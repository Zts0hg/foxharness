package main

import (
	"bytes"
	"context"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/* packageCommandSource creates a developer-owned fixture without any model configuration. */
func packageCommandSource(t *testing.T) string {
	t.Helper()
	path := t.TempDir()
	if err := os.MkdirAll(filepath.Join(path, "skills", "sample"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		packageconfig.ManifestFile: `{"manifestVersion":1,"name":"sample","version":"1.0.0","hostApi":{"minInclusive":"1.0.0","maxExclusive":"2.0.0"},"skills":["skills"],"entries":[{"name":"run","kind":"skill","path":"skills/sample/SKILL.md"}]}`,
		"skills/sample/SKILL.md":   "---\ndescription: generic fixture\n---\nTask $ARGUMENTS",
	} {
		if err := os.WriteFile(filepath.Join(path, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

/* TestPackageCandidateConflict checks effective command names before replacing a selection. */
func TestPackageCandidateConflict(t *testing.T) {
	home, work, source := t.TempDir(), t.TempDir(), packageCommandSource(t)
	var out bytes.Buffer
	if err := runPackage(t.Context(), home, work, []string{"install", "--scope", "project", "--path", source}, &out); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(work, ".foxharness", "commands", "sample", "other.md")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("existing command"), 0600); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(source, packageconfig.ManifestFile)
	raw, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifest, bytes.Replace(raw, []byte(`"run"`), []byte(`"other"`), 1), 0600); err != nil {
		t.Fatal(err)
	}
	if err := runPackage(t.Context(), home, work, []string{"update", "sample", "--scope", "project"}, &out); err == nil || !strings.Contains(err.Error(), "sample:other") {
		t.Fatalf("expected existing command conflict, got %v", err)
	}
}

/* TestShadowedUserCandidateValidation checks that project precedence also applies to rejected project records. */
func TestShadowedUserCandidateValidation(t *testing.T) {
	work, source := t.TempDir(), packageCommandSource(t)
	var out bytes.Buffer
	if err := runPackage(t.Context(), t.TempDir(), work, []string{"install", "--scope", "project", "--path", source}, &out); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(work, ".foxharness", "commands", "sample", "run.md")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("existing command"), 0600); err != nil {
		t.Fatal(err)
	}
	/* This home has no installation receipt for the project's package. */
	home := t.TempDir()
	if err := runPackage(t.Context(), home, work, []string{"install", "--scope", "user", "--path", source}, &out); err != nil {
		t.Fatalf("shadowed user package conflicted with a project command: %v", err)
	}
	if err := os.WriteFile(filepath.Join(source, "skills", "sample", "SKILL.md"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := runPackage(t.Context(), home, work, []string{"update", "sample", "--scope", "user"}, &out); err == nil || !strings.Contains(err.Error(), "skill file is empty") {
		t.Fatalf("invalid shadowed user skill was not rejected: %v", err)
	}
}

/* TestPackageListChecksLegacyConflicts reports new static conflicts only for effective records. */
func TestPackageListChecksLegacyConflicts(t *testing.T) {
	home, work, source := t.TempDir(), t.TempDir(), packageCommandSource(t)
	var out bytes.Buffer
	for _, scope := range []string{"user", "project"} {
		if err := runPackage(t.Context(), home, work, []string{"install", "--scope", scope, "--path", source}, &out); err != nil {
			t.Fatal(err)
		}
	}
	dir := filepath.Join(work, ".foxharness", "commands")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "legacy.md")
	if err := os.WriteFile(path, []byte("---\naliases: [sample:run]\n---\nlegacy"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, conflict := range []bool{true, false} {
		status := "rejected"
		if !conflict {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			status = "pending"
		}
		out.Reset()
		if err := runPackage(t.Context(), home, work, []string{"list"}, &out); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "sample [project] version=1.0.0 status="+status) ||
			!strings.Contains(out.String(), "sample [user] version=1.0.0 status=pending") ||
			!strings.Contains(out.String(), "shadowed") || strings.Contains(out.String(), "sample:run") != conflict {
			t.Fatalf("legacy conflict=%v, list=%s", conflict, &out)
		}
	}
}

/* TestPackageListChecksConflictsAfterUnshadowing verifies both sides of a newly effective collision. */
func TestPackageListChecksConflictsAfterUnshadowing(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	run := func(args ...string) string {
		t.Helper()
		var out bytes.Buffer
		if err := runPackage(t.Context(), home, work, args, &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	install := func(scope, name, entry, skill string) {
		t.Helper()
		source := packageCommandSource(t)
		path := filepath.Join(source, packageconfig.ManifestFile)
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		raw = bytes.Replace(raw, []byte(`"sample"`), []byte(`"`+name+`"`), 1)
		raw = bytes.Replace(raw, []byte(`"run"`), []byte(`"`+entry+`"`), 1)
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(source, "skills", "sample", "SKILL.md"), []byte(skill), 0600); err != nil {
			t.Fatal(err)
		}
		run("install", "--scope", scope, "--path", source)
	}
	install("user", "sample", "run", "user skill")
	install("project", "sample", "other", "project skill")
	install("project", "guide", "help", "---\naliases: [sample:run]\n---\nGuide")
	run("update", "sample", "--scope", "user")
	if out := run("list"); strings.Count(out, "status=pending") != 3 || !strings.Contains(out, "shadowed") {
		t.Fatalf("shadowed entry participated in conflicts: %s", out)
	}
	run("remove", "sample", "--scope", "project")
	if out := run("list"); strings.Count(out, "status=rejected") != 2 || strings.Count(out, "sample:run") != 2 {
		t.Fatalf("effective collision was not reported for both packages: %s", out)
	}
}

/* TestPackageGitUsesWorkDir checks that a local Git source follows the explicit project directory. */
func TestPackageGitUsesWorkDir(t *testing.T) {
	names := []string{"demo"}
	if os.PathSeparator == '/' {
		names = append(names, "demo:one")
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			checkPackageGitWorkDir(t, name)
		})
	}
}

/* checkPackageGitWorkDir installs from a local repository outside the calling directory. */
func checkPackageGitWorkDir(t *testing.T, name string) {
	home, work := t.TempDir(), t.TempDir()
	source := filepath.Join(work, name)
	if err := os.Rename(packageCommandSource(t), source); err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	packageDeliveryGit(t, source, "init", "--quiet")
	packageDeliveryGit(t, source, "add", ".")
	packageDeliveryGit(t, source, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.test", "commit", "--quiet", "-m", "fixture")
	commit := packageDeliveryGit(t, source, "rev-parse", "HEAD")
	var out bytes.Buffer
	if err := runPackage(t.Context(), home, ".", []string{"--workdir", work, "install", "--scope", "project", "--git", "./" + name, "--revision", "HEAD"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), source) || !strings.Contains(out.String(), commit) {
		t.Fatalf("expected workdir source and pinned revision, got %s", &out)
	}
}

/* TestPackageUpdateAttributesGitFailure checks a failed fetch without disclosing the remote or arguments. */
func TestPackageUpdateAttributesGitFailure(t *testing.T) {
	home, work, source := t.TempDir(), t.TempDir(), packageCommandSource(t)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	packageDeliveryGit(t, source, "init", "--quiet")
	packageDeliveryGit(t, source, "add", ".")
	packageDeliveryGit(t, source, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.test", "commit", "--quiet", "-m", "fixture")
	var out bytes.Buffer
	if err := runPackage(t.Context(), home, work, []string{"install", "--scope", "user", "--git", source, "--revision", "HEAD"}, &out); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	err := runPackage(t.Context(), home, work, []string{"update", "sample", "--scope", "user", "--revision", "absent-ref"}, &out)
	if err == nil || !strings.Contains(err.Error(), "sample") || !strings.Contains(err.Error(), "Git acquisition") ||
		strings.Contains(err.Error()+out.String(), source) || strings.Contains(err.Error()+out.String(), "absent-ref") {
		t.Fatalf("unexpected Git update diagnostic: %v, output=%s", err, &out)
	}
}

/* TestPackageCommandsManageScopesAndRetainFailedUpdate exercises actual installation and static listing. */
func TestPackageCommandsManageScopesAndRetainFailedUpdate(t *testing.T) {
	home, work, source := t.TempDir(), t.TempDir(), packageCommandSource(t)
	var out bytes.Buffer
	run := func(args ...string) error {
		out.Reset()
		return runPackage(context.Background(), home, work, args, &out)
	}
	for _, scope := range []string{"user", "project"} {
		if err := run("install", "--scope", scope, "--path", source); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "next startup") {
			t.Fatal(out.String())
		}
	}
	if err := run("install", "--scope", "project", "--path", source); err == nil {
		t.Fatal("duplicate selected")
	}
	if err := run("list"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"user", "project", "shadowed", "pending", "1.0.0", source} {
		if !strings.Contains(out.String(), want) {
			t.Fatal(out.String())
		}
	}
	previous, err := os.ReadFile(filepath.Join(work, ".foxharness", "packages.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, packageconfig.ManifestFile), []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run("update", "sample", "--scope", "project"); err == nil {
		t.Fatal("invalid update accepted")
	} else if !strings.Contains(err.Error(), "sample") || !strings.Contains(err.Error(), "manifestVersion") {
		t.Errorf("update failure lost its package or condition: %v", err)
	}
	after, _ := os.ReadFile(filepath.Join(work, ".foxharness", "packages.json"))
	if !bytes.Equal(after, previous) {
		t.Fatal("failed update replaced selection")
	}
	if err := run("list"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "1.0.0") {
		t.Fatal("old selection lost")
	}
	for _, scope := range []string{"project", "user"} {
		if err := run("remove", "sample", "--scope", scope); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(source, packageconfig.ManifestFile)); err != nil {
		t.Fatal("original source removed")
	}
	if err := run("list"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "sample") {
		t.Fatal("selection remained")
	}
}
