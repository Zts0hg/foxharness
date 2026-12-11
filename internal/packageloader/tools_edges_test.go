package packageloader

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/schema"
	"github.com/Zts0hg/foxharness/internal/toolprotocol"
	"github.com/Zts0hg/foxharness/internal/tools"
)

/* TestWorkerFailureLeavesOtherCapabilitiesUsable covers T017-S03 with actual process exit. */
func TestWorkerFailureLeavesOtherCapabilitiesUsable(t *testing.T) {
	manager, _, _ := loaderFixture(t)
	installFixture(t, manager, agent.ScopeProject, packageFixture(t, "fixture", "worker"))
	installFixture(t, manager, agent.ScopeProject, packageFixture(t, "other", "worker"))
	owner, err := Load(context.Background(), manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	services, err := owner.NewServices(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer services.Close(context.Background())
	registry := tools.NewRegistry()
	registry.Register(tools.NewReadFileTool(t.TempDir()))
	if err := Mount(registry, services); err != nil {
		t.Fatal(err)
	}
	ctx := toolprotocol.WithRun(context.Background(), "session", "run")
	exited := registry.Execute(ctx, schema.ToolCall{ID: "fixture-exit", Name: "fxp_fixture__echo", Arguments: json.RawMessage(`{}`)})
	if !exited.IsError {
		t.Fatal("fixture did not exit")
	}
	failed := registry.Execute(ctx, schema.ToolCall{ID: "next", Name: "fxp_fixture__echo", Arguments: json.RawMessage(`{}`)})
	if !failed.IsError {
		t.Fatal("failed worker restarted")
	}
	healthy := registry.Execute(ctx, schema.ToolCall{ID: "healthy", Name: "fxp_other__echo", Arguments: json.RawMessage(`{}`)})
	if healthy.IsError || healthy.Output != "healthy" {
		t.Fatalf("other worker lost: %+v", healthy)
	}
	catalog := owner.Catalog()
	if catalog.Packages[0].Status != agent.PackageUnavailable || catalog.Packages[0].Failure == nil || catalog.Packages[1].Status != agent.PackageEnabled {
		t.Fatalf("failure attribution=%+v", catalog)
	}
	if len(registryexecNames(registry)) != 3 {
		t.Fatal("worker failure removed ordinary capabilities")
	}
}

/* registryexecNames returns the actual advertised identities for failure assertions. */
func registryexecNames(registry tools.Registry) []string {
	var names []string
	for _, definition := range registry.GetAvailableTools() {
		names = append(names, definition.Name)
	}
	return names
}

/* TestHostToolValidationCancellationAndExactContent covers conservative bounded adapter edges. */
func TestHostToolValidationCancellationAndExactContent(t *testing.T) {
	manager, _, _ := loaderFixture(t)
	owner, err := Load(context.Background(), manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	for _, registration := range []agent.ToolRegistration{{Definition: agent.ToolDefinition{Name: "bad name"}}, {Definition: agent.ToolDefinition{Name: "no-handler", InputSchema: json.RawMessage(`{}`)}}, hostToolFixture("invalid-schema", func(context.Context, agent.ToolCall) (agent.ToolResult, error) { return agent.ToolResult{}, nil })} {
		if registration.Definition.Name == "invalid-schema" {
			registration.Definition.InputSchema = json.RawMessage(`{"type":7}`)
		}
		if services, err := owner.NewServices(nil, []agent.ToolRegistration{registration}); err == nil {
			services.Close(context.Background())
			t.Fatal("invalid registration accepted")
		}
	}
	calls := 0
	registration := hostToolFixture("exact", func(context.Context, agent.ToolCall) (agent.ToolResult, error) {
		calls++
		return agent.ToolResult{Text: "  exact\n"}, nil
	})
	services, err := owner.NewServices(nil, []agent.ToolRegistration{registration})
	if err != nil {
		t.Fatal(err)
	}
	defer services.Close(context.Background())
	registry := tools.NewRegistry()
	if err := Mount(registry, services); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result := registry.Execute(ctx, schema.ToolCall{ID: "cancelled", Name: "exact", Arguments: json.RawMessage(`{}`)})
	if !result.IsError || calls != 0 {
		t.Fatal("cancelled caller executed")
	}
	result = registry.Execute(context.Background(), schema.ToolCall{ID: "exact", Name: "exact", Arguments: json.RawMessage(`{}`)})
	if result.IsError || result.Output != "  exact\n" {
		t.Fatalf("text changed: %+v", result)
	}
}
