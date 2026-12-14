package agenthost

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
)

/* TestPublicHostResolvesProjectScopeWithoutChangingWorkdir checks the actual constructor and override. */
func TestPublicHostResolvesProjectScopeWithoutChangingWorkdir(t *testing.T) {
	for _, mode := range []string{"repository", "worktree", "explicit", "outside"} {
		t.Run(mode, func(t *testing.T) {
			config := embeddedConfig(t, "http://127.0.0.1:1")
			root := config.WorkDir
			if mode != "outside" {
				marker := filepath.Join(root, ".git")
				var err error
				if mode == "worktree" {
					err = os.WriteFile(marker, []byte("gitdir: external-test-marker\n"), 0600)
				} else {
					err = os.Mkdir(marker, 0700)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			installSkillFixture(t, config, "---\ndescription: root fixture\n---\nroot content")
			if mode != "outside" {
				config.WorkDir = filepath.Join(root, "nested")
				if err := os.Mkdir(config.WorkDir, 0700); err != nil {
					t.Fatal(err)
				}
			}
			wantEntries := 1
			if mode == "explicit" {
				config.ProjectRoot = t.TempDir()
				wantEntries = 0
			}
			h, err := New(context.Background(), config)
			if err != nil {
				t.Fatal(err)
			}
			defer h.Close(context.Background())
			catalog := h.Catalog()
			if len(catalog.Entries) != wantEntries {
				t.Fatalf("catalog=%+v want %d entries", catalog, wantEntries)
			}
			if wantEntries != 0 && (catalog.Entries[0].ID != "guide:explain" || catalog.Packages[0].Scope != agent.ScopeProject) {
				t.Fatalf("catalog=%+v", catalog)
			}
			s, err := h.CreateSession(context.Background(), agent.SessionOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if s.Info().WorkDir != config.WorkDir {
				t.Fatalf("session workdir=%s want %s", s.Info().WorkDir, config.WorkDir)
			}
		})
	}
}
