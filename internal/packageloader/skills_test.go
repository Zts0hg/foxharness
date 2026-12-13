package packageloader

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Zts0hg/foxharness/internal/slash"
	"github.com/Zts0hg/foxharness/internal/slash/skilltool"
	"github.com/Zts0hg/foxharness/internal/toolprotocol"
)

/* TestAuxiliarySkillsMountWithoutPublishingAdditionalEntries uses the actual loaded fixed resources. */
func TestAuxiliarySkillsMountWithoutPublishingAdditionalEntries(t *testing.T) {
	manager, home, project := loaderFixture(t)
	source := packageFixture(t, "sample", "skill")
	installFixture(t, manager, "project", source)
	owner, err := Load(context.Background(), manager.Stores, Config{ReservedCommands: []string{"guide"}})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if owner.Catalog().Packages[0].Status != "enabled" {
		t.Fatal("auxiliary skill incorrectly used programmatic conflict policy")
	}
	r := slash.NewRegistry(project).WithUserHome(home)
	if err := r.Load(); err != nil {
		t.Fatal(err)
	}
	r.WithFixedSkills(owner.Skills())
	cmd, ok := r.Lookup("guide")
	if !ok || cmd.Content != "Original fixture $ARGUMENTS" {
		t.Fatalf("missing skill: %+v", cmd)
	}
	if len(owner.Catalog().Entries) != 1 || owner.Catalog().Entries[0].ID != "sample:guide" {
		t.Fatal("auxiliary skill became another public entry")
	}
}

/* auxiliaryFork records the tool restriction received by the child runner. */
type auxiliaryFork struct{ allowed []string }

/* Run retains the distinction between inheritance and an empty tool selection. */
func (f *auxiliaryFork) Run(_ context.Context, task, _ string, allowed []string) (string, error) {
	f.allowed = allowed
	return task, nil
}

/* TestAuxiliarySkillEmptyTools covers raw slash execution and model-requested forks. */
func TestAuxiliarySkillEmptyTools(t *testing.T) {
	for _, mode := range []string{"inline", "fork"} {
		t.Run(mode, func(t *testing.T) {
			manager, _, project := loaderFixture(t)
			source := packageFixture(t, "sample", "skill")
			body := "---\ncontext: " + mode + "\nallowed-tools: []\naliases: [inspect]\n---\nCheck $0"
			if err := os.WriteFile(filepath.Join(source, "skills", "guide", "SKILL.md"), []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
			installFixture(t, manager, "project", source)
			owner, err := Load(t.Context(), manager.Stores, Config{})
			if err != nil {
				t.Fatal(err)
			}
			defer owner.Close()
			registry := slash.NewRegistry(project).WithoutDiscovery().WithFixedSkills(owner.Skills())
			cmd, ok := registry.Lookup("inspect")
			if !ok || cmd.Frontmatter.AllowedTools == nil || len(cmd.Frontmatter.AllowedTools) != 0 {
				t.Fatalf("lost empty selection in package registry: %+v", cmd)
			}
			child := &auxiliaryFork{}
			executor := slash.NewExecutor(slash.WithForkRunner(child))
			result, err := executor.Execute(t.Context(), cmd, `"two words"`, "")
			if err != nil || result.Content != "Check two words" || result.Fork != (mode == "fork") {
				t.Fatalf("slash execution: %+v %v", result, err)
			}
			allowed := result.AllowedTools
			if result.Fork {
				allowed = child.allowed
			}
			if allowed == nil || len(allowed) != 0 {
				t.Errorf("slash allowed tools = %#v, want explicit empty", allowed)
			}
			if mode == "fork" {
				tool := skilltool.NewSkillTool(registry, executor, nil)
				ctx := toolprotocol.WithCapabilities(t.Context(), []string{"skill", "read_file"})
				output, err := tool.Execute(ctx, []byte(`{"name":"guide","arguments":"model"}`))
				if err != nil || output != "Check model" || child.allowed == nil || len(child.allowed) != 0 {
					t.Errorf("model fork: output=%q allowed=%#v err=%v", output, child.allowed, err)
				}
			}
		})
	}
}
