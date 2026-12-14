package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/internal/app"
	"github.com/Zts0hg/foxharness/internal/llmconfig"
	"github.com/Zts0hg/foxharness/internal/provider"
	"github.com/Zts0hg/foxharness/internal/tui"
)

/* packageProjectDirectories creates both repository and worktree marker forms. */
func packageProjectDirectories(t *testing.T, worktree bool) (string, string) {
	t.Helper()
	root := t.TempDir()
	marker := filepath.Join(root, ".git")
	var err error
	if worktree {
		err = os.WriteFile(marker, []byte("gitdir: external-test-marker\n"), 0600)
	} else {
		err = os.Mkdir(marker, 0700)
	}
	if err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "src", "nested")
	if err := os.MkdirAll(nested, 0700); err != nil {
		t.Fatal(err)
	}
	return root, nested
}

/* TestPackageCommandsShareRepositorySelection checks project management from nested directories. */
func TestPackageCommandsShareRepositorySelection(t *testing.T) {
	for _, worktree := range []bool{false, true} {
		t.Run(map[bool]string{false: "repository", true: "worktree"}[worktree], func(t *testing.T) {
			root, nested := packageProjectDirectories(t, worktree)
			home, source := t.TempDir(), packageCommandSource(t)
			var out bytes.Buffer
			for _, scope := range []string{"user", "project"} {
				if err := runPackage(context.Background(), home, nested, []string{"install", "--scope", scope, "--path", source}, &out); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := os.Stat(filepath.Join(root, ".foxharness", "packages.json")); err != nil {
				t.Fatalf("root selection missing: %v", err)
			}
			if _, err := os.Stat(filepath.Join(nested, ".foxharness", "packages.json")); !os.IsNotExist(err) {
				t.Fatalf("nested project selection created: %v", err)
			}
			var parentList, childList bytes.Buffer
			if err := runPackage(context.Background(), home, root, []string{"list"}, &parentList); err != nil {
				t.Fatal(err)
			}
			if err := runPackage(context.Background(), home, nested, []string{"list"}, &childList); err != nil {
				t.Fatal(err)
			}
			if parentList.String() != childList.String() || !strings.Contains(childList.String(), "shadowed") {
				t.Fatalf("root=%s nested=%s", parentList.String(), childList.String())
			}
		})
	}
}

/* TestTUIStartupLoadsRepositoryPackagesFromNestedWorkdir checks actual interactive composition. */
func TestTUIStartupLoadsRepositoryPackagesFromNestedWorkdir(t *testing.T) {
	for _, worktree := range []bool{false, true} {
		t.Run(map[bool]string{false: "repository", true: "worktree"}[worktree], func(t *testing.T) {
			root, nested := packageProjectDirectories(t, worktree)
			home := t.TempDir()
			t.Setenv("HOME", home)
			installTUIScenarioFixture(t, home, root, "skill")
			cfg := foxConfig{WorkDir: nested, Model: "fixture", MaxTurns: 3, ResolvedLLM: llmconfig.ResolvedConfig{Protocol: "openai", BaseURL: "https://example.test", Model: "fixture"}}
			startup, err := newTUIStartupWithProviderFactory(context.Background(), cfg, tui.Interactions{Permissions: denyPermissionPort{}, Questions: cancelQuestionPort{}, PlanReview: cancelPlanPort{}}, func(llmconfig.ResolvedConfig) (provider.LLMProvider, error) { return &targetTUIProvider{}, nil }, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer startup.Close(context.Background())
			catalog := startup.Application.(app.ScenarioApplication).ScenarioCatalog()
			if len(catalog.Entries) != 1 || catalog.Entries[0].ID != "fixture:run" || catalog.Packages[0].Scope != "project" {
				t.Fatalf("catalog=%+v", catalog)
			}
		})
	}
}
