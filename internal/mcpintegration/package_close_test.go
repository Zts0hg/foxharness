package mcpintegration

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/mcpconfig"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/packageinstall"
	"github.com/Zts0hg/foxharness/internal/packageloader"
	foxruntime "github.com/Zts0hg/foxharness/internal/runtime"
	"github.com/Zts0hg/foxharness/internal/session"
)

/* failingCloseClient exposes real MCP terminal error and cleanup-timeout paths. */
type failingCloseClient struct {
	fakeClient
	failure error
	release chan struct{}
}

/* Close reports the owned transport's cleanup outcome without repeating effects. */
func (c *failingCloseClient) Close() error {
	c.closed.Add(1)
	if c.release != nil {
		<-c.release
	}
	return c.failure
}

/* TestSessionMCPFailureReleasesPackageOwnership keeps terminal errors independent of package lifetime. */
func TestSessionMCPFailureReleasesPackageOwnership(t *testing.T) {
	for _, mode := range []string{"client_error", "cleanup_timeout"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			home, work, source := t.TempDir(), t.TempDir(), t.TempDir()
			hostConfig(t, work, "fixture")
			marker := errors.New("fixture connection cleanup failed")
			client := &failingCloseClient{failure: marker}
			if mode == "cleanup_timeout" {
				client.failure, marker = nil, context.DeadlineExceeded
			}
			mcp, err := New(ctx, home, work, func(_ context.Context, server mcpconfig.Server) (Client, error) {
				if server.Name == "bad" {
					return nil, errors.New("fixture disabled")
				}
				return client, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			defer mcp.Close(ctx)
			stores, err := packageconfig.OpenStores(home, work)
			if err != nil {
				t.Fatal(err)
			}
			defer stores.Close()
			manifest := `{"manifestVersion":1,"name":"closefixture","version":"1.0.0","hostApi":{"minInclusive":"1.0.0","maxExclusive":"2.0.0"},"skills":["skills"],"entries":[{"name":"guide","kind":"skill","path":"skills/guide/SKILL.md"}]}`
			if err := os.MkdirAll(filepath.Join(source, "skills", "guide"), 0700); err != nil {
				t.Fatal(err)
			}
			for name, body := range map[string]string{packageconfig.ManifestFile: manifest, "skills/guide/SKILL.md": "---\ndescription: fixture\n---\nFixture instructions"} {
				if err := os.WriteFile(filepath.Join(source, name), []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			manager := &packageinstall.Manager{Stores: stores}
			installed, err := manager.Install(ctx, agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: source})
			if err != nil {
				t.Fatal(err)
			}
			owner, err := packageloader.Load(ctx, stores, packageloader.Config{})
			if err != nil {
				t.Fatal(err)
			}
			defer owner.Close()
			services, err := owner.NewServices(mcp, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer services.Close(ctx)
			harness, err := foxruntime.NewRuntimeHarness(session.NewFileStoreWithHome(work, home), foxruntime.HarnessDependencies{})
			if err != nil {
				t.Fatal(err)
			}
			core, err := harness.CreateSession(ctx, foxruntime.CLIExec, foxruntime.SessionOptions{WorkDir: work, Services: services})
			if err != nil {
				t.Fatal(err)
			}
			removed, err := manager.Remove(ctx, agent.ScopeProject, "closefixture")
			if err != nil || !removed.CleanupPending {
				t.Fatalf("active generation removal = %+v / %v", removed, err)
			}
			if mode == "cleanup_timeout" {
				client.release = make(chan struct{})
				defer close(client.release)
			}
			if err := core.Close(ctx); !errors.Is(err, marker) {
				t.Fatalf("terminal cleanup evidence = %v; want %v", err, marker)
			}
			if err := core.Close(ctx); err != nil {
				t.Fatal(err)
			}
			if client.closed.Load() != 1 || len(mcp.Capabilities()) != 0 {
				t.Fatal("MCP did not close exactly once")
			}
			if err := owner.Close(); err != nil {
				t.Fatalf("closed runtime retained package ownership: %v", err)
			}
			generation := filepath.Join(work, ".foxharness", "package-cache", "closefixture", installed.Record.Generation)
			if _, err := os.Stat(generation); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("unselected generation survived terminal cleanup: %v", err)
			}
			if _, err := os.Stat(filepath.Join(source, packageconfig.ManifestFile)); err != nil {
				t.Fatalf("original source changed: %v", err)
			}
		})
	}
}
