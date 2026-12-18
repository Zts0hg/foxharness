package llmresolve

import (
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/privatefile"
	"github.com/Zts0hg/vulpine/internal/settings"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

/* TestProtectedKeys exercises the persistence contract through the shared resolver. */
func TestProtectedKeys(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	profile := llmconfig.Profile{Protocol: "openai", BaseURL: "https://example.invalid/v1", Model: "m"}
	ref, err := settings.StoreKey(home, profile, "never-render-this")
	if err != nil {
		t.Fatal(err)
	}
	profile.APIKeyRef = ref
	s := &settings.Settings{LLM: llmconfig.Settings{DefaultProvider: "test", Providers: map[string]llmconfig.Profile{"test": profile}}}
	if err := settings.Save(home, s); err != nil {
		t.Fatal(err)
	}
	read := func(cli llmconfig.CLIOverrides) (llmconfig.ResolvedConfig, error) {
		return FromUserSettings(home, cli, nil)
	}
	path := filepath.Join(home, ".vulpine", "credentials", "keys.json")
	t.Run("S1.1", func(t *testing.T) {
		cfg, err := read(llmconfig.CLIOverrides{})
		if err != nil || cfg.APIKey != "never-render-this" {
			t.Fatal("key resolution", err)
		}
		b, e := os.ReadFile(filepath.Join(home, ".vulpine", "settings.json"))
		if e != nil || strings.Contains(string(b), "never-render-this") || !strings.Contains(string(b), ref) {
			t.Fatal("settings must contain only a reference")
		}
		info, err := os.Stat(path)
		if err != nil || (runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
			t.Fatal("unsafe key file", err)
		}
	})
	t.Run("equivalent input", func(t *testing.T) {
		for _, cli := range []llmconfig.CLIOverrides{{Protocol: " OpenAI "}, {BaseURL: "  https://example.invalid/v1 "}} {
			if c, err := read(cli); err != nil || c.APIKeyRef != ref {
				t.Error("equivalent endpoint rejected", err)
			}
		}
		if _, err := read(llmconfig.CLIOverrides{Protocol: "claude"}); err == nil {
			t.Error("accepted changed protocol")
		}
	})
	t.Run("S1.2", func(t *testing.T) {
		if _, err := read(llmconfig.CLIOverrides{BaseURL: "https://other.invalid"}); err == nil {
			t.Fatal("redirected key")
		}
		if runtime.GOOS != "windows" {
			if e := os.Chmod(path, 0644); e != nil {
				t.Fatal(e)
			}
			if _, e := read(llmconfig.CLIOverrides{}); e == nil {
				t.Fatal("permissive file accepted")
			}
			if e := os.Chmod(path, 0600); e != nil {
				t.Fatal(e)
			}
		}
		alias := filepath.Join(home, "copy")
		if err := os.Link(path, alias); err != nil {
			t.Fatal(err)
		}
		defer os.Remove(alias)
		if !privatefile.ProtectedAt(alias, home) {
			t.Fatal("unprotected alias")
		}
		if _, err := read(llmconfig.CLIOverrides{}); err == nil {
			t.Fatal("multiple links accepted")
		}
	})
	t.Run("S1.3", func(t *testing.T) {
		b, err := os.ReadFile(path)
		if err != nil || !privatefile.Protected(path) || !privatefile.ContainsStore(string(b)) {
			t.Fatal("file guard", err)
		}
		cfg, err := read(llmconfig.CLIOverrides{APIKey: "explicit"})
		if err != nil || cfg.APIKey != "explicit" {
			t.Fatal("override", err)
		}
	})
	t.Run("S1.4", func(t *testing.T) {
		other, err := settings.StoreKey(home, profile, "keep")
		if err != nil {
			t.Fatal(err)
		}
		if err := settings.RemoveKey(home, ref); err != nil {
			t.Fatal(err)
		}
		if _, err := read(llmconfig.CLIOverrides{}); err == nil {
			t.Fatal("removed key resolved")
		}
		if v, e := settings.ReadKey(home, other, profile); e != nil || v != "keep" {
			t.Fatal("unrelated key changed", e)
		}
		if err := os.WriteFile(path, []byte("invalid"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := settings.StoreKey(home, profile, "new"); err == nil {
			t.Fatal("overwrote damaged credentials")
		}
	})
}
