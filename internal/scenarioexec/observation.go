package scenarioexec

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/Zts0hg/foxharness/agent"
)

/* invocation holds operation-local evidence and serializes observation delivery. */
type invocation struct {
	binding   Binding
	result    agent.ScenarioResult
	observer  agent.Observer
	observeMu sync.Mutex
	observing atomic.Bool
	sequence  uint64
	workflow  *workflowState
}

/* emit owns mutable payloads and preserves ordered canonical facts inside invocation boundaries. */
func (i *invocation) emit(ctx context.Context, event agent.Event) {
	i.observeMu.Lock()
	defer i.observeMu.Unlock()
	i.emitLocked(ctx, event)
}

/* emitLocked delivers one owned event while the invocation observation lock is held. */
func (i *invocation) emitLocked(ctx context.Context, event agent.Event) {
	i.sequence++
	event.Sequence = i.sequence
	event.InvocationID, event.EntryID = i.result.InvocationID, i.result.EntryID
	if event.SessionID == "" {
		event.SessionID = i.binding.SessionID
	}
	event.Data = slices.Clone(event.Data)
	if event.Artifact != nil {
		value := *event.Artifact
		event.Artifact = &value
	}
	if event.Failure != nil {
		value := *event.Failure
		event.Failure = &value
	}
	if i.observer != nil {
		i.observing.Store(true)
		defer i.observing.Store(false)
		i.observer.Observe(ctx, event)
	}
}

/* retainRun copies canonical evidence without rewriting its success or error fields. */
func (i *invocation) retainRun(result agent.RunResult) {
	i.result.Runs = append(i.result.Runs, copyRun(result))
}

/* copyRun isolates result slices from worker or observer mutation. */
func copyRun(result agent.RunResult) agent.RunResult {
	result.Artifacts = slices.Clone(result.Artifacts)
	result.Warnings = slices.Clone(result.Warnings)
	if result.Failure != nil {
		value := *result.Failure
		result.Failure = &value
	}
	return result
}
