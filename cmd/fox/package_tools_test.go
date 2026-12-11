package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/packageloader"
	"github.com/Zts0hg/foxharness/internal/permission"
	"github.com/Zts0hg/foxharness/internal/registryexec"
	"github.com/Zts0hg/foxharness/internal/schema"
	"github.com/Zts0hg/foxharness/internal/toolprotocol"
	"github.com/Zts0hg/foxharness/internal/tools"
)

/* TestFoxMountsExternalToolsBeforePermissionsAndSelection covers the shared CLI/TUI composition seam. */
func TestFoxMountsExternalToolsBeforePermissionsAndSelection(t *testing.T) {
	stores, err := packageconfig.OpenStores(t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer stores.Close()
	owner, err := packageloader.Load(context.Background(), stores, packageloader.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	calls := 0
	registration := agent.ToolRegistration{Definition: agent.ToolDefinition{Name: "host_fixture", InputSchema: json.RawMessage(`{"type":"object"}`)}, Execute: func(context.Context, agent.ToolCall) (agent.ToolResult, error) {
		calls++
		return agent.ToolResult{Text: "called"}, nil
	}}
	services, err := owner.NewServices(nil, []agent.ToolRegistration{registration})
	if err != nil {
		t.Fatal(err)
	}
	defer services.Close(context.Background())
	registry := tools.NewRegistry()
	registry.Register(tools.NewReadFileTool(t.TempDir()))
	if err := mountExternalTools(registry, services); err != nil {
		t.Fatal(err)
	}
	coordinator := permission.NewCoordinator(permission.Config{State: permission.NewState(permission.ModeAsk, false)})
	decorated := permission.DecorateRegistry(registry, coordinator)
	capabilities := registryexec.Capabilities(decorated, []string{"host_fixture"}, nil)
	if len(capabilities) != 1 || capabilities[0].Definition.Name != "host_fixture" {
		t.Fatal("advertisement differs from selected execution")
	}
	result := capabilities[0].Execute(toolprotocol.WithRun(context.Background(), "session", "run"), schema.ToolCall{ID: "call", Name: "host_fixture", Arguments: json.RawMessage(`{}`)})
	if !result.IsError || calls != 0 {
		t.Fatal("tool bypassed permission decorator")
	}
	if len(registryexec.Capabilities(decorated, []string{}, nil)) != 0 {
		t.Fatal("empty allowed set widened")
	}
}
