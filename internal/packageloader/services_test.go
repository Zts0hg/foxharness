package packageloader

import (
	"context"
	"testing"

	"github.com/Zts0hg/vulpine/agent"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
)

/* serviceFixture counts ownership effects independently of borrowed handles. */
type serviceFixture struct {
	closed, reconnected, borrowed int
	parent                        *serviceFixture
}

/* Capabilities exposes a stable test MCP capability. */
func (*serviceFixture) Capabilities() []vulpineruntime.ExternalCapability {
	return []vulpineruntime.ExternalCapability{{Name: "mcp_fixture", ReadOnly: true}}
}

/* Reconnect counts calls that must remain owner-only. */
func (s *serviceFixture) Reconnect(context.Context, string) error { s.reconnected++; return nil }

/* Close counts releases of this exact handle. */
func (s *serviceFixture) Close(context.Context) error { s.closed++; return nil }

/* Borrow creates a non-owning handle without closing its parent. */
func (s *serviceFixture) Borrow() vulpineruntime.SessionServices {
	s.borrowed++
	return &serviceFixture{parent: s}
}

/* TestCompositeServicesBorrowWithoutTransferringOwnership covers T016-S01/S02. */
func TestCompositeServicesBorrowWithoutTransferringOwnership(t *testing.T) {
	manager, _, _ := loaderFixture(t)
	source := packageFixture(t, "fixture", "worker")
	installFixture(t, manager, agent.ScopeProject, source)
	owner, err := Load(context.Background(), manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	mcp := &serviceFixture{}
	hostTool := hostToolFixture("host_fixture", func(context.Context, agent.ToolCall) (agent.ToolResult, error) { return agent.ToolResult{}, nil })
	hostTool.ReadOnly = true
	services, err := owner.NewServices(mcp, []agent.ToolRegistration{hostTool})
	if err != nil {
		t.Fatal(err)
	}
	if got := services.Capabilities(); len(got) != 3 || got[0].Name != "mcp_fixture" || got[1].Name != "fxp_fixture__echo" || got[1].ReadOnly || got[2].Name != "host_fixture" || !got[2].ReadOnly {
		t.Fatalf("combined capabilities=%+v", got)
	}
	borrowed := services.Borrow()
	if len(borrowed.Capabilities()) != 3 || mcp.borrowed != 1 {
		t.Fatal("missing borrowed view")
	}
	if err := borrowed.Reconnect(context.Background(), "fixture"); err == nil || mcp.reconnected != 0 {
		t.Fatal("borrower reconnected owner")
	}
	if err := services.Close(context.Background()); err == nil || mcp.closed != 0 {
		t.Fatal("parent closed active child")
	}
	if err := owner.Close(); err == nil {
		t.Fatal("host closed active service references")
	}
	if err := borrowed.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	borrowed.Close(context.Background())
	if mcp.closed != 0 {
		t.Fatal("borrower closed parent MCP")
	}
	entry, _ := owner.Entry("fixture:run")
	select {
	case <-entry.Worker.Done():
		t.Fatal("borrower closed worker")
	default:
	}
	if err := services.Reconnect(context.Background(), "fixture"); err != nil || mcp.reconnected != 1 {
		t.Fatal("owner reconnect failed")
	}
	if err := services.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	services.Close(context.Background())
	if mcp.closed != 1 {
		t.Fatalf("parent close count=%d", mcp.closed)
	}
	select {
	case <-entry.Worker.Done():
		t.Fatal("session closed host worker")
	default:
	}
	if err := owner.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-entry.Worker.Done():
	default:
		t.Fatal("host worker survived owner close")
	}
	if _, err := owner.NewServices(nil, nil); err == nil {
		t.Fatal("closed host accepted session")
	}
}
