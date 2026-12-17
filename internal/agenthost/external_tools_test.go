package agenthost

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/Zts0hg/vulpine/internal/engine"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/mcpintegration"
	"github.com/Zts0hg/vulpine/internal/packageconfig"
	"github.com/Zts0hg/vulpine/internal/packageinstall"
	"github.com/Zts0hg/vulpine/internal/packageloader"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/testsupport/mcpfixture"
)

/* TestCompositionRetainsCapabilityScopedTODOCompletion uses the established once-only completion reminder. */
func TestCompositionRetainsCapabilityScopedTODOCompletion(t *testing.T) {
	for _, allowed := range []bool{false, true} {
		t.Run(fmt.Sprint(allowed), func(t *testing.T) {
			requests := make(chan modelObservation, 8)
			config := embeddedConfig(t, modelEndpoint(t, "todo", requests).URL)
			if allowed {
				config.AllowedTools = []string{"update_todo"}
			}
			c, err := newComposition(context.Background(), config)
			if err != nil {
				t.Fatal(err)
			}
			defer c.close(context.Background())
			s, err := c.harness.CreateSession(context.Background(), vulpineruntime.Embedded, vulpineruntime.SessionOptions{WorkDir: config.WorkDir})
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close(context.Background())
			if err := os.WriteFile(filepath.Join(s.Snapshot().RootDir, "TODO.md"), []byte("- [ ] fixture incomplete task\n"), 0600); err != nil {
				t.Fatal(err)
			}
			reminders := 0
			observer := vulpineruntime.RunObserverFunc(func(ctx context.Context, fact vulpineruntime.RuntimeFact) {
				if fact.Fact.Kind == engine.FactSystemReminder && strings.Contains(fact.Fact.Content, "fixture incomplete task") {
					reminders++
				}
			})
			result, err := c.run(context.Background(), s, agent.RunRequest{Prompt: "finish fixture"}, observer)
			if allowed {
				if err == nil || !strings.Contains(err.Error(), "incomplete checklist items after TODO completion reminder") {
					t.Fatalf("missing existing TODO completion failure: %v", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			want := 0
			if allowed {
				want = 1
			}
			if reminders != want || result.Outcome.TurnCount != want+1 {
				t.Fatalf("reminders=%d turns=%d", reminders, result.Outcome.TurnCount)
			}
		})
	}
}

/* installWorkerFixture builds an independent tool-only process and installs its immutable generation. */
func installWorkerFixture(t *testing.T, config agent.Config, workflow ...bool) {
	t.Helper()
	source := t.TempDir()
	build := exec.Command("go", "build", "-o", filepath.Join(source, "worker"), "../testsupport/scenariofixture/worker")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build fixture: %v\n%s", err, output)
	}
	manifest := packageconfig.Manifest{ManifestVersion: 1, Name: "fixture", Version: "1.0.0", HostAPI: packageconfig.VersionRange{MinInclusive: "1.0.0", MaxExclusive: "2.0.0"}, Worker: &packageconfig.Worker{Command: []string{"./worker", "--tool-only"}}, Tools: []packageconfig.Tool{{Name: "echo", InputSchema: json.RawMessage(`{"type":"object"}`)}}}
	if len(workflow) > 0 && workflow[0] {
		manifest.Worker.Command = []string{"./worker", "--two-stage"}
		manifest.Entries = []packageconfig.Entry{{Name: "run", Kind: "worker", ArgumentsSchema: json.RawMessage(`{"type":"object"}`)}}
	}
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, packageconfig.ManifestFile), raw, 0600); err != nil {
		t.Fatal(err)
	}
	stores, err := packageconfig.OpenStores(config.UserHome, config.WorkDir)
	if err != nil {
		t.Fatal(err)
	}
	defer stores.Close()
	manager := packageinstall.Manager{Stores: stores, Acquirer: packageinstall.Acquirer{Probe: packageloader.CandidateProbe{}}}
	if _, err := manager.Install(context.Background(), agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: source}); err != nil {
		t.Fatal(err)
	}
}

/* TestCompositionMountsActualPackageAndMCPTools verifies ownership, permissions and provider execution names together. */
func TestCompositionMountsActualPackageAndMCPTools(t *testing.T) {
	for _, kind := range []string{"package", "mcp"} {
		t.Run(kind, func(t *testing.T) {
			name, want := "fxp_fixture__echo", "fixture-call"
			if kind == "mcp" {
				name = mcpintegration.ToolName("browser", "screenshot")
				want = "page state"
			}
			observations := make(chan toolRequest, 16)
			config := embeddedConfig(t, toolEndpoint(t, name, observations).URL)
			config.AllowedTools = []string{name}
			approvals := 0
			config.PermissionResponder = agent.PermissionResponderFunc(func(ctx context.Context, request agent.PermissionRequest) (agent.PermissionResponse, error) {
				approvals++
				if request.ToolName != name {
					t.Errorf("permission tool=%s", request.ToolName)
				}
				return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
			})
			if kind == "package" {
				installWorkerFixture(t, config)
			} else {
				mcpfixture.Start(t, config.WorkDir)
			}
			c, err := newComposition(context.Background(), config)
			if err != nil {
				t.Fatal(err)
			}
			defer c.close(context.Background())
			s, err := c.harness.CreateSession(context.Background(), vulpineruntime.Embedded, vulpineruntime.SessionOptions{WorkDir: config.WorkDir})
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close(context.Background())
			result, err := c.run(context.Background(), s, agent.RunRequest{Prompt: "external fixture"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			first, second := <-observations, <-observations
			if !slices.Equal(first.names, []string{name}) || !strings.Contains(second.result, want) || approvals != 1 || result.RunID == "" {
				t.Fatalf("first=%#v result=%s approvals=%d run=%#v", first, second.result, approvals, result)
			}
		})
	}
}

/* TestCompositionIncludesExistingSkillContext exercises reused per-session skill discovery. */
func TestCompositionIncludesExistingSkillContext(t *testing.T) {
	requests := make(chan modelObservation, 8)
	config := embeddedConfig(t, modelEndpoint(t, "skills", requests).URL)
	config.AllowedTools = []string{"skill"}
	path := filepath.Join(config.WorkDir, ".vulpine", "skills", "fixture", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("---\ndescription: distinct model skill description\n---\nfixture instructions"), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := newComposition(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer c.close(context.Background())
	s, err := c.harness.CreateSession(context.Background(), vulpineruntime.Embedded, vulpineruntime.SessionOptions{WorkDir: config.WorkDir})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())
	if _, err := c.run(context.Background(), s, agent.RunRequest{Prompt: "list available instructions"}, nil); err != nil {
		t.Fatal(err)
	}
	request := <-requests
	if !strings.Contains(request.system, "distinct model skill description") {
		t.Fatalf("skill description absent from system prompt: %s", request.system)
	}
}
