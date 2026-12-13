package packageloader

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
)

/* fixtureManifest reads a test-owned declaration for explicit mutation. */
func fixtureManifest(t *testing.T, source string) packageconfig.Manifest {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(source, packageconfig.ManifestFile))
	if err != nil {
		t.Fatal(err)
	}
	var manifest packageconfig.Manifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	return manifest
}

/* TestLoaderRejectsEveryCollidingNewPackage covers cross-package skill aliases. */
func TestLoaderRejectsEveryCollidingNewPackage(t *testing.T) {
	manager, _, _ := loaderFixture(t)
	first := packageFixture(t, "fixture", "worker")
	second := packageFixture(t, "other", "skill")
	if err := os.WriteFile(filepath.Join(second, "skills", "guide", "SKILL.md"), []byte("---\naliases: [fixture:run]\n---\nAuxiliary skill"), 0600); err != nil {
		t.Fatal(err)
	}
	installFixture(t, manager, agent.ScopeUser, first)
	installFixture(t, manager, agent.ScopeProject, second)
	owner, err := Load(context.Background(), manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	catalog := owner.Catalog()
	if len(catalog.Packages) != 2 || len(catalog.Entries) != 0 || len(catalog.Tools) != 0 {
		t.Fatalf("collision partially activated: %+v", catalog)
	}
	for _, info := range catalog.Packages {
		if info.Status != agent.PackageRejected || info.Failure == nil {
			t.Fatalf("colliding owner enabled: %+v", info)
		}
	}
}

/* TestLoaderReturnsOwnedMetadataAndProtectsLeases covers fixed snapshots and release order. */
func TestLoaderReturnsOwnedMetadataAndProtectsLeases(t *testing.T) {
	manager, _, _ := loaderFixture(t)
	source := packageFixture(t, "sample", "skill")
	installed := installFixture(t, manager, agent.ScopeProject, source)
	owner, err := Load(context.Background(), manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	catalog := owner.Catalog()
	catalog.Entries[0].ArgumentsSchema[0] = '!'
	catalog.Packages[0].Name = "changed"
	entry, _ := owner.Entry("sample:guide")
	entry.Skill.Content = "changed"
	entry.SkillBytes[0] = '!'
	fresh, _ := owner.Entry("sample:guide")
	if fresh.Skill.Content == "changed" || fresh.SkillBytes[0] == '!' || owner.Catalog().Packages[0].Name != "sample" || !json.Valid(owner.Catalog().Entries[0].ArgumentsSchema) {
		t.Fatal("caller mutated active catalog")
	}
	change, err := manager.Remove(context.Background(), agent.ScopeProject, "sample")
	if err != nil || !change.CleanupPending {
		t.Fatalf("active lease not retained: %+v %v", change, err)
	}
	if err := owner.Close(); err != nil {
		t.Fatal(err)
	}
	if busy, err := manager.Cleanup(context.Background(), agent.ScopeProject, installed.Record); err != nil || busy {
		t.Fatalf("released lease busy=%v %v", busy, err)
	}
}

/* TestRealProbeFailureRetainsSuccessfulSelection covers registration and forbidden core calls. */
func TestRealProbeFailureRetainsSuccessfulSelection(t *testing.T) {
	for _, mode := range []string{"registration", "core"} {
		t.Run(mode, func(t *testing.T) {
			manager, _, _ := loaderFixture(t)
			source := packageFixture(t, "fixture", "worker")
			first := installFixture(t, manager, agent.ScopeProject, source)
			manifest := fixtureManifest(t, source)
			if mode == "registration" {
				manifest.Tools[0].Name = "changed"
			} else {
				manifest.Worker.Command = append(manifest.Worker.Command, "--probe-core")
			}
			writeFixtureManifest(t, source, manifest)
			result, err := manager.Update(context.Background(), agent.ScopeProject, "fixture", "")
			if err == nil || result.Selected {
				t.Fatalf("bad candidate selected: %+v %v", result, err)
			}
			if mode == "core" && !strings.Contains(err.Error(), "permission_denied") {
				t.Fatalf("probe did not refuse core execution: %v", err)
			}
			owner, err := Load(context.Background(), manager.Stores, Config{})
			if err != nil {
				t.Fatal(err)
			}
			defer owner.Close()
			info := owner.Catalog().Packages[0]
			if info.Generation != first.Record.Generation || info.Status != agent.PackageEnabled {
				t.Fatalf("previous success lost: %+v", info)
			}
		})
	}
}

/* acceptingProbe isolates startup validation from deliberately bypassed candidate validation. */
type acceptingProbe struct{}

/* Probe accepts a test candidate without starting its worker. */
func (acceptingProbe) Probe(context.Context, *os.Root, packageconfig.Manifest) error { return nil }

/* TestStaticValidationSkipsWorkerStartup checks listing independently of interpreter availability. */
func TestStaticValidationSkipsWorkerStartup(t *testing.T) {
	manager, _, _ := loaderFixture(t)
	manager.Acquirer.Probe = acceptingProbe{}
	source := packageFixture(t, "fixture", "skill")
	manifest := fixtureManifest(t, source)
	manifest.Worker = &packageconfig.Worker{Command: []string{"fox-missing-runtime-7cb641"}}
	manifest.Entries = append(manifest.Entries, packageconfig.Entry{Name: "run", Kind: "worker", ArgumentsSchema: json.RawMessage(`{"type":"object"}`)})
	writeFixtureManifest(t, source, manifest)
	installFixture(t, manager, agent.ScopeProject, source)
	snapshot, err := manager.Stores.SnapshotAllLeased(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Close()
	if got := ValidateSelections(t.Context(), snapshot.Selections, Config{}); len(got) != 1 || got[0] != nil {
		t.Fatalf("static checks required the runtime: %v", got)
	}
}

/* TestAuxiliarySkillKeepsFrontmatterFallback preserves loose parsing outside public entries. */
func TestAuxiliarySkillKeepsFrontmatterFallback(t *testing.T) {
	manager, _, _ := loaderFixture(t)
	source := packageFixture(t, "fixture", "skill")
	manifest := fixtureManifest(t, source)
	manifest.Entries = nil
	writeFixtureManifest(t, source, manifest)
	path := filepath.Join(source, "skills", "guide", "SKILL.md")
	if err := os.WriteFile(path, []byte("---\ndescription: [\n---\nAuxiliary task"), 0600); err != nil {
		t.Fatal(err)
	}
	installFixture(t, manager, agent.ScopeProject, source)
	owner, err := Load(t.Context(), manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if got := owner.Skills(); len(got) != 1 || got[0].Content != "Auxiliary task" {
		t.Fatalf("auxiliary skill lost its fallback: %+v", got)
	}
}

/* TestInvalidPublicSkillRejectsSelection protects first install, update and startup from unusable entries. */
func TestInvalidPublicSkillRejectsSelection(t *testing.T) {
	for _, tc := range []struct{ name, data, reason string }{
		{"empty", "", "empty"},
		{"malformed", "---\ndescription: [\n---\nTask", "frontmatter"},
		{"unterminated", "---\ndescription: missing delimiter", "frontmatter"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			manager, _, _ := loaderFixture(t)
			source := packageFixture(t, "fixture", "skill")
			path := filepath.Join(source, "skills", "guide", "SKILL.md")
			write := func(content string) {
				t.Helper()
				if err := os.WriteFile(path, []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
			}
			attributed := func(message string) bool {
				return strings.Contains(message, "fixture:guide") && strings.Contains(message, "SKILL.md") && strings.Contains(message, tc.reason)
			}
			t.Run("first-install", func(t *testing.T) {
				install, _, _ := loaderFixture(t)
				write(tc.data)
				first, err := install.Install(t.Context(), agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: source})
				if err == nil || first.Selected || !attributed(err.Error()) {
					t.Fatalf("invalid first install: %+v / %v", first, err)
				}
			})
			write("Valid task")
			previous := installFixture(t, manager, agent.ScopeProject, source)
			write(tc.data)
			change, err := manager.Update(t.Context(), agent.ScopeProject, "fixture", "")
			if err == nil || change.Selected || !attributed(err.Error()) {
				t.Errorf("invalid update: %+v / %v", change, err)
			}
			owner, err := Load(t.Context(), manager.Stores, Config{})
			if err != nil {
				t.Fatal(err)
			}
			defer owner.Close()
			if got := owner.Catalog(); len(got.Entries) != 1 || got.Packages[0].Generation != previous.Record.Generation {
				t.Errorf("failed update replaced the prior selection: %+v", got)
			}
			/* Simulate content selected by an older installer with weaker validation. */
			manager.Acquirer.Probe = acceptingProbe{}
			if _, err := manager.Update(t.Context(), agent.ScopeProject, "fixture", ""); err != nil {
				t.Fatal(err)
			}
			fresh, err := Load(t.Context(), manager.Stores, Config{})
			if err != nil {
				t.Fatal(err)
			}
			defer fresh.Close()
			got := fresh.Catalog()
			if len(got.Entries) != 0 || len(fresh.Skills()) != 0 || len(got.Packages) != 1 ||
				got.Packages[0].Status != agent.PackageRejected || got.Packages[0].Failure == nil || !attributed(got.Packages[0].Failure.Message) {
				t.Fatalf("startup failed to reject the whole invalid package: %+v", got)
			}
		})
	}
}

/* TestLoaderRechecksStartupAndReleasesRejectedLease covers new environment/registration failures. */
func TestLoaderRechecksStartupAndReleasesRejectedLease(t *testing.T) {
	for _, mode := range []string{"registration", "prerequisite", "resource"} {
		t.Run(mode, func(t *testing.T) {
			manager, _, project := loaderFixture(t)
			source := packageFixture(t, "fixture", "mixed")
			manifest := fixtureManifest(t, source)
			manager.Acquirer.Probe = acceptingProbe{}
			if mode == "registration" {
				manifest.Tools[0].Name = "changed"
			}
			if mode == "prerequisite" {
				manifest.Worker.Command = []string{"fox-missing-runtime-7cb641"}
			}
			writeFixtureManifest(t, source, manifest)
			installed := installFixture(t, manager, agent.ScopeProject, source)
			if mode == "resource" {
				if err := os.Remove(filepath.Join(project, ".foxharness", "package-cache", "fixture", installed.Record.Generation, "skills", "guide", "SKILL.md")); err != nil {
					t.Fatal(err)
				}
			}
			owner, err := Load(context.Background(), manager.Stores, Config{})
			if err != nil {
				t.Fatal(err)
			}
			defer owner.Close()
			catalog := owner.Catalog()
			if catalog.Packages[0].Status != agent.PackageRejected || len(catalog.Entries) != 0 || len(catalog.Tools) != 0 {
				t.Fatalf("startup accepted invalid content: %+v", catalog)
			}
			result, err := manager.Remove(context.Background(), agent.ScopeProject, "fixture")
			if err != nil || result.CleanupPending {
				t.Fatalf("rejected lease not released: %+v %v", result, err)
			}
		})
	}
}

/* TestLoaderActiveWorkerRemainsBoundAcrossUpdate checks old process/resource generation ownership. */
func TestLoaderActiveWorkerRemainsBoundAcrossUpdate(t *testing.T) {
	manager, _, _ := loaderFixture(t)
	source := packageFixture(t, "fixture", "worker")
	first := installFixture(t, manager, agent.ScopeProject, source)
	owner, err := Load(context.Background(), manager.Stores, Config{Callbacks: extension.HostCallbacks{RunStage: func(context.Context, extension.CoreRunRequest) (agent.RunResult, error) {
		return agent.RunResult{RunID: "old-host"}, nil
	}}})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if err := os.WriteFile(filepath.Join(source, "new-resource"), []byte("next startup"), 0600); err != nil {
		t.Fatal(err)
	}
	updated, err := manager.Update(context.Background(), agent.ScopeProject, "fixture", "")
	if err != nil {
		t.Fatal(err)
	}
	entry, _ := owner.Entry("fixture:run")
	result, err := entry.Worker.Invoke(context.Background(), extension.Invocation{InvocationID: "test", Token: "unique-test", SessionID: "session", Entry: "run", Arguments: json.RawMessage(`{}`)})
	if err != nil || string(result) != `"old-host"` || owner.Catalog().Packages[0].Generation != first.Record.Generation || updated.Record.Generation == first.Record.Generation {
		t.Fatalf("old worker changed: %s %v", result, err)
	}
	next, err := Load(context.Background(), manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	if next.Catalog().Packages[0].Generation != updated.Record.Generation {
		t.Fatal("new startup did not activate update")
	}
	if _, err := os.Stat(source); errors.Is(err, os.ErrNotExist) {
		t.Fatal("developer source deleted")
	}
}
