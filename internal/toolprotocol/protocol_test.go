package toolprotocol

import (
	"context"
	"testing"
)

func TestCapabilitiesPreserveExplicitEmptySnapshot(t *testing.T) {
	ctx := WithCapabilities(context.Background(), []string{})
	if !HasCapabilities(ctx) {
		t.Fatal("expected explicit capability snapshot")
	}
	got := CapabilitiesFromContext(ctx)
	if got == nil || len(got) != 0 {
		t.Fatalf("capabilities = %#v, want explicit empty deny-all slice", got)
	}
}

/* TestWithoutToolState masks stale callback metadata without changing the parent snapshot. */
func TestWithoutToolState(t *testing.T) {
	parent := WithToolCall(WithRun(WithCapabilities(t.Context(), []string{}), "session", "run"), "call")
	ctx := WithoutToolState(parent)
	if _, ok := FromContext(ctx); ok || HasCapabilities(ctx) || CapabilitiesFromContext(ctx) != nil {
		t.Fatal("independent operation retained tool metadata")
	}
	if inv, ok := FromContext(parent); !ok || inv.ToolCallID != "call" || !HasCapabilities(parent) {
		t.Fatal("original operation lost tool metadata")
	}
}
