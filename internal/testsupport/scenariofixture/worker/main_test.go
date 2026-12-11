package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
)

/* fixtureCore records stages and can fail an executed stage with its canonical identity. */
type fixtureCore struct {
	requests []agent.RunRequest
	progress []json.RawMessage
	failAt   int
	failure  error
}

/* Run retains the request and returns the identity of the executed fixture stage. */
func (c *fixtureCore) Run(_ context.Context, request agent.RunRequest) (agent.RunResult, error) {
	c.requests = append(c.requests, request)
	result := agent.RunResult{RunID: fmt.Sprintf("run-%d", len(c.requests)), Status: agent.StatusSucceeded}
	if len(c.requests) == c.failAt {
		result.Status = agent.StatusFailed
		return result, c.failure
	}
	return result, nil
}

/* Progress retains each nonterminal fixture observation. */
func (c *fixtureCore) Progress(_ context.Context, value json.RawMessage) error {
	c.progress = append(c.progress, append(json.RawMessage(nil), value...))
	return nil
}

/* TestFixtureStagesPreserveCanonicalIdentity checks the fixture's success and failed-stage evidence. */
func TestFixtureStagesPreserveCanonicalIdentity(t *testing.T) {
	for _, scenario := range []struct {
		name   string
		run    func(context.Context, extension.Invocation, extension.Core) (json.RawMessage, error)
		stages int
	}{{"one", run, 1}, {"two", twoStages, 2}} {
		for failAt := 0; failAt <= scenario.stages; failAt++ {
			t.Run(fmt.Sprintf("%s/failure-%d", scenario.name, failAt), func(t *testing.T) {
				cause := errors.New("fixture stage failure")
				core := &fixtureCore{failAt: failAt, failure: cause}
				options := agent.RunOptions{Model: "fixture", AllowedTools: []string{}}
				output, err := scenario.run(context.Background(), extension.Invocation{Options: options}, core)
				want := scenario.stages
				if failAt != 0 {
					want = failAt
					if !errors.Is(err, cause) {
						t.Fatalf("lost stage failure: %v", err)
					}
				} else if err != nil {
					t.Fatal(err)
				}
				if len(core.requests) != want {
					t.Fatalf("executed %d stages, want %d", len(core.requests), want)
				}
				for _, request := range core.requests {
					if request.Prompt == "" || !reflect.DeepEqual(request.Options, options) {
						t.Fatalf("request=%+v", request)
					}
				}
				if scenario.stages == 1 {
					var id string
					if err := json.Unmarshal(output, &id); err != nil || id != "run-1" {
						t.Fatalf("output=%s, error=%v", output, err)
					}
				} else {
					var ids []string
					if err := json.Unmarshal(output, &ids); err != nil {
						t.Fatal(err)
					}
					if len(ids) != want || len(core.progress) != want {
						t.Fatalf("ids=%v progress=%d", ids, len(core.progress))
					}
					for i, id := range ids {
						if id != fmt.Sprintf("run-%d", i+1) || string(core.progress[i]) != `{"phase":"stage"}` {
							t.Fatalf("stage %d: %s/%s", i, id, core.progress[i])
						}
					}
				}
			})
		}
	}
}

/* TestFixtureEchoPreservesCallEvidence checks the actual tool handler used by external acceptance. */
func TestFixtureEchoPreservesCallEvidence(t *testing.T) {
	call := agent.ToolCall{CallID: "fixture-call", Arguments: json.RawMessage(`{"text":"two words","empty":""}`)}
	result, err := echo(context.Background(), call)
	if err != nil || result.Text != call.CallID || string(result.Structured) != string(call.Arguments) {
		t.Fatalf("result=%+v error=%v", result, err)
	}
}
