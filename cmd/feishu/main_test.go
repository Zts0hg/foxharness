package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/vulpine/internal/provider"
)

func TestConfiguredLLMProviderUsesSettingsProfileWithoutLegacyZhipu(t *testing.T) {
	home := t.TempDir()
	writeLLMSettings(t, home)

	got, err := newConfiguredLLMProvider(home, mapEnv{"ZHIPU_API_KEY": "legacy-key"}.Lookup)
	if err != nil {
		t.Fatalf("newConfiguredLLMProvider() error = %v", err)
	}
	if _, ok := got.(*provider.OpenAIProvider); !ok {
		t.Fatalf("provider = %T, want *provider.OpenAIProvider", got)
	}
}

func TestConfiguredLLMProviderMissingConfigDoesNotMentionLegacyDefaults(t *testing.T) {
	_, err := newConfiguredLLMProvider(t.TempDir(), mapEnv{
		"VULPINE_MODEL": "legacy-model",
		"ZHIPU_API_KEY": "legacy-key",
	}.Lookup)
	if err == nil {
		t.Fatal("newConfiguredLLMProvider() error = nil, want missing config")
	}
	if strings.Contains(err.Error(), "ZHIPU_API_KEY") || strings.Contains(err.Error(), "glm-4.5-air") {
		t.Fatalf("error = %q, want no legacy fallback guidance", err.Error())
	}
}

func TestDeliveryStoreUsesExplicitUserStateAndSurvivesReopen(t *testing.T) {
	home := t.TempDir()
	store, err := newDeliveryStore(home)
	if err != nil {
		t.Fatalf("newDeliveryStore() error = %v", err)
	}
	accepted, err := store.Reserve("message-1")
	if err != nil || !accepted {
		t.Fatalf("first Reserve() = %v, %v", accepted, err)
	}
	if _, err := os.Stat(filepath.Join(home, ".vulpine", "feishu", "deliveries.json")); err != nil {
		t.Fatalf("delivery authority Stat() error = %v", err)
	}

	reopened, err := newDeliveryStore(home)
	if err != nil {
		t.Fatalf("reopen newDeliveryStore() error = %v", err)
	}
	accepted, err = reopened.Reserve("message-1")
	if err != nil || accepted {
		t.Fatalf("reopened Reserve() = %v, %v", accepted, err)
	}
}

type mapEnv map[string]string

func (m mapEnv) Lookup(name string) (string, bool) {
	value, present := m[name]
	return value, present
}

func writeLLMSettings(t *testing.T, home string) {
	t.Helper()
	dir := filepath.Join(home, ".vulpine")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(map[string]any{
		"llm": map[string]any{
			"default_provider": "local",
			"providers": map[string]any{
				"local": map[string]any{
					"protocol": "openai",
					"base_url": "http://127.0.0.1:11434/v1",
					"model":    "local-model",
					"auth":     "none",
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
}
