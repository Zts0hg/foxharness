package runtime

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"time"

	"github.com/Zts0hg/foxharness/internal/engine"
	"github.com/Zts0hg/foxharness/internal/session"
)

const terminalObserverTimeout = 5 * time.Second

/* RunAssembly is the immutable identity and policy snapshot supplied to one run factory. */
type RunAssembly struct {
	Services     SessionServices
	Session      AgentSessionSnapshot
	Run          RunScopeSnapshot
	Spec         RunSnapshot
	AllowedTools []string
	Permission   PermissionScope
	ChildRunner  *ChildRunner
}

/* RuntimeFact correlates one canonical engine fact with its owning session and run. */
type RuntimeFact struct {
	SessionID session.ID
	RunID     session.RunID
	Fact      engine.Fact
	/* Cause is the canonical terminal error for local observers; it is never serialized. */
	Cause error `json:"-"`
}

/* RunObserver synchronously receives correlated user-observable runtime facts. */
type RunObserver interface {
	ObserveRunFact(context.Context, RuntimeFact)
}

/* RunObserverFunc adapts a function to RunObserver. */
type RunObserverFunc func(context.Context, RuntimeFact)

/* ObserveRunFact invokes the adapted observer function. */
func (f RunObserverFunc) ObserveRunFact(ctx context.Context, fact RuntimeFact) {
	f(ctx, fact)
}

/* SessionArtifactJournal records non-authoritative session artifacts from canonical facts. */
type SessionArtifactJournal interface {
	RecordArtifact(context.Context, RuntimeFact) error
}

/* TelemetryJournal records best-effort metrics or tracing data from canonical facts. */
type TelemetryJournal interface {
	RecordTelemetry(context.Context, RuntimeFact) error
}

/* RunWarning reports a non-terminal failure from one best-effort runtime sink. */
type RunWarning struct {
	Sink      string
	Operation string
	Error     string
}

/* RunResult combines the engine outcome with runtime-owned artifacts and warnings. */
type RunResult struct {
	SessionID        session.ID
	RunID            session.RunID
	Outcome          engine.RunOutcome
	ArtifactPaths    []string
	Warnings         []RunWarning
	CommittedMessage string
}

/* ReturnsPartialResult reports whether one finished run still carries the
 * result the caller consumes. Completed runs always do; a failed run only
 * carries the baseline partial evidence — turn-exhausted, gate-reminder, and
 * blocked-budget failures — while mid-run persistence and model failures
 * return no result at all. */
func (r RunResult) ReturnsPartialResult() bool {
	if r.Outcome.Err == nil {
		return true
	}
	if r.Outcome.Partial {
		return true
	}
	var blocked *ContextBlockedError
	return errors.As(r.Outcome.Err, &blocked)
}

/* ReturnedResult reports whether one finished run produced the baseline
 * result post-run consumers arm on: a run identity plus a result the caller
 * can consume. The baseline fired its post-run hooks whenever its Run
 * returned a result, which mid-run persistence and model failures never did. */
func (r RunResult) ReturnedResult() bool {
	return r.RunID != "" && r.ReturnsPartialResult()
}

/* HarnessDependencies contains immutable factories and shared dependency hooks. */
type HarnessDependencies struct {
	NewSessionServices  func(context.Context, AgentSessionSnapshot) (SessionServices, error)
	InitializeSession   func(context.Context, AgentSessionSnapshot) error
	NewModel            func(context.Context, RunAssembly) (engine.ModelInvoker, error)
	NewTools            func(context.Context, RunAssembly) (engine.ToolExecutor, error)
	NewPolicy           func(context.Context, RunAssembly) (engine.TurnPolicy, error)
	NewContext          func(context.Context, RunAssembly) (ContextCollector, ContextCompactor, error)
	NewArtifactJournal  func(context.Context, RunAssembly) (SessionArtifactJournal, error)
	NewTelemetryJournal func(context.Context, RunAssembly) (TelemetryJournal, error)
}

/* Run executes one fully assembled target-engine run and always completes durable run lifecycle. */
func (s *AgentSession) Run(ctx context.Context, spec RunSpec) (result RunResult, runErr error) {
	scope, err := s.BeginRun(ctx, spec)
	if err != nil {
		return RunResult{}, err
	}
	assembly := RunAssembly{
		Services: s.services,
		Session:  s.Snapshot(), Run: scope.Snapshot(), Spec: scope.resolved.Snapshot(),
		AllowedTools: scope.AllowedTools(), Permission: scope.Permission(),
	}
	observer := newRuntimeObserver(assembly, scope.Observer())
	defer func() {
		if recovered := recover(); recovered != nil {
			panicErr := fmt.Errorf("runtime run panic: %v", recovered)
			result.Outcome, runErr = failedRuntimeOutcome(scope.Context(), observer, "panic", panicErr)
			result, runErr = s.finishRun(scope, observer, result, runErr)
		}
	}()
	assembly.ChildRunner, err = s.NewChildRunner(scope)
	if err != nil {
		result.Outcome, runErr = failedAssemblyOutcome(scope.Context(), observer, "child", err)
		return s.finishRun(scope, observer, result, runErr)
	}
	permission, err := resolveRunPermission(scope.Context(), scope, assembly)
	if err != nil {
		result.Outcome, runErr = failedAssemblyOutcome(scope.Context(), observer, "permission", err)
		return s.finishRun(scope, observer, result, runErr)
	}
	assembly.Permission = permission

	artifactJournal, warning := buildArtifactJournal(scope.Context(), s.dependencies, assembly)
	if warning != nil {
		observer.addWarning(*warning)
	}
	telemetryJournal, warning := buildTelemetryJournal(scope.Context(), s.dependencies, assembly)
	if warning != nil {
		observer.addWarning(*warning)
	}
	observer.artifacts = artifactJournal
	observer.telemetry = telemetryJournal

	model, err := buildModel(scope.Context(), s.dependencies, assembly)
	if err != nil {
		result.Outcome, runErr = failedAssemblyOutcome(scope.Context(), observer, "provider", err)
	} else {
		result.Outcome, runErr = s.runAssembled(scope, assembly, observer, model)
	}

	return s.finishRun(scope, observer, result, runErr)
}

func (s *AgentSession) finishRun(scope *RunScope, observer *runtimeObserver, result RunResult, runErr error) (RunResult, error) {
	/* A failed terminal run write is announced and left to the recovery hook;
	 * the outcome the run already produced stays authoritative. */
	if finishErr := s.FinishRun(scope); finishErr != nil {
		logRunFinishFailure(finishErr)
	}
	terminalCtx, cancel := context.WithTimeout(context.WithoutCancel(scope.Context()), terminalObserverTimeout)
	/* Terminal delivery uses a fresh context; classification comes from the
	 * authoritative outcome, never from that cleanup context or FinishRun's cancellation. */
	cause := runErr
	if cause == nil {
		cause = result.Outcome.Err
	}
	observer.finish(terminalCtx, cause)
	cancel()
	result = observer.result(result.Outcome)
	return result, runErr
}

func (s *AgentSession) runAssembled(
	scope *RunScope,
	assembly RunAssembly,
	observer *runtimeObserver,
	model engine.ModelInvoker,
) (engine.RunOutcome, error) {
	tools, err := buildTools(scope.Context(), s.dependencies, assembly)
	if err != nil {
		return failedAssemblyOutcome(scope.Context(), observer, "tool", err)
	}
	policy, err := buildPolicy(scope.Context(), s.dependencies, assembly)
	if err != nil {
		return failedAssemblyOutcome(scope.Context(), observer, "policy", err)
	}
	collector, compactor, err := buildContext(scope.Context(), s.dependencies, assembly)
	if err != nil {
		return failedAssemblyOutcome(scope.Context(), observer, "conversation", err)
	}
	diagnostics := newDiagnosticLogger(assembly)
	conversation, err := s.NewContextController(scope, collector, diagnostics.wrapCompactor(compactor))
	if err != nil {
		return failedAssemblyOutcome(scope.Context(), observer, "conversation", err)
	}

	input := engine.RunInput{
		Prompt: assembly.Spec.Prompt, MaxTurns: assembly.Spec.MaxTurns, Thinking: assembly.Spec.Thinking,
	}
	return engine.NewAgentEngine(
		diagnostics.wrapModel(model), tools, conversation, policy, diagnostics.wrapObserver(observer),
	).Run(scope.Context(), input)
}

func failedAssemblyOutcome(ctx context.Context, observer *runtimeObserver, kind string, err error) (engine.RunOutcome, error) {
	wrapped := fmt.Errorf("assemble runtime %s: %w", kind, err)
	return failedRuntimeOutcome(ctx, observer, kind, wrapped)
}

func failedRuntimeOutcome(ctx context.Context, observer *runtimeObserver, kind string, err error) (engine.RunOutcome, error) {
	observer.observeFailure(ctx, err)
	return engine.RunOutcome{ErrorKind: kind, Err: err}, err
}

func buildModel(ctx context.Context, dependencies HarnessDependencies, request RunAssembly) (engine.ModelInvoker, error) {
	if dependencies.NewModel == nil {
		return nil, errors.New("runtime model factory is required")
	}
	value, err := dependencies.NewModel(ctx, cloneRunAssembly(request))
	if err != nil {
		return nil, err
	}
	if isNilRuntimeDependency(value) {
		return nil, errors.New("runtime model factory returned nil")
	}
	return value, nil
}

func buildTools(ctx context.Context, dependencies HarnessDependencies, request RunAssembly) (engine.ToolExecutor, error) {
	if dependencies.NewTools == nil {
		return nil, errors.New("runtime tool factory is required")
	}
	value, err := dependencies.NewTools(ctx, cloneRunAssembly(request))
	if err != nil {
		return nil, err
	}
	if isNilRuntimeDependency(value) {
		return nil, errors.New("runtime tool factory returned nil")
	}
	return value, nil
}

func buildPolicy(ctx context.Context, dependencies HarnessDependencies, request RunAssembly) (engine.TurnPolicy, error) {
	if dependencies.NewPolicy == nil {
		return nil, errors.New("runtime policy factory is required")
	}
	value, err := dependencies.NewPolicy(ctx, cloneRunAssembly(request))
	if err != nil {
		return nil, err
	}
	if isNilRuntimeDependency(value) {
		return nil, errors.New("runtime policy factory returned nil")
	}
	return value, nil
}

func buildContext(ctx context.Context, dependencies HarnessDependencies, request RunAssembly) (ContextCollector, ContextCompactor, error) {
	if dependencies.NewContext == nil {
		return nil, nil, errors.New("runtime context factory is required")
	}
	collector, compactor, err := dependencies.NewContext(ctx, cloneRunAssembly(request))
	if err != nil {
		return nil, nil, err
	}
	if isNilRuntimeDependency(collector) {
		return nil, nil, errors.New("runtime context factory returned nil collector")
	}
	if isNilRuntimeDependency(compactor) {
		compactor = nil
	}
	return collector, compactor, nil
}

func buildArtifactJournal(ctx context.Context, dependencies HarnessDependencies, request RunAssembly) (SessionArtifactJournal, *RunWarning) {
	if dependencies.NewArtifactJournal == nil {
		return nil, nil
	}
	var journal SessionArtifactJournal
	warning := runJournalInitializer("artifact", func() error {
		var err error
		journal, err = dependencies.NewArtifactJournal(ctx, cloneRunAssembly(request))
		return err
	})
	if warning != nil {
		return nil, warning
	}
	if isNilRuntimeDependency(journal) {
		return nil, nil
	}
	return journal, nil
}

func buildTelemetryJournal(ctx context.Context, dependencies HarnessDependencies, request RunAssembly) (TelemetryJournal, *RunWarning) {
	if dependencies.NewTelemetryJournal == nil {
		return nil, nil
	}
	var journal TelemetryJournal
	warning := runJournalInitializer("telemetry", func() error {
		var err error
		journal, err = dependencies.NewTelemetryJournal(ctx, cloneRunAssembly(request))
		return err
	})
	if warning != nil {
		return nil, warning
	}
	if isNilRuntimeDependency(journal) {
		return nil, nil
	}
	return journal, nil
}

func runJournalInitializer(sink string, initialize func() error) (warning *RunWarning) {
	defer func() {
		if recovered := recover(); recovered != nil {
			warning = &RunWarning{Sink: sink, Operation: "initialize", Error: fmt.Sprintf("panic: %v", recovered)}
		}
	}()
	if err := initialize(); err != nil {
		return &RunWarning{Sink: sink, Operation: "initialize", Error: err.Error()}
	}
	return nil
}

type runtimeObserver struct {
	mu               sync.Mutex
	sessionID        session.ID
	runID            session.RunID
	observer         RunObserver
	artifacts        SessionArtifactJournal
	telemetry        TelemetryJournal
	warnings         []RunWarning
	artifactPaths    []string
	committedMessage string
	terminal         *engine.Fact
	lastSequence     int
}

func newRuntimeObserver(request RunAssembly, observer RunObserver) *runtimeObserver {
	if isNilRuntimeDependency(observer) {
		observer = nil
	}
	return &runtimeObserver{
		sessionID: request.Session.ID, runID: request.Run.RunID, observer: observer,
	}
}

func (o *runtimeObserver) Observe(ctx context.Context, fact engine.Fact) {
	o.mu.Lock()
	if fact.Sequence > o.lastSequence {
		o.lastSequence = fact.Sequence
	}
	if fact.Kind == engine.FactRunCompleted || fact.Kind == engine.FactRunError {
		copy := fact
		o.terminal = &copy
		o.mu.Unlock()
		return
	}
	o.mu.Unlock()
	o.dispatch(ctx, fact, nil)
}

func (o *runtimeObserver) dispatch(ctx context.Context, fact engine.Fact, cause error) {
	correlated := RuntimeFact{SessionID: o.sessionID, RunID: o.runID, Fact: fact, Cause: cause}
	if o.observer != nil {
		o.notifyObserver(ctx, correlated)
	}
	o.mu.Lock()
	if fact.Kind == engine.FactMessage {
		o.committedMessage = fact.Content
	}
	if fact.ArtifactPath != "" {
		o.artifactPaths = append(o.artifactPaths, fact.ArtifactPath)
	}
	o.mu.Unlock()
	if o.artifacts != nil {
		o.recordBestEffort("artifact", func() error { return o.artifacts.RecordArtifact(ctx, correlated) })
	}
	if o.telemetry != nil {
		o.recordBestEffort("telemetry", func() error { return o.telemetry.RecordTelemetry(ctx, correlated) })
	}
}

func (o *runtimeObserver) notifyObserver(ctx context.Context, fact RuntimeFact) {
	defer func() {
		if recovered := recover(); recovered != nil {
			o.addWarning(RunWarning{
				Sink: "observer", Operation: "observe_fact", Error: fmt.Sprintf("panic: %v", recovered),
			})
		}
	}()
	o.observer.ObserveRunFact(ctx, fact)
}

func (o *runtimeObserver) recordBestEffort(sink string, record func() error) {
	var recordErr error
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				recordErr = fmt.Errorf("panic: %v", recovered)
			}
		}()
		recordErr = record()
	}()
	if recordErr != nil {
		o.addWarning(RunWarning{Sink: sink, Operation: "record_fact", Error: recordErr.Error()})
	}
}

func (o *runtimeObserver) observeFailure(ctx context.Context, err error) {
	o.mu.Lock()
	sequence := o.lastSequence
	o.mu.Unlock()
	if sequence == 0 {
		o.Observe(ctx, engine.Fact{Kind: engine.FactRunStarted, Sequence: 1})
		sequence = 1
	}
	o.Observe(ctx, engine.Fact{
		Kind: engine.FactRunError, Sequence: sequence + 1, Content: err.Error(), IsError: true,
	})
}

func (o *runtimeObserver) finish(ctx context.Context, cause error) {
	o.mu.Lock()
	terminal := o.terminal
	o.terminal = nil
	o.mu.Unlock()
	if terminal != nil {
		if terminal.Kind != engine.FactRunError {
			cause = nil
		}
		o.dispatch(ctx, *terminal, cause)
	}
}

func (o *runtimeObserver) addWarning(warning RunWarning) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.warnings = append(o.warnings, warning)
}

func (o *runtimeObserver) result(outcome engine.RunOutcome) RunResult {
	o.mu.Lock()
	defer o.mu.Unlock()
	return RunResult{
		SessionID: o.sessionID, RunID: o.runID, Outcome: outcome,
		ArtifactPaths:    append([]string(nil), o.artifactPaths...),
		Warnings:         append([]RunWarning(nil), o.warnings...),
		CommittedMessage: o.committedMessage,
	}
}

func cloneRunAssembly(request RunAssembly) RunAssembly {
	request.AllowedTools = cloneToolNames(request.AllowedTools)
	return request
}

func isNilRuntimeDependency(value any) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}
