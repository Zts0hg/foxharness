package agenthost

import (
	"context"
	"encoding/json"
	"errors"
	"sync"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/engine"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/session"
)

/* publicFailure annotates typed failures without losing cancellation or local error identity. */
func publicFailure(err error, code agent.ErrorCode, phase, sessionID, runID string) *agent.Failure {
	if err == nil {
		return nil
	}
	failure := &agent.Failure{Code: code, Message: err.Error(), Phase: phase, SessionID: sessionID, RunID: runID, Cause: err}
	var existing *agent.Failure
	if errors.As(err, &existing) {
		*failure = *existing
		failure.Cause = err
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		failure.Code = agent.CodeCancelled
	}
	if errors.Is(err, vulpineruntime.ErrSessionRecoveryRequired) {
		failure.Code = agent.CodeRecoveryRequired
	}
	if errors.Is(err, vulpineruntime.ErrSessionClosed) {
		failure.Code = agent.CodeSessionClosed
	}
	if failure.SessionID == "" {
		failure.SessionID = sessionID
	}
	if failure.RunID == "" {
		failure.RunID = runID
	}
	if failure.Phase == "" {
		failure.Phase = phase
	}
	if failure.Code == agent.CodeSessionBusy || failure.Code == agent.CodeRecoveryRequired {
		failure.Retryable = true
	}
	return failure
}

/* busyFailure describes a lifecycle retry without authorizing replay of admitted effects. */
func busyFailure(message, phase, sessionID string) *agent.Failure {
	return &agent.Failure{Code: agent.CodeSessionBusy, Message: message, Phase: phase, SessionID: sessionID, Retryable: true}
}

/* rejectedRun preserves known session identity without inventing core admission. */
func rejectedRun(sessionID string, err error) (agent.RunResult, error) {
	return mapRunResult(vulpineruntime.RunResult{SessionID: session.ID(sessionID)}, err)
}

/* mapRunResult retains every canonical field even when ordinary CLI presentation would discard it. */
func mapRunResult(internal vulpineruntime.RunResult, err error) (agent.RunResult, error) {
	if err == nil {
		err = internal.Outcome.Err
	}
	outcome := internal.Outcome
	result := agent.RunResult{SessionID: string(internal.SessionID), RunID: string(internal.RunID), Status: agent.StatusSucceeded, FinishReason: outcome.FinishReason, FinalMessage: outcome.FinalMessage, CommittedMessage: internal.CommittedMessage, TurnCount: outcome.TurnCount, Usage: agent.Usage{InputTokens: outcome.Usage.InputTokens, OutputTokens: outcome.Usage.OutputTokens, CacheCreationTokens: outcome.Usage.CacheCreationTokens, CacheReadTokens: outcome.Usage.CacheReadTokens}, Partial: outcome.Partial, ErrorKind: outcome.ErrorKind}
	for _, path := range internal.ArtifactPaths {
		result.Artifacts = append(result.Artifacts, agent.Artifact{Path: path})
	}
	for _, warning := range internal.Warnings {
		result.Warnings = append(result.Warnings, agent.Warning{Source: warning.Sink, Operation: warning.Operation, Message: warning.Error})
	}
	if err != nil {
		result.Failure = publicFailure(err, agent.CodeExecutionFailed, outcome.ErrorKind, result.SessionID, result.RunID)
		result.Status = agent.StatusFailed
		if result.Failure.Code == agent.CodeCancelled {
			result.Status = agent.StatusCancelled
		}
		return result, result.Failure
	}
	return result, nil
}

/* newRunObserver maps synchronous canonical facts into owned, ordered public observations. */
func newRunObserver(operation context.Context, observer agent.Observer) vulpineruntime.RunObserver {
	if observer == nil {
		return nil
	}
	var mu sync.Mutex
	var sequence uint64
	return vulpineruntime.RunObserverFunc(func(ctx context.Context, fact vulpineruntime.RuntimeFact) {
		mu.Lock()
		defer mu.Unlock()
		sequence++
		f := fact.Fact
		event := agent.Event{Kind: agent.EventKind(f.Kind), Sequence: sequence, SessionID: string(fact.SessionID), RunID: string(fact.RunID), Turn: f.Turn, Phase: string(f.Phase), CallID: f.CallID, Name: f.Name, Content: f.Content}
		if f.Kind == engine.FactSystemReminder || f.Kind == engine.FactErrorRecovery {
			event.Kind = agent.EventMessage
			event.Name = string(f.Kind)
		}
		if f.ArtifactPath != "" {
			event.Artifact = &agent.Artifact{Path: f.ArtifactPath}
		}
		if f.Kind == engine.FactContextCompacted {
			event.Data, _ = json.Marshal(map[string]int{"beforeMessages": f.BeforeMessages, "afterMessages": f.AfterMessages})
		}
		if f.IsError || f.Kind == engine.FactRunError {
			cause := fact.Cause
			if cause == nil {
				cause = errors.New(f.Content)
				if operation.Err() != nil {
					cause = operation.Err()
				}
			}
			event.Failure = publicFailure(cause, agent.CodeExecutionFailed, string(f.Phase), event.SessionID, event.RunID)
			event.Failure.CallID = f.CallID
		}
		observer.Observe(ctx, event)
	})
}
