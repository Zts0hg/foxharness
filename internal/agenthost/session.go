package agenthost

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/childruntime"
	foxruntime "github.com/Zts0hg/foxharness/internal/runtime"
	"github.com/Zts0hg/foxharness/internal/scenarioexec"
	"github.com/Zts0hg/foxharness/internal/session"
	"github.com/Zts0hg/foxharness/internal/toolprotocol"
)

/* embeddedSession adds nonblocking outer operation admission around authoritative core sessions. */
type embeddedSession struct {
	host                              *host
	core                              *foxruntime.AgentSession
	defaults                          agent.RunOptions
	mu                                sync.Mutex
	active, closing, closed, cleaning bool
	cancel                            context.CancelFunc
}

/* Info maps durable identity and artifact locations without exposing mutable runtime state. */
func (s *embeddedSession) Info() agent.SessionInfo {
	snapshot := s.core.Snapshot()
	return agent.SessionInfo{ID: string(snapshot.ID), WorkDir: snapshot.WorkDir, Directory: snapshot.RootDir, TranscriptPath: (&session.StoredSession{RootDir: snapshot.RootDir}).TranscriptPath()}
}

/* begin admits one outer run or invocation without waiting, including callback reentry. */
func (s *embeddedSession) begin(ctx context.Context) (context.Context, error) {
	s.host.mu.Lock()
	defer s.host.mu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.host.closing || s.closing {
		return nil, publicFailure(errors.New("session is closed to new operations"), agent.CodeSessionClosed, "admission", s.Info().ID, "")
	}
	if s.active {
		return nil, busyFailure("session already has an active operation", "admission", s.Info().ID)
	}
	if err := ctx.Err(); err != nil {
		return nil, publicFailure(err, agent.CodeCancelled, "admission", s.Info().ID, "")
	}
	// Applications may reuse a callback context. Only public operations reset these
	// bindings so that nested stages and delegated tasks retain their parent's limits.
	ctx = scenarioexec.WithoutInvocation(ctx)
	ctx = toolprotocol.WithoutToolState(ctx)
	ctx = childruntime.WithChildObservation(ctx, childruntime.ChildObservation{})
	operation, cancel := context.WithCancel(ctx)
	s.cancel = cancel
	s.active = true
	return operation, nil
}

/* end releases only outer admission after every canonical result and observation has returned. */
func (s *embeddedSession) end() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
	s.cancel = nil
	s.active = false
}

/* Run returns full core evidence and leaves the reusable session open after completion. */
func (s *embeddedSession) Run(ctx context.Context, request agent.RunRequest, observer agent.Observer) (agent.RunResult, error) {
	operation, err := s.begin(ctx)
	if err != nil {
		return rejectedRun(s.Info().ID, err)
	}
	defer s.end()
	request.Options = applyDefaults(s.defaults, request.Options)
	return s.runBound(operation, request, observer)
}

/* runBound bypasses only the public outer gate; the existing runtime still admits every stage. */
func (s *embeddedSession) runBound(ctx context.Context, request agent.RunRequest, observer agent.Observer) (agent.RunResult, error) {
	result, err := s.host.composition.run(ctx, s.core, request, newRunObserver(ctx, observer))
	if result.SessionID == "" {
		result.SessionID = s.core.Snapshot().ID
	}
	if err != nil && result.RunID == "" {
		err = publicFailure(err, agent.CodeInvalidArguments, "validation", s.Info().ID, "")
	}
	return mapRunResult(result, err)
}

/* InvokeScenario binds the shared dispatcher to one admitted public session operation. */
func (s *embeddedSession) InvokeScenario(ctx context.Context, request agent.ScenarioRequest, observer agent.Observer) (agent.ScenarioResult, error) {
	operation, err := s.begin(ctx)
	if err != nil {
		failure := publicFailure(err, agent.CodeExecutionFailed, "admission", s.Info().ID, "")
		status := agent.StatusFailed
		if failure.Code == agent.CodeCancelled {
			status = agent.StatusCancelled
		}
		return agent.ScenarioResult{EntryID: request.EntryID, Status: status, Failure: failure}, failure
	}
	defer s.end()
	return s.dispatcher().Invoke(operation, request, observer)
}

/* Cancel signals the active operation and never waits for its callbacks or core cleanup. */
func (s *embeddedSession) Cancel() {
	s.mu.Lock()
	cancel := s.cancel
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

/* Close stops admissions and cancels before checking busy, then recovers durable finish before release. */
func (s *embeddedSession) Close(ctx context.Context) error {
	s.mu.Lock()
	s.closing = true
	if s.cancel != nil {
		s.cancel()
	}
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	if s.active || s.cleaning {
		s.mu.Unlock()
		return busyFailure("session operation or cleanup is still active", "close", s.Info().ID)
	}
	s.cleaning = true
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.cleaning = false; s.mu.Unlock() }()
	terminal, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := s.core.RecoverRunFinish(terminal); err != nil {
		return publicFailure(err, agent.CodeRecoveryRequired, "close", s.Info().ID, "")
	}
	if err := s.core.Close(terminal); err != nil {
		return publicFailure(err, agent.CodeRecoveryRequired, "close", s.Info().ID, "")
	}
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	s.host.mu.Lock()
	/* A durable identity may reopen while this view finishes external cleanup. */
	id := s.Info().ID
	if s.host.sessions[id] == s {
		delete(s.host.sessions, id)
	}
	s.host.mu.Unlock()
	return nil
}

/* cloneOptions owns optional bounds and preserves explicit empty tool restrictions. */
func cloneOptions(options agent.RunOptions) agent.RunOptions {
	options.AllowedTools = slices.Clone(options.AllowedTools)
	if options.MaxTurns != nil {
		value := *options.MaxTurns
		options.MaxTurns = &value
	}
	if options.Timeout != nil {
		value := *options.Timeout
		options.Timeout = &value
	}
	return options
}

/* applyDefaults selects caller overrides while retaining every session-level tool restriction. */
func applyDefaults(defaults, requested agent.RunOptions) agent.RunOptions {
	result := cloneOptions(defaults)
	if requested.Model != "" {
		result.Model = requested.Model
	}
	if requested.Effort != "" {
		result.Effort = requested.Effort
	}
	if requested.MaxTurns != nil {
		value := *requested.MaxTurns
		result.MaxTurns = &value
	}
	if requested.Timeout != nil {
		value := *requested.Timeout
		result.Timeout = &value
	}
	result.AllowedTools = intersectTools(defaults.AllowedTools, requested.AllowedTools)
	return result
}
