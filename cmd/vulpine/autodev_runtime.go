package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/Zts0hg/vulpine/internal/mcpintegration"
	"github.com/Zts0hg/vulpine/internal/media"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Zts0hg/vulpine/internal/autodev"
	"github.com/Zts0hg/vulpine/internal/automemory"
	"github.com/Zts0hg/vulpine/internal/checkpoint"
	"github.com/Zts0hg/vulpine/internal/childruntime"
	"github.com/Zts0hg/vulpine/internal/compaction"
	"github.com/Zts0hg/vulpine/internal/engine"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/memory"
	"github.com/Zts0hg/vulpine/internal/middleware"
	"github.com/Zts0hg/vulpine/internal/modelinvoke"
	"github.com/Zts0hg/vulpine/internal/permission"
	"github.com/Zts0hg/vulpine/internal/provider"
	"github.com/Zts0hg/vulpine/internal/registryexec"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/runtimecompaction"
	"github.com/Zts0hg/vulpine/internal/runtimejournal"
	"github.com/Zts0hg/vulpine/internal/schema"
	"github.com/Zts0hg/vulpine/internal/session"
	"github.com/Zts0hg/vulpine/internal/slash"
	"github.com/Zts0hg/vulpine/internal/slash/skilltool"
	"github.com/Zts0hg/vulpine/internal/subagent"
	"github.com/Zts0hg/vulpine/internal/todopolicy"
	"github.com/Zts0hg/vulpine/internal/toolresult"
	"github.com/Zts0hg/vulpine/internal/toolruntime"
	"github.com/Zts0hg/vulpine/internal/tools"
	"github.com/Zts0hg/vulpine/internal/turnpolicy"
)

type autodevProviderFactory func(llmconfig.ResolvedConfig) (provider.LLMProvider, error)

type autodevRuntimeCoreFactory struct {
	llmConfig      llmconfig.ResolvedConfig
	maxTurns       int
	newChildRunner childRunnerFactory
	newProvider    autodevProviderFactory
}

var _ autodev.CoreRunnerFactory = (*autodevRuntimeCoreFactory)(nil)

func (f *autodevRuntimeCoreFactory) New(ctx context.Context, workDir, model string) (autodev.CoreRunner, error) {
	if model == "" {
		model = f.llmConfig.Model
	}
	providerFactory := f.newProvider
	if providerFactory == nil {
		providerFactory = provider.NewProvider
	}
	providerState, err := newAutodevProviderState(f.llmConfig.WithModel(model), providerFactory)
	if err != nil {
		return nil, err
	}
	workDir, err = filepath.Abs(workDir)
	if err != nil {
		return nil, err
	}

	store := session.NewFileStore(workDir)
	stored, err := store.Create(session.CreateOptions{Source: session.SOURCECLI, WorkDir: workDir})
	if err != nil {
		return nil, fmt.Errorf("创建 Session 失败: %w", err)
	}
	memoryStore := memory.NewSessionStore(workDir, stored.RootDir)
	if err := memoryStore.EnsureFiles(); err != nil {
		return nil, fmt.Errorf("初始化文件记忆失败: %w", err)
	}
	checkpointer := checkpoint.New(checkpoint.Config{SessionDir: stored.RootDir})
	if checkpointDisabled() {
		checkpointer.SetDisabled(true)
	}
	permissions := permission.NewCoordinator(permission.Config{
		State: permission.NewState(permission.ModeFullAccess, true), Workspace: workDir, CWD: workDir,
	})
	questionBridge := &autodevQuestionBridge{}
	skillRegistry := slash.NewRegistry(workDir)
	if err := skillRegistry.Load(); err != nil {
		log.Printf("[slash] registry load failed: %v", err)
	}
	activations := &runtimeActivations{}
	skillRegistry.OnActivate(activations.record)
	autoMemory := automemory.NewStore(store.HomeDir(), workDir)
	messageID := &runtimeMessageID{}
	extractionCtx, cancelExtraction := context.WithCancel(ctx)
	var extraction sync.WaitGroup

	assets := &autodevRunAssets{
		provider: providerState, workDir: workDir,
		autoMemory: autoMemory,
		byRun:      make(map[session.RunID]*autodevRunAsset),
	}
	var parentSession *vulpineruntime.AgentSession
	childFor := func(assemblies ...vulpineruntime.RunAssembly) subagent.Runner {
		var services vulpineruntime.SessionServices
		var allowed []string
		if len(assemblies) > 0 {
			services = assemblies[0].Services
			allowed = assemblies[0].AllowedTools
		} else if parentSession != nil {
			services = parentSession.Services()
		}
		if f.newChildRunner == nil {
			return nil
		}
		return f.newChildRunner(childruntime.Config{
			Services: services, ParentTools: allowed,
			Provider: providerState, WorkDir: workDir, HomeDir: store.HomeDir(),
			ParentProfile:    childruntime.ParentProfile(vulpineruntime.AutodevPipeline),
			ProviderProtocol: strings.ToLower(strings.TrimSpace(providerState.configSnapshot().Protocol)),
			Model:            providerState.model(), Permission: permissions,
		})
	}
	fork := &autodevForkRunner{newRunner: func() subagent.Runner { return childFor() }, parentSessionID: string(stored.ID)}
	slashExecutor := slash.NewExecutor(slash.WithWorkDir(workDir), slash.WithForkRunner(fork))

	dependencies := vulpineruntime.HarnessDependencies{
		NewSessionServices: mcpintegration.Factory(store.HomeDir()),
		NewArtifactJournal: func(_ context.Context, assembly vulpineruntime.RunAssembly) (vulpineruntime.SessionArtifactJournal, error) {
			asset, err := assets.get(assembly)
			if err != nil {
				return nil, err
			}
			return asset.journal, nil
		},
		NewTelemetryJournal: func(_ context.Context, assembly vulpineruntime.RunAssembly) (vulpineruntime.TelemetryJournal, error) {
			asset, err := assets.get(assembly)
			if err != nil {
				return nil, err
			}
			return asset.journal, nil
		},
		NewModel: func(_ context.Context, assembly vulpineruntime.RunAssembly) (engine.ModelInvoker, error) {
			asset, err := assets.get(assembly)
			if err != nil {
				return nil, err
			}
			return asset.journal.WrapModel(modelinvoke.New(providerState, modelinvoke.Config{ResolveImage: media.NewStore(assembly.Session.RootDir).Resolve, OnSuccess: asset.compactor.ResetCircuitBreaker})), nil
		},
		NewTools: func(_ context.Context, assembly vulpineruntime.RunAssembly) (engine.ToolExecutor, error) {
			asset, err := assets.get(assembly)
			if err != nil {
				return nil, err
			}
			registry := tools.NewRegistry()
			registry.Use(middleware.NewCheckpointMiddleware(checkpointer, messageID.get, workDir))
			registry.Register(tools.NewReadFileTool(workDir))
			registry.Register(tools.NewWriteFileTool(workDir))
			registry.Register(tools.NewBashTool(workDir))
			registry.Register(tools.NewEditFileTool(workDir))
			registry.Register(tools.NewReadTodoTool(stored.RootDir))
			registry.Register(tools.NewUpdateTodoTool(stored.RootDir))
			registry.Register(subagent.NewTool(childFor(assembly), string(stored.ID)))
			registry.Register(skilltool.NewSkillTool(skillRegistry, slashExecutor, func() string { return string(stored.ID) }))
			registry.Register(tools.NewAskUserQuestionTool(questionBridge))
			if err := mountExternalTools(registry, assembly.Services); err != nil {
				return nil, err
			}
			registry = permission.DecorateRegistry(registry, permissions)
			hook := combineResultHooks(conditionalSkillHook(skillRegistry), asset.hooks.RecordCallback(asset.tracker))
			capabilities := registryexec.CapabilitiesWithContext(registry, assembly.AllowedTools, func(ctx context.Context) context.Context {
				return tools.WithRunContext(ctx, string(assembly.Session.ID), string(assembly.Run.RunID))
			}, hook)
			base := toolruntime.New(capabilities, toolresult.OSFileSystem{}, filepath.Join(assembly.Session.RootDir, "tool-results")).WithImageStore(media.NewStore(assembly.Session.RootDir))
			return asset.journal.WrapTools(base), nil
		},
		NewPolicy: func(context.Context, vulpineruntime.RunAssembly) (engine.TurnPolicy, error) {
			return turnpolicy.New(turnpolicy.Config{Bind: func(context.Context, engine.RunInput) (turnpolicy.Bindings, error) {
				return turnpolicy.Bindings{
					NextTurn: func(context.Context, int) ([]string, error) { return activations.drain(), nil },
					TODOGate: func(context.Context) (string, error) { return todopolicy.CompletionReminder(stored.RootDir, true), nil },
				}, nil
			}}), nil
		},
		NewContext: func(_ context.Context, assembly vulpineruntime.RunAssembly) (vulpineruntime.ContextCollector, vulpineruntime.ContextCompactor, error) {
			asset, err := assets.get(assembly)
			if err != nil {
				return nil, nil, err
			}
			collector := vulpineruntime.NewPromptCollector(workDir).
				WithInteractiveAsk(true).
				WithMemory(memoryStore.WorkingMemoryPath()).
				WithAutoMemory(autoMemory, automemory.MainMemoryGuidance).
				WithSkillList(func() string {
					window := compaction.NewModelRegistry().Lookup(assembly.Spec.Model)
					return skilltool.FormatSkillsWithinBudget(skillRegistry.ModelInvocable(), window)
				})
			return collector, runtimecompaction.New(asset.compactor), nil
		},
	}
	harness, err := vulpineruntime.NewRuntimeHarness(store, dependencies)
	if err != nil {
		cancelExtraction()
		return nil, err
	}
	agentSession, err := harness.OpenSession(ctx, vulpineruntime.AutodevPipeline, stored.ID)
	if err != nil {
		cancelExtraction()
		return nil, err
	}
	parentSession = agentSession
	failed := true
	defer func() {
		if failed {
			cancelExtraction()
			_ = agentSession.Close(context.Background())
		}
	}()

	maxTurns := f.maxTurns
	runner, err := autodev.NewRuntimeCoreRunner(autodev.RuntimeCoreRunnerConfig{
		Session: agentSession, WorkDir: workDir,
		BaseSpec: vulpineruntime.RunSpec{
			ProviderProtocol: strings.ToLower(strings.TrimSpace(f.llmConfig.Protocol)),
			Model:            model, WorkDir: workDir, MaxTurns: &maxTurns,
		},
		SetQuestionAsker: questionBridge.set,
		SetModel:         providerState.setModel,
		StagePrompt: func(ctx context.Context, command, args string) (string, error) {
			commandValue, ok := skillRegistry.Lookup(command)
			if !ok {
				return "", fmt.Errorf("slash command %q not found", command)
			}
			result, err := slashExecutor.Execute(ctx, commandValue, args, string(stored.ID))
			if err != nil {
				return "", fmt.Errorf("materialize %q: %w", command, err)
			}
			return result.Content, nil
		},
		BeforeRun: func(context.Context, autodev.CoreAttempt) error {
			nextSequence, err := session.NewMessageLog(stored).NextSeq()
			if err != nil {
				return fmt.Errorf("读取下一条消息序号失败: %w", err)
			}
			if err := memory.NewStateHistory(memoryStore).SnapshotBeforeMessage(nextSequence); err != nil {
				return fmt.Errorf("创建 session state 快照失败: %w", err)
			}
			id := fmt.Sprintf("%d", nextSequence)
			messageID.set(id)
			if err := checkpointer.MakeSnapshot(id); err != nil {
				log.Printf("[Checkpoint] 创建快照失败，将继续执行: %v", err)
			}
			return nil
		},
		AfterRun: func(_ context.Context, result vulpineruntime.RunResult, _ error) {
			if !result.ReturnedResult() {
				return
			}
			asset := assets.lookup(result.RunID)
			if asset == nil {
				return
			}
			defer func() {
				if recovered := recover(); recovered != nil {
					log.Printf("[automemory] extraction launch panic recovered: %v", recovered)
				}
			}()
			asset.hooks.FireTrackedContext(extractionCtx, &extraction, stored, string(result.RunID), asset.tracker)
		},
		Drain: func(ctx context.Context) error { return waitForExtraction(ctx, &extraction) },
		Close: func(ctx context.Context) error {
			waitErr := waitForExtraction(ctx, &extraction)
			cancelExtraction()
			recoveryCtx, cancelRecovery := context.WithTimeout(context.Background(), 5*time.Second)
			recoveryErr := agentSession.RecoverRunFinish(recoveryCtx)
			cancelRecovery()
			closeCtx, cancelClose := context.WithTimeout(context.Background(), 5*time.Second)
			closeErr := agentSession.Close(closeCtx)
			cancelClose()
			return errors.Join(waitErr, recoveryErr, closeErr)
		},
	})
	if err != nil {
		return nil, err
	}
	failed = false
	return runner, nil
}

type autodevRunAsset struct {
	journal   *runtimejournal.Journal
	compactor *compaction.Compactor
	hooks     *automemory.PerRunHooks
	tracker   *automemory.Tracker
}

type autodevRunAssets struct {
	mu         sync.Mutex
	provider   provider.LLMProvider
	workDir    string
	autoMemory *automemory.Store
	byRun      map[session.RunID]*autodevRunAsset
}

func (s *autodevRunAssets) get(assembly vulpineruntime.RunAssembly) (*autodevRunAsset, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if asset := s.byRun[assembly.Run.RunID]; asset != nil {
		return asset, nil
	}
	config := compaction.DefaultCompactionConfig()
	config.Model = assembly.Spec.Model
	config.SessionDir = assembly.Session.RootDir
	config.TranscriptPath = filepath.Join(assembly.Session.RootDir, "transcript.jsonl")
	compactor, err := compaction.NewCompactor(s.provider, config)
	if err != nil {
		return nil, err
	}
	journal, err := runtimejournal.New(assembly)
	if err != nil {
		return nil, err
	}
	hooks := automemory.NewPerRunHooks(s.provider, s.autoMemory, s.workDir)
	tracker := hooks.NewTracker()
	asset := &autodevRunAsset{journal: journal, compactor: compactor, hooks: hooks, tracker: tracker}
	s.byRun[assembly.Run.RunID] = asset
	return asset, nil
}

func (s *autodevRunAssets) lookup(runID session.RunID) *autodevRunAsset {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.byRun[runID]
}

type autodevProviderState struct {
	mu          sync.RWMutex
	config      llmconfig.ResolvedConfig
	provider    provider.LLMProvider
	newProvider autodevProviderFactory
}

func newAutodevProviderState(config llmconfig.ResolvedConfig, factory autodevProviderFactory) (*autodevProviderState, error) {
	created, err := factory(config)
	if err != nil {
		return nil, err
	}
	return &autodevProviderState{config: config, provider: created, newProvider: factory}, nil
}

func (s *autodevProviderState) Generate(ctx context.Context, messages []schema.Message, definitions []schema.ToolDefinition) (*provider.GenerateResponse, error) {
	s.mu.RLock()
	current := s.provider
	s.mu.RUnlock()
	return current.Generate(ctx, messages, definitions)
}

func (s *autodevProviderState) GenerateWithOptions(ctx context.Context, messages []schema.Message, definitions []schema.ToolDefinition, options provider.GenerateOptions) (*provider.GenerateResponse, error) {
	s.mu.RLock()
	current := s.provider
	s.mu.RUnlock()
	if generator, ok := current.(provider.OptionsGenerator); ok {
		return generator.GenerateWithOptions(ctx, messages, definitions, options)
	}
	return current.Generate(ctx, messages, definitions)
}

func (s *autodevProviderState) setModel(model string) error {
	s.mu.RLock()
	config := s.config.WithModel(model)
	s.mu.RUnlock()
	created, err := s.newProvider(config)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.config, s.provider = config, created
	s.mu.Unlock()
	return nil
}

func (s *autodevProviderState) model() string { return s.configSnapshot().Model }

func (s *autodevProviderState) configSnapshot() llmconfig.ResolvedConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.config
}

type autodevQuestionBridge struct {
	mu   sync.RWMutex
	next autodev.QuestionAsker
}

func (b *autodevQuestionBridge) set(next autodev.QuestionAsker) {
	b.mu.Lock()
	b.next = next
	b.mu.Unlock()
}

func (b *autodevQuestionBridge) Ask(ctx context.Context, questions []tools.Question) ([]tools.Answer, error) {
	b.mu.RLock()
	next := b.next
	b.mu.RUnlock()
	if next == nil {
		return nil, errors.New("autodev Engineer question port is unavailable")
	}
	mapped := make([]autodev.Question, len(questions))
	for index, question := range questions {
		options := make([]autodev.Option, len(question.Options))
		for optionIndex, option := range question.Options {
			options[optionIndex] = autodev.Option{Label: option.Label, Description: option.Description, Preview: option.Preview}
		}
		mapped[index] = autodev.Question{Header: question.Header, Prompt: question.Prompt, Options: options, MultiSelect: question.MultiSelect}
	}
	answers, err := next.Ask(ctx, mapped)
	if err != nil {
		return nil, err
	}
	result := make([]tools.Answer, len(answers))
	for index, answer := range answers {
		result[index] = tools.Answer{QuestionText: answer.QuestionText, Value: answer.Value, Preview: answer.Preview, Notes: answer.Notes}
	}
	return result, nil
}

type autodevForkRunner struct {
	newRunner       func() subagent.Runner
	parentSessionID string
}

func (r *autodevForkRunner) PermissionEnforced() bool {
	runner := r.newRunner()
	return runner != nil && runner.PermissionEnforced()
}

func (r *autodevForkRunner) Run(ctx context.Context, task, agentType string, allowedTools []string) (string, error) {
	runner := r.newRunner()
	if runner == nil {
		return "", errors.New("fork runner: subagent runner unavailable")
	}
	invocation, _ := tools.InvocationContextFrom(ctx)
	result, err := runner.Run(ctx, subagent.Request{
		ParentSessionID: r.parentSessionID, ParentRunID: invocation.RunID,
		DelegationID: invocation.ToolCallID, Task: task, Agent: subagent.AgentID(agentType),
		Depth: 1, AllowedTools: allowedTools,
	})
	if err != nil {
		if result == nil {
			return "", err
		}
		return subagent.FormatFailureOutcome(result, err), &subagent.OutcomeError{Outcome: result, Err: err}
	}
	if result == nil {
		return "", nil
	}
	return result.Report, nil
}

func buildRuntimeAutodevDeps(ctx context.Context, config vulpineConfig, reporter autodev.Reporter) (autodev.Deps, error) {
	repoRoot, err := filepath.Abs(config.WorkDir)
	if err != nil {
		return autodev.Deps{}, err
	}
	autodevConfig, err := autodev.Load(repoRoot)
	if err != nil {
		return autodev.Deps{}, err
	}
	if strings.TrimSpace(config.Prompt) != "" {
		autodevConfig.BacklogFile = strings.TrimSpace(config.Prompt)
	}
	autodevConfig.Model = autodev.ResolveModel(config.Model, autodevConfig)
	persona, err := autodev.ResolveEngineerPersona(autodevConfig, repoRoot)
	if err != nil {
		return autodev.Deps{}, err
	}
	if err := validateCLILLM(config); err != nil {
		return autodev.Deps{}, err
	}
	llmConfig := config.ResolvedLLM.WithModel(autodevConfig.Model)
	engineerProvider, err := provider.NewProvider(llmConfig)
	if err != nil {
		return autodev.Deps{}, err
	}
	return autodev.Deps{
		Config: autodevConfig, RepoRoot: repoRoot,
		CoreFactory: &autodevRuntimeCoreFactory{
			llmConfig: llmConfig, maxTurns: config.MaxTurns, newChildRunner: config.NewChildRunner,
		},
		Engineer: autodev.NewEngineerAgent(engineerProvider, autodevConfig.Model, persona),
		Git:      autodev.NewExecGitRunner(), Exec: autodev.NewExecCommandRunner(), Reporter: reporter,
	}, nil
}

func runAutodev(ctx context.Context, config vulpineConfig, reporter autodev.Reporter) error {
	deps, err := buildRuntimeAutodevDeps(ctx, config, reporter)
	if err != nil {
		return err
	}
	return autodev.New(deps).Run(ctx)
}

func autodevConfigForTUILaunch(config vulpineConfig, backlogPath string) vulpineConfig {
	config.Prompt = backlogPath
	return config
}

var _ provider.LLMProvider = (*autodevProviderState)(nil)
var _ provider.OptionsGenerator = (*autodevProviderState)(nil)
var _ tools.UserAsker = (*autodevQuestionBridge)(nil)

func (s *autodevProviderState) ImageInput() string { return s.configSnapshot().ImageInput }
