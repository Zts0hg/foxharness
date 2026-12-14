package packageinstall

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/testsupport/hermetic"
)

/* declareWorker converts a source fixture into a package requiring startup probing. */
func declareWorker(t *testing.T, source string) {
	t.Helper()
	path := filepath.Join(source, ManifestFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m packageconfig.Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	m.Worker = &packageconfig.Worker{Command: []string{"./worker"}}
	raw, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
}

/* TestManagerProbeFailureAndFirstInstall preserves old selections without inventing one. */
func TestManagerProbeFailureAndFirstInstall(t *testing.T) {
	for _, installed := range []bool{false, true} {
		t.Run(map[bool]string{false: "first", true: "update"}[installed], func(t *testing.T) {
			m, _, source := managerFixture(t)
			ctx := context.Background()
			var first Change
			if installed {
				var err error
				first, err = m.Install(ctx, agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: source})
				if err != nil {
					t.Fatal(err)
				}
			}
			declareWorker(t, source)
			marker := errors.New("probe failed")
			m.Acquirer.Probe = probeFunc(func(context.Context, *os.Root, packageconfig.Manifest) error { return marker })
			var result Change
			var err error
			if installed {
				result, err = m.Update(ctx, agent.ScopeProject, "sample", "")
			} else {
				result, err = m.Install(ctx, agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: source})
			}
			if !errors.Is(err, marker) || result.Selected {
				t.Fatalf("probe failure=%+v %v", result, err)
			}
			if installed {
				if selectedFixture(t, m) != first.Record {
					t.Fatal("failed probe replaced old record")
				}
			} else {
				snapshot, err := m.Stores.SnapshotLeased(ctx)
				if err != nil {
					t.Fatal(err)
				}
				defer snapshot.Close()
				if len(snapshot.Selections) != 0 {
					t.Fatal("failed first install created selection")
				}
			}
		})
	}
}

/* TestManagerRetainsStagingWhenProcessOwnershipUnresolved covers T011-S05 cleanup evidence. */
func TestManagerRetainsStagingWhenProcessOwnershipUnresolved(t *testing.T) {
	m, project, source := managerFixture(t)
	ctx := context.Background()
	first, err := m.Install(ctx, agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: source})
	if err != nil {
		t.Fatal(err)
	}
	declareWorker(t, source)
	cleanup := errors.New("unresolved owned process")
	m.Acquirer.Probe = probeFunc(func(context.Context, *os.Root, packageconfig.Manifest) error {
		return &ProcessError{Cause: context.Canceled, Cleanup: cleanup}
	})
	result, err := m.Update(ctx, agent.ScopeProject, "sample", "")
	if result.Selected || !result.CleanupPending || !errors.Is(err, context.Canceled) || !errors.Is(err, cleanup) {
		t.Fatalf("unresolved cleanup=%+v %v", result, err)
	}
	if selectedFixture(t, m) != first.Record {
		t.Fatal("cancelled update replaced selection")
	}
	staging := filepath.Join(project, ".foxharness", "package-staging")
	entries, err := os.ReadDir(staging)
	if err != nil || len(entries) != 1 {
		t.Fatalf("unsafe staging cleanup: %v %v", entries, err)
	}
	if _, err := os.Stat(filepath.Join(staging, entries[0].Name(), "content", ManifestFile)); err != nil {
		t.Fatal(err)
	}
}

/* externalCleanupFailure models a probe owner's structural cleanup evidence. */
type externalCleanupFailure struct{}

/* Error describes incomplete ownership discharge without a concrete dependency. */
func (externalCleanupFailure) Error() string { return "probe process cleanup unresolved" }

/* CleanupIncomplete requires retaining resources possibly used by an owned process. */
func (externalCleanupFailure) CleanupIncomplete() bool { return true }

/* TestManagerRetainsExternalProbeCleanupFailure protects real probe-owned staging. */
func TestManagerRetainsExternalProbeCleanupFailure(t *testing.T) {
	m, project, source := managerFixture(t)
	declareWorker(t, source)
	m.Acquirer.Probe = probeFunc(func(context.Context, *os.Root, packageconfig.Manifest) error { return externalCleanupFailure{} })
	result, err := m.Install(context.Background(), agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: source})
	if err == nil || result.Selected || !result.CleanupPending {
		t.Fatalf("cleanup ownership lost: %+v %v", result, err)
	}
	entries, err := os.ReadDir(filepath.Join(project, ".foxharness", "package-staging"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("unresolved staging removed: %v %v", entries, err)
	}
}

/* TestManagerGitUpdateRevisionAndCancellation covers fixed updates and failed acquisition. */
func TestManagerGitUpdateRevisionAndCancellation(t *testing.T) {
	isolateGitConfiguration(t)
	m, project, _ := managerFixture(t)
	ctx := context.Background()
	repo, err := hermetic.NewLocalGitRepository(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	sourceFixture(t, repo.Dir)
	for _, args := range [][]string{{"add", "."}, {"commit", "-m", "first"}} {
		if _, err := repo.Git(ctx, args...); err != nil {
			t.Fatal(err)
		}
	}
	first, err := m.Install(ctx, agent.ScopeProject, agent.PackageSource{Kind: agent.SourceGit, URL: repo.Dir, RequestedRevision: "main"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo.Dir, "worker"), []byte("new commit"), 0750); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-m", "second"}} {
		if _, err := repo.Git(ctx, args...); err != nil {
			t.Fatal(err)
		}
	}
	fixed, err := m.Update(ctx, agent.ScopeProject, "sample", "")
	if err != nil || fixed.Record != first.Record {
		t.Fatalf("fixed update=%+v %v", fixed, err)
	}
	next, err := m.Update(ctx, agent.ScopeProject, "sample", "main")
	if err != nil || !next.Selected || next.Record.Source.ResolvedRevision == first.Record.Source.ResolvedRevision {
		t.Fatalf("explicit update=%+v %v", next, err)
	}
	operation, cancel := context.WithCancel(ctx)
	defer cancel()
	calls := 0
	m.Acquirer.Git = gitFunc(func(context.Context, string, ...string) ([]byte, error) {
		calls++
		cancel()
		return nil, &ProcessError{Cause: context.Canceled}
	})
	failed, err := m.Update(operation, agent.ScopeProject, "sample", "")
	if failed.Selected || !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatalf("cancelled update=%+v %v calls=%d", failed, err, calls)
	}
	if selectedFixture(t, m) != next.Record {
		t.Fatal("cancelled Git acquisition replaced selection")
	}
	entries, err := os.ReadDir(filepath.Join(project, ".foxharness", "package-staging"))
	if err != nil || len(entries) != 0 {
		t.Fatalf("owned staging not cleaned: %v %v", entries, err)
	}
}

/* TestManagerDoesNotReplaceExistingCorruptGeneration rejects unsafe reuse. */
func TestManagerDoesNotReplaceExistingCorruptGeneration(t *testing.T) {
	m, project, source := managerFixture(t)
	ctx := context.Background()
	first, err := m.Install(ctx, agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: source})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(project, ".foxharness", "package-cache", "sample", first.Record.Generation, "worker")
	if err := os.WriteFile(path, []byte("externally changed"), 0750); err != nil {
		t.Fatal(err)
	}
	result, err := m.Update(ctx, agent.ScopeProject, "sample", "")
	if err == nil || result.Selected {
		t.Fatalf("corrupt generation reused: %+v %v", result, err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "externally changed" {
		t.Fatalf("existing generation overwritten: %q %v", got, err)
	}
}

/* TestManagerCanInstallItsProjectRoot excludes the manager's own live storage. */
func TestManagerCanInstallItsProjectRoot(t *testing.T) {
	m, project, _ := managerFixture(t)
	sourceFixture(t, project)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	first, err := m.Install(ctx, agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: project})
	if err != nil {
		t.Fatal(err)
	}
	second, err := m.Update(ctx, agent.ScopeProject, "sample", "")
	if err != nil || first.Record != second.Record {
		t.Fatalf("self-hosted snapshot changed: %+v %v", second, err)
	}
	snapshot, err := m.Stores.SnapshotLeased(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Close()
	if _, err := snapshot.Selections[0].Root.Stat(".foxharness"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("copied live host storage: %v", err)
	}
}

/* TestManagerExcludesBothStores keeps receipts and selections out of local generations. */
func TestManagerExcludesBothStores(t *testing.T) {
	for _, layout := range []string{"shared-home", "nested-home"} {
		t.Run(layout, func(t *testing.T) {
			project := t.TempDir()
			home := project
			if layout == "nested-home" {
				home = filepath.Join(project, "home")
				if err := os.Mkdir(home, 0700); err != nil {
					t.Fatal(err)
				}
			}
			sourceFixture(t, project)
			resource := filepath.Join(project, "example", ".foxharness", "keep")
			if err := os.MkdirAll(filepath.Dir(resource), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(resource, []byte("package resource"), 0600); err != nil {
				t.Fatal(err)
			}
			root, err := os.OpenRoot(project)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			want, err := ContentDigest(t.Context(), root)
			if err != nil {
				t.Fatal(err)
			}
			stores, err := packageconfig.OpenStores(home, project)
			if err != nil {
				t.Fatal(err)
			}
			defer stores.Close()
			m := Manager{Stores: stores}
			local := agent.PackageSource{Kind: agent.SourceLocal, Path: project}
			for _, scope := range []agent.Scope{agent.ScopeProject, agent.ScopeUser} {
				first, err := m.Install(t.Context(), scope, local)
				if err != nil {
					t.Fatal(err)
				}
				if first.Record.Generation != want {
					t.Errorf("%s install generation = %s, want original source digest %s", scope, first.Record.Generation, want)
				}
				next, err := m.Update(t.Context(), scope, "sample", "")
				if err != nil || next.Record != first.Record {
					t.Errorf("%s update changed generation from %s to %s, err = %v", scope, first.Record.Generation, next.Record.Generation, err)
				}
			}
		})
	}
}
