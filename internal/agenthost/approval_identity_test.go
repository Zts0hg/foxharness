package agenthost

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/session"
)

/* approvalIdentityEndpoint makes the parent delegate once and the executing child call the host tool once. */
func approvalIdentityEndpoint(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Stream   bool
			Messages []struct{ Role string }
			Tools    []struct{ Function struct{ Name string } }
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			http.Error(w, "bad request", 400)
			return
		}
		parent, complete := false, false
		for _, tool := range body.Tools {
			if tool.Function.Name == "delegate_task" {
				parent = true
			}
		}
		for _, message := range body.Messages {
			if message.Role == "tool" {
				complete = true
			}
		}
		message := map[string]any{"role": "assistant"}
		finish := "stop"
		if complete {
			message["content"] = "done"
		} else {
			name, id, args := "host_echo", "child-tool", "{}"
			if parent {
				name, id, args = "delegate_task", "parent-delegate", `{"task":"call host_echo","read_only":false}`
			}
			call := map[string]any{"id": id, "type": "function", "function": map[string]any{"name": name, "arguments": args}}
			if body.Stream {
				call["index"] = 0
			}
			message["tool_calls"] = []any{call}
			finish = "tool_calls"
		}
		key := "message"
		if body.Stream {
			key = "delta"
		}
		raw, err := json.Marshal(map[string]any{"choices": []any{map[string]any{"index": 0, key: message, "finish_reason": finish}}})
		if err != nil {
			t.Error(err)
			return
		}
		if body.Stream {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", raw)
		} else {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(raw)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

/* TestPublicApprovalIdentityMatchesExecutingRun covers ordinary and scenario tools, child approvals and complete invocation attribution. */
func TestPublicApprovalIdentityMatchesExecutingRun(t *testing.T) {
	for _, mode := range []string{"root", "inline", "fork", "delegate", "scenario-delegate"} {
		t.Run(mode, func(t *testing.T) {
			scenario := mode == "inline" || mode == "fork" || mode == "scenario-delegate"
			delegated := mode == "delegate" || mode == "scenario-delegate"
			cfg := embeddedConfig(t, approvalIdentityEndpoint(t).URL)
			cfg.AllowedTools = []string{"host_echo"}
			if delegated {
				cfg.AllowedTools = append(cfg.AllowedTools, "delegate_task")
			}
			approvals := make(chan agent.PermissionRequest, 8)
			calls := make(chan agent.ToolCall, 2)
			cfg.PermissionResponder = agent.PermissionResponderFunc(func(_ context.Context, r agent.PermissionRequest) (agent.PermissionResponse, error) {
				select {
				case approvals <- r:
				default:
					t.Error("unexpected additional approval")
				}
				return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
			})
			cfg.Tools = []agent.ToolRegistration{{Definition: agent.ToolDefinition{Name: "host_echo", InputSchema: json.RawMessage(`{"type":"object"}`)}, Execute: func(_ context.Context, r agent.ToolCall) (agent.ToolResult, error) {
				select {
				case calls <- r:
				default:
					t.Error("unexpected additional tool execution")
				}
				return agent.ToolResult{Text: "done"}, nil
			}}}
			if scenario {
				body := "Call host_echo"
				if mode == "fork" {
					body = "---\ncontext: fork\nagent: general-purpose\n---\nCall host_echo"
				}
				installSkillFixture(t, cfg, body)
			}
			host, err := newHost(context.Background(), cfg)
			if err != nil {
				t.Fatal(err)
			}
			defer host.Close(context.Background())
			s, err := host.CreateSession(context.Background(), agent.SessionOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close(context.Background())
			var canonical agent.RunResult
			invocationID := ""
			if scenario {
				result, err := s.InvokeScenario(context.Background(), agent.ScenarioRequest{EntryID: "guide:explain", Arguments: json.RawMessage(`[]`)}, nil)
				if err != nil || result.Status != agent.StatusSucceeded || len(result.Runs) != 1 {
					t.Fatalf("scenario=%+v error=%v", result, err)
				}
				canonical = result.Runs[0]
				invocationID = result.InvocationID
				if invocationID == "" {
					t.Fatal("scenario identity missing")
				}
			} else {
				canonical, err = s.Run(context.Background(), agent.RunRequest{Prompt: "run fixture"}, nil)
				if err != nil || canonical.Status != agent.StatusSucceeded {
					t.Fatalf("run=%+v error=%v", canonical, err)
				}
			}
			var call agent.ToolCall
			select {
			case call = <-calls:
			default:
				t.Fatal("host tool did not execute")
			}
			if call.SessionID == "" || call.RunID == "" || call.CallID != "child-tool" || call.InvocationID != invocationID {
				t.Fatalf("tool identity=%+v", call)
			}
			found := false
			for len(approvals) > 0 {
				approval := <-approvals
				if approval.ToolName == "host_echo" {
					found = true
					if approval.SessionID != call.SessionID || approval.RunID != call.RunID || approval.CallID != call.CallID {
						t.Errorf("approval=%+v tool=%+v", approval, call)
					}
				}
				if approval.ToolName == "delegate_task" && (approval.SessionID != s.Info().ID || approval.RunID != canonical.RunID || approval.CallID != "parent-delegate") {
					t.Errorf("root delegation approval=%+v", approval)
				}
			}
			if !found {
				t.Fatal("host tool bypassed approval")
			}
			if delegated {
				stored, err := session.NewFileStoreWithHome(cfg.WorkDir, cfg.UserHome).Open(session.ID(call.SessionID))
				if err != nil {
					t.Fatal(err)
				}
				if call.SessionID == s.Info().ID || call.RunID == canonical.RunID || stored.ParentSessionID != session.ID(s.Info().ID) || stored.ParentRunID != session.RunID(canonical.RunID) {
					t.Fatalf("child=%+v parent=%+v stored=%+v", call, canonical, stored)
				}
			} else if call.SessionID != canonical.SessionID || call.RunID != canonical.RunID {
				t.Fatalf("tool=%+v canonical=%+v", call, canonical)
			}
		})
	}
}
