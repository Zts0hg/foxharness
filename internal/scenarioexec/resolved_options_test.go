package scenarioexec

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
)

/* TestWorkflowFreezesResolvedCoreDefaultsBeforeWorkerEffects prevents omitted defaults from becoming unlimited stage authority. */
func TestWorkflowFreezesResolvedCoreDefaultsBeforeWorkerEffects(t *testing.T) {
	entry, binding, router := workflowFixture(t)
	binding.Options = agent.RunOptions{}
	binding.ResolveOptions = func(ctx context.Context, options agent.RunOptions) (agent.RunOptions, error) {
		turns := 20
		timeout := 5 * time.Minute
		options.Model = "configured"
		options.Effort = "auto"
		options.MaxTurns = &turns
		options.Timeout = &timeout
		options.AllowedTools = []string{}
		return options, nil
	}
	calls := 0
	binding.Run = func(context.Context, agent.RunRequest, agent.Observer) (agent.RunResult, error) {
		calls++
		return agent.RunResult{}, nil
	}
	entry.Worker = workflowFunc(func(ctx context.Context, call extension.Invocation) (json.RawMessage, error) {
		if call.Options.Model != "configured" || call.Options.MaxTurns == nil || *call.Options.MaxTurns != 20 || call.Options.Timeout == nil || *call.Options.Timeout != 5*time.Minute || call.Options.AllowedTools == nil {
			t.Fatalf("unresolved worker defaults=%#v", call.Options)
		}
		larger := 21
		_, err := router.Callbacks().RunStage(ctx, extension.CoreRunRequest{Token: call.Token, InvocationID: call.InvocationID, Request: agent.RunRequest{Prompt: "must reject", Options: agent.RunOptions{MaxTurns: &larger}}})
		if err == nil {
			t.Fatal("stage enlarged actual default budget")
		}
		return nil, err
	})
	result, err := invokeWorkflow(context.Background(), entry, binding, nil)
	if err == nil || result.Status == agent.StatusSucceeded || calls != 0 {
		t.Fatalf("result=%#v calls=%d/%v", result, calls, err)
	}
}
