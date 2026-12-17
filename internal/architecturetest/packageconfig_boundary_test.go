package architecturetest

import "testing"

/*
TestPackageConfigDependencyBoundary permits only the public contract dependency.
*/
func TestPackageConfigDependencyBoundary(t *testing.T) {
	if reason := violationReason(importEdge{From: "internal/packageconfig", To: "agent"}); reason != "" {
		t.Fatalf("packageconfig -> agent rejected: %s", reason)
	}
	for _, target := range []string{"internal/runtime", "internal/app", "internal/mcpconfig", "internal/tools", "vulpine"} {
		if reason := violationReason(importEdge{From: "internal/packageconfig", To: target}); reason == "" {
			t.Fatalf("packageconfig -> %s must remain forbidden", target)
		}
	}
}
