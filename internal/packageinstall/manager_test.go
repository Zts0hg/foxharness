package packageinstall

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
)

/* managerFixture isolates selection, cache and source ownership. */
func managerFixture(t *testing.T) (*Manager, string, string) {
	t.Helper()
	home, project, source := t.TempDir(), t.TempDir(), t.TempDir()
	sourceFixture(t, source)
	stores, err := packageconfig.OpenStores(home, project)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stores.Close() })
	return &Manager{Stores: stores}, project, source
}

/* selectedFixture reads effective selection through the real lease boundary. */
func selectedFixture(t *testing.T, m *Manager) packageconfig.Record {
	t.Helper()
	snapshot, err := m.Stores.SnapshotLeased(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Close()
	if len(snapshot.Selections) != 1 || snapshot.Selections[0].Err != nil {
		t.Fatalf("selection=%+v", snapshot.Selections)
	}
	return snapshot.Selections[0].Record
}

/* TestManagerRejectsOversizedResources keeps the last usable generation selected. */
func TestManagerRejectsOversizedResources(t *testing.T) {
	for _, path := range []string{"skills/sample/SKILL.md", "skills/aux/SKILL.md", "notes.md"} {
		t.Run(path, func(t *testing.T) {
			m, _, source := managerFixture(t)
			current, err := m.Install(t.Context(), agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: source})
			if err != nil {
				t.Fatal(err)
			}
			if path == "notes.md" {
				name := filepath.Join(source, ManifestFile)
				data, err := os.ReadFile(name)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(name, bytes.Replace(data, []byte(`"kind":"skill"`), []byte(`"kind":"skill","instructions":"notes.md"`), 1), 0600); err != nil {
					t.Fatal(err)
				}
			}
			name := filepath.Join(source, path)
			if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(name, make([]byte, (1<<20)+1), 0600); err != nil {
				t.Fatal(err)
			}
			if change, err := m.Update(t.Context(), agent.ScopeProject, "sample", ""); err == nil || change.Selected {
				t.Fatal("selected oversized resource")
			}
			if selectedFixture(t, m).Generation != current.Record.Generation {
				t.Fatal("replaced prior generation")
			}
		})
	}
}

/* TestManagerInstallUpdateRemove covers T011-S01/S03/S04 ownership and activation. */
func TestManagerInstallUpdateRemove(t *testing.T) {
	ctx := context.Background()
	m, project, source := managerFixture(t)
	first, err := m.Install(ctx, agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: source})
	if err != nil || !first.Selected {
		t.Fatalf("install=%+v %v", first, err)
	}
	if _, err := m.Install(ctx, agent.ScopeProject, first.Record.Source); err == nil {
		t.Fatal("duplicate install accepted")
	}
	snapshot, err := m.Stores.SnapshotLeased(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Close()
	if err := os.WriteFile(filepath.Join(source, "worker"), []byte("new source"), 0750); err != nil {
		t.Fatal(err)
	}
	next, err := m.Update(ctx, agent.ScopeProject, "sample", "")
	if err != nil || !next.Selected || !next.CleanupPending {
		t.Fatalf("update=%+v %v", next, err)
	}
	if next.Record.Generation == first.Record.Generation {
		t.Fatal("update did not snapshot source")
	}
	if old, err := snapshot.Selections[0].Root.ReadFile("worker"); err != nil || string(old) != "fixture artifact" {
		t.Fatalf("active generation changed: %q %v", old, err)
	}
	removed, err := m.Remove(ctx, agent.ScopeProject, "sample")
	if err != nil || !removed.Removed {
		t.Fatalf("remove=%+v %v", removed, err)
	}
	if _, err := os.Stat(filepath.Join(project, ".foxharness", "package-cache", "sample", next.Record.Generation)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unleased content survived remove: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(source, "worker")); err != nil || string(got) != "new source" {
		t.Fatalf("developer source changed: %q %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(project, ".foxharness", "package-cache", "sample", first.Record.Generation)); err != nil {
		t.Fatal("active old generation deleted", err)
	}
	if err := snapshot.Close(); err != nil {
		t.Fatal(err)
	}
	if busy, err := m.Cleanup(ctx, agent.ScopeProject, first.Record); err != nil || busy {
		t.Fatalf("released cleanup=%v %v", busy, err)
	}
	entries, err := os.ReadDir(filepath.Join(project, ".foxharness", "package-staging"))
	if err != nil || len(entries) != 0 {
		t.Fatalf("staging remains: %v %v", entries, err)
	}
}

/* TestManagerUpdateFailureRetainsSelection covers source/identity/publication failure. */
func TestManagerUpdateFailureRetainsSelection(t *testing.T) {
	for _, mode := range []string{"invalid-resource", "different-name", "publish", "selection"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			m, project, source := managerFixture(t)
			first, err := m.Install(ctx, agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: source})
			if err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "invalid-resource":
				if err := os.Remove(filepath.Join(source, "skills", "sample", "SKILL.md")); err != nil {
					t.Fatal(err)
				}
			case "different-name":
				raw, err := os.ReadFile(filepath.Join(source, ManifestFile))
				if err != nil {
					t.Fatal(err)
				}
				raw = bytes.Replace(raw, []byte(`"name":"sample"`), []byte(`"name":"different"`), 1)
				if err := os.WriteFile(filepath.Join(source, ManifestFile), raw, 0600); err != nil {
					t.Fatal(err)
				}
			case "publish":
				m.publish = func(*packageconfig.Transaction, *packageconfig.Stage, packageconfig.Record) (*os.Root, bool, error) {
					return nil, false, errors.New("publication failed")
				}
			case "selection":
				m.publish = func(tx *packageconfig.Transaction, stage *packageconfig.Stage, record packageconfig.Record) (*os.Root, bool, error) {
					root, reused, err := tx.Publish(stage, record)
					if err != nil {
						return root, reused, err
					}
					lock := filepath.Join(project, ".foxharness", "packages.lock")
					if err := os.Rename(lock, lock+".old"); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(lock, nil, 0600); err != nil {
						t.Fatal(err)
					}
					return root, reused, nil
				}
			}
			result, err := m.Update(ctx, agent.ScopeProject, "sample", "")
			if err == nil || result.Selected {
				t.Fatalf("failed update=%+v %v", result, err)
			}
			if got := selectedFixture(t, m); got != first.Record {
				t.Fatalf("failed update replaced prior selection: %+v", got)
			}
		})
	}
}

/* TestManagerRemoveReportsCleanupFailure distinguishes selection from cleanup. */
func TestManagerRemoveReportsCleanupFailure(t *testing.T) {
	ctx := context.Background()
	m, project, source := managerFixture(t)
	first, err := m.Install(ctx, agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: source})
	if err != nil {
		t.Fatal(err)
	}
	leaseDir := filepath.Join(project, ".foxharness", "package-leases", "sample")
	if err := os.MkdirAll(leaseDir, 0700); err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(leaseDir, first.Record.Generation+".lock")
	if err := os.Symlink(filepath.Join(source, "worker"), lock); err != nil {
		t.Fatal(err)
	}
	result, err := m.Remove(ctx, agent.ScopeProject, "sample")
	if err == nil || !result.Removed || !result.CleanupPending {
		t.Fatalf("cleanup failure=%+v %v", result, err)
	}
	snapshot, err := m.Stores.SnapshotLeased(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Close()
	if len(snapshot.Selections) != 0 {
		t.Fatal("removed selection restored by cleanup failure")
	}
	if _, err := os.Stat(filepath.Join(source, "worker")); err != nil {
		t.Fatal(err)
	}
}

/* TestManagerRequiresExplicitScope prevents implicit writes or revision changes. */
func TestManagerRequiresExplicitScope(t *testing.T) {
	m, _, source := managerFixture(t)
	ctx := context.Background()
	if _, err := m.Install(ctx, "", agent.PackageSource{Kind: agent.SourceLocal, Path: source}); err == nil {
		t.Fatal("implicit scope accepted")
	}
	if _, err := m.Update(ctx, agent.ScopeProject, "missing", ""); err == nil {
		t.Fatal("missing update accepted")
	}
	if _, err := m.Remove(ctx, agent.ScopeProject, "missing"); err == nil {
		t.Fatal("missing removal accepted")
	}
}

/* TestManagerRejectsIdentityBeforeProbe excludes candidates that cannot be selected. */
func TestManagerRejectsIdentityBeforeProbe(t *testing.T) {
	m, _, source := managerFixture(t)
	local := agent.PackageSource{Kind: agent.SourceLocal, Path: source}
	first, err := m.Install(t.Context(), agent.ScopeProject, local)
	if err != nil {
		t.Fatal(err)
	}
	declareWorker(t, source)
	var probed []string
	m.Acquirer.Probe = probeFunc(func(_ context.Context, _ *os.Root, manifest packageconfig.Manifest) error {
		probed = append(probed, manifest.Name)
		return nil
	})
	if change, err := m.Install(t.Context(), agent.ScopeProject, local); err == nil || change.Selected {
		t.Fatal("duplicate installation accepted")
	}
	path := filepath.Join(source, ManifestFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bytes.Replace(raw, []byte(`"name":"sample"`), []byte(`"name":"other"`), 1), 0600); err != nil {
		t.Fatal(err)
	}
	if change, err := m.Update(t.Context(), agent.ScopeProject, "sample", ""); err == nil || change.Selected {
		t.Fatal("identity change accepted")
	}
	if len(probed) != 0 || selectedFixture(t, m) != first.Record {
		t.Fatalf("ineligible candidates reached the probe %v or changed selection", probed)
	}
}
