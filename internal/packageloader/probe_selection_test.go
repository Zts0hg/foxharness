package packageloader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/packageinstall"
	"github.com/Zts0hg/foxharness/internal/slash"
)

/* TestPackageManagementPreservesStandaloneDiscovery covers non-Git projects nested below a command root. */
func TestPackageManagementPreservesStandaloneDiscovery(t *testing.T) {
	for _, existing := range []bool{false, true} {
		t.Run(map[bool]string{false: "new", true: "existing"}[existing], func(t *testing.T) {
			parent, home := t.TempDir(), t.TempDir()
			work := filepath.Join(parent, "sub")
			addCommand := func(dir, name string) {
				t.Helper()
				commands := filepath.Join(dir, ".foxharness", "commands")
				if err := os.MkdirAll(commands, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(commands, name+".md"), []byte("Run "+name), 0600); err != nil {
					t.Fatal(err)
				}
			}
			addCommand(parent, "parent")
			if err := os.Mkdir(work, 0700); err != nil {
				t.Fatal(err)
			}
			want := "parent"
			if existing {
				if err := os.Mkdir(filepath.Join(work, ".foxharness"), 0700); err != nil {
					t.Fatal(err)
				}
				want = ""
			}
			check := func(name string) {
				t.Helper()
				_, commands, err := slash.DiscoverCommands(work, home)
				if err != nil {
					t.Fatal(err)
				}
				if name == "" && len(commands) == 0 {
					return
				}
				if len(commands) != 1 || commands[0].Name != name {
					t.Fatalf("expected standalone command %q, got %v, %v", name, commands, err)
				}
			}
			check(want)
			stores, err := packageconfig.OpenStores(home, work)
			if err != nil {
				t.Fatal(err)
			}
			defer stores.Close()
			manager := &packageinstall.Manager{Stores: stores}
			if _, err := manager.Remove(t.Context(), agent.ScopeProject, "absent"); err == nil {
				t.Fatal("expected missing package")
			}
			check(want)
			installFixture(t, manager, agent.ScopeProject, packageFixture(t, "demo", "skill"))
			check(want)
			if _, err := manager.Remove(t.Context(), agent.ScopeProject, "demo"); err != nil {
				t.Fatal(err)
			}
			check(want)
			addCommand(work, "child")
			check("child")
		})
	}
}

/* probeManager prepares a command before another command commits its selection. */
func probeManager(t *testing.T, manager *packageinstall.Manager, scope agent.Scope) *packageinstall.Manager {
	t.Helper()
	pending := &packageinstall.Manager{Stores: manager.Stores}
	pending.PrepareProbe = func(selections []packageconfig.Selection) (packageinstall.CandidateProbe, error) {
		return NewCandidateProbe(t.Context(), selections, scope, Config{})
	}
	return pending
}

/* TestCandidateProbeUsesLockedSelections reproduces an update queued before a conflicting install. */
func TestCandidateProbeUsesLockedSelections(t *testing.T) {
	for _, scope := range []agent.Scope{agent.ScopeUser, agent.ScopeProject} {
		for _, other := range []agent.Scope{agent.ScopeUser, agent.ScopeProject} {
			t.Run(string(scope)+"-after-"+string(other), func(t *testing.T) {
				manager, _, _ := loaderFixture(t)
				source := packageFixture(t, "first", "skill")
				before := installFixture(t, manager, scope, source)
				manifest := fixtureManifest(t, source)
				manifest.Entries[0].Name = "run"
				writeFixtureManifest(t, source, manifest)
				pending := probeManager(t, manager, scope)
				second := packageFixture(t, "second", "skill")
				if err := os.WriteFile(filepath.Join(second, "skills", "guide", "SKILL.md"), []byte("---\naliases: [first:run]\n---\nOther skill"), 0600); err != nil {
					t.Fatal(err)
				}
				installFixture(t, probeManager(t, manager, other), other, second)
				change, err := pending.Update(t.Context(), scope, "first", "")
				if change.Selected || err == nil || !strings.Contains(err.Error(), "first:run") {
					t.Fatalf("conflicting update selected=%v err=%v", change.Selected, err)
				}
				view, err := manager.Stores.SnapshotLeased(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				defer view.Close()
				if len(view.Selections) != 2 || view.Selections[0].Record != before.Record || view.Selections[0].Err != nil {
					t.Fatalf("lost original generation: %+v", view.Selections)
				}
			})
		}
	}
}
