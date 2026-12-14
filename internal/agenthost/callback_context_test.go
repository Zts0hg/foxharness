package agenthost

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
)

/* TestPublicOperationsIsolateCallbackState chains independent sessions through application-retained contexts. */
func TestPublicOperationsIsolateCallbackState(t *testing.T) {
	cfg := embeddedConfig(t, approvalIdentityEndpoint(t).URL)
	cfg.Models = append(cfg.Models, agent.ModelDefinition{ID: "probe", Provider: agent.ProviderOpenAI, Model: "probe", BaseURL: toolEndpoint(t, "probe", make(chan toolRequest, 8)).URL, Auth: agent.AuthNone})
	cfg.AllowedTools = []string{"probe", "host_echo", "delegate_task"}
	cfg.PermissionResponder = agent.PermissionResponderFunc(func(context.Context, agent.PermissionRequest) (agent.PermissionResponse, error) {
		return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
	})
	var toolContext, forkContext context.Context
	var echoes []agent.ToolCall
	cfg.Tools = []agent.ToolRegistration{
		{Definition: agent.ToolDefinition{Name: "probe", InputSchema: json.RawMessage(`{"type":"object"}`)}, Execute: func(ctx context.Context, call agent.ToolCall) (agent.ToolResult, error) {
			toolContext = context.WithoutCancel(ctx)
			return agent.ToolResult{Text: "ok"}, nil
		}},
		{Definition: agent.ToolDefinition{Name: "host_echo", InputSchema: json.RawMessage(`{"type":"object"}`)}, Execute: func(ctx context.Context, call agent.ToolCall) (agent.ToolResult, error) {
			echoes = append(echoes, call)
			return agent.ToolResult{Text: "ok"}, nil
		}},
	}
	installSkillFixture(t, cfg, "---\ncontext: fork\nagent: general-purpose\n---\nCall host_echo")
	h, err := newHost(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(t.Context())
	newSession := func() agent.Session {
		t.Helper()
		s, err := h.CreateSession(t.Context(), agent.SessionOptions{})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	_, err = newSession().Run(t.Context(), agent.RunRequest{Prompt: "probe", Options: agent.RunOptions{Model: "probe", AllowedTools: []string{"probe"}}}, nil)
	if err != nil || toolContext == nil {
		t.Fatalf("no tool callback: %v", err)
	}

	// A new public fork must use its own tool selection, even after a restricted tool callback.
	events := 0
	result, err := newSession().InvokeScenario(toolContext, agent.ScenarioRequest{
		EntryID: "guide:explain", Arguments: json.RawMessage(`[]`), Options: agent.RunOptions{AllowedTools: []string{"host_echo"}},
	}, agent.ObserverFunc(func(ctx context.Context, event agent.Event) {
		events++
		if event.Kind == agent.EventRunStarted {
			forkContext = context.WithoutCancel(ctx)
		}
	}))
	if err != nil || forkContext == nil || len(result.Runs) != 1 {
		t.Fatalf("missing fork: %+v error=%v", result, err)
	}
	if len(echoes) != 1 || echoes[0].InvocationID != result.InvocationID {
		t.Errorf("fork lost its selected tool: %+v", echoes)
	}

	// Ordinary delegation must never emit child events to the completed fork's observer.
	completed := events
	echoes = nil
	_, err = newSession().Run(forkContext, agent.RunRequest{Prompt: "delegate", Options: agent.RunOptions{AllowedTools: []string{"delegate_task", "host_echo"}}}, nil)
	if err != nil || len(echoes) != 1 || echoes[0].InvocationID != "" {
		t.Fatalf("independent delegation: %+v error=%v", echoes, err)
	}
	if events != completed {
		t.Errorf("completed fork received %d events from another session", events-completed)
	}
}
