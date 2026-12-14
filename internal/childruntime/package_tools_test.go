package childruntime

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/packageloader"
	"github.com/Zts0hg/foxharness/internal/permission"
	"github.com/Zts0hg/foxharness/internal/provider"
	"github.com/Zts0hg/foxharness/internal/schema"
	"github.com/Zts0hg/foxharness/internal/subagent"
)

/* packageToolModel observes one child tool request and its correlated outcome. */
type packageToolModel struct{ advertised, failed bool }

/* Generate requests only the advertised test tool and observes its exact call result. */
func (m *packageToolModel) Generate(_ context.Context, messages []schema.Message, definitions []schema.ToolDefinition) (*provider.GenerateResponse, error) {
	for _, message := range messages {
		if message.ToolCallID == "package-child-call" {
			m.failed = message.IsError || strings.Contains(message.Content, "Tool execution denied by permission policy")
			return &provider.GenerateResponse{Message: &schema.Message{Role: schema.RoleAssistant, Content: "child complete"}}, nil
		}
	}
	for _, definition := range definitions {
		if definition.Name == "host_fixture" {
			m.advertised = true
			return &provider.GenerateResponse{Message: &schema.Message{Role: schema.RoleAssistant, ToolCalls: []schema.ToolCall{{ID: "package-child-call", Name: "host_fixture", Arguments: json.RawMessage(`{}`)}}}}, nil
		}
	}
	return &provider.GenerateResponse{Message: &schema.Message{Role: schema.RoleAssistant, Content: "no fixture capability"}}, nil
}

/* TestChildPackageToolsRespectPermissionsAndReadOnlyCeilings covers T017-S01/S02. */
func TestChildPackageToolsRespectPermissionsAndReadOnlyCeilings(t *testing.T) {
	for _, mode := range []string{"allowed", "readonly", "trusted-readonly", "denied", "empty"} {
		t.Run(mode, func(t *testing.T) {
			home, work := t.TempDir(), t.TempDir()
			stores, err := packageconfig.OpenStores(home, work)
			if err != nil {
				t.Fatal(err)
			}
			defer stores.Close()
			owner, err := packageloader.Load(context.Background(), stores, packageloader.Config{})
			if err != nil {
				t.Fatal(err)
			}
			defer owner.Close()
			var calls atomic.Int32
			var observed agent.ToolCall
			registration := agent.ToolRegistration{Definition: agent.ToolDefinition{Name: "host_fixture", InputSchema: json.RawMessage(`{"type":"object"}`)}, ReadOnly: mode == "trusted-readonly", Execute: func(_ context.Context, call agent.ToolCall) (agent.ToolResult, error) {
				calls.Add(1)
				observed = call
				return agent.ToolResult{Text: "child tool"}, nil
			}}
			services, err := owner.NewServices(nil, []agent.ToolRegistration{registration})
			if err != nil {
				t.Fatal(err)
			}
			defer services.Close(context.Background())
			model := &packageToolModel{}
			config := Config{Provider: model, HomeDir: home, WorkDir: work, ParentProfile: CLIExec, Services: services}
			if mode == "denied" {
				config.ParentProfile = TUIInteractive
				config.Permission = permission.NewCoordinator(permission.Config{State: permission.NewState(permission.ModeAsk, false)})
			}
			request := subagent.Request{ParentSessionID: "parent", ParentRunID: "run", Task: "fixture", Depth: 1, ReadOnly: mode == "readonly" || mode == "trusted-readonly"}
			if mode == "empty" {
				request.AllowedTools = []string{}
			}
			outcome, err := New(config).Run(context.Background(), request)
			if err != nil {
				t.Fatal(err)
			}
			expected := mode == "allowed" || mode == "trusted-readonly"
			if (calls.Load() == 1) != expected {
				t.Fatalf("mode=%s advertised=%v calls=%d result=%+v", mode, model.advertised, calls.Load(), outcome)
			}
			if expected && (observed.SessionID == "parent" || observed.SessionID != outcome.SessionID || observed.RunID != outcome.RunID || observed.CallID != "package-child-call" || observed.InvocationID != "") {
				t.Fatalf("child correlation=%+v result=%+v", observed, outcome)
			}
			if mode == "denied" && (!model.advertised || !model.failed) {
				t.Fatal("permission denial not observed")
			}
			if (mode == "readonly" || mode == "empty") && model.advertised {
				t.Fatal("restricted tool advertised")
			}
		})
	}
}
