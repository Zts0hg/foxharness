package packageloader

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
)

/* TestEmptyStartupLeavesStandaloneRootsUnchanged keeps package maintenance absent when no managed content exists. */
func TestEmptyStartupLeavesStandaloneRootsUnchanged(t *testing.T) {
	manager, home, project := loaderFixture(t)
	for _, base := range []string{home, project} {
		if err := os.Mkdir(filepath.Join(base, ".foxharness"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	owner, err := Load(t.Context(), manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.Close(); err != nil {
		t.Fatal(err)
	}
	for _, base := range []string{home, project} {
		entries, err := os.ReadDir(filepath.Join(base, ".foxharness"))
		if err != nil || len(entries) != 0 {
			t.Fatalf("unconfigured package scope mutated: %v / %v", entries, err)
		}
	}
}

/* TestLastHostReleaseCleansUnselectedGenerations exercises supported update/remove and normal host ownership. */
func TestLastHostReleaseCleansUnselectedGenerations(t *testing.T) {
	for _, scope := range []agent.Scope{agent.ScopeUser, agent.ScopeProject} {
		for _, operation := range []string{"remove", "update"} {
			t.Run(string(scope)+"/"+operation, func(t *testing.T) {
				manager, home, project := loaderFixture(t)
				source := packageFixture(t, "sample", "skill")
				installed := installFixture(t, manager, scope, source)
				first, err := Load(t.Context(), manager.Stores, Config{})
				if err != nil {
					t.Fatal(err)
				}
				defer first.Close()
				second, err := Load(t.Context(), manager.Stores, Config{})
				if err != nil {
					t.Fatal(err)
				}
				defer second.Close()
				base := project
				if scope == agent.ScopeUser {
					base = home
				}
				old := filepath.Join(base, ".foxharness", "package-cache", "sample", installed.Record.Generation)
				var selected string
				if operation == "remove" {
					change, err := manager.Remove(t.Context(), scope, "sample")
					if err != nil || !change.Removed || !change.CleanupPending {
						t.Fatalf("remove = %+v / %v", change, err)
					}
				} else {
					manifest := fixtureManifest(t, source)
					manifest.Version = "1.1.0"
					writeFixtureManifest(t, source, manifest)
					change, err := manager.Update(t.Context(), scope, "sample", "")
					if err != nil || !change.Selected || !change.CleanupPending {
						t.Fatalf("update = %+v / %v", change, err)
					}
					selected = filepath.Join(base, ".foxharness", "package-cache", "sample", change.Record.Generation)
				}
				if err := first.Close(); err != nil {
					t.Fatal(err)
				}
				if _, err := os.Stat(old); err != nil {
					t.Fatalf("deleted another host's generation: %v", err)
				}
				if err := second.Close(); err != nil {
					t.Fatal(err)
				}
				if _, err := os.Stat(old); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("last host left deferred content: %v", err)
				}
				if selected != "" {
					if _, err := os.Stat(selected); err != nil {
						t.Fatalf("selected generation deleted: %v", err)
					}
				}
				if _, err := os.Stat(filepath.Join(source, packageconfig.ManifestFile)); err != nil {
					t.Fatalf("original source changed: %v", err)
				}
			})
		}
	}
}

/* TestStartupRetriesUnselectedGenerationCleanup simulates selection commit followed by interrupted cleanup. */
func TestStartupRetriesUnselectedGenerationCleanup(t *testing.T) {
	manager, _, project := loaderFixture(t)
	source := packageFixture(t, "sample", "skill")
	installed := installFixture(t, manager, agent.ScopeProject, source)
	old := filepath.Join(project, ".foxharness", "package-cache", "sample", installed.Record.Generation)
	if committed, err := manager.Stores.Update(context.Background(), agent.ScopeProject, func(tx *packageconfig.Transaction) error { return tx.Remove("sample") }); err != nil || !committed {
		t.Fatalf("remove selection = %v / %v", committed, err)
	}
	owner, err := Load(t.Context(), manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if _, err := os.Stat(old); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("startup discarded cleanup obligation: %v", err)
	}
	if _, err := os.Stat(filepath.Join(source, packageconfig.ManifestFile)); err != nil {
		t.Fatal(err)
	}
}
