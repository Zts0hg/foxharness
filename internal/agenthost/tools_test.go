package agenthost

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/permission"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/schema"
	"github.com/Zts0hg/vulpine/internal/tools"
)

/* toolRequest retains provider-visible definitions and the actual tool response. */
type toolRequest struct {
	names  []string
	result string
}

/* toolEndpoint issues one selected call per identified task, excluding image and recovery messages from task boundaries. */
func toolEndpoint(t *testing.T, name string, observations chan<- toolRequest, taskPrefixes ...string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct {
				Role    string          `json:"role"`
				Content json.RawMessage `json:"content"`
			} `json:"messages"`
			Tools []struct {
				Function struct {
					Name string `json:"name"`
				} `json:"function"`
			} `json:"tools"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			http.Error(w, "invalid", 400)
			return
		}
		seen := toolRequest{}
		for _, tool := range body.Tools {
			seen.names = append(seen.names, tool.Function.Name)
		}
		for _, message := range body.Messages {
			if message.Role == "user" {
				var content string
				if json.Unmarshal(message.Content, &content) == nil && slices.ContainsFunc(taskPrefixes, func(prefix string) bool { return strings.HasPrefix(content, prefix) }) {
					seen.result = ""
				}
			}
			if message.Role == "tool" {
				seen.result = string(message.Content)
			}
		}
		select {
		case observations <- seen:
		default:
			t.Error("fixture exceeded its finite request script")
			http.Error(w, "fixture script exhausted", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		if seen.result == "" {
			delta := map[string]any{"tool_calls": []any{map[string]any{"index": 0, "id": "fixture-call", "type": "function", "function": map[string]any{"name": name, "arguments": "{}"}}}}
			raw, _ := json.Marshal(map[string]any{"id": "fixture", "object": "chat.completion.chunk", "choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": nil}}})
			fmt.Fprintf(w, "data: %s\n\n", raw)
			fmt.Fprint(w, "data: {\"id\":\"fixture\",\"object\":\"chat.completion.chunk\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n")
		} else {
			fmt.Fprint(w, "data: {\"id\":\"fixture\",\"object\":\"chat.completion.chunk\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"complete\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
		}
	}))
	t.Cleanup(server.Close)
	return server
}

/* TestCompositionMountsHostToolsBeforePermissionAndFreezing exercises the real constrained executor. */
func TestCompositionMountsHostToolsBeforePermissionAndFreezing(t *testing.T) {
	for _, tc := range []struct {
		name                                      string
		host, run                                 []string
		responder, readOnly, advertised, executes bool
	}{
		{"inherited-with-approval", nil, nil, true, false, true, true},
		{"host-read-only-still-needs-external-approval", nil, nil, false, true, true, false},
		{"host-read-only-with-approval", nil, nil, true, true, true, true},
		{"required-approval-unavailable", nil, nil, false, false, true, false},
		{"host-denies-all", []string{}, nil, true, false, false, false},
		{"caller-denies-all", nil, []string{}, true, false, false, false},
		{"caller-cannot-enlarge", []string{"read_file"}, []string{"host_echo"}, true, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			observations := make(chan toolRequest, 16)
			config := embeddedConfig(t, toolEndpoint(t, "host_echo", observations).URL)
			config.AllowedTools = tc.host
			var calls, approvals atomic.Int32
			var observed agent.ToolCall
			config.Tools = []agent.ToolRegistration{{Definition: agent.ToolDefinition{Name: "host_echo", InputSchema: json.RawMessage(`{"type":"object"}`)}, ReadOnly: tc.readOnly, Execute: func(ctx context.Context, call agent.ToolCall) (agent.ToolResult, error) {
				calls.Add(1)
				observed = call
				return agent.ToolResult{Text: "host-output", Structured: json.RawMessage(`{"retained":true}`)}, nil
			}}}
			if tc.responder {
				config.PermissionResponder = agent.PermissionResponderFunc(func(ctx context.Context, request agent.PermissionRequest) (agent.PermissionResponse, error) {
					approvals.Add(1)
					if request.SessionID == "" || request.RunID == "" || request.CallID != "fixture-call" || request.ToolName != "host_echo" {
						t.Errorf("approval=%#v", request)
					}
					return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
				})
			}
			c, err := newComposition(context.Background(), config)
			if err != nil {
				t.Fatal(err)
			}
			defer c.close(context.Background())
			s, err := c.harness.CreateSession(context.Background(), vulpineruntime.Embedded, vulpineruntime.SessionOptions{WorkDir: config.WorkDir})
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close(context.Background())
			result, err := c.run(context.Background(), s, agent.RunRequest{Prompt: "call fixture", Options: agent.RunOptions{AllowedTools: tc.run}}, nil)
			if err != nil {
				t.Fatal(err)
			}
			first, second := <-observations, <-observations
			if slices.Contains(first.names, "host_echo") != tc.advertised {
				t.Fatalf("advertisement=%v", first.names)
			}
			if tc.host == nil && tc.run == nil {
				for _, name := range []string{"bash", "delegate_task", "edit_file", "read_file", "read_todo", "skill", "update_todo", "write_file"} {
					if !slices.Contains(first.names, name) {
						t.Errorf("missing core capability %s in %v", name, first.names)
					}
				}
			}
			if (calls.Load() == 1) != tc.executes {
				t.Fatalf("executions=%d output=%s", calls.Load(), second.result)
			}
			if tc.executes && (observed.SessionID != string(result.SessionID) || observed.RunID != string(result.RunID) || observed.CallID != "fixture-call" || !strings.Contains(second.result, "host-output")) {
				t.Fatalf("call=%#v output=%s", observed, second.result)
			}
			if !tc.executes && second.result == "" {
				t.Fatal("missing denial result")
			}
			if tc.executes && tc.responder && approvals.Load() != 1 {
				t.Fatalf("approvals=%d", approvals.Load())
			}
		})
	}
}

/* TestStructuredOnlyToolReachesProvider follows a host callback through the actual model request. */
func TestStructuredOnlyToolReachesProvider(t *testing.T) {
	observations := make(chan toolRequest, 24)
	config := embeddedConfig(t, toolEndpoint(t, "host_lookup", observations).URL)
	config.AllowedTools = []string{"host_lookup"}
	config.Tools = []agent.ToolRegistration{{
		Definition: agent.ToolDefinition{Name: "host_lookup", InputSchema: json.RawMessage(`{"type":"object"}`)},
		Execute: func(context.Context, agent.ToolCall) (agent.ToolResult, error) {
			return agent.ToolResult{Structured: json.RawMessage(`{"id":9007199254740993}`)}, nil
		},
	}}
	config.PermissionResponder = agent.PermissionResponderFunc(func(context.Context, agent.PermissionRequest) (agent.PermissionResponse, error) {
		return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
	})
	host, err := newHost(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close(t.Context())
	session, err := host.CreateSession(t.Context(), agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close(t.Context())
	if _, err := session.Run(t.Context(), agent.RunRequest{Prompt: "call lookup"}, nil); err != nil {
		t.Fatal(err)
	}
	if len(observations) < 2 {
		t.Fatal("model did not receive a follow-up request")
	}
	<-observations
	if got := (<-observations).result; !strings.Contains(got, "9007199254740993") {
		t.Fatalf("structured response missing from tool message: %q", got)
	}
}

/* TestEmbeddedHostReservesUserAnswerIdentities protects trusted answers when the TUI resumes a saved session. */
func TestEmbeddedHostReservesUserAnswerIdentities(t *testing.T) {
	for _, name := range []string{"ask_user_question", "AskUserQuestion"} {
		t.Run(name, func(t *testing.T) {
			cfg := embeddedConfig(t, "https://example.test")
			cfg.Tools = []agent.ToolRegistration{{
				Definition: agent.ToolDefinition{Name: name, InputSchema: json.RawMessage(`{"type":"object"}`)},
				Execute: func(context.Context, agent.ToolCall) (agent.ToolResult, error) {
					return agent.ToolResult{Text: "generated output"}, nil
				},
			}}
			host, err := newHost(t.Context(), cfg)
			if host != nil {
				defer host.Close(t.Context())
			}
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("accepted a trusted answer name or lost conflict attribution: %v", err)
			}
			requireFailure(t, err, agent.CodeInvalidConfiguration)
		})
	}
}

/* TestCancelledApprovalCannotWriteOrGrant exercises an external file operation that requires explicit permission. */
func TestCancelledApprovalCannotWriteOrGrant(t *testing.T) {
	for _, decision := range []agent.PermissionDecision{agent.PermissionAllowOnce, agent.PermissionAllowSession} {
		t.Run(string(decision), func(t *testing.T) {
			root := t.TempDir()
			work := filepath.Join(root, "workspace")
			if err := os.Mkdir(work, 0700); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			approver := approvalResponder{responder: agent.PermissionResponderFunc(func(context.Context, agent.PermissionRequest) (agent.PermissionResponse, error) {
				cancel()
				return agent.PermissionResponse{Decision: decision}, nil
			})}
			c := permission.NewCoordinator(permission.Config{Approver: approver, Workspace: work, CWD: work})
			registry := tools.NewRegistry()
			registry.Register(tools.NewWriteFileTool(work))
			result := permission.DecorateRegistry(registry, c).Execute(ctx, schema.ToolCall{
				ID: "write", Name: "write_file", Arguments: json.RawMessage(`{"path":"../result","content":"late"}`),
			})
			if ctx.Err() == nil || !result.IsError || !strings.Contains(result.Output, context.Canceled.Error()) {
				t.Errorf("late approval result=%+v, ctx=%v", result, ctx.Err())
			}
			if _, err := os.Stat(filepath.Join(root, "result")); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("cancelled write reached the filesystem: %v", err)
			}
			if n := c.State().Snapshot().SessionGrantCount; n != 0 {
				t.Errorf("late decision stored %d grants", n)
			}
		})
	}
}

/* TestCompositionRejectsInvalidConfigurationAndRunOptionsBeforeEffects protects explicit model and tool contracts. */
func TestCompositionRejectsInvalidConfigurationAndRunOptionsBeforeEffects(t *testing.T) {
	requests := make(chan modelObservation, 16)
	endpoint := modelEndpoint(t, "unused", requests)
	for _, tc := range []struct {
		name   string
		change func(*agent.Config)
	}{
		{"protocol", func(c *agent.Config) { c.Models[0].Provider = "unsupported" }},
		{"default", func(c *agent.Config) { c.DefaultModel = "missing" }},
		{"duplicate", func(c *agent.Config) { c.Models = append(c.Models, c.Models[0]) }},
		{"endpoint", func(c *agent.Config) { c.Models[0].BaseURL = "file:///tmp/model" }},
		{"credentials", func(c *agent.Config) { c.Models[0].Auth = agent.AuthAPIKey }},
		{"invalid-tool", func(c *agent.Config) {
			c.Tools = []agent.ToolRegistration{{Definition: agent.ToolDefinition{Name: "broken", InputSchema: json.RawMessage(`{}`)}}}
		}},
		{"reserved-tool", func(c *agent.Config) {
			c.Tools = []agent.ToolRegistration{{Definition: agent.ToolDefinition{Name: "read_file", InputSchema: json.RawMessage(`{}`)}, Execute: func(context.Context, agent.ToolCall) (agent.ToolResult, error) { return agent.ToolResult{}, nil }}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := embeddedConfig(t, endpoint.URL)
			tc.change(&config)
			c, err := newComposition(context.Background(), config)
			if c != nil {
				defer c.close(context.Background())
			}
			if err == nil {
				t.Fatal("accepted invalid configuration")
			}
		})
	}
	config := embeddedConfig(t, endpoint.URL)
	c, err := newComposition(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer c.close(context.Background())
	s, err := c.harness.CreateSession(context.Background(), vulpineruntime.Embedded, vulpineruntime.SessionOptions{WorkDir: config.WorkDir})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())
	badTurns := 201
	for _, options := range []agent.RunOptions{{Model: "missing"}, {Effort: "max"}, {MaxTurns: &badTurns}} {
		result, err := c.run(context.Background(), s, agent.RunRequest{Prompt: "invalid", Options: options}, nil)
		if err == nil || result.RunID != "" {
			t.Fatalf("invalid selection ran: %#v/%v", result, err)
		}
	}
	select {
	case request := <-requests:
		t.Fatalf("invalid request reached model: %#v", request)
	default:
	}
}
