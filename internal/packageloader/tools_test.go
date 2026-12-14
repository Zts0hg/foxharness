package packageloader

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/registryexec"
	"github.com/Zts0hg/foxharness/internal/schema"
	"github.com/Zts0hg/foxharness/internal/toolpolicy"
	"github.com/Zts0hg/foxharness/internal/toolprotocol"
	"github.com/Zts0hg/foxharness/internal/tools"
)

/* hostToolFixture supplies a valid explicit host policy registration. */
func hostToolFixture(name string, handler agent.ToolFunc) agent.ToolRegistration {
	return agent.ToolRegistration{Definition: agent.ToolDefinition{Name: name, InputSchema: json.RawMessage(`{"type":"object"}`)}, Execute: handler}
}

/* TestPackageToolsUseOneAdvertisedExecutionSelection covers T017-S01/S02. */
func TestPackageToolsUseOneAdvertisedExecutionSelection(t *testing.T) {
	manager, _, _ := loaderFixture(t)
	source := packageFixture(t, "fixture", "worker")
	installFixture(t, manager, agent.ScopeProject, source)
	owner, err := Load(context.Background(), manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	var observed agent.ToolCall
	hostTool := hostToolFixture("host_echo", func(_ context.Context, call agent.ToolCall) (agent.ToolResult, error) {
		observed = call
		return agent.ToolResult{Text: "partial", Structured: json.RawMessage(`{"kept":true}`)}, errors.New("fixture failure")
	})
	hostTool.ReadOnly = true
	hostTool.ParallelSafe = true
	services, err := owner.NewServices(nil, []agent.ToolRegistration{hostTool})
	if err != nil {
		t.Fatal(err)
	}
	defer services.Close(context.Background())
	registry := tools.NewRegistry()
	if err := Mount(registry, services); err != nil {
		t.Fatal(err)
	}
	if registry.IsParallelSafe("fxp_fixture__echo") || !registry.IsParallelSafe("host_echo") {
		t.Fatal("parallel policy changed")
	}
	permissionRegistry := registry.(tools.PermissionRegistry)
	packageAssessment, found, err := permissionRegistry.AssessPermission("fxp_fixture__echo", toolpolicy.Context{}, json.RawMessage(`{}`))
	if err != nil || !found || packageAssessment.ReadOnly || packageAssessment.Behavior != toolpolicy.BehaviorHumanOnly {
		t.Fatalf("package trust=%+v %v", packageAssessment, err)
	}
	hostAssessment, _, err := permissionRegistry.AssessPermission("host_echo", toolpolicy.Context{}, json.RawMessage(`{}`))
	if err != nil || !hostAssessment.ReadOnly || hostAssessment.Scope != toolpolicy.ScopeExternal ||
		hostAssessment.Behavior != toolpolicy.BehaviorHumanOnly || hostAssessment.RiskHint != toolpolicy.RiskHigh ||
		!strings.Contains(hostAssessment.Reason, "authorization") {
		t.Fatalf("host classification=%+v %v", hostAssessment, err)
	}
	ctx := WithInvocation(toolprotocol.WithRun(context.Background(), "session", "run"), "scenario")
	capabilities := registryexec.Capabilities(registry, []string{"fxp_fixture__echo", "host_echo"}, nil)
	if len(capabilities) != 2 {
		t.Fatalf("capabilities=%v", capabilities)
	}
	for _, capability := range capabilities {
		result := capability.Execute(ctx, schema.ToolCall{ID: "call", Name: capability.Definition.Name, Arguments: json.RawMessage(`{"fixture":true}`)})
		if capability.Definition.Name == "fxp_fixture__echo" {
			if result.IsError || result.ModelContent != "call" || string(result.StructuredContent) != `{"fixture":true}` {
				t.Fatalf("worker result=%+v", result)
			}
		} else {
			if !result.IsError || !strings.Contains(result.ModelContent, "partial") || !strings.Contains(result.ModelContent, "fixture failure") || string(result.StructuredContent) != `{"kept":true}` {
				t.Fatalf("partial result lost: %+v", result)
			}
		}
	}
	if observed.SessionID != "session" || observed.RunID != "run" || observed.CallID != "call" || observed.InvocationID != "scenario" || observed.Name != "host_echo" {
		t.Fatalf("lineage=%+v", observed)
	}
	if got := registryexec.Capabilities(registry, []string{}, nil); len(got) != 0 {
		t.Fatal("empty ceiling exposed tools")
	}
	invalid := registry.Execute(ctx, schema.ToolCall{ID: "invalid", Name: "fxp_fixture__echo", Arguments: json.RawMessage(`[]`)})
	if !invalid.IsError {
		t.Fatal("invalid arguments reached worker")
	}
	for _, name := range []string{"fxp_fixture__echo", "host_echo"} {
		for _, input := range []string{`{"correlation":true,"correlation":null}`, `{"items":[{"id":1,"\u0069d":null}]}`} {
			result := registry.Execute(ctx, schema.ToolCall{ID: "ambiguous", Name: name, Arguments: json.RawMessage(input)})
			if !result.IsError || !strings.Contains(result.Output, "duplicate") || observed.CallID != "call" {
				t.Errorf("%s accepted ambiguous input %s: %+v", name, input, result)
			}
		}
	}
	denied := registry.Execute(toolprotocol.WithCapabilities(ctx, []string{}), schema.ToolCall{ID: "denied", Name: "host_echo", Arguments: json.RawMessage(`{}`)})
	if !denied.IsError || observed.CallID != "call" {
		t.Fatal("frozen empty ceiling reached host tool")
	}
}

/* TestBoundMountUsesOwningRunIdentity rejects stale ambient parent correlation. */
func TestBoundMountUsesOwningRunIdentity(t *testing.T) {
	manager, _, _ := loaderFixture(t)
	owner, err := Load(context.Background(), manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	var observed agent.ToolCall
	registration := hostToolFixture("bound", func(_ context.Context, call agent.ToolCall) (agent.ToolResult, error) {
		observed = call
		return agent.ToolResult{}, nil
	})
	services, err := owner.NewServices(nil, []agent.ToolRegistration{registration})
	if err != nil {
		t.Fatal(err)
	}
	defer services.Close(context.Background())
	registry := tools.NewRegistry()
	if err := MountForRun(registry, services, "child-session", "child-run"); err != nil {
		t.Fatal(err)
	}
	ctx := WithInvocation(toolprotocol.WithRun(context.Background(), "parent", "parent-run"), "scenario")
	result := registry.Execute(ctx, schema.ToolCall{ID: "call", Name: "bound", Arguments: json.RawMessage(`{}`)})
	if result.IsError || observed.SessionID != "child-session" || observed.RunID != "child-run" || observed.InvocationID != "scenario" || observed.CallID != "call" {
		t.Fatalf("bound correlation=%+v result=%+v", observed, result)
	}
}

/* aliasFixture exercises collision detection against effective legacy aliases. */
type aliasFixture struct{}

/* Name returns its canonical registry identity. */
func (aliasFixture) Name() string { return "existing" }

/* Aliases reserves the package's actual execution name. */
func (aliasFixture) Aliases() []string { return []string{"fxp_fixture__echo"} }

/* Definition supplies a regular existing tool declaration. */
func (aliasFixture) Definition() schema.ToolDefinition {
	return schema.ToolDefinition{Name: "existing", InputSchema: map[string]any{"type": "object"}}
}

/* Execute proves the preexisting registration was not replaced. */
func (aliasFixture) Execute(context.Context, json.RawMessage) (string, error) { return "existing", nil }

/* TestMountRejectsAllCollisionsBeforeRegistryMutation covers canonical and alias identities. */
func TestMountRejectsAllCollisionsBeforeRegistryMutation(t *testing.T) {
	manager, _, _ := loaderFixture(t)
	source := packageFixture(t, "fixture", "worker")
	installFixture(t, manager, agent.ScopeProject, source)
	owner, err := Load(context.Background(), manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	services, err := owner.NewServices(nil, []agent.ToolRegistration{hostToolFixture("host_echo", func(context.Context, agent.ToolCall) (agent.ToolResult, error) { return agent.ToolResult{}, nil })})
	if err != nil {
		t.Fatal(err)
	}
	defer services.Close(context.Background())
	registry := tools.NewRegistry()
	registry.Register(aliasFixture{})
	if err := Mount(registry, services); err == nil {
		t.Fatal("alias collision replaced legacy tool")
	}
	if len(registry.GetAvailableTools()) != 2 || registry.Execute(context.Background(), schema.ToolCall{ID: "call", Name: "fxp_fixture__echo"}).Output != "existing" {
		t.Fatal("partial mounting changed registry")
	}
}

/* TestToolCallsKeepServiceAndGenerationOwnership covers close ordering during execution. */
func TestToolCallsKeepServiceAndGenerationOwnership(t *testing.T) {
	manager, _, _ := loaderFixture(t)
	source := packageFixture(t, "fixture", "worker")
	installed := installFixture(t, manager, agent.ScopeProject, source)
	owner, err := Load(context.Background(), manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	started, release := make(chan struct{}), make(chan struct{})
	registration := hostToolFixture("host_wait", func(ctx context.Context, _ agent.ToolCall) (agent.ToolResult, error) {
		close(started)
		select {
		case <-release:
			return agent.ToolResult{Text: "complete"}, nil
		case <-ctx.Done():
			return agent.ToolResult{}, ctx.Err()
		}
	})
	services, err := owner.NewServices(nil, []agent.ToolRegistration{registration})
	if err != nil {
		t.Fatal(err)
	}
	defer services.Close(context.Background())
	child := services.Borrow()
	registry := tools.NewRegistry()
	if err := Mount(registry, child); err != nil {
		t.Fatal(err)
	}
	done := make(chan schema.ToolResult, 1)
	go func() {
		done <- registry.Execute(toolprotocol.WithRun(context.Background(), "session", "run"), schema.ToolCall{ID: "call", Name: "host_wait", Arguments: json.RawMessage(`{}`)})
	}()
	<-started
	if err := child.Close(context.Background()); err == nil {
		t.Fatal("active tool lost service reference")
	}
	removed, err := manager.Remove(context.Background(), agent.ScopeProject, "fixture")
	if err != nil || !removed.CleanupPending {
		t.Fatalf("active generation removed: %+v %v", removed, err)
	}
	if err := owner.Close(); err == nil {
		t.Fatal("active worker owner closed")
	}
	close(release)
	if result := <-done; result.IsError {
		t.Fatal(result.Output)
	}
	if err := child.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := services.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := owner.Close(); err != nil {
		t.Fatal(err)
	}
	if busy, err := manager.Cleanup(context.Background(), agent.ScopeProject, installed.Record); err != nil || busy {
		t.Fatalf("released generation remains busy=%v %v", busy, err)
	}
}
