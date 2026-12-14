package slash

import (
	"os"
	"path/filepath"
	"testing"
)

/* TestFixedSkillsRemainSeparateFromStandaloneRefresh preserves startup content and legacy precedence. */
func TestFixedSkillsRemainSeparateFromStandaloneRefresh(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	dir := filepath.Join(work, ".foxharness", "skills", "same")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "SKILL.md")
	if err := os.WriteFile(path, []byte("---\ndescription: standalone\n---\nstandalone v1"), 0600); err != nil {
		t.Fatal(err)
	}
	r := NewRegistry(work).WithUserHome(home)
	if err := r.Load(); err != nil {
		t.Fatal(err)
	}
	fixed := &Command{Name: "aux", Type: CommandPrompt, Source: SourceProject, Content: "fixed v1", Frontmatter: Frontmatter{UserInvocable: true}}
	conditional := &Command{Name: "conditional", Type: CommandPrompt, Source: SourceProject, Content: "conditional", Frontmatter: Frontmatter{Paths: []string{"*.go"}, UserInvocable: false}}
	r.WithFixedSkills([]*Command{fixed, conditional, {Name: "same", Type: CommandPrompt, Source: SourceProject, Content: "package", Frontmatter: Frontmatter{UserInvocable: true}}})
	fixed.Content = "mutated by caller"
	if got, _ := r.Lookup("same"); got.Content != "standalone v1" {
		t.Fatal("package replaced same-scope standalone")
	}
	if got, _ := r.Lookup("aux"); got.Content != "fixed v1" {
		t.Fatal("startup content was mutable")
	}
	if _, ok := r.Lookup("conditional"); ok {
		t.Fatal("conditional activated early")
	}
	if got := r.CheckConditional(filepath.Join(work, "main.go")); len(got) != 1 || got[0] != "conditional" {
		t.Fatal(got)
	}
	if got, _ := r.Lookup("conditional"); got == nil || got.IsUserInvocable() || !got.IsModelInvocable() {
		t.Fatal("frontmatter not preserved")
	}
	if err := os.WriteFile(path, []byte("---\ndescription: standalone\n---\nstandalone v2"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := r.Refresh(); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.Lookup("same"); got.Content != "standalone v2" {
		t.Fatal("legacy refresh stopped")
	}
	if got, _ := r.Lookup("aux"); got == nil || got.Content != "fixed v1" {
		t.Fatal("refresh replaced package generation")
	}
	if got, _ := r.Lookup("conditional"); got == nil {
		t.Fatal("standalone refresh reset fixed activation")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := r.Refresh(); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.Lookup("same"); got == nil || got.Content != "package" {
		t.Fatal("fixed skill not exposed after standalone removal")
	}
}

/* TestFixedConditionalActivationUsesEffectiveSkill keeps notifications aligned with resolved precedence. */
func TestFixedConditionalActivationUsesEffectiveSkill(t *testing.T) {
	for _, tc := range []struct {
		name         string
		local, fixed CommandSource
		conditional  bool
		want         string
	}{
		{"higher_fixed_active", SourceUser, SourceProject, false, ""},
		{"higher_fixed_matches", SourceUser, SourceProject, true, "fixed"},
		{"same_scope_active", SourceProject, SourceProject, false, "local"},
		{"same_scope_matches", SourceProject, SourceProject, true, "local"},
		{"higher_standalone_active", SourceProject, SourceUser, false, "local"},
		{"higher_standalone_matches", SourceProject, SourceUser, true, "local"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := NewRegistry(t.TempDir()).WithoutDiscovery()
			r.Register(&Command{Name: "shared", Type: CommandPrompt, Source: tc.local, Description: "local", Frontmatter: Frontmatter{Paths: []string{"*.go"}}})
			fixed := &Command{Name: "shared", Type: CommandPrompt, Source: tc.fixed, Description: "fixed"}
			if tc.conditional {
				fixed.Frontmatter.Paths = []string{"*.go"}
			}
			r.WithFixedSkills([]*Command{fixed})
			var callbacks []*Command
			r.OnActivate(func(command *Command) { callbacks = append(callbacks, command) })
			path := filepath.Join(r.WorkDir(), "main.go")
			activated := r.CheckConditional(path)
			effective, ok := r.Lookup("shared")
			if !ok {
				t.Fatal("effective skill disappeared")
			}
			if tc.want == "" {
				if len(activated) != 0 || len(callbacks) != 0 || effective.Description != "fixed" {
					t.Fatalf("shadowed activation: names=%v callbacks=%v effective=%+v", activated, callbacks, effective)
				}
			} else if len(activated) != 1 || activated[0] != "shared" || len(callbacks) != 1 || callbacks[0] != effective || effective.Description != tc.want {
				t.Fatalf("activation differs from lookup: names=%v callbacks=%v effective=%+v", activated, callbacks, effective)
			}
			count := len(callbacks)
			if names := r.CheckConditional(path); len(names) != 0 || len(callbacks) != count {
				t.Fatal("matching the same path repeated activation")
			}
		})
	}
}
