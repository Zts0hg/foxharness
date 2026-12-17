package mcpintegration

import (
	"context"
	"errors"
	"testing"

	"github.com/Zts0hg/vulpine/internal/mcpconfig"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/schema"
	"github.com/Zts0hg/vulpine/internal/tools"
)

/* composedServiceFixture supplies the narrow provider independently of loader internals. */
type composedServiceFixture struct {
	vulpineruntime.SessionServices
	handle  vulpineruntime.SessionServices
	failure error
}

/* MCPServices exposes the true handle or its ownership failure. */
func (s composedServiceFixture) MCPServices() (vulpineruntime.SessionServices, error) {
	return s.handle, s.failure
}

/* TestMountUnwrapsCompositeOwnerAndBorrower preserves existing concrete mounting. */
func TestMountUnwrapsCompositeOwnerAndBorrower(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	hostConfig(t, work, "fixture")
	client := &fakeClient{}
	host, err := New(context.Background(), home, work, func(_ context.Context, server mcpconfig.Server) (Client, error) {
		if server.Name == "bad" {
			return nil, errors.New("fixture disabled")
		}
		return client, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close(context.Background())
	for _, handle := range []vulpineruntime.SessionServices{host, host.Borrow(), nil} {
		registry := tools.NewRegistry()
		if err := Mount(registry, composedServiceFixture{handle: handle}); err != nil {
			t.Fatal(err)
		}
		if handle != nil {
			result := registry.Execute(context.Background(), schema.ToolCall{ID: "call", Name: ToolName("browser", "click")})
			if result.IsError {
				t.Fatal(result.Output)
			}
		}
	}
	marker := errors.New("closed composite")
	if err := Mount(tools.NewRegistry(), composedServiceFixture{failure: marker}); !errors.Is(err, marker) {
		t.Fatalf("lost provider error: %v", err)
	}
	if client.calls.Load() != 2 || client.closed.Load() != 0 {
		t.Fatal("composite changed connection ownership")
	}
}
