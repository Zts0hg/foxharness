package packageconfig

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
)

/* TestFirstSelectionLocksUser checks both first-install orders without scheduling a second writer. */
func TestFirstSelectionLocksUser(t *testing.T) {
	for _, scope := range []agent.Scope{agent.ScopeUser, agent.ScopeProject} {
		t.Run(string(scope), func(t *testing.T) {
			stores, _, project := storeFixture(t)
			check := func() {
				user, err := stores.openScope(agent.ScopeUser, false)
				if err != nil {
					t.Fatal(err)
				}
				defer user.Close()
				peer, busy, err := acquireStoreLock(t.Context(), user, "packages.lock", scope == agent.ScopeUser, false)
				if peer != nil {
					peer.Close()
				}
				if err != nil || !busy {
					t.Fatalf("competing selection not excluded: busy=%v err=%v", busy, err)
				}
			}
			committed, err := stores.UpdateWithSelections(t.Context(), scope, func(items []Selection) error {
				check()
				if len(items) != 0 {
					t.Fatalf("unexpected selections: %+v", items)
				}
				return nil
			}, func(tx *Transaction) error {
				check()
				return tx.Select(testRecord("1.0.0", "a"))
			})
			if err != nil || !committed {
				t.Fatalf("commit=%v err=%v", committed, err)
			}
			if scope == agent.ScopeUser {
				if _, err := os.Stat(filepath.Join(project, ".foxharness")); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("user selection created project metadata: %v", err)
				}
			}
		})
	}
}

/* TestUserSelectionReadsCopiedProject preserves project shadowing without creating checkout metadata. */
func TestUserSelectionReadsCopiedProject(t *testing.T) {
	stores, _, project := storeFixture(t)
	dir := filepath.Join(project, ".foxharness")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "packages.json"), []byte(`{"formatVersion":1,"packages":{"sample":{}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	committed, err := stores.UpdateWithSelections(t.Context(), agent.ScopeUser, func(items []Selection) error {
		if len(items) != 1 || items[0].Scope != agent.ScopeProject || items[0].Record.Name != "sample" || items[0].Err == nil {
			t.Fatalf("missing rejected project selection: %+v", items)
		}
		return nil
	}, func(tx *Transaction) error { return tx.Select(testRecord("1.0.0", "a")) })
	if err != nil || !committed {
		t.Fatalf("commit=%v err=%v", committed, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 || entries[0].Name() != "packages.json" {
		t.Fatalf("user selection wrote project metadata: %v err=%v", entries, err)
	}
}
