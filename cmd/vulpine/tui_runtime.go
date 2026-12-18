package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/Zts0hg/vulpine/internal/mcpintegration"
	"github.com/Zts0hg/vulpine/internal/media"
	"github.com/Zts0hg/vulpine/internal/privatefile"
	"log"
	"os"
	"path/filepath"
	"sort"

	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Zts0hg/vulpine/internal/app"
	"github.com/Zts0hg/vulpine/internal/automemory"
	"github.com/Zts0hg/vulpine/internal/checkpoint"
	"github.com/Zts0hg/vulpine/internal/childruntime"
	"github.com/Zts0hg/vulpine/internal/collaboration"
	"github.com/Zts0hg/vulpine/internal/compaction"
	"github.com/Zts0hg/vulpine/internal/engine"
	"github.com/Zts0hg/vulpine/internal/interactionruntime"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/memory"
	"github.com/Zts0hg/vulpine/internal/metrics"
	"github.com/Zts0hg/vulpine/internal/middleware"
	"github.com/Zts0hg/vulpine/internal/modelinvoke"
	"github.com/Zts0hg/vulpine/internal/packageconfig"
	"github.com/Zts0hg/vulpine/internal/packageloader"
	"github.com/Zts0hg/vulpine/internal/permission"
	"github.com/Zts0hg/vulpine/internal/planruntime"
	"github.com/Zts0hg/vulpine/internal/provider"
	"github.com/Zts0hg/vulpine/internal/registryexec"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/runtimecompaction"
	"github.com/Zts0hg/vulpine/internal/runtimejournal"
	"github.com/Zts0hg/vulpine/internal/scenarioexec"
	"github.com/Zts0hg/vulpine/internal/schema"
	"github.com/Zts0hg/vulpine/internal/session"
	"github.com/Zts0hg/vulpine/internal/settings"
	"github.com/Zts0hg/vulpine/internal/slash"
	"github.com/Zts0hg/vulpine/internal/slash/skilltool"
	"github.com/Zts0hg/vulpine/internal/subagent"
	"github.com/Zts0hg/vulpine/internal/todopolicy"
	"github.com/Zts0hg/vulpine/internal/toolexec"
	"github.com/Zts0hg/vulpine/internal/toolresult"
	"github.com/Zts0hg/vulpine/internal/toolruntime"
	"github.com/Zts0hg/vulpine/internal/tools"
	"github.com/Zts0hg/vulpine/internal/tui"
	"github.com/Zts0hg/vulpine/internal/turnpolicy"
)

type tuiProviderFactory func(llmconfig.ResolvedConfig) (provider.LLMProvider, error)

type tuiSessionResources struct {
	stored       *session.StoredSession
	memory       *memory.Store
	checkpointer checkpoint.Checkpointer
	messageID    *runtimeMessageID
	compactorsMu sync.Mutex
	compactors   map[session.RunID]*compaction.Compactor
}

/* contextEstimatePublisher republishes the live context estimate each time the
 * engine prepares an invocation, so presentation reads the same
 * tool-overhead-inclusive estimate the engine budgets against. */
type contextEstimatePublisher struct {
	inner     vulpineruntime.ContextCompactor
	mechanism *compaction.Compactor
	publish   func(used int, window int)
}

func (p *contextEstimatePublisher) Compact(ctx context.Context, request vulpineruntime.ContextCompactionRequest) (vulpineruntime.ContextCompactionProposal, error) {
	proposal, err := p.inner.Compact(ctx, request)
	if err != nil {
		return proposal, err
	}
	/* The baseline published the estimate from the compacted history, so a
	 * committed message projection republishes from the result. The durable
	 * session-history proposal rebuilds the projection, and the same
	 * prepare's budget check republishes the post-build estimate. */
	if proposal.Changed && len(proposal.Messages) > 0 {
		p.publishEstimate(proposal.Messages, request.ToolDefinitions)
		return proposal, nil
	}
	p.publishEstimate(request.Messages, request.ToolDefinitions)
	return proposal, nil
}

func (p *contextEstimatePublisher) CheckContext(ctx context.Context, request vulpineruntime.ContextBudgetRequest) error {
	messages := request.Messages
	if len(request.EstimateMessages) > 0 {
		messages = request.EstimateMessages
	}
	p.publishEstimate(messages, request.ToolDefinitions)
	return p.inner.CheckContext(ctx, request)
}

func (p *contextEstimatePublisher) publishEstimate(messages []engine.Message, definitions []engine.ToolDefinition) {
	if p.publish == nil {
		return
	}
	overhead := metrics.EstimateToolDefinitions(metrics.RoughEstimator{}, definitions)
	p.publish(p.mechanism.Estimate(messages)+overhead, p.mechanism.ContextWindow())
}

type tuiRunResources struct {
	hooks     *automemory.PerRunHooks
	tracker   *automemory.Tracker
	lifecycle *planruntime.Lifecycle
	// skillExposedToModel mirrors whether the run's capability-filtered
	// surface actually exposes the skill tool; the activation drain is gated
	// on it, matching the baseline registry-exposure gate.
	skillExposedToModel bool
	// todoUpdateExposedToModel mirrors whether the resolved post-ceiling tool
	// intersection keeps update_todo reachable. The TODO completion gate can
	// demand nothing else, so it must stay disarmed when this is false. A nil
	// restriction leaves every registered tool exposed.
	todoUpdateExposedToModel bool
}

// runExposesSkillTool reports whether the surface the model currently sees
// includes the skill tool. A Formal Plan lifecycle advertises whatever its
// active phase registry holds, so the check is re-evaluated at drain time
// and additionally requires the run's allowed-tools to keep the skill tool
// exposed; plain runs use the capability-filtered exposure snapshot.
func runExposesSkillTool(run tuiRunResources) bool {
	if run.lifecycle != nil {
		if !run.skillExposedToModel {
			return false
		}
		for _, definition := range run.lifecycle.GetAvailableTools() {
			if definition.Name == "skill" {
				return true
			}
		}
		return false
	}
	return run.skillExposedToModel
}

// runExposesTodoUpdateTool reports whether the surface the model currently
// sees includes update_todo, the only tool the TODO completion gate can
// demand. Plain runs resolve it from the allowed-tools exposure snapshot; a
// Formal Plan lifecycle resolves it from the active phase registry at gate
// time, because update_todo belongs to its checklist and implementation
// surfaces rather than the initial proposal surface.
func runExposesTodoUpdateTool(run tuiRunResources) bool {
	if run.lifecycle != nil {
		if !run.todoUpdateExposedToModel {
			return false
		}
		for _, definition := range run.lifecycle.GetAvailableTools() {
			if definition.Name == "update_todo" {
				return true
			}
		}
		return false
	}
	return run.todoUpdateExposedToModel
}

type tuiRuntimeComposition struct {
	mu sync.Mutex

	config          vulpineConfig
	workDir         string
	store           *session.FileStore
	harness         *vulpineruntime.RuntimeHarness
	providerFactory tuiProviderFactory
	providers       map[string]provider.LLMProvider
	resources       map[session.ID]*tuiSessionResources
	runs            map[session.RunID]tuiRunResources
	current         *vulpineruntime.AgentSession
	model           string
	effort          string
	sessionEfforts  map[string]string

	autoMemory  *automemory.Store
	registry    *slash.Registry
	executor    *slash.Executor
	activations runtimeActivations
	journals    tuiJournalSet

	/* contextUsed and contextWindow hold the latest tool-overhead-inclusive
	 * context estimate published by the engine turn flow. They live on the
	 * composition, not the session resources, so a session switch such as
	 * /new keeps showing the last published estimate until the next run
	 * publishes a fresh one, the way the baseline's runner-level estimate
	 * holder did. */
	contextUsed   atomic.Int64
	contextWindow atomic.Int64

	permissions           *permission.Coordinator
	controller            *interactionruntime.PermissionController
	asker                 tools.UserAsker
	reviewer              tools.PlanReviewer
	application           *app.InteractiveRuntimeApplication
	packages              *packageloader.Owner
	packageStores         *packageconfig.Stores
	scenarioRouter        *scenarioexec.Router
	permissionReviewRetry func(permission.Request, int)

	extractionCtx    context.Context
	extractionCancel context.CancelFunc
	extraction       sync.WaitGroup
	onModelChange    func(string) error
}

func newTUIStartup(ctx context.Context, config vulpineConfig, interactions tui.Interactions, onModelChange func(string) error) (tui.Startup, error) {
	return newTUIStartupWithProviderFactory(ctx, config, interactions, provider.NewProvider, onModelChange)
}

func newTUIStartupWithProviderFactory(
	ctx context.Context,
	config vulpineConfig,
	interactions tui.Interactions,
	providerFactory tuiProviderFactory,
	onModelChange func(string) error,
) (startup tui.Startup, resultErr error) {
	/* Session selection runs first, matching the baseline admission order
	 * shared with the CLI entry: a bad selection is reported before any
	 * provider construction, so an under-specified LLM configuration cannot
	 * mask it. */
	workDir, err := filepath.Abs(config.WorkDir)
	if err != nil {
		return tui.Startup{}, err
	}
	store := session.NewFileStore(workDir)
	stored, err := selectCLIStoredSession(store, workDir, config)
	if err != nil {
		return tui.Startup{}, err
	}
	if err := validateCLILLM(config); err != nil && (config.BindConnection == nil || config.Model != "") {
		return tui.Startup{}, err
	}
	homeDir, _ := os.UserHomeDir()
	loadedSettings, _ := settings.Load(homeDir)
	permissionState := permission.NewState(
		permission.NormalizeMode(loadedSettings.TUI.Permissions.Mode),
		loadedSettings.TUI.Permissions.FullAccessWarningRemembered,
	)
	events := interactionruntime.NewPermissionEvents(interactions.InteractionNotices)
	composition := &tuiRuntimeComposition{
		config: config, workDir: workDir, store: store, providerFactory: providerFactory,
		providers: make(map[string]provider.LLMProvider), resources: make(map[session.ID]*tuiSessionResources),
		runs: make(map[session.RunID]tuiRunResources), model: config.Model, effort: config.EffortOverride,
		autoMemory:    automemory.NewStore(store.HomeDir(), workDir),
		controller:    interactionruntime.NewPermissionController(permissionState),
		asker:         interactionruntime.NewQuestionAsker(interactions.Questions),
		reviewer:      interactionruntime.NewPlanReviewer(interactions.PlanReview),
		onModelChange: onModelChange,
	}
	composition.extractionCtx, composition.extractionCancel = context.WithCancel(context.Background())
	if config.Model != "" {
		if _, err := composition.providerFor(config.Model); err != nil {
			composition.extractionCancel()
			return tui.Startup{}, err
		}
	}
	providerReviewer := permission.NewProviderReviewer(composition.currentProvider)
	providerReviewer.OnRetry = events.OnReviewRetry
	composition.permissionReviewRetry = events.OnReviewRetry
	composition.permissions = permission.NewCoordinator(permission.Config{
		State: permissionState, Workspace: workDir, CWD: workDir, Source: permission.SourceMain,
		Approver: interactionruntime.NewPermissionApprover(interactions.Permissions),
		Reviewer: providerReviewer, Sink: events,
	})

	composition.registry = slash.NewRegistry(workDir)
	if err := composition.registry.Load(); err != nil {
		log.Printf("[slash] registry load failed: %v", err)
	}
	composition.registry.OnActivate(composition.activations.record)
	if err := composition.initializePackages(ctx); err != nil {
		composition.extractionCancel()
		return tui.Startup{}, err
	}
	defer func() {
		if resultErr != nil {
			resultErr = errors.Join(resultErr, composition.closePackages())
		}
	}()
	composition.executor = slash.NewExecutor(
		slash.WithWorkDir(workDir),
		slash.WithForkRunner(&tuiForkRunner{composition: composition}),
	)

	dependencies := vulpineruntime.HarnessDependencies{
		NewSessionServices: composition.newSessionServices,
		InitializeSession:  composition.initializeSession,
		NewArtifactJournal: func(_ context.Context, assembly vulpineruntime.RunAssembly) (vulpineruntime.SessionArtifactJournal, error) {
			return composition.journals.get(assembly)
		},
		NewTelemetryJournal: func(_ context.Context, assembly vulpineruntime.RunAssembly) (vulpineruntime.TelemetryJournal, error) {
			return composition.journals.get(assembly)
		},
		NewModel:   composition.newModel,
		NewTools:   composition.newTools,
		NewPolicy:  composition.newPolicy,
		NewContext: composition.newContext,
	}
	composition.harness, err = vulpineruntime.NewRuntimeHarness(store, dependencies)
	if err != nil {
		composition.extractionCancel()
		return tui.Startup{}, err
	}
	if err := composition.initializeSession(ctx, vulpineruntime.AgentSessionSnapshot{
		ID: stored.ID, Profile: vulpineruntime.TUIInteractive, Source: stored.Source,
		WorkDir: stored.WorkDir, RootDir: stored.RootDir,
	}); err != nil {
		composition.extractionCancel()
		return tui.Startup{}, err
	}
	agentSession, err := composition.harness.OpenSession(ctx, vulpineruntime.TUIInteractive, stored.ID)
	if err != nil {
		composition.extractionCancel()
		return tui.Startup{}, err
	}
	binding, err := composition.bind(agentSession)
	if err != nil {
		_ = agentSession.Close(context.Background())
		composition.extractionCancel()
		return tui.Startup{}, err
	}
	maxTurns := config.MaxTurns
	thinking := config.EnableThinking
	application, err := app.NewInteractiveRuntimeApplication(app.InteractiveRuntimeApplicationConfig{
		Initial: binding, RequireConnection: config.BindConnection != nil,
		NewSession: func(ctx context.Context) (app.InteractiveRuntimeBinding, error) {
			next, err := composition.harness.CreateSession(ctx, vulpineruntime.TUIInteractive, vulpineruntime.SessionOptions{WorkDir: workDir})
			if err != nil {
				return app.InteractiveRuntimeBinding{}, err
			}
			return composition.bind(next)
		},
		RunSpec: vulpineruntime.RunSpec{
			ProviderProtocol: strings.ToLower(strings.TrimSpace(config.ResolvedLLM.Protocol)), WorkDir: workDir,
			MaxTurns: &maxTurns, Thinking: &thinking,
		},
		Model: config.Model, Effort: config.EffortOverride, CollaborationMode: string(collaboration.ModeDefault),
		NormalizeCollaboration: func(value string) string { return string(collaboration.Normalize(collaboration.Mode(value))) },
		OnModelChange:          composition.changeModel,
		OnEffortChange: func(value string) {
			composition.mu.Lock()
			composition.effort = value
			if composition.sessionEfforts == nil {
				composition.sessionEfforts = make(map[string]string)
			}
			composition.sessionEfforts[composition.config.ResolvedLLM.Protocol] = value
			composition.mu.Unlock()
		},
		Permissions: composition.controller,
	})
	if err != nil {
		_ = agentSession.Close(context.Background())
		composition.extractionCancel()
		return tui.Startup{}, err
	}
	composition.mu.Lock()
	composition.application = application
	composition.mu.Unlock()
	if config.BindConnection != nil {
		config.BindConnection(composition)
	}
	return tui.Startup{
		MCP: mcpintegration.NewManager(store.HomeDir(), workDir, func() *vulpineruntime.AgentSession {
			composition.mu.Lock()
			defer composition.mu.Unlock()
			return composition.current
		}),
		Application: application, Registry: composition.registry, Executor: composition.executor,
		SessionLogDir: stored.RootDir,
		Close: func(ctx context.Context) error {
			composition.controller.ClearPermissionGrants(ctx)
			composition.extractionCancel()
			waitErr := waitForExtraction(ctx, &composition.extraction)
			composition.mu.Lock()
			current := composition.current
			composition.current = nil
			composition.mu.Unlock()
			if current == nil {
				return errors.Join(waitErr, composition.closePackages())
			}
			return errors.Join(waitErr, current.RecoverRunFinish(ctx), current.Close(ctx), composition.closePackages())
		},
	}, nil
}

func (c *tuiRuntimeComposition) initializeSession(_ context.Context, snapshot vulpineruntime.AgentSessionSnapshot) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.resources[snapshot.ID] != nil {
		return nil
	}
	stored, err := c.store.Open(snapshot.ID)
	if err != nil {
		return err
	}
	memoryStore := memory.NewSessionStore(c.workDir, stored.RootDir)
	if err := memoryStore.EnsureFiles(); err != nil {
		return fmt.Errorf("初始化文件记忆失败: %w", err)
	}
	checkpointer := checkpoint.New(checkpoint.Config{SessionDir: stored.RootDir})
	if checkpointDisabled() {
		checkpointer.SetDisabled(true)
	}
	if err := checkpointer.RestoreStateFromLog(); err != nil {
		return fmt.Errorf("恢复 checkpoint 状态失败: %w", err)
	}
	c.resources[snapshot.ID] = &tuiSessionResources{
		stored: stored, memory: memoryStore, checkpointer: checkpointer,
		messageID: &runtimeMessageID{}, compactors: make(map[session.RunID]*compaction.Compactor),
	}
	return nil
}

func (c *tuiRuntimeComposition) resource(id session.ID) (*tuiSessionResources, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	resource := c.resources[id]
	if resource == nil {
		return nil, fmt.Errorf("TUI runtime session resources unavailable for %s", id)
	}
	return resource, nil
}

/* launchConfig snapshots the live connection before passing it to control work. */
func (c *tuiRuntimeComposition) launchConfig() vulpineConfig {
	c.mu.Lock()
	defer c.mu.Unlock()
	cfg := c.config
	cfg.BindConnection = nil
	cfg.Model = c.model
	cfg.LLM = llmconfig.CLIOverrides{Model: c.model}
	cfg.ResolvedLLM = cfg.ResolvedLLM.WithModel(c.model)
	cfg.EffortOverride = c.effort
	return cfg
}

/* activate changes the complete connection without rebuilding session services. */
func (c *tuiRuntimeComposition) activate(next llmconfig.ResolvedConfig, effort string) error {
	return c.replace(next, effort, nil)
}

/* replace runs optional credential retirement and publishes the new route under one gate. */
func (c *tuiRuntimeComposition) replace(next llmconfig.ResolvedConfig, effort string, prepare func() error) error {
	providers := make(map[string]provider.LLMProvider)
	if next.Model != "" {
		created, err := c.providerFactory(next)
		if err != nil {
			return err
		}
		providers[next.Model] = created
	}
	return c.application.ReplaceConnection(next.Protocol, next.Model, effort, prepare, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.config.ResolvedLLM = next
		c.providers = providers
		c.model = next.Model
		c.effort = effort
		c.contextUsed.Store(0)
		c.contextWindow.Store(0)
	})
}

func (c *tuiRuntimeComposition) providerFor(model string) (provider.LLMProvider, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.config.BindConnection != nil && c.model == "" {
		return nil, errors.New("no active model, use /login or /model")
	}
	if current := c.providers[model]; current != nil {
		return current, nil
	}
	resolved := c.config.ResolvedLLM.WithModel(model)
	created, err := c.providerFactory(resolved)
	if err != nil {
		return nil, err
	}
	c.providers[model] = created
	return created, nil
}

func (c *tuiRuntimeComposition) currentProvider() provider.LLMProvider {
	c.mu.Lock()
	model := c.model
	current := c.providers[model]
	c.mu.Unlock()
	return current
}

func (c *tuiRuntimeComposition) changeModel(model string) error {
	if _, err := c.providerFor(model); err != nil {
		return err
	}
	c.mu.Lock()
	c.model = model
	c.mu.Unlock()
	if c.onModelChange != nil {
		if err := c.onModelChange(model); err != nil {
			log.Printf("[Runner] onModelChange callback failed: %v", err)
		}
	}
	return nil
}

/* compactor returns the one compactor owned by a run. A new run always starts
 * from a fresh instance, so the first threshold check runs with zero tool
 * overhead and a cleared failure breaker instead of inheriting the previous
 * run's mutable compaction state. */
func (c *tuiRuntimeComposition) compactor(resource *tuiSessionResources, assembly vulpineruntime.RunAssembly, modelProvider provider.LLMProvider) (*compaction.Compactor, error) {
	resource.compactorsMu.Lock()
	defer resource.compactorsMu.Unlock()
	if current := resource.compactors[assembly.Run.RunID]; current != nil {
		return current, nil
	}
	created, err := newTUICompactor(resource, assembly.Run.Model, modelProvider)
	if err != nil {
		return nil, err
	}
	resource.compactors[assembly.Run.RunID] = created
	return created, nil
}

/* newTUICompactor builds an unshared compactor for one explicit operation. */
func newTUICompactor(resource *tuiSessionResources, model string, modelProvider provider.LLMProvider) (*compaction.Compactor, error) {
	config := compaction.DefaultCompactionConfig()
	config.Model = model
	config.SessionDir = resource.stored.RootDir
	config.TranscriptPath = resource.stored.TranscriptPath()
	return compaction.NewCompactor(modelProvider, config)
}

func (c *tuiRuntimeComposition) newModel(_ context.Context, assembly vulpineruntime.RunAssembly) (engine.ModelInvoker, error) {
	modelProvider, err := c.providerFor(assembly.Run.Model)
	if err != nil {
		return nil, err
	}
	resource, err := c.resource(assembly.Session.ID)
	if err != nil {
		return nil, err
	}
	compactor, err := c.compactor(resource, assembly, modelProvider)
	if err != nil {
		return nil, err
	}
	journal, err := c.journals.get(assembly)
	if err != nil {
		return nil, err
	}
	return journal.WrapModel(modelinvoke.New(modelProvider, modelinvoke.Config{ResolveImage: media.NewStore(assembly.Session.RootDir).Resolve, OnSuccess: compactor.ResetCircuitBreaker, Streaming: true})), nil
}

func (c *tuiRuntimeComposition) newTools(ctx context.Context, assembly vulpineruntime.RunAssembly) (engine.ToolExecutor, error) {
	resource, err := c.resource(assembly.Session.ID)
	if err != nil {
		return nil, err
	}
	modelProvider, err := c.providerFor(assembly.Run.Model)
	if err != nil {
		return nil, err
	}
	hooks := automemory.NewPerRunHooks(modelProvider, c.autoMemory, c.workDir)
	tracker := hooks.NewTracker()
	evidence := c.permissionEvidence(resource.stored, assembly.Spec)
	permissions := scenarioPermissions(ctx, c.permissions)
	registry, skillRegistered := c.buildToolRegistry(assembly, resource, modelProvider, permissions)
	if err := mountExternalTools(registry, assembly.Services); err != nil {
		return nil, err
	}
	registry = permission.DecorateRegistry(registry, permissions, evidence)
	var lifecycle *planruntime.Lifecycle
	capabilityNames := assembly.AllowedTools
	if collaboration.Normalize(collaboration.Mode(assembly.Spec.CollaborationMode)) == collaboration.ModeFormalPlan {
		checklistRegistry := tools.NewRegistry()
		checklistRegistry.Register(tools.NewReadFileTool(c.workDir))
		checklistRegistry.Register(tools.NewBashTool(c.workDir))
		checklistRegistry.Register(tools.NewAskUserQuestionTool(c.asker))
		checklistRegistry.Register(tools.NewReadTodoTool(resource.stored.RootDir))
		checklistRegistry.Register(tools.NewUpdateTodoTool(resource.stored.RootDir))
		checklist := permission.DecorateRegistry(checklistRegistry, permissions, evidence)
		lifecycle = planruntime.New(nil, checklist, registry, c.resetCollaboration)
		formalRegistry := tools.NewRegistry()
		formalRegistry.Register(tools.NewReadFileTool(c.workDir))
		formalRegistry.Register(tools.NewBashTool(c.workDir))
		formalRegistry.Register(tools.NewAskUserQuestionTool(c.asker))
		formalRegistry.Register(tools.NewSubmitPlanTool(resource.memory, c.reviewer, lifecycle.Approve))
		lifecycle.SetFormalRegistry(permission.DecorateRegistry(formalRegistry, permissions, evidence))
		registry = lifecycle
		capabilityNames = append(append([]string(nil), capabilityNames...), "submit_plan")
	}
	c.mu.Lock()
	c.runs[assembly.Run.RunID] = tuiRunResources{
		hooks: hooks, tracker: tracker, lifecycle: lifecycle,
		skillExposedToModel:      skillRegistered && (len(capabilityNames) == 0 || containsToolName(capabilityNames, "skill")),
		todoUpdateExposedToModel: resolvedSurfaceExposesTodoUpdate(assembly.AllowedTools),
	}
	c.mu.Unlock()
	resultHook := combineResultHooks(conditionalSkillHook(c.registry), hooks.RecordCallback(tracker))
	contextHook := func(ctx context.Context) context.Context {
		return packageloader.WithInvocation(tools.WithRunContext(ctx, string(assembly.Session.ID), string(assembly.Run.RunID)), scenarioexec.InvocationID(ctx))
	}
	capabilitySource := func() []toolexec.Capability {
		return registryexec.CapabilitiesWithContext(registry, capabilityNames, contextHook, resultHook)
	}
	beginTurn := func(context.Context) error { return nil }
	if lifecycle != nil {
		beginTurn = func(context.Context) error { lifecycle.BeginTurn(); return nil }
	}
	journal, err := c.journals.get(assembly)
	if err != nil {
		return nil, err
	}
	base := toolruntime.NewDynamic(capabilitySource, beginTurn, toolresult.OSFileSystem{}, filepath.Join(assembly.Session.RootDir, "tool-results")).WithImageStore(media.NewStore(assembly.Session.RootDir))
	return journal.WrapTools(base), nil
}

func (c *tuiRuntimeComposition) resetCollaboration() {
	c.mu.Lock()
	application := c.application
	c.mu.Unlock()
	if application != nil {
		application.UpdateCollaborationMode(context.Background(), app.CollaborationCommand{Mode: string(collaboration.ModeDefault)})
	}
}

func (c *tuiRuntimeComposition) buildToolRegistry(assembly vulpineruntime.RunAssembly, resource *tuiSessionResources, modelProvider provider.LLMProvider, selected ...*permission.Coordinator) (tools.Registry, bool) {
	permissions := c.permissions
	if len(selected) > 0 {
		permissions = selected[0]
	}
	registry := tools.NewRegistry()
	registry.Use(middleware.NewCheckpointMiddleware(resource.checkpointer, resource.messageID.get, c.workDir))
	registry.Register(tools.NewReadFileTool(c.workDir))
	registry.Register(tools.NewWriteFileTool(c.workDir))
	registry.Register(tools.NewBashTool(c.workDir))
	registry.Register(tools.NewEditFileTool(c.workDir))
	registry.Register(tools.NewReadTodoTool(resource.stored.RootDir))
	registry.Register(tools.NewUpdateTodoTool(resource.stored.RootDir))
	registry.Register(tools.NewAskUserQuestionTool(c.asker))

	var child subagent.Runner
	if c.config.NewChildRunner != nil {
		child = c.config.NewChildRunner(childruntime.Config{
			Services: assembly.Services, ParentTools: assembly.AllowedTools,
			Provider: modelProvider, WorkDir: c.workDir, HomeDir: c.store.HomeDir(), ParentProfile: childruntime.ParentProfile(vulpineruntime.TUIInteractive),
			ProviderProtocol: assembly.Spec.ProviderProtocol, Model: assembly.Run.Model, Effort: assembly.Run.Effort,
			Permission: permissions, ParentEvidence: c.permissionEvidence(resource.stored, vulpineruntime.RunSnapshot{}),
		})
	}
	registry.Register(subagent.NewTool(child, string(assembly.Session.ID)))
	fork := &runtimeForkRunner{runner: child, parentSessionID: string(assembly.Session.ID)}
	// The skill tool exists only when the slash registry is available, and
	// the Formal Plan activation reminder drain is gated on the registry
	// exposing it (see newPolicy).
	skillRegistered := false
	if c.registry != nil {
		executor := slash.NewExecutor(slash.WithWorkDir(c.workDir), slash.WithForkRunner(fork))
		registry.Register(skilltool.NewSkillTool(c.registry, executor, func() string { return string(assembly.Session.ID) }))
		skillRegistered = true
	}
	return registry, skillRegistered
}

func (c *tuiRuntimeComposition) newPolicy(_ context.Context, assembly vulpineruntime.RunAssembly) (engine.TurnPolicy, error) {
	c.mu.Lock()
	run := c.runs[assembly.Run.RunID]
	c.mu.Unlock()
	return turnpolicy.New(turnpolicy.Config{Bind: func(context.Context, engine.RunInput) (turnpolicy.Bindings, error) {
		// Formal Plan runs drain pending skill activations only while the
		// active phase registry still exposes the skill tool; every other run
		// drains unconditionally, matching the baseline shared run path where
		// held reminders would otherwise wait for a later unrestricted run.
		nextTurn := func(context.Context, int) ([]string, error) {
			return c.activations.drain(), nil
		}
		var completionGate func(context.Context) (string, error)
		if run.lifecycle != nil {
			nextTurn = func(context.Context, int) ([]string, error) {
				reminders := run.lifecycle.RuntimeReminders()
				if !runExposesSkillTool(run) {
					return reminders, nil
				}
				return append(reminders, c.activations.drain()...), nil
			}
			completionGate = func(context.Context) (string, error) { return run.lifecycle.CompletionReminder(), nil }
		}
		return turnpolicy.Bindings{
			NextTurn:       nextTurn,
			CompletionGate: completionGate,
			TODOGate: func(context.Context) (string, error) {
				resource, err := c.resource(assembly.Session.ID)
				if err != nil {
					return "", err
				}
				return todopolicy.CompletionReminder(resource.stored.RootDir, runExposesTodoUpdateTool(run)), nil
			},
		}, nil
	}}), nil
}

func (c *tuiRuntimeComposition) newContext(_ context.Context, assembly vulpineruntime.RunAssembly) (vulpineruntime.ContextCollector, vulpineruntime.ContextCompactor, error) {
	resource, err := c.resource(assembly.Session.ID)
	if err != nil {
		return nil, nil, err
	}
	modelProvider, err := c.providerFor(assembly.Run.Model)
	if err != nil {
		return nil, nil, err
	}
	compactor, err := c.compactor(resource, assembly, modelProvider)
	if err != nil {
		return nil, nil, err
	}
	/* TUI runs always keep the full base prompt; allowed-tools restrictions
	 * only filter the run's tool surface (see
	 * ContextCollectionRequest.RestrictedTools). */
	collector := vulpineruntime.NewPromptCollector(c.workDir).
		WithInteractiveAsk(true).
		WithMemory(resource.memory.WorkingMemoryPath()).
		WithAutoMemory(c.autoMemory, automemory.GuidanceForPrompt(assembly.Spec.Prompt, assembly.Spec.DisplayPrompt, assembly.Spec.UntrustedPrompt)).
		WithSkillList(func() string {
			window := compaction.NewModelRegistry().Lookup(assembly.Run.Model)
			return skilltool.FormatSkillsWithinBudget(c.registry.ModelInvocable(), window)
		})
	return collector, &contextEstimatePublisher{
		inner: runtimecompaction.New(compactor), mechanism: compactor,
		publish: c.publishContextEstimate,
	}, nil
}

func (c *tuiRuntimeComposition) bind(agentSession *vulpineruntime.AgentSession) (app.InteractiveRuntimeBinding, error) {
	resource, err := c.resource(agentSession.Snapshot().ID)
	if err != nil {
		return app.InteractiveRuntimeBinding{}, err
	}
	return app.InteractiveRuntimeBinding{
		Session:   agentSession,
		Scenarios: &tuiScenarioAdapter{composition: c, session: agentSession},
		Commit: func() {
			c.mu.Lock()
			c.current = agentSession
			c.mu.Unlock()
		},
		State: func() app.InteractiveSessionState { return c.sessionState(resource) },
		Conversation: func(context.Context) ([]app.ConversationRecord, error) {
			records, err := session.NewMessageLog(resource.stored).LoadRecords()
			return mapTUIConversation(records), err
		},
		ProjectInputHistory: func(_ context.Context, limit int) ([]string, error) {
			return c.projectInputHistory(resource.stored.ID, limit)
		},
		RewindTargets: func(context.Context) ([]app.RewindTarget, error) { return tuiRewindTargets(resource) },
		Compact: func(ctx context.Context, command app.CompactCommand) (app.CompactOutcome, error) {
			return c.compact(ctx, agentSession, resource, command)
		},
		Rewind: func(ctx context.Context, command app.RewindCommand) app.RewindOutcome {
			return c.rewind(ctx, agentSession, resource, command)
		},
		RestoreLatestInput: func(ctx context.Context) (app.RestoreInputOutcome, error) {
			return c.restoreLatestInput(ctx, agentSession, resource)
		},
		BeforeRun: func(_ context.Context, command app.RunCommand) error {
			if err := c.validateFormalPlanAllowedTools(command); err != nil {
				return err
			}
			nextSequence, err := session.NewMessageLog(resource.stored).NextSeq()
			if err != nil {
				return fmt.Errorf("读取下一条消息序号失败: %w", err)
			}
			if err := memory.NewStateHistory(resource.memory).SnapshotBeforeMessage(nextSequence); err != nil {
				return fmt.Errorf("创建 session state 快照失败: %w", err)
			}
			id := strconv.FormatInt(nextSequence, 10)
			resource.messageID.set(id)
			if err := resource.checkpointer.MakeSnapshot(id); err != nil {
				log.Printf("[Checkpoint] 创建快照失败，将继续执行: %v", err)
			}
			return nil
		},
		AfterRun: func(_ context.Context, result vulpineruntime.RunResult, runErr error) {
			c.afterRun(resource, result, runErr)
		},
		Close: func(ctx context.Context) error {
			return errors.Join(agentSession.RecoverRunFinish(ctx), agentSession.Close(ctx))
		},
	}, nil
}

/* publishContextEstimate records one engine-published context estimate. */
func (c *tuiRuntimeComposition) publishContextEstimate(used int, window int) {
	c.contextUsed.Store(int64(used))
	c.contextWindow.Store(int64(window))
}

func (c *tuiRuntimeComposition) sessionState(resource *tuiSessionResources) app.InteractiveSessionState {
	return app.InteractiveSessionState{
		Session: app.SessionInfo{
			ID: string(resource.stored.ID), Directory: resource.stored.RootDir,
			TranscriptPath: resource.stored.TranscriptPath(),
		},
		WorkDir: c.workDir, ContextUsage: c.contextUsage(resource),
		AutoMemoryIndex: c.autoMemory.MergedIndexString(), RewindAvailable: resource.checkpointer != nil,
		RunCapabilities: app.RunCapabilities{ToolRestrictions: true, EffortOverrides: true},
	}
}

/* runArmsMemoryExtraction reports whether one finished run arms the post-run
 * memory extraction hook: the run must have returned a baseline result, which
 * mid-run persistence and model failures never do. */
func runArmsMemoryExtraction(result vulpineruntime.RunResult) bool {
	return result.ReturnedResult()
}

func (c *tuiRuntimeComposition) afterRun(resource *tuiSessionResources, result vulpineruntime.RunResult, runErr error) {
	if result.RunID == "" {
		return
	}
	c.mu.Lock()
	run := c.runs[result.RunID]
	delete(c.runs, result.RunID)
	c.mu.Unlock()
	c.journals.remove(result.RunID)
	resource.releaseCompactor(result.RunID)
	if !runArmsMemoryExtraction(result) {
		return
	}
	if run.hooks == nil || (run.lifecycle != nil && !run.lifecycle.MemoryExtractionAllowed()) {
		return
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("[automemory] extraction launch panic recovered: %v", recovered)
		}
	}()
	run.hooks.FireTrackedContext(c.extractionCtx, &c.extraction, resource.stored, string(result.RunID), run.tracker)
}

/* releaseCompactor drops one finished run's compactor so the next run on the
 * same session and model cannot inherit its mutable state. */
func (r *tuiSessionResources) releaseCompactor(runID session.RunID) {
	r.compactorsMu.Lock()
	defer r.compactorsMu.Unlock()
	delete(r.compactors, runID)
}

/* resolvedSurfaceExposesTodoUpdate reports whether the resolved run surface
 * still exposes update_todo. A nil restriction means the profile ceiling
 * applied unchanged, so every registered tool is reachable; an explicit list
 * is exposed only when the resolved intersection keeps the tool, so a list
 * that resolves to nothing never arms the TODO completion gate. */
func resolvedSurfaceExposesTodoUpdate(resolved []string) bool {
	return resolved == nil || containsToolName(resolved, "update_todo")
}

func containsToolName(names []string, target string) bool {
	for _, name := range names {
		if name == target {
			return true
		}
	}
	return false
}

/* formalPlanRequiredTools is the lifecycle tool set that every restricted
 * Formal Plan run must keep reachable. */
var formalPlanRequiredTools = []string{
	"read_file",
	"bash",
	"ask_user_question",
	"submit_plan",
	"update_todo",
}

/* validateFormalPlanAllowedTools rejects an allowed-tools restriction that
 * would strand a Formal Plan run without a required lifecycle tool. The run's
 * collaboration mode is the command override when present, otherwise the
 * mode selected for future runs. */
func (c *tuiRuntimeComposition) validateFormalPlanAllowedTools(command app.RunCommand) error {
	if command.AllowedTools == nil {
		return nil
	}
	mode := collaboration.Normalize(collaboration.Mode(command.CollaborationMode))
	if command.CollaborationMode == "" && c.application != nil {
		mode = collaboration.Normalize(collaboration.Mode(c.application.State().CollaborationMode))
	}
	if mode != collaboration.ModeFormalPlan {
		return nil
	}
	allowed := make(map[string]bool, len(command.AllowedTools))
	for _, name := range command.AllowedTools {
		allowed[name] = true
	}
	var missing []string
	for _, required := range formalPlanRequiredTools {
		if !allowed[required] {
			missing = append(missing, required)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("restricted Formal Plan run is missing required lifecycle tools: %s", strings.Join(missing, ", "))
	}
	return nil
}

func (c *tuiRuntimeComposition) permissionEvidence(stored *session.StoredSession, spec vulpineruntime.RunSnapshot) permission.EvidenceProvider {
	/* Generated-input provenance takes precedence over display text. Legacy
	 * slash displays retain their existing direct-user evidence semantics. */
	trustPrompt := !spec.UntrustedPrompt && (spec.DisplayPrompt == "" || spec.DisplayPrompt == spec.Prompt)
	instructions := snapshotTUIInstructions(c.workDir)
	return func(request permission.Request) permission.Evidence {
		records, _ := session.NewMessageLog(stored).LoadRecords()
		messages := make([]schema.Message, 0, len(records)+1)
		for _, record := range records {
			message := record.Message
			generatedDisplay := strings.TrimSpace(record.DisplayContent) != "" && record.DisplayContent != message.Content
			if generatedDisplay && !message.Untrusted {
				messages = append(messages, schema.Message{Role: schema.RoleUser, Content: record.DisplayContent})
			}
			if message.Role == schema.RoleUser && message.ToolCallID == "" && (record.IsMeta || record.IsCompactSummary || record.IsVisibleInTranscriptOnly || generatedDisplay) {
				message.Role = schema.RoleSystem
			}
			messages = append(messages, message)
		}
		if trustPrompt && strings.TrimSpace(spec.Prompt) != "" && !containsDirectUserMessage(messages, spec.Prompt) {
			messages = append(messages, schema.Message{Role: schema.RoleUser, Content: spec.Prompt})
		}
		return permission.BuildEvidence(messages, instructions, request)
	}
}

/* containsDirectUserMessage avoids duplicating a prompt already persisted as direct user evidence. */
func containsDirectUserMessage(messages []schema.Message, content string) bool {
	for index := len(messages) - 1; index >= 0; index-- {
		message := messages[index]
		if message.Role == schema.RoleUser && !message.Untrusted && message.ToolCallID == "" && message.Content == content {
			return true
		}
	}
	return false
}

func snapshotTUIInstructions(workDir string) []string {
	content, err := privatefile.ReadFile(filepath.Join(workDir, "AGENTS.md"))
	if err != nil || len(content) == 0 {
		return nil
	}
	return []string{string(content)}
}

func mapTUIConversation(records []session.MessageRecord) []app.ConversationRecord {
	result := make([]app.ConversationRecord, len(records))
	for index, record := range records {
		calls := make([]app.ConversationToolCall, len(record.Message.ToolCalls))
		for callIndex, call := range record.Message.ToolCalls {
			calls[callIndex] = app.ConversationToolCall{ID: call.ID, Name: call.Name, Arguments: string(call.Arguments)}
		}
		result[index] = app.ConversationRecord{
			Sequence: record.Seq, Time: record.Time, Role: string(record.Message.Role),
			Content: record.Message.Content, DisplayContent: record.DisplayContent,
			ToolCallID: record.Message.ToolCallID, ToolCalls: calls,
			IsMeta: record.IsMeta, IsCompactSummary: record.IsCompactSummary,
			IsVisibleInTranscriptOnly: record.IsVisibleInTranscriptOnly,
		}
	}
	return result
}

func tuiRewindTargets(resource *tuiSessionResources) ([]app.RewindTarget, error) {
	records, err := session.NewMessageLog(resource.stored).LoadRecords()
	if err != nil {
		return nil, err
	}
	messages := checkpoint.SelectableMessages(records)
	targets := make([]app.RewindTarget, 0, len(messages))
	for _, message := range messages {
		target := app.RewindTarget{Sequence: message.Seq, Content: message.Content, Timestamp: message.Timestamp, IsCurrent: message.IsCurrent}
		if resource.checkpointer != nil {
			stats, statsErr := resource.checkpointer.GetDiffStats(strconv.FormatInt(message.Seq, 10))
			if statsErr != nil {
				target.DiffError = statsErr.Error()
			} else if stats != nil {
				target.Diff = app.RewindDiff{
					FilesChanged: stats.FilesChanged, Insertions: stats.Insertions, Deletions: stats.Deletions,
					ChangedFiles: append([]string(nil), stats.ChangedFiles...),
				}
			}
		}
		targets = append(targets, target)
	}
	return targets, nil
}

func (c *tuiRuntimeComposition) compact(ctx context.Context, agentSession *vulpineruntime.AgentSession, resource *tuiSessionResources, command app.CompactCommand) (app.CompactOutcome, error) {
	c.mu.Lock()
	model := c.model
	c.mu.Unlock()
	modelProvider, err := c.providerFor(model)
	if err != nil {
		return app.CompactOutcome{}, err
	}
	mechanism, err := newTUICompactor(resource, model, modelProvider)
	if err != nil {
		return app.CompactOutcome{}, fmt.Errorf("failed to create compactor: %w", err)
	}
	records, err := session.NewMessageLog(resource.stored).LoadRecords()
	if err != nil {
		return app.CompactOutcome{}, fmt.Errorf("failed to load message history: %w", err)
	}
	state, err := session.LoadCompactState(resource.stored)
	if err != nil {
		return app.CompactOutcome{}, err
	}
	projected := tuiProjectedMessages(state, records)
	if len(projected) < 2 {
		return app.CompactOutcome{}, fmt.Errorf("not enough messages to compact (%d messages)", len(projected))
	}
	preTokens := mechanism.Estimate(projected)
	proposal, err := agentSession.CompactContext(ctx, runtimecompaction.New(mechanism), command.Instructions)
	if err != nil {
		return app.CompactOutcome{}, err
	}
	postState := proposal.CompactState
	if postState == nil {
		postState, _ = session.LoadCompactState(resource.stored)
	}
	postTokens := mechanism.Estimate(tuiProjectedMessages(postState, records))
	return app.CompactOutcome{PreTokens: preTokens, PostTokens: postTokens, MessagesSummarized: len(projected)}, nil
}

func (c *tuiRuntimeComposition) rewind(ctx context.Context, agentSession *vulpineruntime.AgentSession, resource *tuiSessionResources, command app.RewindCommand) app.RewindOutcome {
	outcome := app.RewindOutcome{}
	records, err := session.NewMessageLog(resource.stored).LoadRecords()
	if err != nil {
		outcome.Error = err.Error()
		return outcome
	}
	content := conversationContent(records, command.Sequence)
	if command.Action == app.RewindBoth || command.Action == app.RewindCode {
		if resource.checkpointer != nil {
			outcome.CodeAttempted = true
			files, rewindErr := resource.checkpointer.Rewind(strconv.FormatInt(command.Sequence, 10))
			if rewindErr != nil {
				outcome.CodeError = rewindErr.Error()
				if command.Action == app.RewindCode {
					return outcome
				}
			} else {
				outcome.CodeFiles = append([]string(nil), files...)
			}
		}
	}
	if command.Action != app.RewindBoth && command.Action != app.RewindConversation {
		return outcome
	}
	outcome.ConversationAttempted = true
	if err := agentSession.RewindContext(ctx, command.Sequence); err != nil {
		outcome.ConversationError = err.Error()
		return outcome
	}
	records, err = session.NewMessageLog(resource.stored).LoadRecords()
	if err != nil {
		outcome.ConversationError = err.Error()
		return outcome
	}
	outcome.Conversation = mapTUIConversation(records)
	outcome.RestoredInput = content
	outcome.SessionStateAttempted = true
	err = memory.NewStateHistory(resource.memory).RestoreBeforeMessage(command.Sequence)
	if errors.Is(err, memory.ErrStateSnapshotNotFound) {
		return outcome
	}
	if err != nil {
		outcome.SessionStateError = err.Error()
		return outcome
	}
	outcome.SessionStateRestored = true
	return outcome
}

func (c *tuiRuntimeComposition) restoreLatestInput(ctx context.Context, agentSession *vulpineruntime.AgentSession, resource *tuiSessionResources) (app.RestoreInputOutcome, error) {
	records, err := session.NewMessageLog(resource.stored).LoadRecords()
	if err != nil {
		return app.RestoreInputOutcome{}, nil
	}
	index := -1
	var target checkpoint.SelectableMessage
	for candidate := len(records) - 1; candidate >= 0; candidate-- {
		messages := checkpoint.SelectableMessages(records[candidate : candidate+1])
		if len(messages) > 0 {
			index = candidate
			target = messages[0]
			break
		}
	}
	if index < 0 || !checkpoint.MessagesAfterAreOnlySynthetic(records, index) {
		return app.RestoreInputOutcome{}, nil
	}
	outcome := app.RestoreInputOutcome{Attempted: true}
	if err := agentSession.RewindContext(ctx, target.Seq); err != nil {
		return outcome, err
	}
	records, err = session.NewMessageLog(resource.stored).LoadRecords()
	if err != nil {
		return outcome, err
	}
	return app.RestoreInputOutcome{Attempted: true, Restored: true, Conversation: mapTUIConversation(records), Input: target.Content}, nil
}

func conversationContent(records []session.MessageRecord, sequence int64) string {
	for _, record := range records {
		if record.Seq == sequence {
			return strings.TrimSpace(record.HumanContent())
		}
	}
	return ""
}

func tuiProjectedMessages(state *session.CompactState, records []session.MessageRecord) []schema.Message {
	coveredUntil := int64(-1)
	var messages []schema.Message
	if state != nil && state.Summary != "" {
		coveredUntil = state.CoveredUntilSeq
		messages = append(messages, schema.Message{Role: schema.RoleUser, Content: state.Summary})
	}
	for _, record := range records {
		if record.Seq > coveredUntil {
			messages = append(messages, record.Message)
		}
	}
	return messages
}

func (c *tuiRuntimeComposition) contextUsage(resource *tuiSessionResources) string {
	if used := c.contextUsed.Load(); used > 0 {
		if window := c.contextWindow.Load(); window > 0 {
			return formatTUIContextUsage(int(used), int(window))
		}
	}
	records, err := session.NewMessageLog(resource.stored).LoadRecords()
	if err != nil {
		return "unknown"
	}
	state, _ := session.LoadCompactState(resource.stored)
	c.mu.Lock()
	model := c.model
	c.mu.Unlock()
	estimator := compaction.NewHybridEstimator(compaction.ImprovedRoughEstimator{})
	return formatTUIContextUsage(estimator.Estimate(tuiProjectedMessages(state, records)), compaction.NewModelRegistry().Lookup(model))
}

func formatTUIContextUsage(used int, maximum int) string {
	if maximum <= 0 {
		return "unknown"
	}
	if used <= 0 {
		return "0%"
	}
	if used*100 < maximum {
		return "<1%"
	}
	return fmt.Sprintf("%d%%", (used*100+maximum-1)/maximum)
}

func (c *tuiRuntimeComposition) projectInputHistory(current session.ID, limit int) ([]string, error) {
	sessions, err := c.store.List(session.LookupOptions{Source: session.SOURCECLI})
	if errors.Is(err, session.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	type promptRecord struct {
		text      string
		when      time.Time
		seq       int64
		sessionID string
		current   bool
	}
	var prompts []promptRecord
	for _, stored := range sessions {
		records, err := session.NewMessageLog(stored).LoadRecords()
		if err != nil {
			return nil, err
		}
		for _, record := range records {
			message := record.Message
			text := strings.TrimSpace(record.HumanContent())
			if message.Role != schema.RoleUser || message.ToolCallID != "" || text == "" || strings.HasPrefix(text, "## Compacted Context Summary") {
				continue
			}
			prompts = append(prompts, promptRecord{text: text, when: record.Time, seq: record.Seq, sessionID: string(stored.ID), current: stored.ID == current})
		}
	}
	sort.SliceStable(prompts, func(i, j int) bool {
		if !prompts[i].when.Equal(prompts[j].when) {
			return prompts[i].when.After(prompts[j].when)
		}
		if prompts[i].sessionID != prompts[j].sessionID {
			return prompts[i].sessionID > prompts[j].sessionID
		}
		return prompts[i].seq > prompts[j].seq
	})
	if limit > 0 && len(prompts) > limit {
		prompts = prompts[:limit]
	}
	sort.SliceStable(prompts, func(i, j int) bool {
		if prompts[i].current != prompts[j].current {
			return !prompts[i].current
		}
		if !prompts[i].when.Equal(prompts[j].when) {
			return prompts[i].when.Before(prompts[j].when)
		}
		if prompts[i].sessionID != prompts[j].sessionID {
			return prompts[i].sessionID < prompts[j].sessionID
		}
		return prompts[i].seq < prompts[j].seq
	})
	history := make([]string, 0, len(prompts))
	for _, prompt := range prompts {
		if len(history) == 0 || history[len(history)-1] != prompt.text {
			history = append(history, prompt.text)
		}
	}
	return history, nil
}

type tuiJournalSet struct {
	mu       sync.Mutex
	journals map[session.RunID]*runtimejournal.Journal
}

func (s *tuiJournalSet) get(assembly vulpineruntime.RunAssembly) (*runtimejournal.Journal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.journals == nil {
		s.journals = make(map[session.RunID]*runtimejournal.Journal)
	}
	if journal := s.journals[assembly.Run.RunID]; journal != nil {
		return journal, nil
	}
	journal, err := runtimejournal.New(assembly)
	if err != nil {
		return nil, err
	}
	s.journals[assembly.Run.RunID] = journal
	return journal, nil
}

func (s *tuiJournalSet) remove(runID session.RunID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.journals, runID)
}

type tuiForkRunner struct{ composition *tuiRuntimeComposition }

func (r *tuiForkRunner) PermissionEnforced() bool {
	return r.composition != nil && r.composition.permissions != nil
}

func (r *tuiForkRunner) Run(ctx context.Context, task string, agentType string, allowedTools []string) (string, error) {
	if r.composition == nil || r.composition.config.NewChildRunner == nil {
		return "", errors.New("fork runner: subagent runner unavailable")
	}
	r.composition.mu.Lock()
	current := r.composition.current
	model := r.composition.model
	effort := r.composition.effort
	modelProvider := r.composition.providers[model]
	protocol := r.composition.config.ResolvedLLM.Protocol
	r.composition.mu.Unlock()
	if current == nil || modelProvider == nil {
		return "", errors.New("fork runner: active runtime session unavailable")
	}
	resource, err := r.composition.resource(current.Snapshot().ID)
	if err != nil {
		return "", err
	}
	invocation, _ := tools.InvocationContextFrom(ctx)
	child := r.composition.config.NewChildRunner(childruntime.Config{
		Services: current.Services(),
		Provider: modelProvider, WorkDir: r.composition.workDir, HomeDir: r.composition.store.HomeDir(),
		ParentProfile:    childruntime.ParentProfile(vulpineruntime.TUIInteractive),
		ProviderProtocol: strings.ToLower(strings.TrimSpace(protocol)),
		Model:            model, Effort: effort, Permission: r.composition.permissions,
		ParentEvidence: r.composition.permissionEvidence(resource.stored, vulpineruntime.RunSnapshot{}),
	})
	if child == nil {
		return "", errors.New("fork runner: subagent runner unavailable")
	}
	result, err := child.Run(ctx, subagent.Request{
		ParentSessionID: string(current.Snapshot().ID), ParentRunID: invocation.RunID,
		DelegationID: invocation.ToolCallID, Task: task, Agent: subagent.AgentID(agentType), Depth: 1,
		AllowedTools: allowedTools,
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
