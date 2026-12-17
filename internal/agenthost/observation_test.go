package agenthost

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/engine"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"testing"
	"time"
)

/* TestPublicToolFailureObservationRetainsAttribution keeps recoverable tool failures visible to consumers. */
func TestPublicToolFailureObservationRetainsAttribution(t *testing.T) {
	var got agent.Event
	observer := newRunObserver(context.Background(), agent.ObserverFunc(func(_ context.Context, event agent.Event) { got = event }))
	observer.ObserveRunFact(context.Background(), vulpineruntime.RuntimeFact{SessionID: "session", RunID: "run", Fact: engine.Fact{Kind: engine.FactToolResult, CallID: "call", Content: "tool failed", IsError: true}})
	if got.Failure == nil || got.Failure.CallID != "call" || got.Failure.RunID != "run" {
		t.Fatalf("tool failure observation lost: %+v", got)
	}
}

/* TestPublicRunFailureObservationsPreserveCancellation exercises internal timeout and explicit cancellation through the public host. */
func TestPublicRunFailureObservationsPreserveCancellation(t *testing.T) {
	for _, mode := range []string{"timeout", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			config := embeddedConfig(t, toolEndpoint(t, "wait", make(chan toolRequest, 8)).URL)
			config.AllowedTools = []string{"wait"}
			config.PermissionResponder = agent.PermissionResponderFunc(func(context.Context, agent.PermissionRequest) (agent.PermissionResponse, error) {
				return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
			})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			executed := false
			config.Tools = []agent.ToolRegistration{{Definition: agent.ToolDefinition{Name: "wait", InputSchema: json.RawMessage(`{"type":"object"}`)},
				Execute: func(ctx context.Context, _ agent.ToolCall) (agent.ToolResult, error) {
					executed = true
					if mode == "cancel" {
						cancel()
					}
					<-ctx.Done()
					return agent.ToolResult{}, ctx.Err()
				}}}
			h, err := newHost(context.Background(), config)
			if err != nil {
				t.Fatal(err)
			}
			defer h.Close(context.Background())
			session, err := h.CreateSession(context.Background(), agent.SessionOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer session.Close(context.Background())
			timeout := 500 * time.Millisecond
			options := agent.RunOptions{}
			want := context.Canceled
			if mode == "timeout" {
				options.Timeout = &timeout
				want = context.DeadlineExceeded
			}
			var terminal []agent.Event
			result, err := session.Run(ctx, agent.RunRequest{Prompt: "wait for cancellation", Options: options},
				agent.ObserverFunc(func(observeCtx context.Context, event agent.Event) {
					if event.Kind == agent.EventRunError {
						if observeCtx.Err() != nil {
							t.Errorf("terminal notification used cancelled context: %v", observeCtx.Err())
						}
						terminal = append(terminal, event)
					}
				}))
			if !executed || !errors.Is(err, want) || result.Status != agent.StatusCancelled || result.Failure == nil || result.Failure.Code != agent.CodeCancelled {
				t.Fatalf("cancellation not reached: executed=%v result=%+v error=%v", executed, result, err)
			}
			if len(terminal) != 1 {
				t.Fatalf("terminal events=%+v", terminal)
			}
			event := terminal[0]
			if event.Failure == nil || event.Failure.Code != agent.CodeCancelled || !errors.Is(event.Failure, want) {
				t.Fatalf("cancelled run observation lost cause: event=%+v failure=%+v", event, event.Failure)
			}
			if event.SessionID != result.SessionID || event.RunID != result.RunID || event.Failure.Message != event.Content {
				t.Fatalf("terminal attribution/text changed: event=%+v result=%+v", event, result)
			}
		})
	}
}

/* TestPublicObservationUsesCanonicalCause avoids guessing cancellation from text or a later outer cancellation. */
func TestPublicObservationUsesCanonicalCause(t *testing.T) {
	for _, tc := range []struct {
		name      string
		cause     error
		cancelled bool
		want      agent.ErrorCode
	}{
		{"wrapped_timeout", fmt.Errorf("wrapped: %w", context.DeadlineExceeded), false, agent.CodeCancelled},
		{"cancelled", context.Canceled, false, agent.CodeCancelled},
		{"same_text", errors.New("context deadline exceeded"), false, agent.CodeExecutionFailed},
		{"failure_then_cancel", errors.New("provider failed"), true, agent.CodeExecutionFailed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			operation, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.cancelled {
				cancel()
			}
			var got agent.Event
			observer := newRunObserver(operation, agent.ObserverFunc(func(_ context.Context, event agent.Event) { got = event }))
			observer.ObserveRunFact(context.Background(), vulpineruntime.RuntimeFact{SessionID: "session", RunID: "run", Cause: tc.cause, Fact: engine.Fact{Kind: engine.FactRunError, Content: tc.cause.Error(), IsError: true}})
			if got.Failure == nil || got.Failure.Code != tc.want || !errors.Is(got.Failure, tc.cause) || got.Failure.Message != tc.cause.Error() {
				t.Fatalf("cause classification lost: event=%+v failure=%+v", got, got.Failure)
			}
		})
	}
}
