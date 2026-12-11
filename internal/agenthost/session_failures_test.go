package agenthost

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
)

/* TestPublicCoreFailureAndCancelledScenarioRetainExecutedRuns verifies failure ownership through both adapters. */
func TestPublicCoreFailureAndCancelledScenarioRetainExecutedRuns(t *testing.T) {
	for _, kind := range []string{"provider", "cancelled-skill", "cancelled-worker"} {
		t.Run(kind, func(t *testing.T) {
			requests := make(chan modelObservation, 10)
			endpoint := modelEndpoint(t, "failure", requests)
			if kind == "provider" {
				endpoint = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					http.Error(w, `{"error":{"message":"fixture provider rejection","type":"invalid_request_error"}}`, http.StatusBadRequest)
				}))
				defer endpoint.Close()
			}
			config := embeddedConfig(t, endpoint.URL)
			entry := "guide:explain"
			arguments := json.RawMessage(`[]`)
			if kind == "cancelled-skill" {
				installSkillFixture(t, config, "fixture instructions")
			}
			if kind == "cancelled-worker" {
				installWorkerFixture(t, config, true)
				entry = "fixture:run"
				arguments = json.RawMessage(`{}`)
			}
			host, err := newHost(context.Background(), config)
			if err != nil {
				t.Fatal(err)
			}
			defer host.Close(context.Background())
			s, err := host.CreateSession(context.Background(), agent.SessionOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close(context.Background())
			if kind == "provider" {
				result, err := s.Run(context.Background(), agent.RunRequest{Prompt: "fail fixture"}, nil)
				requireFailure(t, err, agent.CodeExecutionFailed)
				if result.RunID == "" || result.SessionID != s.Info().ID || result.Status != agent.StatusFailed || result.Failure == nil || result.ErrorKind == "" {
					t.Fatalf("failed run=%#v", result)
				}
				return
			}
			result, err := s.InvokeScenario(context.Background(), agent.ScenarioRequest{EntryID: entry, Arguments: arguments}, agent.ObserverFunc(func(ctx context.Context, event agent.Event) {
				if event.Kind == agent.EventRunStarted {
					s.Cancel()
				}
			}))
			requireFailure(t, err, agent.CodeCancelled)
			if result.Status != agent.StatusCancelled || len(result.Runs) != 1 || result.Runs[0].RunID == "" || result.Runs[0].Status != agent.StatusCancelled {
				t.Fatalf("cancelled scenario=%#v", result)
			}
		})
	}
}

/* TestPublicToolCallbackCannotReenterItsSession preserves the active stage and its invocation identity. */
func TestPublicToolCallbackCannotReenterItsSession(t *testing.T) {
	observations := make(chan toolRequest, 16)
	config := embeddedConfig(t, toolEndpoint(t, "host_callback", observations, "Execute fixture stage ").URL)
	config.AllowedTools = []string{"host_callback"}
	config.PermissionResponder = agent.PermissionResponderFunc(func(context.Context, agent.PermissionRequest) (agent.PermissionResponse, error) {
		return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
	})
	var s agent.Session
	calls := []agent.ToolCall{}
	config.Tools = []agent.ToolRegistration{{Definition: agent.ToolDefinition{Name: "host_callback", InputSchema: json.RawMessage(`{"type":"object"}`)}, Execute: func(ctx context.Context, call agent.ToolCall) (agent.ToolResult, error) {
		calls = append(calls, call)
		_, err := s.Run(ctx, agent.RunRequest{Prompt: "forbidden callback run"}, nil)
		if failure, ok := err.(*agent.Failure); !ok || failure.Code != agent.CodeSessionBusy {
			t.Errorf("tool callback run=%v", err)
		}
		_, err = s.InvokeScenario(ctx, agent.ScenarioRequest{EntryID: "fixture:run", Arguments: json.RawMessage(`{}`)}, nil)
		if failure, ok := err.(*agent.Failure); !ok || failure.Code != agent.CodeSessionBusy {
			t.Errorf("tool callback scenario=%v", err)
		}
		return agent.ToolResult{Text: "callback complete"}, nil
	}}}
	installWorkerFixture(t, config, true)
	host, err := newHost(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close(context.Background())
	s, err = host.CreateSession(context.Background(), agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())
	result, err := s.InvokeScenario(context.Background(), agent.ScenarioRequest{EntryID: "fixture:run", Arguments: json.RawMessage(`{}`)}, nil)
	if err != nil || len(result.Runs) != 2 || len(calls) != 2 {
		t.Fatalf("scenario=%#v calls=%#v/%v", result, calls, err)
	}
	for index, call := range calls {
		if call.InvocationID != result.InvocationID || call.SessionID != s.Info().ID || call.RunID != result.Runs[index].RunID || call.CallID != "fixture-call" {
			t.Fatalf("tool correlation=%#v", call)
		}
	}
}
