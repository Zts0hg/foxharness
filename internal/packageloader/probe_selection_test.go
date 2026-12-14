package packageloader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/packageinstall"
)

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
