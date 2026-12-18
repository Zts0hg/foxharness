package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/Zts0hg/vulpine/internal/mcpintegration"
	"github.com/Zts0hg/vulpine/internal/media"
	"log"
	"path/filepath"
	"reflect"
	"strings"
	"sync"

	"github.com/Zts0hg/vulpine/internal/app"
	"github.com/Zts0hg/vulpine/internal/approval"
	"github.com/Zts0hg/vulpine/internal/automemory"
	"github.com/Zts0hg/vulpine/internal/childruntime"
	"github.com/Zts0hg/vulpine/internal/compaction"
	"github.com/Zts0hg/vulpine/internal/engine"
	"github.com/Zts0hg/vulpine/internal/feishu"
	"github.com/Zts0hg/vulpine/internal/memory"
	"github.com/Zts0hg/vulpine/internal/modelinvoke"
	"github.com/Zts0hg/vulpine/internal/permission"
	"github.com/Zts0hg/vulpine/internal/provider"
	"github.com/Zts0hg/vulpine/internal/registryexec"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/runtimecompaction"
	"github.com/Zts0hg/vulpine/internal/runtimejournal"
	"github.com/Zts0hg/vulpine/internal/schema"
	"github.com/Zts0hg/vulpine/internal/session"
	"github.com/Zts0hg/vulpine/internal/subagent"
	"github.com/Zts0hg/vulpine/internal/todopolicy"
	"github.com/Zts0hg/vulpine/internal/toolresult"
	"github.com/Zts0hg/vulpine/internal/toolruntime"
	"github.com/Zts0hg/vulpine/internal/tools"
	"github.com/Zts0hg/vulpine/internal/turnpolicy"
)

type feishuTaskExecutionFactory struct {
	provider  provider.LLMProvider
	workDir   string
	messenger feishu.TextMessenger
	store     *session.FileStore
	approvals *approval.Store
	mu        sync.Mutex
	closed    bool
	sessions  map[feishuConversationKey]*feishuLiveSession
}

func newFeishuTaskExecutionFactory(
	modelProvider provider.LLMProvider,
	workDir string,
	messenger feishu.TextMessenger,
	store *session.FileStore,
	approvals *approval.Store,
) *feishuTaskExecutionFactory {
	return &feishuTaskExecutionFactory{
		provider: modelProvider, workDir: workDir, messenger: messenger, store: store, approvals: approvals,
		sessions: make(map[feishuConversationKey]*feishuLiveSession),
	}
}

func (f *feishuTaskExecutionFactory) PrepareTask(ctx context.Context, request feishu.TaskExecutionRequest) (feishu.PreparedTaskExecution, error) {
	if err := provider.CheckTaskLogin(ctx, f.provider); err != nil {
		return feishu.PreparedTaskExecution{}, err
	}
	live, err := f.conversation(ctx, request)
	if err != nil {
		return feishu.PreparedTaskExecution{}, err
	}
	defer live.unlock()
	if request.ForceNewSession && live.session != nil {
		if err := closeFeishuSession(ctx, live.session); err != nil {
			return feishu.PreparedTaskExecution{}, err
		}
		live.session, live.stored = nil, nil
	}
	if err := ctx.Err(); err != nil {
		return feishu.PreparedTaskExecution{}, err
	}
	created := false
	if live.stored == nil {
		live.stored, created, err = f.selectSession(request)
		if err != nil {
			return feishu.PreparedTaskExecution{}, err
		}
	}
	stored := live.stored
	if live.session == nil {
		harness, harnessErr := vulpineruntime.NewRuntimeHarness(f.store, feishuSessionDependencies(f.store.HomeDir()))
		if harnessErr != nil {
			return feishu.PreparedTaskExecution{}, harnessErr
		}
		live.session, err = harness.OpenSession(ctx, vulpineruntime.FeishuRemote, stored.ID)
		if err != nil {
			return feishu.PreparedTaskExecution{}, err
		}
	}
	application, err := f.newApplication(request, stored, live.session)
	if err != nil {
		return feishu.PreparedTaskExecution{
			Session: app.SessionInfo{
				ID: string(stored.ID), Directory: stored.RootDir, TranscriptPath: stored.TranscriptPath(),
			},
			Created: created, SetupError: err,
		}, nil
	}
	return feishu.PreparedTaskExecution{
		Application: application,
		Session: app.SessionInfo{
			ID: string(stored.ID), Directory: stored.RootDir, TranscriptPath: stored.TranscriptPath(),
		},
		Created: created,
		Drain:   application.Drain,
	}, nil
}

func (f *feishuTaskExecutionFactory) selectSession(request feishu.TaskExecutionRequest) (*session.StoredSession, bool, error) {
	if !request.ForceNewSession {
		stored, err := f.store.Latest(session.LookupOptions{
			Source: session.SOURCEFeishu, UserID: request.Task.SenderID, ChatID: request.Task.ChatID,
		})
		if err == nil {
			return stored, false, nil
		}
		if !errors.Is(err, session.ErrNotFound) {
			return nil, false, err
		}
	}
	stored, err := f.store.Create(session.CreateOptions{
		Source: session.SOURCEFeishu, WorkDir: f.workDir,
		UserID: request.Task.SenderID, ChatID: request.Task.ChatID,
	})
	if err != nil {
		return nil, false, err
	}
	if err := memory.NewSessionStore(f.workDir, stored.RootDir).EnsureWorkingMemory(); err != nil {
		return nil, false, fmt.Errorf("初始化 Working Memory 失败: %w", err)
	}
	return stored, true, nil
}

func (f *feishuTaskExecutionFactory) newApplication(request feishu.TaskExecutionRequest, stored *session.StoredSession, agentSession *vulpineruntime.AgentSession) (*app.RuntimeApplication, error) {
	metadata := snapshotFeishuProvider(f.provider)
	autoMemory := automemory.NewStore(f.store.HomeDir(), f.workDir)
	workingMemory := memory.NewSessionStore(f.workDir, stored.RootDir)
	hooks := automemory.NewPerRunHooks(f.provider, autoMemory, f.workDir)
	tracker := hooks.NewTracker()
	evidence := feishuPermissionEvidence(f.store, stored.ID, request.Prompt)
	permissionPort := feishu.NewPermissionPort(request.Task.ChatID, f.messenger, f.approvals)
	coordinator := permission.NewCoordinator(permission.Config{
		State: permission.NewState(permission.ModeAsk, false), Workspace: f.workDir, CWD: f.workDir,
		Source:   permission.SourceMain,
		Approver: applicationPermissionApprover{port: permissionPort, taskID: request.Task.TaskID},
		Evidence: evidence,
	})
	compactionConfig := compaction.DefaultCompactionConfig()
	compactionConfig.Model = metadata.model
	compactionConfig.SessionDir = stored.RootDir
	compactionConfig.TranscriptPath = stored.TranscriptPath()
	compactor, err := compaction.NewCompactor(f.provider, compactionConfig)
	if err != nil {
		return nil, err
	}
	assets := &feishuRunAssets{}
	dependencies := vulpineruntime.HarnessDependencies{
		NewArtifactJournal: func(_ context.Context, assembly vulpineruntime.RunAssembly) (vulpineruntime.SessionArtifactJournal, error) {
			return assets.journalFor(assembly)
		},
		NewTelemetryJournal: func(_ context.Context, assembly vulpineruntime.RunAssembly) (vulpineruntime.TelemetryJournal, error) {
			return assets.journalFor(assembly)
		},
		NewModel: func(_ context.Context, assembly vulpineruntime.RunAssembly) (engine.ModelInvoker, error) {
			journal, err := assets.journalFor(assembly)
			if err != nil {
				return nil, err
			}
			return journal.WrapModel(modelinvoke.New(f.provider, modelinvoke.Config{ResolveImage: media.NewStore(assembly.Session.RootDir).Resolve, OnSuccess: compactor.ResetCircuitBreaker})), nil
		},
		NewTools: func(_ context.Context, assembly vulpineruntime.RunAssembly) (engine.ToolExecutor, error) {
			journal, err := assets.journalFor(assembly)
			if err != nil {
				return nil, err
			}
			registry := f.buildTools(stored, metadata, coordinator, evidence, assembly)
			if err := mcpintegration.Mount(registry, assembly.Services); err != nil {
				return nil, err
			}
			registry = permission.DecorateRegistry(registry, coordinator, evidence)
			capabilities := registryexec.CapabilitiesWithContext(
				registry, assembly.AllowedTools,
				func(ctx context.Context) context.Context {
					return tools.WithRunContext(ctx, string(assembly.Session.ID), string(assembly.Run.RunID))
				},
				hooks.RecordCallback(tracker),
			)
			base := toolruntime.New(capabilities, toolresult.OSFileSystem{}, filepath.Join(assembly.Session.RootDir, "tool-results")).WithImageStore(media.NewStore(assembly.Session.RootDir))
			return journal.WrapTools(base), nil
		},
		NewPolicy: func(context.Context, vulpineruntime.RunAssembly) (engine.TurnPolicy, error) {
			return newFeishuTurnPolicy(stored.RootDir), nil
		},
		NewContext: func(_ context.Context, _ vulpineruntime.RunAssembly) (vulpineruntime.ContextCollector, vulpineruntime.ContextCompactor, error) {
			collector := vulpineruntime.NewPromptCollector(f.workDir).WithMemory(workingMemory.WorkingMemoryPath()).WithAutoMemory(autoMemory, automemory.MainMemoryGuidance)
			return collector, runtimecompaction.New(compactor), nil
		},
	}
	runSpec := vulpineruntime.RunSpec{
		ForceNewSession:  request.ForceNewSession,
		ProviderProtocol: metadata.protocol, Model: metadata.model, WorkDir: f.workDir,
	}
	application, err := app.NewRuntimeApplication(app.RuntimeApplicationConfig{
		Session: feishuTaskRuntime{session: agentSession, dependencies: dependencies},
		Info: app.SessionInfo{
			ID: string(stored.ID), Directory: stored.RootDir, TranscriptPath: stored.TranscriptPath(),
		},
		RunSpec: runSpec,
		AfterRun: func(_ context.Context, result vulpineruntime.RunResult, _ error) {
			if !result.ReturnedResult() {
				return
			}
			defer func() {
				if recovered := recover(); recovered != nil {
					log.Printf("[Feishu Runtime] memory extraction launch panic recovered: %v", recovered)
				}
			}()
			hooks.Fire(stored, string(result.RunID), tracker)
		},
		Drain: func(ctx context.Context) error {
			return agentSession.RecoverRunFinish(ctx)
		},
	})
	if err != nil {
		return nil, err
	}
	return application, nil
}

/* newFeishuTurnPolicy builds the run policy for one Feishu task session root,
 * binding the TODO completion gate to that session's checklist. */
func newFeishuTurnPolicy(sessionRoot string) engine.TurnPolicy {
	return turnpolicy.New(turnpolicy.Config{Bind: func(context.Context, engine.RunInput) (turnpolicy.Bindings, error) {
		return turnpolicy.Bindings{
			TODOGate: func(context.Context) (string, error) {
				return todopolicy.CompletionReminder(sessionRoot, true), nil
			},
		}, nil
	}})
}

type applicationPermissionApprover struct {
	port   app.PermissionPort
	taskID string
}

func (a applicationPermissionApprover) Approve(ctx context.Context, request permission.ApprovalRequest) (permission.UserDecision, error) {
	invocation, _ := tools.InvocationContextFrom(ctx)
	correlationID := invocation.ToolCallID
	if correlationID == "" {
		correlationID = request.Request.ToolCall.ID
	}
	if correlationID == "" {
		correlationID = a.taskID
	}
	effects := make([]string, len(request.Request.Capabilities.Effects))
	for index, effect := range request.Request.Capabilities.Effects {
		effects[index] = string(effect)
	}
	mapped := app.PermissionRequest{
		Correlation: app.InteractionCorrelation{
			ID: correlationID, SessionID: invocation.SessionID,
			RunID: invocation.RunID, ToolCallID: request.Request.ToolCall.ID,
		},
		ToolName: request.Request.ToolName, Arguments: request.Request.Arguments,
		Action: request.Request.Action, Risk: string(request.Request.Risk), Source: string(request.Request.Source),
		CWD: request.Request.CWD, Workspace: request.Request.Workspace, Effects: effects,
		ReviewerFailure: request.ReviewerFailure,
	}
	if request.Review != nil {
		mapped.ReviewerReason = request.Review.Rationale
	}
	response, err := a.port.RequestPermission(ctx, mapped)
	if err != nil {
		return permission.UserDecision{}, err
	}
	if response.CorrelationID != correlationID {
		return permission.UserDecision{}, fmt.Errorf("Feishu permission response correlation %q does not match %q", response.CorrelationID, correlationID)
	}
	switch response.Decision {
	case app.PermissionAllowOnce:
		return permission.UserDecision{Kind: permission.UserAllowOnce}, nil
	case app.PermissionAllowSession:
		return permission.UserDecision{Kind: permission.UserAllowSession}, nil
	case app.PermissionDenyWithFeedback:
		return permission.UserDecision{Kind: permission.UserDenyFeedback, Feedback: response.Feedback}, nil
	default:
		return permission.UserDecision{Kind: permission.UserDeny}, nil
	}
}

func (f *feishuTaskExecutionFactory) buildTools(
	stored *session.StoredSession,
	metadata feishuProviderMetadata,
	coordinator *permission.Coordinator,
	evidence permission.EvidenceProvider,
	assemblies ...vulpineruntime.RunAssembly,
) tools.Registry {
	var assembly vulpineruntime.RunAssembly
	if len(assemblies) > 0 {
		assembly = assemblies[0]
	}
	registry := tools.NewRegistry()
	registry.Register(tools.NewReadFileTool(f.workDir))
	registry.Register(tools.NewWriteFileTool(f.workDir))
	registry.Register(tools.NewEditFileTool(f.workDir))
	registry.Register(tools.NewBashTool(f.workDir))
	registry.Register(tools.NewReadTodoTool(stored.RootDir))
	registry.Register(tools.NewUpdateTodoTool(stored.RootDir))
	child := childruntime.New(childruntime.Config{
		Services: assembly.Services, ParentTools: assembly.AllowedTools,
		Provider: f.provider, WorkDir: f.workDir, HomeDir: f.store.HomeDir(),
		ParentProfile:    childruntime.FeishuRemote,
		ProviderProtocol: metadata.protocol, Model: metadata.model,
		Permission: coordinator, ParentEvidence: evidence,
	})
	registry.Register(subagent.NewTool(child, string(stored.ID)))
	if len(assemblies) == 0 {
		return permission.DecorateRegistry(registry, coordinator, evidence)
	}
	return registry
}

type feishuProviderMetadata struct {
	protocol string
	model    string
}

type feishuProviderMetadataSource interface {
	ProviderProtocol() string
	ModelName() string
}

func snapshotFeishuProvider(modelProvider provider.LLMProvider) feishuProviderMetadata {
	if isNilProvider(modelProvider) {
		return feishuProviderMetadata{}
	}
	metadata, ok := modelProvider.(feishuProviderMetadataSource)
	if !ok {
		return feishuProviderMetadata{}
	}
	return feishuProviderMetadata{
		protocol: strings.ToLower(strings.TrimSpace(metadata.ProviderProtocol())),
		model:    metadata.ModelName(),
	}
}

func isNilProvider(value provider.LLMProvider) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}

func feishuPermissionEvidence(store *session.FileStore, sessionID session.ID, currentPrompt string) permission.EvidenceProvider {
	return func(request permission.Request) permission.Evidence {
		var messages []schema.Message
		stored, err := store.Open(sessionID)
		if err == nil {
			records, loadErr := session.NewMessageLog(stored).LoadRecords()
			if loadErr == nil {
				messages = make([]schema.Message, 0, len(records)+1)
				for _, record := range records {
					messages = append(messages, record.Message)
				}
			}
		}
		if strings.TrimSpace(currentPrompt) != "" && !containsFeishuUserMessage(messages, currentPrompt) {
			messages = append(messages, schema.Message{Role: schema.RoleUser, Content: currentPrompt})
		}
		return permission.BuildEvidence(messages, nil, request)
	}
}

func containsFeishuUserMessage(messages []schema.Message, content string) bool {
	for _, message := range messages {
		if message.Role == schema.RoleUser && message.ToolCallID == "" && message.Content == content {
			return true
		}
	}
	return false
}

type feishuRunAssets struct {
	mu      sync.Mutex
	journal *runtimejournal.Journal
	runID   session.RunID
}

func (a *feishuRunAssets) journalFor(assembly vulpineruntime.RunAssembly) (*runtimejournal.Journal, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.journal != nil {
		if a.runID != assembly.Run.RunID {
			return nil, errors.New("Feishu runtime assets cannot span multiple runs")
		}
		return a.journal, nil
	}
	journal, err := runtimejournal.New(assembly)
	if err != nil {
		return nil, err
	}
	a.journal = journal
	a.runID = assembly.Run.RunID
	return journal, nil
}
