package packageconfig

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

/* TestWalkSkillsRequiresExactSkillFilename retains nested skills below a lowercase document. */
func TestWalkSkillsRequiresExactSkillFilename(t *testing.T) {
	directory := t.TempDir()
	if err := os.MkdirAll(filepath.Join(directory, "skills/team/nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"skills/team/skill.md", "skills/team/nested/SKILL.md"} {
		if err := os.WriteFile(filepath.Join(directory, file), []byte("fixture"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	var names []string
	if err := WalkSkills(root, []string{"skills"}, func(resource, name string) error {
		names = append(names, name+"="+resource)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(names, []string{"team:nested=skills/team/nested/SKILL.md"}) {
		t.Fatalf("lowercase skill.md changed package skills: %v", names)
	}
}

/*
resourceFixture creates only test-owned resources; validation must execute none.
*/
func resourceFixture(t *testing.T) (string, Manifest) {
	t.Helper()
	directory := t.TempDir()
	for name, content := range map[string]string{
		"skills/explain/SKILL.md": "# Explain\nControlled instructions.",
		"prompts/context.md":      "Supplemental instructions.",
		"sample-worker":           "This is a resource fixture, not an executable program.",
	} {
		target := filepath.Join(directory, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	document := manifestDocument()
	document["entries"].([]any)[0].(map[string]any)["instructions"] = "prompts/context.md"
	document["worker"] = map[string]any{"command": []string{"./sample-worker"}}
	manifest, err := ParseManifest(manifestBytes(t, document))
	if err != nil {
		t.Fatal(err)
	}
	return directory, manifest
}

/*
TestValidateResourcesUsesOpenedRoot covers T006-S03 existing regular resources.
*/
func TestValidateResourcesUsesOpenedRoot(t *testing.T) {
	directory, manifest := resourceFixture(t)
	root, err := os.OpenRoot(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := ValidateResources(root, manifest); err != nil {
		t.Fatal(err)
	}
	manifest.Worker.Command = []string{"interpreter-not-installed", "script.py"}
	if err := ValidateResources(root, manifest); err != nil {
		t.Fatalf("resource validation must not look up interpreters: %v", err)
	}
}

/*
TestValidateResourcesRejectsMissingAndNonregularFiles freezes pre-effect checks.
*/
func TestValidateResourcesRejectsMissingAndNonregularFiles(t *testing.T) {
	for _, name := range []string{"missing_skill", "skill_is_directory", "missing_instructions", "missing_worker", "skill_root_is_file"} {
		t.Run(name, func(t *testing.T) {
			directory, manifest := resourceFixture(t)
			switch name {
			case "missing_skill":
				if err := os.Remove(filepath.Join(directory, "skills/explain/SKILL.md")); err != nil {
					t.Fatal(err)
				}
			case "skill_is_directory":
				target := filepath.Join(directory, "skills/explain/SKILL.md")
				if err := os.Remove(target); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(target, 0o700); err != nil {
					t.Fatal(err)
				}
			case "missing_instructions":
				manifest.Entries[0].Instructions = "prompts/missing.md"
			case "missing_worker":
				manifest.Worker.Command[0] = "./missing-worker"
			case "skill_root_is_file":
				manifest.Skills = []string{"sample-worker"}
				manifest.Entries = nil
			}
			root, err := os.OpenRoot(directory)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			if err := ValidateResources(root, manifest); err == nil {
				t.Fatal("invalid resource accepted")
			}
		})
	}
	if err := ValidateResources(nil, Manifest{}); err == nil {
		t.Fatal("nil opened root accepted")
	}
}

/*
TestValidateResourcesRejectsEscapingLinks confines resolution to the opened root.
*/
func TestValidateResourcesRejectsEscapingLinks(t *testing.T) {
	directory, manifest := resourceFixture(t)
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte("outside resource"), 0o600); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(directory, "skills/explain/SKILL.md")
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, target); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := ValidateResources(root, manifest); err == nil {
		t.Fatal("escaping symlink accepted")
	}
}
