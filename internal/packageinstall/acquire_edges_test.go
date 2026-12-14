package packageinstall

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
)

/* TestAcquirePreservesConfinedLinks distinguishes internal links from escapes. */
func TestAcquirePreservesConfinedLinks(t *testing.T) {
	source := t.TempDir()
	sourceFixture(t, source)
	if err := os.Symlink("worker", filepath.Join(source, "alias")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("skills", filepath.Join(source, "skill-alias")); err != nil {
		t.Fatal(err)
	}
	c, err := acquireFixture(t, Acquirer{}, agent.PackageSource{Kind: agent.SourceLocal, Path: source})
	if err != nil {
		t.Fatal(err)
	}
	if target, err := c.Root.Readlink("alias"); err != nil || target != "worker" {
		t.Fatalf("link=%q %v", target, err)
	}
	if _, err := c.Root.Stat("skill-alias/sample/SKILL.md"); err != nil {
		t.Fatal(err)
	}
}

/* TestSnapshotRejectsReplacedFile validates identity after rooted file opening. */
func TestSnapshotRejectsReplacedFile(t *testing.T) {
	source, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	destination, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer destination.Close()
	if err := source.WriteFile("file", []byte("before"), 0600); err != nil {
		t.Fatal(err)
	}
	expected, err := source.Stat("file")
	if err != nil {
		t.Fatal(err)
	}
	if err := source.Rename("file", "old"); err != nil {
		t.Fatal(err)
	}
	if err := source.WriteFile("file", []byte("after"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := copyRegular(context.Background(), source, destination, "file", expected); err == nil {
		t.Fatal("replacement copied under prior identity")
	}
}

/* TestAcquireCancellationStopsProbe rejects a probe returning nil after its deadline. */
func TestAcquireCancellationStopsProbe(t *testing.T) {
	source := t.TempDir()
	sourceFixture(t, source)
	raw, err := os.ReadFile(filepath.Join(source, ManifestFile))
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
	if err := os.WriteFile(filepath.Join(source, ManifestFile), raw, 0600); err != nil {
		t.Fatal(err)
	}
	stage, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer stage.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	a := Acquirer{Probe: probeFunc(func(ctx context.Context, _ *os.Root, _ packageconfig.Manifest) error { <-ctx.Done(); return nil })}
	c, err := a.Acquire(ctx, agent.PackageSource{Kind: agent.SourceLocal, Path: source}, stage)
	if c != nil {
		c.Close()
	}
	if c != nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("late probe candidate=%v err=%v", c, err)
	}
}

/* gitFunc adapts source acquisition's consumer-owned command port. */
type gitFunc func(context.Context, string, ...string) ([]byte, error)

/* Run executes one test-owned Git exchange. */
func (f gitFunc) Run(ctx context.Context, dir string, args ...string) ([]byte, error) {
	return f(ctx, dir, args...)
}

/* TestAcquireCancelledGitStartsNoNextCommand retains cancellation before selection. */
func TestAcquireCancelledGitStartsNoNextCommand(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	a := Acquirer{Git: gitFunc(func(context.Context, string, ...string) ([]byte, error) {
		calls++
		cancel()
		return nil, context.Canceled
	})}
	stage, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer stage.Close()
	c, err := a.Acquire(ctx, agent.PackageSource{Kind: agent.SourceGit, URL: "local-fixture", RequestedRevision: "main"}, stage)
	if c != nil {
		c.Close()
	}
	if calls != 1 || !errors.Is(err, context.Canceled) || c != nil {
		t.Fatalf("commands=%d candidate=%v err=%v", calls, c, err)
	}
	if _, err := stage.Stat("content"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cancelled acquisition copied content: %v", err)
	}
}

/* TestAcquireRejectsProbeContentMutation keeps validated generation bytes fixed. */
func TestAcquireRejectsProbeContentMutation(t *testing.T) {
	source := t.TempDir()
	sourceFixture(t, source)
	raw, err := os.ReadFile(filepath.Join(source, ManifestFile))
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
	if err := os.WriteFile(filepath.Join(source, ManifestFile), raw, 0600); err != nil {
		t.Fatal(err)
	}
	a := Acquirer{Probe: probeFunc(func(_ context.Context, root *os.Root, _ packageconfig.Manifest) error {
		return root.WriteFile(ManifestFile, []byte(`{}`), 0600)
	})}
	if candidate, err := acquireFixture(t, a, agent.PackageSource{Kind: agent.SourceLocal, Path: source}); err == nil || candidate != nil {
		t.Fatalf("probe changed validated content: %+v %v", candidate, err)
	}
}

/* TestAcquireRejectsCredentialURLs prevents secret-bearing persisted provenance. */
func TestAcquireRejectsCredentialURLs(t *testing.T) {
	for _, address := range []string{"https://person:private-value@example.invalid/repo", "https://example.invalid/repo?token=private-value", "https://private-value@example.invalid/repo", "ext::private-value"} {
		t.Run(address[:5], func(t *testing.T) {
			calls := 0
			a := Acquirer{Git: gitFunc(func(context.Context, string, ...string) ([]byte, error) {
				calls++
				return nil, errors.New("unexpected command")
			})}
			_, err := acquireFixture(t, a, agent.PackageSource{Kind: agent.SourceGit, URL: address, RequestedRevision: "main"})
			if calls != 0 || err == nil || strings.Contains(err.Error(), "private-value") {
				t.Fatalf("credential URL admission: calls=%d err=%v", calls, err)
			}
		})
	}
}

/* TestGitChecksStagingDirectoriesBetweenCommands simulates replacement during acquisition. */
func TestGitChecksStagingDirectoriesBetweenCommands(t *testing.T) {
	for _, name := range []string{"git", "empty-hooks"} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			runner := gitFunc(func(_ context.Context, dir string, _ ...string) ([]byte, error) {
				calls++
				if calls > 1 {
					return nil, errors.New("reused replaced staging path")
				}
				path := filepath.Join(filepath.Dir(dir), name)
				if err := os.Rename(path, path+".moved"); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal(err)
				}
				return nil, nil
			})
			source := agent.PackageSource{Kind: agent.SourceGit, URL: "local-fixture", RequestedRevision: "main"}
			if _, err := acquireFixture(t, Acquirer{Git: runner}, source); err == nil || calls != 1 {
				t.Fatalf("Git calls after directory replacement = %d, error = %v", calls-1, err)
			}
		})
	}
}
