package llmresolve

import (
	"github.com/Zts0hg/foxharness/internal/effort"
	"github.com/Zts0hg/foxharness/internal/llmconfig"
	"github.com/Zts0hg/foxharness/internal/settings"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlanSelection(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".foxharness")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	data := `{"llm":{"default_provider":"plan","providers":{"plan":{"protocol":"openai-responses","auth":"chatgpt","chatgpt_account":"a","model":"first"}}}}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := FromUserSettings(home, llmconfig.CLIOverrides{Model: "test"}, func(name string) string {
		if name == "FOXHARNESS_LLM_MODEL" {
			return "env"
		}
		return ""
	})
	if err != nil || cfg.Model != "test" || cfg.ChatGPTAccount != "a" || cfg.UserHome != home || cfg.APIKey != "" {
		t.Fatal(cfg, err)
	}
	if _, err := effort.Validate(cfg.Protocol, "high"); err != nil {
		t.Fatal(err)
	}
	original, _ := settings.Load(home)
	if original.LLM.Providers["plan"].Model != "first" {
		t.Fatal("persisted override")
	}
	if err := settings.SetProvider(original, "second", original.LLM.Providers["plan"]); err != nil {
		t.Fatal(err)
	}
	if err := settings.Save(home, original); err != nil {
		t.Fatal(err)
	}
	again, _ := settings.Load(home)
	if again.LLM.Providers["second"].ChatGPTAccount != "a" {
		t.Fatal("lost reference")
	}
	for _, override := range []llmconfig.CLIOverrides{{BaseURL: "https://example.com"}, {Auth: "none"}, {APIKey: "k"}, {APIKeyEnv: "KEY"}, {Protocol: "openai"}} {
		if _, err := FromUserSettings(home, override, nil); err == nil {
			t.Fatalf("accepted mixed config %+v", override)
		}
	}
	if _, err := llmconfig.Resolve(llmconfig.Settings{}, llmconfig.EnvOverrides{}, llmconfig.CLIOverrides{Protocol: cfg.Protocol, Auth: cfg.Auth, Model: "m"}, nil); err == nil {
		t.Fatal("missing account")
	}
}

func TestPlanGuardReplacement(t *testing.T) {
	h := t.TempDir()
	if err := os.Mkdir(filepath.Join(h, ".foxharness"), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(h, ".foxharness", "settings.json")
	if err := os.WriteFile(path, []byte(`{"llm":{"default_provider":"test","providers":{"test":{"other":42,"base_url":"https://example.com","api_key":"old","api_key_env":"KEY"}}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, v := range []llmconfig.Profile{{Protocol: "openai-responses", Auth: "chatgpt", ChatGPTAccount: "one", Model: "m"}, {Protocol: "openai", Auth: "none", BaseURL: "https://example.com", Model: "api"}} {
		s, err := settings.Load(h)
		if err != nil {
			t.Fatal(err)
		}
		if err := settings.SetProvider(s, "test", v); err != nil {
			t.Fatal(err)
		}
		if err := settings.Save(h, s); err != nil {
			t.Fatal(err)
		}
		got, err := FromUserSettings(h, llmconfig.CLIOverrides{}, nil)
		raw, _ := os.ReadFile(path)
		if err != nil || got.Auth != v.Auth || got.ChatGPTAccount != v.ChatGPTAccount || !strings.Contains(string(raw), `"other"`) || strings.Contains(string(raw), `"old"`) {
			t.Fatal("incorrect persisted profile", err)
		}
	}
}
