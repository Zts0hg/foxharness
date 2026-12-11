package childruntime

import (
	"context"
	"errors"

	"github.com/Zts0hg/foxharness/internal/subagent"
)

/* ForkBinding identifies the admitted invocation's frozen parent and restrictions. */
type ForkBinding struct {
	/* ParentSessionID is the actual originating session. */
	ParentSessionID string
	/* ParentRunID is the known originating run, or empty when none exists. */
	ParentRunID string
	/* DelegationID attributes the fork to its owning invocation. */
	DelegationID string
	/* ReadOnly can narrow child execution but cannot enlarge its parent ceiling. */
	ReadOnly bool
}

/* ForkRunner adapts one frozen child configuration to the existing skill signature. */
type ForkRunner struct {
	runner      *Runner
	binding     ForkBinding
	observation ChildObservation
}

/* NewForkRunner freezes configuration and lineage instead of reading future-run defaults. */
func NewForkRunner(config Config, binding ForkBinding, observation ChildObservation) *ForkRunner {
	return &ForkRunner{runner: New(config), binding: binding, observation: observation}
}

/* PermissionEnforced reports the existing nested permission boundary. */
func (r *ForkRunner) PermissionEnforced() bool {
	return r != nil && r.runner != nil && r.runner.PermissionEnforced()
}

/* Run executes one child and preserves the existing success/failure report format. */
func (r *ForkRunner) Run(ctx context.Context, task, agentType string, allowedTools []string) (string, error) {
	if r == nil || r.runner == nil {
		return "", errors.New("fork runner: subagent runner unavailable")
	}
	ctx = WithChildObservation(ctx, r.observation)
	result, err := r.runner.Run(ctx, subagent.Request{ParentSessionID: r.binding.ParentSessionID, ParentRunID: r.binding.ParentRunID, DelegationID: r.binding.DelegationID, Task: task, ReadOnly: r.binding.ReadOnly, Agent: subagent.AgentID(agentType), Depth: 1, AllowedTools: allowedTools})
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
