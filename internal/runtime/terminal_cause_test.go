package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/Zts0hg/foxharness/internal/engine"
)

/* TestRuntimeTerminalFactsRetainCanonicalCause preserves local errors across detached terminal delivery without changing serialized facts. */
func TestRuntimeTerminalFactsRetainCanonicalCause(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cause error
	}{
		{"cancelled", context.Canceled},
		{"timeout", context.DeadlineExceeded},
		{"wrapped", fmt.Errorf("provider: %w", context.DeadlineExceeded)},
		{"same_text", errors.New("context deadline exceeded")},
		{"success", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			deps := successfulHarnessDependencies(nil)
			if tc.cause != nil {
				deps.NewModel = func(context.Context, RunAssembly) (engine.ModelInvoker, error) { return nil, tc.cause }
			}
			harness, err := NewRuntimeHarness(newLifecycleStore(), deps)
			if err != nil {
				t.Fatal(err)
			}
			s, err := harness.CreateSession(context.Background(), CLIExec, SessionOptions{WorkDir: "/workspace"})
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close(context.Background())
			var facts []RuntimeFact
			result, runErr := s.Run(context.Background(), RunSpec{Prompt: "inspect", Observer: RunObserverFunc(func(ctx context.Context, fact RuntimeFact) {
				if fact.Fact.Kind == engine.FactRunError || fact.Fact.Kind == engine.FactRunCompleted {
					if ctx.Err() != nil {
						t.Errorf("terminal context cancelled: %v", ctx.Err())
					}
				} else if fact.Cause != nil {
					t.Errorf("nonterminal fact contains terminal cause: %+v", fact)
				}
				facts = append(facts, fact)
			})})
			terminal := facts[len(facts)-1]
			if tc.cause == nil {
				if runErr != nil || terminal.Cause != nil || terminal.Fact.Kind != engine.FactRunCompleted {
					t.Fatalf("success changed: %+v %v", terminal, runErr)
				}
			} else {
				if !errors.Is(runErr, tc.cause) || terminal.Cause != runErr || terminal.Cause != result.Outcome.Err || terminal.Fact.Kind != engine.FactRunError {
					t.Fatalf("canonical cause lost: fact=%+v error=%v outcome=%v", terminal, runErr, result.Outcome.Err)
				}
			}
			payload, err := json.Marshal(terminal)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err = json.Unmarshal(payload, &fields); err != nil {
				t.Fatal(err)
			}
			if _, exists := fields["Cause"]; exists {
				t.Fatalf("serialized local cause: %s", payload)
			}
			if terminal.SessionID != result.SessionID || terminal.RunID != result.RunID {
				t.Fatalf("identity changed: %+v", terminal)
			}
		})
	}
}
