package main

import (
	"context"
	"errors"
	"slices"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/app"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
)

/* scenarioFailure maps only owned diagnostic values across the application boundary. */
func scenarioFailure(f *agent.Failure) *app.ScenarioFailure {
	if f == nil {
		return nil
	}
	return &app.ScenarioFailure{Code: string(f.Code), Message: f.Message, Phase: f.Phase, EntryID: f.EntryID, InvocationID: f.InvocationID, SessionID: f.SessionID, RunID: f.RunID, CallID: f.CallID, Retryable: f.Retryable, Cause: f}
}

/* scenarioOptions maps supported selections while preserving explicit-empty tool restrictions. */
func scenarioOptions(o app.ScenarioOptions) agent.RunOptions {
	result := agent.RunOptions{Model: o.Model, Effort: o.Effort, AllowedTools: slices.Clone(o.AllowedTools)}
	if o.MaxTurns != nil {
		value := *o.MaxTurns
		result.MaxTurns = &value
	}
	if o.Timeout != nil {
		value := *o.Timeout
		result.Timeout = &value
	}
	return result
}

/* scenarioRunResult preserves complete application-stage evidence for the shared dispatcher. */
func scenarioRunResult(r app.RunOutcome, err error) (agent.RunResult, error) {
	result := agent.RunResult{SessionID: r.SessionID, RunID: r.RunID, Status: agent.StatusSucceeded, FinishReason: r.FinishReason, FinalMessage: r.FinalMessage, CommittedMessage: r.CommittedMessage, TurnCount: r.TurnCount, Partial: r.Partial, ErrorKind: r.ErrorKind, Usage: agent.Usage{InputTokens: r.Usage.InputTokens, OutputTokens: r.Usage.OutputTokens, CacheReadTokens: r.Usage.CacheReadTokens, CacheCreationTokens: r.Usage.CacheCreationTokens}}
	for _, path := range r.ArtifactPaths {
		result.Artifacts = append(result.Artifacts, agent.Artifact{Path: path})
	}
	for _, warning := range r.Warnings {
		result.Warnings = append(result.Warnings, agent.Warning{Source: warning.Sink, Operation: warning.Operation, Message: warning.Error})
	}
	if err == nil && r.Error != "" {
		err = errors.New(r.Error)
	}
	if err != nil {
		code := scenarioErrorCode(err)
		result.Failure = &agent.Failure{Code: code, Message: err.Error(), SessionID: r.SessionID, RunID: r.RunID, Phase: r.ErrorKind, Cause: err, Retryable: code == agent.CodeRecoveryRequired}
		result.Status = agent.StatusFailed
		if code == agent.CodeCancelled {
			result.Status = agent.StatusCancelled
		}
		return result, result.Failure
	}
	return result, nil
}

/* scenarioErrorCode classifies canonical local errors identically for results and observations. */
func scenarioErrorCode(err error) agent.ErrorCode {
	code := agent.CodeExecutionFailed
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		code = agent.CodeCancelled
	}
	if errors.Is(err, vulpineruntime.ErrSessionRecoveryRequired) {
		code = agent.CodeRecoveryRequired
	}
	if errors.Is(err, vulpineruntime.ErrSessionClosed) {
		code = agent.CodeSessionClosed
	}
	return code
}

/* scenarioStageOutcome converts a retained public stage without applying ordinary presentation filtering. */
func scenarioStageOutcome(r agent.RunResult) app.ScenarioRunResult {
	result := app.ScenarioRunResult{Status: string(r.Status), Failure: scenarioFailure(r.Failure), Run: app.RunOutcome{SessionID: r.SessionID, RunID: r.RunID, FinalMessage: r.FinalMessage, CommittedMessage: r.CommittedMessage, FinishReason: r.FinishReason, TurnCount: r.TurnCount, Partial: r.Partial, ErrorKind: r.ErrorKind, Usage: app.Usage{InputTokens: r.Usage.InputTokens, OutputTokens: r.Usage.OutputTokens, CacheReadTokens: r.Usage.CacheReadTokens, CacheCreationTokens: r.Usage.CacheCreationTokens}}}
	if r.Failure != nil {
		result.Run.Error = r.Failure.Message
	}
	for _, artifact := range r.Artifacts {
		result.Run.ArtifactPaths = append(result.Run.ArtifactPaths, artifact.Path)
	}
	for _, warning := range r.Warnings {
		result.Run.Warnings = append(result.Run.Warnings, app.Warning{Sink: warning.Source, Operation: warning.Operation, Error: warning.Message})
	}
	return result
}

/* scenarioNotificationSink forwards canonical stage facts into the dispatcher's invocation ordering. */
type scenarioNotificationSink struct{ observer agent.Observer }

/* Notify maps available immutable fact values without deciding invocation completion. */
func (s scenarioNotificationSink) Notify(ctx context.Context, f app.Notification) {
	if s.observer == nil {
		return
	}
	event := agent.Event{Kind: agent.EventKind(f.Kind), SessionID: f.SessionID, RunID: f.RunID, Turn: f.Turn, Phase: f.Phase, CallID: f.CallID, Name: f.Name, Content: f.Content}
	if f.IsError || f.Kind == app.NotificationRunError {
		cause := f.Cause
		if cause == nil {
			cause = errors.New(f.Content)
		}
		code := scenarioErrorCode(cause)
		event.Failure = &agent.Failure{Code: code, Message: f.Content, Phase: f.Phase, SessionID: f.SessionID, RunID: f.RunID, CallID: f.CallID, Cause: cause, Retryable: code == agent.CodeRecoveryRequired}
	}
	if f.ArtifactPath != "" {
		event.Artifact = &agent.Artifact{Path: f.ArtifactPath}
	}
	s.observer.Observe(ctx, event)
}

/* scenarioObserver maps shared dispatcher facts to the UI-neutral scenario stream. */
func scenarioObserver(sink app.ScenarioSink) agent.Observer {
	if sink == nil {
		return nil
	}
	return agent.ObserverFunc(func(ctx context.Context, e agent.Event) {
		n := app.ScenarioNotification{InvocationID: e.InvocationID, EntryID: e.EntryID, Sequence: e.Sequence, Data: slices.Clone(e.Data), Failure: scenarioFailure(e.Failure), Fact: app.Notification{SessionID: e.SessionID, RunID: e.RunID, Kind: app.NotificationKind(e.Kind), Sequence: int(e.Sequence), Turn: e.Turn, Phase: e.Phase, CallID: e.CallID, Name: e.Name, Content: e.Content, IsError: e.Failure != nil}}
		if e.Artifact != nil {
			n.Fact.ArtifactPath = e.Artifact.Path
		}
		sink.NotifyScenario(ctx, n)
	})
}
