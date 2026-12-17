package architecturetest

import (
	"path/filepath"
	"testing"
)

/*
TestCoreLibraryDependencyRules permits the reviewed initial project edges and
rejects unrelated implementation dependencies. Later source additions must keep
these expectations and the dependency document synchronized.
*/
func TestCoreLibraryDependencyRules(t *testing.T) {
	allowed := map[string][]string{
		"agent":                   {},
		"extension":               {"agent"},
		"vulpine":                 {"agent", "internal/agenthost"},
		"internal/packageconfig":  {"agent"},
		"internal/packageinstall": {"agent", "internal/packageconfig", "internal/processtree"},
		"internal/extensionproc":  {"agent", "extension", "internal/processtree"},
		"internal/packageloader":  {"agent", "extension", "internal/packageconfig", "internal/extensionproc", "internal/slash", "internal/runtime", "internal/tools", "internal/toolprotocol", "internal/toolpolicy", "internal/schema"},
		"internal/scenarioexec":   {"agent", "extension", "internal/packageconfig", "internal/extensionproc", "internal/slash", "internal/schema"},
		"internal/packagecmd":     {"internal/app"},
		"internal/agenthost": {
			"agent", "internal/packageconfig", "internal/packageloader", "internal/scenarioexec",
			"internal/runtime", "internal/engine", "internal/session", "internal/provider",
			"internal/modelinvoke", "internal/tools", "internal/registryexec", "internal/toolruntime",
			"internal/permission", "internal/compaction", "internal/runtimecompaction",
			"internal/runtimejournal", "internal/childruntime", "internal/mcpintegration",
			"internal/schema", "internal/slash",
			"internal/effort", "internal/llmconfig", "internal/media", "internal/memory",
			"internal/toolresult", "internal/turnpolicy", "internal/todopolicy", "internal/slash/skilltool", "internal/subagent",
			"internal/toolpolicy",
		},
	}
	targets := []string{
		"agent", "extension", "vulpine", "internal/agenthost", "internal/packageconfig",
		"internal/packageinstall", "internal/extensionproc", "internal/packageloader",
		"internal/scenarioexec", "internal/packagecmd", "internal/runtime", "internal/engine",
		"internal/app", "internal/session", "internal/provider", "internal/modelinvoke",
		"internal/tools", "internal/registryexec", "internal/toolruntime", "internal/permission",
		"internal/compaction", "internal/runtimecompaction", "internal/runtimejournal",
		"internal/childruntime", "internal/mcpintegration", "internal/schema", "internal/slash",
		"internal/processtree", "internal/tui", "internal/cli", "internal/autodev", "cmd/vulpine",
		"internal/unreviewed",
	}
	for from, dependencies := range allowed {
		t.Run(from, func(t *testing.T) {
			for _, to := range targets {
				if from == to {
					continue
				}
				reason := violationReason(importEdge{From: from, To: to})
				if wantAllowed := oneOf(to, dependencies...); (reason == "") != wantAllowed {
					t.Errorf("%s -> %s: reason = %q, want allowed = %t", from, to, reason, wantAllowed)
				}
			}
		})
	}
}

/*
TestCoreLibraryBackEdgesRemainForbidden retains the established inner-package
ceilings and keeps presentation dependent on application-owned scenario ports.
*/
func TestCoreLibraryBackEdgesRemainForbidden(t *testing.T) {
	for _, from := range []string{"internal/runtime", "internal/engine", "internal/app", "internal/tui", "internal/cli", "internal/feishu", "internal/agentops"} {
		for _, to := range []string{
			"agent", "extension", "vulpine", "internal/agenthost", "internal/packageconfig",
			"internal/packageinstall", "internal/extensionproc", "internal/packageloader",
			"internal/scenarioexec", "internal/packagecmd",
		} {
			t.Run(from+"/"+to, func(t *testing.T) {
				if reason := violationReason(importEdge{From: from, To: to}); reason == "" {
					t.Fatalf("%s -> %s bypasses the established application/runtime boundary", from, to)
				}
			})
		}
	}
}

/*
TestCoreLibraryKeepsHistoricalLedgerEmpty prevents the completed migration's
historical allowance from being reused for new feature dependencies.
*/
func TestCoreLibraryKeepsHistoricalLedgerEmpty(t *testing.T) {
	ledger := readAllowlist(t, filepath.Join(moduleRoot(t), "internal", "architecturetest", "allowlist.json"))
	if len(ledger) != 0 {
		t.Fatalf("the completed historical migration ledger must remain empty: %v", ledger)
	}
}
