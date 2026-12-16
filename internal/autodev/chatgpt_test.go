package autodev

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPlanGuardPrompt(t *testing.T) {
	h := t.TempDir()
	p := filepath.Join(h, ".foxharness", "chatgpt", "accounts.json")
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("secret"), 0600); err != nil {
		t.Fatal(err)
	}
	if s, err := ResolveEngineerPersona(AutodevConfig{EngineerPromptFile: p}, h); err == nil || s != "" {
		t.Fatal("credential prompt allowed")
	}
}
