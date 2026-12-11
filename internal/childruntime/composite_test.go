package childruntime

import (
	"context"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/internal/mcpintegration"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/packageloader"
	"github.com/Zts0hg/foxharness/internal/subagent"
	"github.com/Zts0hg/foxharness/internal/testsupport/mcpfixture"
)

/* TestChildCompositeServicesPreserveMCPAndCeilings covers T016-S01/S03/S04. */
func TestChildCompositeServicesPreserveMCPAndCeilings(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	fixture := mcpfixture.Start(t, work)
	mcp, err := mcpintegration.New(context.Background(), home, work, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer mcp.Close(context.Background())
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
	services, err := owner.NewServices(mcp, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer services.Close(context.Background())
	model := &mcpfixture.Model{}
	runner := New(Config{Provider: model, HomeDir: home, WorkDir: work, ParentProfile: CLIExec, Services: services})
	for range 2 {
		if _, err := runner.Run(context.Background(), subagent.Request{ParentSessionID: "parent", ParentRunID: "run", DelegationID: "call", Task: "capture", Depth: 1}); err != nil {
			t.Fatal(err)
		}
	}
	images, _ := model.Counts()
	if images != 2 || fixture.Calls.Load() != 2 || fixture.Active() != 1 {
		t.Fatalf("images=%d calls=%d active=%d", images, fixture.Calls.Load(), fixture.Active())
	}
	for _, readOnly := range []bool{true, false} {
		capture := &captureProvider{}
		restricted := New(Config{Provider: capture, HomeDir: home, WorkDir: work, ParentProfile: CLIExec, Services: services})
		var allowed []string
		if !readOnly {
			allowed = []string{}
		}
		if _, err := restricted.Run(context.Background(), subagent.Request{ParentSessionID: "parent", ParentRunID: "run", Task: "inspect", ReadOnly: readOnly, AllowedTools: allowed, Depth: 1}); err != nil {
			t.Fatal(err)
		}
		for _, tool := range capture.tools {
			if strings.HasPrefix(tool.Name, "mcp_") || tool.Name == "delegate_task" {
				t.Fatalf("restricted child tool=%s", tool.Name)
			}
		}
	}
	if _, err := runner.Run(context.Background(), subagent.Request{ParentSessionID: "parent", ParentRunID: "run", Task: "nested", Depth: 2}); err == nil {
		t.Fatal("composite bypassed child depth limit")
	}
	if fixture.Calls.Load() != 2 || fixture.Active() != 1 {
		t.Fatal("restricted child executed or closed MCP")
	}
}
