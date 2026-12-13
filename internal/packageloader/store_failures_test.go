package packageloader

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/packageinstall"
)

/* TestStartupReportsStoreFailure keeps ordinary capabilities and prevents fallback through a broken project scope. */
func TestStartupReportsStoreFailure(t *testing.T) {
	for _, failure := range []string{"project", "user", "cleanup"} {
		t.Run(failure, func(t *testing.T) {
			manager, home, project := loaderFixture(t)
			bad, valid, scope := project, agent.ScopeUser, agent.ScopeProject
			if failure == "user" {
				bad, valid, scope = home, agent.ScopeProject, agent.ScopeUser
			}
			installFixture(t, manager, valid, packageFixture(t, "fixture", "skill"))
			dir := filepath.Join(bad, ".foxharness")
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			name := "packages.json"
			if failure == "cleanup" {
				name = "package-cache"
			}
			if err := os.WriteFile(filepath.Join(dir, name), []byte("{"), 0600); err != nil {
				t.Fatal(err)
			}
			owner, err := Load(t.Context(), manager.Stores, Config{})
			if err != nil {
				t.Fatalf("package error prevented host startup: %v", err)
			}
			catalog := owner.Catalog()
			rejected := false
			for _, item := range catalog.Packages {
				if item.Scope == scope && item.Status == agent.PackageRejected && item.Failure != nil && item.Failure.Message != "" {
					rejected = true
				}
			}
			if !rejected || (len(catalog.Entries) > 0) != (failure != "project") {
				t.Fatalf("unexpected startup after %s failure: %+v", failure, catalog)
			}
			if err := owner.Close(); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if got, err := Load(ctx, manager.Stores, Config{}); got != nil || !errors.Is(err, context.Canceled) {
				t.Fatalf("cancelled load=%v / %v", got, err)
			}
		})
	}
}

/* TestProjectInstallationIsPersonal requires explicit install before a teammate's worker can run. */
func TestProjectInstallationIsPersonal(t *testing.T) {
	for _, action := range []string{"remove", "reinstall"} {
		t.Run(action, func(t *testing.T) {
			manager, _, project := loaderFixture(t)
			source := packageFixture(t, "fixture", "worker")
			installed := installFixture(t, manager, agent.ScopeProject, source)
			stores, err := packageconfig.OpenStores(t.TempDir(), project)
			if err != nil {
				t.Fatal(err)
			}
			defer stores.Close()
			other := &packageinstall.Manager{Stores: stores, Acquirer: manager.Acquirer}
			owner, err := Load(t.Context(), stores, Config{})
			if err != nil {
				t.Fatal(err)
			}
			catalog := owner.Catalog()
			if err := owner.Close(); err != nil {
				t.Fatal(err)
			}
			if len(catalog.Entries) != 0 || len(catalog.Packages) != 1 || catalog.Packages[0].Status != agent.PackageRejected {
				t.Errorf("teammate package enabled without installation: %+v", catalog.Packages)
			}
			if _, err := other.Update(t.Context(), agent.ScopeProject, "fixture", ""); err == nil {
				t.Error("unverified update accepted")
			}
			if action == "reinstall" {
				installFixture(t, other, agent.ScopeProject, source)
				owner, err = Load(t.Context(), stores, Config{})
				if err != nil {
					t.Fatal(err)
				}
				defer owner.Close()
				if len(owner.Catalog().Entries) != 1 {
					t.Fatalf("explicitly installed package missing: %+v", owner.Catalog())
				}
				return
			}
			removed, err := other.Remove(t.Context(), agent.ScopeProject, "fixture")
			if err != nil || !removed.Removed {
				t.Fatalf("explicit removal=%+v / %v", removed, err)
			}
			if err := stores.CleanupUnused(t.Context()); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(project, ".foxharness", "package-cache", "fixture", installed.Record.Generation, "worker")); err != nil {
				t.Errorf("deleted another user's generation: %v", err)
			}
			if _, err := os.Stat(filepath.Join(source, "worker")); err != nil {
				t.Errorf("deleted original source: %v", err)
			}
		})
	}
}
