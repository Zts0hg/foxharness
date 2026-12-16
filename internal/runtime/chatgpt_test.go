package runtime

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/* TestPlanPrivatePrompt uses the actual instruction, skill and working memory loaders. */
func TestPlanPrivatePrompt(t *testing.T) {
	for _, name := range []string{"AGENTS.md", ".foxharness/skills/demo/SKILL.md", "memory.md"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			db := filepath.Join(dir, ".foxharness", "chatgpt", "accounts.json")
			link := filepath.Join(dir, name)
			for _, p := range []string{link, db} {
				if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(db, []byte("untrusted-fixture-grant"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(db, link); err != nil {
				t.Skip(err)
			}
			c := NewPromptCollector(dir)
			msg := "please proceed"
			if strings.HasSuffix(name, "SKILL.md") {
				msg = "$demo"
			}
			if name == "memory.md" {
				c = c.WithMemory(link)
			}
			got, err := c.compose(msg)
			if err == nil || strings.Contains(got, "untrusted-fixture-grant") {
				t.Error("accepted linked account file")
			}
		})
	}
}

/* TestOptionalPromptLink treats a missing link target just like an absent optional file. */
func TestOptionalPromptLink(t *testing.T) {
	for _, name := range []string{"AGENTS.md", "memory.md"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			link := filepath.Join(dir, name)
			if err := os.Symlink("generated.md", link); err != nil {
				t.Skip(err)
			}
			c := NewPromptCollector(dir)
			if name == "memory.md" {
				c = c.WithMemory(link)
			}
			if body, err := c.compose("hello"); err != nil || body == "" {
				t.Fatal("missing optional file blocked the prompt", err)
			}
			if err := os.WriteFile(filepath.Join(dir, "generated.md"), []byte("generated instruction"), 0600); err != nil {
				t.Fatal(err)
			}
			if body, err := c.compose("hello"); err != nil || !strings.Contains(body, "generated instruction") {
				t.Fatal("linked document ignored", err)
			}
		})
	}
}
