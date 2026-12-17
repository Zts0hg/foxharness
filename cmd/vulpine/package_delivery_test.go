package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/app"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/packageconfig"
	"github.com/Zts0hg/vulpine/internal/provider"
	"github.com/Zts0hg/vulpine/internal/testsupport/hermetic"
	"github.com/Zts0hg/vulpine/internal/tui"
)

/* TestPackageCLIIndependentDelivery uses one unchanged Vulpine binary without model credentials. */
func TestPackageCLIIndependentDelivery(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "vulpine")
	build := exec.Command("go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("Vulpine build: %v\n%s", err, output)
	}
	bytesBefore, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	digestBefore := sha256.Sum256(bytesBefore)
	worker := filepath.Join(t.TempDir(), "worker")
	build = exec.Command("go", "build", "-o", worker, "../../internal/testsupport/scenariofixture/worker")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("worker build: %v\n%s", err, output)
	}
	workerBytes, err := os.ReadFile(worker)
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"local", "git"} {
		for _, scope := range []string{"project", "user"} {
			t.Run(kind+"/"+scope, func(t *testing.T) {
				home, work, source := t.TempDir(), t.TempDir(), packageCommandSource(t)
				t.Setenv("HOME", home)
				manifest := packageconfig.Manifest{ManifestVersion: 1, Name: "fixture", Version: "1.0.0", HostAPI: packageconfig.VersionRange{MinInclusive: "1.0.0", MaxExclusive: "2.0.0"}, Skills: []string{"skills"}, Worker: &packageconfig.Worker{Command: []string{"./worker", "--two-stage"}}, Entries: []packageconfig.Entry{{Name: "run", Kind: "worker", ArgumentsSchema: json.RawMessage(`{"type":"object"}`)}}, Tools: []packageconfig.Tool{{Name: "echo", InputSchema: json.RawMessage(`{"type":"object"}`)}}}
				writeManifest := func() {
					raw, _ := json.Marshal(manifest)
					if err := os.WriteFile(filepath.Join(source, packageconfig.ManifestFile), raw, 0600); err != nil {
						t.Fatal(err)
					}
				}
				writeManifest()
				if err := os.WriteFile(filepath.Join(source, "worker"), workerBytes, 0700); err != nil {
					t.Fatal(err)
				}
				git := func(args ...string) string { return packageDeliveryGit(t, source, args...) }
				if kind == "git" {
					git("init", "--quiet")
					git("add", ".")
					git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.test", "commit", "--quiet", "-m", "fixture v1")
				}
				run := func(args ...string) (string, error) {
					c := exec.Command(binary, append([]string{"package"}, args...)...)
					c.Dir = work
					c.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH"), "TMPDIR=" + os.TempDir(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
					out, err := c.CombinedOutput()
					return string(out), err
				}
				install := []string{"install", "--scope", scope, "--path", source}
				if kind == "git" {
					install = []string{"install", "--scope", scope, "--git", source, "--revision", git("rev-parse", "HEAD")}
				}
				if out, err := run(install...); err != nil {
					t.Fatalf("install: %v\n%s", err, out)
				}
				start := func() tui.Startup {
					cfg := vulpineConfig{WorkDir: work, Model: "fixture", MaxTurns: 3, ResolvedLLM: llmconfig.ResolvedConfig{Protocol: "openai", BaseURL: "https://example.test", Model: "fixture"}}
					s, err := newTUIStartupWithProviderFactory(context.Background(), cfg, tui.Interactions{Permissions: allowMCPPort{}, Questions: cancelQuestionPort{}, PlanReview: cancelPlanPort{}}, func(llmconfig.ResolvedConfig) (provider.LLMProvider, error) { return &targetTUIProvider{}, nil }, nil)
					if err != nil {
						t.Fatal(err)
					}
					return s
				}
				old := start()
				defer old.Close(context.Background())
				oldCatalog := old.Application.(app.ScenarioApplication).ScenarioCatalog()
				if skill, ok := old.Registry.Lookup("sample"); !ok || !strings.Contains(skill.Content, "Task") {
					t.Fatal("package auxiliary skill was not mounted")
				}
				if len(oldCatalog.Packages) != 1 || oldCatalog.Packages[0].Status != "enabled" {
					t.Fatalf("startup: %+v", oldCatalog)
				}
				manifest.Version = "1.1.0"
				writeManifest()
				if err := os.WriteFile(filepath.Join(source, "skills", "sample", "SKILL.md"), []byte("---\ndescription: updated\n---\nUpdated auxiliary skill"), 0600); err != nil {
					t.Fatal(err)
				}
				update := []string{"update", "fixture", "--scope", scope}
				if kind == "git" {
					git("add", ".")
					git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.test", "commit", "--quiet", "-m", "fixture v2")
					update = append(update, "--revision", git("rev-parse", "HEAD"))
				}
				if out, err := run(update...); err != nil {
					t.Fatalf("update: %v\n%s", err, out)
				}
				unchanged := old.Application.(app.ScenarioApplication).ScenarioCatalog().Packages[0]
				if err := old.Registry.Refresh(); err != nil {
					t.Fatal(err)
				}
				if skill, _ := old.Registry.Lookup("sample"); skill == nil || !strings.Contains(skill.Content, "Task") {
					t.Fatal("standalone refresh activated pending package update")
				}
				if unchanged.ActiveGeneration != oldCatalog.Packages[0].ActiveGeneration || unchanged.Version != "1.0.0" {
					t.Fatal("active host switched generation")
				}
				if out, err := run("list"); err != nil || !strings.Contains(out, "1.1.0") || !strings.Contains(out, "pending") || strings.Contains(out, " active=") {
					t.Fatalf("list invented live state: %v\n%s", err, out)
				}
				fresh := start()
				freshCatalog := fresh.Application.(app.ScenarioApplication).ScenarioCatalog()
				if skill, _ := fresh.Registry.Lookup("sample"); skill == nil || skill.Content != "Updated auxiliary skill" {
					t.Fatal("new startup lost updated auxiliary resource")
				}
				if freshCatalog.Packages[0].Version != "1.1.0" || freshCatalog.Packages[0].ActiveGeneration == unchanged.ActiveGeneration {
					t.Fatal("new startup did not activate update")
				}
				if err := fresh.Close(context.Background()); err != nil {
					t.Fatal(err)
				}
				if out, err := run("remove", "fixture", "--scope", scope); err != nil || !strings.Contains(out, "removed=true") {
					t.Fatalf("remove: %v\n%s", err, out)
				}
				result, err := old.Application.(app.ScenarioApplication).InvokeScenario(context.Background(), app.ScenarioCommand{EntryID: "fixture:run", Arguments: json.RawMessage(`{}`)}, nil)
				if err != nil || len(result.Runs) != 2 {
					t.Fatalf("active removed generation failed: %+v %v", result, err)
				}
				if _, err := os.Stat(filepath.Join(source, "worker")); err != nil {
					t.Fatal("original worker removed")
				}
				if out, err := run("install", "--scope", scope, "--path", filepath.Join(source, "missing")); err == nil || !strings.Contains(out, "not changed") {
					t.Fatalf("first failure: %v\n%s", err, out)
				}
			})
		}
	}
	bytesAfter, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	digestAfter := sha256.Sum256(bytesAfter)
	if digestBefore != digestAfter {
		t.Fatal("Vulpine executable changed")
	}
	t.Logf("unchanged Vulpine SHA-256: %s", hex.EncodeToString(digestAfter[:]))
}

/* TestPackageListReportsStaticRejectionWithoutActivatingOrFallingBack exposes corrupt selections. */
func TestPackageListReportsStaticRejectionWithoutActivatingOrFallingBack(t *testing.T) {
	home, work, source := t.TempDir(), t.TempDir(), packageCommandSource(t)
	var out bytes.Buffer
	for _, scope := range []string{"user", "project"} {
		if err := runPackage(context.Background(), home, work, []string{"install", "--scope", scope, "--path", source}, &out); err != nil {
			t.Fatal(err)
		}
	}
	stores, err := packageconfig.OpenStores(home, work)
	if err != nil {
		t.Fatal(err)
	}
	defer stores.Close()
	snapshot, err := stores.SnapshotLeased(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	selected := snapshot.Selections[0]
	if selected.Scope != agent.ScopeProject {
		t.Fatal("wrong selection")
	}
	if err := selected.Root.WriteFile(packageconfig.ManifestFile, []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	snapshot.Close()
	out.Reset()
	if err := runPackage(context.Background(), home, work, []string{"list"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "[project] version=1.0.0 status=rejected") || !strings.Contains(out.String(), "shadowed") {
		t.Fatal(out.String())
	}
}

/* packageDeliveryGit prepares only the temporary delivery source repository. */
func packageDeliveryGit(t *testing.T, source string, args ...string) string {
	t.Helper()
	command := exec.Command("git", args...)
	command.Dir = source
	home := t.TempDir()
	/* Dir alone does not isolate Git's repository, index or object database. */
	command.Env = []string{
		"HOME=" + home, "TMPDIR=" + home, "PATH=" + os.Getenv("PATH"),
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull, "LC_ALL=C",
	}
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %q: %v\n%s", args, err, output)
	}
	return strings.TrimSpace(string(output))
}

/* snapshotDeliveryCaller captures all caller bytes and modes, including index, refs and objects. */
func snapshotDeliveryCaller(t *testing.T, dir string) map[string]string {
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
		digest := sha256.Sum256(data)
		snapshot[relative] = info.Mode().String() + "\x00" + hex.EncodeToString(digest[:])
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

/* TestPackageDeliveryGitPreservesCallerRepository prevents delivery fixture commands from inheriting a caller's repository authority. */
func TestPackageDeliveryGitPreservesCallerRepository(t *testing.T) {
	for _, kind := range []string{"clean", "directory", "worktree", "index", "objects", "common", "alternate_objects", "inline_configuration"} {
		t.Run(kind, func(t *testing.T) {
			ctx := context.Background()
			caller, err := hermetic.NewLocalGitRepository(ctx, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(caller.Dir, "sentinel.txt"), []byte("caller-owned data\n"), 0600); err != nil {
				t.Fatal(err)
			}
			for _, args := range [][]string{{"add", "."}, {"commit", "-m", "caller sentinel"}} {
				if _, err := caller.Git(ctx, args...); err != nil {
					t.Fatal(err)
				}
			}
			before := snapshotDeliveryCaller(t, caller.Dir)
			t.Cleanup(func() {
				if !maps.Equal(before, snapshotDeliveryCaller(t, caller.Dir)) {
					t.Error("delivery fixture changed caller worktree or Git metadata")
				}
			})
			gitDir := filepath.Join(caller.Dir, ".git")
			switch kind {
			case "directory":
				t.Setenv("GIT_DIR", gitDir)
			case "worktree":
				t.Setenv("GIT_WORK_TREE", caller.Dir)
			case "index":
				t.Setenv("GIT_INDEX_FILE", filepath.Join(gitDir, "index"))
			case "objects":
				t.Setenv("GIT_OBJECT_DIRECTORY", filepath.Join(gitDir, "objects"))
			case "common":
				t.Setenv("GIT_COMMON_DIR", gitDir)
			case "alternate_objects":
				t.Setenv("GIT_ALTERNATE_OBJECT_DIRECTORIES", filepath.Join(gitDir, "objects"))
			case "inline_configuration":
				t.Setenv("GIT_CONFIG_COUNT", "1")
				t.Setenv("GIT_CONFIG_KEY_0", "core.worktree")
				t.Setenv("GIT_CONFIG_VALUE_0", caller.Dir)
			}
			source := packageCommandSource(t)
			packageDeliveryGit(t, source, "init", "--quiet")
			packageDeliveryGit(t, source, "add", ".")
			packageDeliveryGit(t, source, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.test", "commit", "--quiet", "-m", "fixture source")
			if info, err := os.Stat(filepath.Join(source, ".git")); err != nil || !info.IsDir() {
				t.Fatalf("fixture lacks its own repository: %v", err)
			}
			manifest, err := os.ReadFile(filepath.Join(source, packageconfig.ManifestFile))
			if err != nil {
				t.Fatal(err)
			}
			if got := packageDeliveryGit(t, source, "show", "HEAD:"+packageconfig.ManifestFile); got != strings.TrimSpace(string(manifest)) {
				t.Fatalf("fixture commit does not contain its own source: %s", got)
			}
		})
	}
}
