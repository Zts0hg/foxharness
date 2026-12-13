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
