package packageinstall

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/packageconfig"
	"github.com/Zts0hg/vulpine/internal/testsupport/hermetic"
)

/* sourceFixture creates a skill package in a developer-owned temporary root. */
func sourceFixture(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "skills", "sample"), 0700); err != nil {
		t.Fatal(err)
	}
	manifest := `{"manifestVersion":1,"name":"sample","version":"1.0.0","hostApi":{"minInclusive":"1.0.0","maxExclusive":"2.0.0"},"skills":["skills"],"entries":[{"name":"run","kind":"skill","path":"skills/sample/SKILL.md"}]}`
	for path, content := range map[string]string{"vulpine-package.json": manifest, "skills/sample/SKILL.md": "---\nname: sample\ndescription: fixture\n---\nRun $ARGUMENTS", "worker": "fixture artifact"} {
		if err := os.WriteFile(filepath.Join(dir, path), []byte(content), 0750); err != nil {
			t.Fatal(err)
		}
	}
}

/* acquireFixture supplies an isolated owned staging root with deterministic closure. */
func acquireFixture(t *testing.T, a Acquirer, source agent.PackageSource) (*Candidate, error) {
	t.Helper()
	stage, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stage.Close() })
	candidate, err := a.Acquire(context.Background(), source, stage)
	if candidate != nil {
		t.Cleanup(func() { candidate.Close() })
	}
	return candidate, err
}

/* TestAcquireLocalSnapshot covers T010-S01 immutable bytes, modes and VCS exclusion. */
func TestAcquireLocalSnapshot(t *testing.T) {
	source := t.TempDir()
	sourceFixture(t, source)
	for _, vcs := range []string{".git", ".hg", ".svn"} {
		if err := os.Mkdir(filepath.Join(source, vcs), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(source, vcs, "private"), []byte("excluded"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	first, err := acquireFixture(t, Acquirer{}, agent.PackageSource{Kind: agent.SourceLocal, Path: source})
	if err != nil {
		t.Fatal(err)
	}
	second, err := acquireFixture(t, Acquirer{}, agent.PackageSource{Kind: agent.SourceLocal, Path: source})
	if err != nil {
		t.Fatal(err)
	}
	if first.Record.Generation != second.Record.Generation || first.Record.Name != "sample" || first.Record.Source.Path != source {
		t.Fatalf("unstable identities: %+v %+v", first.Record, second.Record)
	}
	for _, vcs := range []string{".git", ".hg", ".svn"} {
		if _, err := first.Root.Lstat(vcs); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("copied %s: %v", vcs, err)
		}
	}
	info, err := first.Root.Stat("worker")
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0750 {
		t.Fatalf("mode=%o", info.Mode().Perm())
	}
	if err := os.WriteFile(filepath.Join(source, "worker"), []byte("changed"), 0750); err != nil {
		t.Fatal(err)
	}
	got, err := first.Root.ReadFile("worker")
	if err != nil || string(got) != "fixture artifact" {
		t.Fatalf("snapshot changed: %q %v", got, err)
	}
	third, err := acquireFixture(t, Acquirer{}, agent.PackageSource{Kind: agent.SourceLocal, Path: source})
	if err != nil {
		t.Fatal(err)
	}
	if third.Record.Generation == first.Record.Generation {
		t.Fatal("content change did not change generation")
	}
	if _, err := os.Stat(filepath.Join(source, ".git", "private")); err != nil {
		t.Fatal("source metadata changed", err)
	}
}

/* TestAcquireRejectsInvalidSourceAndResources covers T010-S03 before selection. */
func TestAcquireRejectsInvalidSourceAndResources(t *testing.T) {
	for _, kind := range []string{"missing", "missing-resource", "escape", "invalid-manifest", "unknown-source"} {
		t.Run(kind, func(t *testing.T) {
			source := t.TempDir()
			sourceFixture(t, source)
			selection := agent.PackageSource{Kind: agent.SourceLocal, Path: source}
			switch kind {
			case "missing":
				selection.Path = filepath.Join(source, "missing")
			case "missing-resource":
				if err := os.Remove(filepath.Join(source, "skills", "sample", "SKILL.md")); err != nil {
					t.Fatal(err)
				}
			case "escape":
				if err := os.Symlink(t.TempDir(), filepath.Join(source, "escape")); err != nil {
					t.Fatal(err)
				}
			case "invalid-manifest":
				if err := os.WriteFile(filepath.Join(source, "vulpine-package.json"), []byte(`{}`), 0600); err != nil {
					t.Fatal(err)
				}
			case "unknown-source":
				selection.Kind = "unknown"
			}
			if candidate, err := acquireFixture(t, Acquirer{}, selection); err == nil || candidate != nil {
				t.Fatalf("accepted invalid source: %+v %v", candidate, err)
			}
		})
	}
}

/* probeFunc adapts a bounded test-owned candidate initialization probe. */
type probeFunc func(context.Context, *os.Root, packageconfig.Manifest) error

/* Probe checks candidate-only startup without granting execution capabilities. */
func (f probeFunc) Probe(ctx context.Context, root *os.Root, m packageconfig.Manifest) error {
	return f(ctx, root, m)
}

/* TestAcquireWorkerRequiresProbe covers T010-S04 including failed and timed probes. */
func TestAcquireWorkerRequiresProbe(t *testing.T) {
	source := t.TempDir()
	sourceFixture(t, source)
	raw, err := os.ReadFile(filepath.Join(source, "vulpine-package.json"))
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
	if err := os.WriteFile(filepath.Join(source, "vulpine-package.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	selection := agent.PackageSource{Kind: agent.SourceLocal, Path: source}
	if _, err := acquireFixture(t, Acquirer{}, selection); err == nil {
		t.Fatal("worker bypassed probe")
	}
	marker := errors.New("probe rejected")
	if _, err := acquireFixture(t, Acquirer{Probe: probeFunc(func(context.Context, *os.Root, packageconfig.Manifest) error { return marker })}, selection); !errors.Is(err, marker) {
		t.Fatalf("probe failure=%v", err)
	}
	calls := 0
	if _, err := acquireFixture(t, Acquirer{Probe: probeFunc(func(ctx context.Context, r *os.Root, m packageconfig.Manifest) error {
		calls++
		if _, ok := ctx.Deadline(); !ok {
			t.Error("unbounded probe")
		}
		if _, err := r.Stat("worker"); err != nil {
			t.Error(err)
		}
		return nil
	})}, selection); err != nil || calls != 1 {
		t.Fatalf("valid probe=%v calls=%d", err, calls)
	}
}

/* isolateGitConfiguration keeps real acquisition tests independent of caller configuration. */
func isolateGitConfiguration(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
}

/* TestAcquireGitPinsCommit covers T010-S02 moved references and explicit revision. */
func TestAcquireGitPinsCommit(t *testing.T) {
	isolateGitConfiguration(t)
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
	first, err := acquireFixture(t, Acquirer{}, agent.PackageSource{Kind: agent.SourceGit, URL: repo.Dir, RequestedRevision: "main"})
	if err != nil {
		t.Fatal(err)
	}
	commit, err := repo.Git(ctx, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if first.Record.Source.ResolvedRevision != strings.TrimSpace(commit) {
		t.Fatalf("unpinned source: %+v", first.Record.Source)
	}
	if err := os.WriteFile(filepath.Join(repo.Dir, "worker"), []byte("second"), 0750); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-m", "second"}} {
		if _, err := repo.Git(ctx, args...); err != nil {
			t.Fatal(err)
		}
	}
	fixed, err := acquireFixture(t, Acquirer{}, first.Record.Source)
	if err != nil {
		t.Fatal(err)
	}
	if fixed.Record.Generation != first.Record.Generation {
		t.Fatal("fixed update followed moved branch")
	}
	explicit := first.Record.Source
	explicit.ResolvedRevision = ""
	newer, err := acquireFixture(t, Acquirer{}, explicit)
	if err != nil {
		t.Fatal(err)
	}
	if newer.Record.Source.ResolvedRevision == first.Record.Source.ResolvedRevision || newer.Record.Generation == first.Record.Generation {
		t.Fatal("explicit revision did not update")
	}
}

/* snapshotGitAcquisitionCaller records all caller bytes and modes, including Git metadata. */
func snapshotGitAcquisitionCaller(t *testing.T, dir string) map[string]string {
	t.Helper()
	snapshot := make(map[string]string)
	err := filepath.Walk(dir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			return nil
		}
		if !info.Mode().IsRegular() {
			return errors.New("caller fixture contains a nonregular file")
		}
		relative, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		snapshot[relative] = info.Mode().String() + "\x00" + string(data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

/* TestAcquireGitIgnoresCallerRepositoryEnvironment keeps every acquisition in its own repository. */
func TestAcquireGitIgnoresCallerRepositoryEnvironment(t *testing.T) {
	isolateGitConfiguration(t)
	for _, mode := range []string{"repository", "index", "objects", "common", "inline_configuration"} {
		t.Run(mode, func(t *testing.T) {
			ctx := t.Context()
			source, err := hermetic.NewLocalGitRepository(ctx, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			caller, err := hermetic.NewLocalGitRepository(ctx, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			sourceFixture(t, source.Dir)
			if err := os.WriteFile(filepath.Join(caller.Dir, "caller-file"), []byte("preserve caller"), 0600); err != nil {
				t.Fatal(err)
			}
			for _, repo := range []*hermetic.LocalGitRepository{source, caller} {
				for _, args := range [][]string{{"add", "."}, {"commit", "-m", "fixture"}} {
					if _, err := repo.Git(ctx, args...); err != nil {
						t.Fatal(err)
					}
				}
			}
			commit, err := source.Git(ctx, "rev-parse", "HEAD")
			if err != nil {
				t.Fatal(err)
			}
			before := snapshotGitAcquisitionCaller(t, caller.Dir)
			switch mode {
			case "repository":
				t.Setenv("GIT_DIR", filepath.Join(caller.Dir, ".git"))
				t.Setenv("GIT_WORK_TREE", caller.Dir)
			case "index":
				t.Setenv("GIT_INDEX_FILE", filepath.Join(caller.Dir, ".git", "index"))
			case "objects":
				t.Setenv("GIT_OBJECT_DIRECTORY", filepath.Join(caller.Dir, ".git", "objects"))
			case "common":
				t.Setenv("GIT_COMMON_DIR", filepath.Join(caller.Dir, ".git"))
			case "inline_configuration":
				t.Setenv("GIT_CONFIG_COUNT", "1")
				t.Setenv("GIT_CONFIG_KEY_0", "core.worktree")
				t.Setenv("GIT_CONFIG_VALUE_0", caller.Dir)
			}
			candidate, acquireErr := acquireFixture(t, Acquirer{}, agent.PackageSource{
				Kind: agent.SourceGit, URL: source.Dir, RequestedRevision: "main",
			})
			after := snapshotGitAcquisitionCaller(t, caller.Dir)
			for path, value := range before {
				if after[path] != value {
					t.Errorf("acquisition changed caller path %s", path)
				}
			}
			for path := range after {
				if _, existed := before[path]; !existed {
					t.Errorf("acquisition created caller path %s", path)
				}
			}
			if acquireErr != nil || candidate == nil {
				t.Fatalf("acquisition failed under caller environment: %v", acquireErr)
			}
			if candidate.Record.Source.ResolvedRevision != strings.TrimSpace(commit) {
				t.Fatalf("resolved revision = %q, want source %q", candidate.Record.Source.ResolvedRevision, strings.TrimSpace(commit))
			}
			data, err := candidate.Root.ReadFile("worker")
			if err != nil || string(data) != "fixture artifact" {
				t.Fatalf("acquired source content = %q, %v", data, err)
			}
		})
	}
}
