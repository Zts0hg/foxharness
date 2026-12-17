package mcpintegration

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/schema"
	"github.com/Zts0hg/vulpine/internal/tools"
)

type coreLibraryUnknownServices struct{}

/* Capabilities describes a service that the existing MCP adapter cannot mount. */
func (coreLibraryUnknownServices) Capabilities() []vulpineruntime.ExternalCapability {
	return []vulpineruntime.ExternalCapability{{Name: "unregistered_capability"}}
}

/* Reconnect satisfies the ordinary runtime service contract. */
func (coreLibraryUnknownServices) Reconnect(context.Context, string) error { return nil }

/* Close satisfies the ordinary runtime service contract without resources. */
func (coreLibraryUnknownServices) Close(context.Context) error { return nil }

type coreLibraryExistingTool struct{}

/* Name identifies the pre-existing registry entry. */
func (coreLibraryExistingTool) Name() string { return "baseline_existing" }

/* Definition returns the pre-existing model-visible contract. */
func (tool coreLibraryExistingTool) Definition() schema.ToolDefinition {
	return schema.ToolDefinition{
		Name: tool.Name(), Description: "Existing baseline tool",
		InputSchema: map[string]any{"type": "object"},
	}
}

/* Execute exposes the unchanged pre-existing behavior after a rejected mount. */
func (coreLibraryExistingTool) Execute(context.Context, json.RawMessage) (string, error) {
	return "existing tool remains usable", nil
}

/* TestCoreLibraryBaselineMountRejectsUnknownServicesWithoutRegistryChanges
 * freezes the old rejection branch before a narrow composite-provider bridge
 * is added. The existing registry remains both discoverable and executable. */
func TestCoreLibraryBaselineMountRejectsUnknownServicesWithoutRegistryChanges(t *testing.T) {
	registry := tools.NewRegistry()
	registry.Register(coreLibraryExistingTool{})
	before := registry.GetAvailableTools()
	err := Mount(registry, coreLibraryUnknownServices{})
	if err == nil || err.Error() != "unknown external tool service" {
		t.Fatalf("unsupported service mount error = %v, want the existing rejection", err)
	}
	if after := registry.GetAvailableTools(); !reflect.DeepEqual(after, before) {
		t.Fatalf("registry changed after rejection: before=%#v after=%#v", before, after)
	}
	result := registry.Execute(context.Background(), schema.ToolCall{
		ID: "baseline-call", Name: "baseline_existing", Arguments: json.RawMessage(`{}`),
	})
	if result.IsError || result.Output != "existing tool remains usable" {
		t.Fatalf("existing tool after rejected mount = %#v", result)
	}
}
