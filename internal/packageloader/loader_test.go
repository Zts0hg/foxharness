package packageloader

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/packageinstall"
)

/* loaderFixture owns isolated user/project storage and real candidate probing. */
func loaderFixture(t *testing.T) (*packageinstall.Manager, string, string) {
	t.Helper()
	home, project := t.TempDir(), t.TempDir()
	stores, err := packageconfig.OpenStores(home, project)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stores.Close() })
	return &packageinstall.Manager{Stores: stores, Acquirer: packageinstall.Acquirer{Probe: CandidateProbe{}}}, home, project
}

/* packageFixture writes a generic package, optionally with an independent worker binary. */
func packageFixture(t *testing.T, name, kind string) string {
	t.Helper()
	source := t.TempDir()
	manifest := packageconfig.Manifest{ManifestVersion: 1, Name: name, Version: "1.0.0", HostAPI: packageconfig.VersionRange{MinInclusive: "1.0.0", MaxExclusive: "2.0.0"}}
	if kind == "skill" || kind == "mixed" {
		manifest.Skills = []string{"skills"}
		manifest.Entries = append(manifest.Entries, packageconfig.Entry{Name: "guide", Kind: "skill", Path: "skills/guide/SKILL.md"})
		if err := os.MkdirAll(filepath.Join(source, "skills", "guide"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(source, "skills", "guide", "SKILL.md"), []byte("---\ndescription: fixture guide\n---\nOriginal fixture $ARGUMENTS"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if kind != "skill" {
		binary := filepath.Join(source, "worker")
		build := exec.Command("go", "build", "-o", binary, "../testsupport/scenariofixture/worker")
		if output, err := build.CombinedOutput(); err != nil {
			t.Fatalf("fixture worker: %v\n%s", err, output)
		}
		manifest.Worker = &packageconfig.Worker{Command: []string{"./worker"}}
		if name != "fixture" {
			manifest.Worker.Command = append(manifest.Worker.Command, "--package="+name)
		}
		manifest.Tools = []packageconfig.Tool{{Name: "echo", InputSchema: json.RawMessage(`{"type":"object"}`)}}
		if kind == "tool" {
			manifest.Worker.Command = append(manifest.Worker.Command, "--tool-only")
		} else {
			manifest.Entries = append(manifest.Entries, packageconfig.Entry{Name: "run", Kind: "worker", ArgumentsSchema: json.RawMessage(`{"type":"object"}`)})
		}
	}
	writeFixtureManifest(t, source, manifest)
	return source
}

/* writeFixtureManifest serializes only test-owned declaration bytes. */
func writeFixtureManifest(t *testing.T, source string, manifest packageconfig.Manifest) {
	t.Helper()
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, packageconfig.ManifestFile), raw, 0600); err != nil {
		t.Fatal(err)
	}
}

/* installFixture commits one test-owned package through actual installation. */
func installFixture(t *testing.T, manager *packageinstall.Manager, scope agent.Scope, source string) packageinstall.Change {
	t.Helper()
	result, err := manager.Install(context.Background(), scope, agent.PackageSource{Kind: agent.SourceLocal, Path: source})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

/* TestLoaderActivatesSupportedPackageForms covers T015-S01 real startup validation. */
func TestLoaderActivatesSupportedPackageForms(t *testing.T) {
	for _, kind := range []string{"skill", "worker", "mixed", "tool"} {
		t.Run(kind, func(t *testing.T) {
			manager, _, _ := loaderFixture(t)
			source := packageFixture(t, "fixture", kind)
			installFixture(t, manager, agent.ScopeProject, source)
			owner, err := Load(context.Background(), manager.Stores, Config{})
			if err != nil {
				t.Fatal(err)
			}
			defer owner.Close()
			catalog := owner.Catalog()
			if len(catalog.Packages) != 1 || catalog.Packages[0].Status != agent.PackageEnabled {
				t.Fatalf("catalog=%+v", catalog)
			}
			if kind == "skill" {
				if len(catalog.Tools) != 0 {
					t.Fatal("skill-only package started tools")
				}
				entry, ok := owner.Entry("fixture:guide")
				if !ok || entry.Skill == nil || entry.Worker != nil {
					t.Fatalf("skill entry=%+v/%v", entry, ok)
				}
			} else {
				if len(catalog.Tools) != 1 {
					t.Fatalf("worker tools=%v", catalog.Tools)
				}
			}
			if kind == "tool" && len(catalog.Entries) != 0 {
				t.Fatal("tool-only package invented a public entry")
			}
		})
	}
}

/* TestLoaderProjectPrecedenceAndFixedGeneration covers T015-S02/S04 without fallback. */
func TestLoaderProjectPrecedenceAndFixedGeneration(t *testing.T) {
	manager, _, project := loaderFixture(t)
	userSource := packageFixture(t, "sample", "skill")
	projectSource := packageFixture(t, "sample", "skill")
	installFixture(t, manager, agent.ScopeUser, userSource)
	selected := installFixture(t, manager, agent.ScopeProject, projectSource)
	owner, err := Load(context.Background(), manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if info := owner.Catalog().Packages[0]; info.Scope != agent.ScopeProject {
		t.Fatalf("wrong scope: %+v", info)
	}
	entry, ok := owner.Entry("sample:guide")
	if !ok {
		t.Fatal("missing entry")
	}
	original := entry.Skill.Content
	if err := os.WriteFile(filepath.Join(projectSource, "skills", "guide", "SKILL.md"), []byte("Updated fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	updated, err := manager.Update(context.Background(), agent.ScopeProject, "sample", "")
	if err != nil {
		t.Fatal(err)
	}
	entry, _ = owner.Entry("sample:guide")
	if entry.Skill.Content != original || owner.Catalog().Packages[0].Generation != selected.Record.Generation {
		t.Fatal("active catalog followed management update")
	}
	manifest := filepath.Join(project, ".foxharness", "package-cache", "sample", updated.Record.Generation, packageconfig.ManifestFile)
	if err := os.WriteFile(manifest, []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	rejected, err := Load(context.Background(), manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer rejected.Close()
	catalog := rejected.Catalog()
	if len(catalog.Packages) != 1 || catalog.Packages[0].Status != agent.PackageRejected || catalog.Packages[0].Scope != agent.ScopeProject || len(catalog.Entries) != 0 {
		t.Fatalf("invalid project fell back: %+v", catalog)
	}
}

/* TestAuxiliarySkillExactTools checks the tool ceiling of a package skill in the ordinary registry. */
func TestAuxiliarySkillExactTools(t *testing.T) {
	manager, _, _ := loaderFixture(t)
	source := packageFixture(t, "demo", "skill")
	if err := os.WriteFile(filepath.Join(source, "skills", "guide", "SKILL.md"), []byte("---\nallowed-tools: [send-Note]\n---\nRun"), 0600); err != nil {
		t.Fatal(err)
	}
	installFixture(t, manager, agent.ScopeProject, source)
	owner, err := Load(t.Context(), manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	skills := owner.Skills()
	if len(skills) != 1 {
		t.Fatalf("skills=%v", skills)
	}
	if allowed := skills[0].Frontmatter.AllowedTools; len(allowed) != 1 || allowed[0] != "send-Note" {
		t.Fatalf("allowed=%v", allowed)
	}
}

/* TestLoaderRejectsConflictsAndIncompatibility covers visible whole-package rejection. */
func TestLoaderRejectsConflictsAndIncompatibility(t *testing.T) {
	manager, _, _ := loaderFixture(t)
	source := packageFixture(t, "fixture", "mixed")
	installFixture(t, manager, agent.ScopeProject, source)
	for _, config := range []Config{{ReservedCommands: []string{"fixture:run"}}, {ReservedTools: []string{"fxp_fixture__echo"}}, {HostVersion: "2.0.0"}} {
		owner, err := Load(context.Background(), manager.Stores, config)
		if err != nil {
			t.Fatal(err)
		}
		catalog := owner.Catalog()
		if len(catalog.Packages) != 1 || catalog.Packages[0].Status != agent.PackageRejected || catalog.Packages[0].Failure == nil || len(catalog.Entries) != 0 || len(catalog.Tools) != 0 {
			t.Errorf("partial/conflicting activation: %+v", catalog)
		}
		if err := owner.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
