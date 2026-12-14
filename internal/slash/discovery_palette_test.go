package slash

import (
	"path/filepath"
	"reflect"
	"testing"
)

/* TestDiscoveryRequiresExactSkillFilename preserves namespaces on case-insensitive filesystems. */
func TestDiscoveryRequiresExactSkillFilename(t *testing.T) {
	for _, config := range []string{".claude", ".foxharness"} {
		t.Run(config, func(t *testing.T) {
			home := t.TempDir()
			for _, file := range []string{
				"commands/team/skill.md", "commands/team/build.md",
				"skills/group/skill.md", "skills/group/nested/SKILL.md",
			} {
				writeFile(t, filepath.Join(home, config, file), "fixture")
			}
			commands, _, err := DiscoverCommands("", home)
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, command := range commands {
				names = append(names, command.Name)
			}
			if !reflect.DeepEqual(names, []string{"group:nested", "team:build", "team:skill"}) {
				t.Fatalf("lowercase skill.md changed namespace discovery: %v", names)
			}
		})
	}
}

/* TestDiscoveryExcludesHiddenAndSupportingFiles distinguishes command namespaces from skill resources. */
func TestDiscoveryExcludesHiddenAndSupportingFiles(t *testing.T) {
	for _, config := range []string{".claude", ".foxharness"} {
		for _, kind := range []string{"commands", "skills"} {
			t.Run(config+"/"+kind, func(t *testing.T) {
				home, project := t.TempDir(), t.TempDir()
				for _, root := range []string{home, project} {
					base := filepath.Join(root, config, kind)
					for _, file := range []string{
						".trash/old/disabled/SKILL.md", "namespace/.cache/hidden/SKILL.md",
						".hidden.md", "namespace/.hidden.md",
						"namespace/live/SKILL.md", "namespace/live/README.md",
						"namespace/live/examples/nested/SKILL.md", "namespace/live/references/guide.md",
					} {
						writeFile(t, filepath.Join(base, file), "fixture")
					}
				}
				user, local, err := DiscoverCommands(project, home)
				if err != nil {
					t.Fatal(err)
				}
				for scope, commands := range map[string][]*Command{"user": user, "project": local} {
					var names []string
					for _, command := range commands {
						names = append(names, command.Name)
					}
					if !reflect.DeepEqual(names, []string{"namespace:live"}) {
						t.Errorf("%s discovered supporting/hidden files: %v", scope, names)
					}
				}
			})
		}
	}
}
