package main

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/Zts0hg/vulpine/internal/benchmark"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/session"
)

func TestBuildBenchmarkRegistryIncludesTodoTools(t *testing.T) {
	sess := &session.StoredSession{RootDir: t.TempDir()}
	registry := buildBenchmarkRegistry(t.TempDir(), sess)
	names := map[string]bool{}
	for _, definition := range registry.GetAvailableTools() {
		names[definition.Name] = true
	}
	for _, name := range []string{"read_file", "write_file", "bash", "edit_file", "read_todo", "update_todo"} {
		if !names[name] {
			t.Fatalf("benchmark registry missing %s: %v", name, names)
		}
	}
}

func TestBenchmarkSourceHasNoLegacyPlannerPrepass(t *testing.T) {
	source, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatalf("ReadFile(main.go) error = %v", err)
	}
	for _, forbidden := range []string{"memory.NewPlanner", ".BuildPlan("} {
		if strings.Contains(string(source), forbidden) {
			t.Fatalf("main.go still contains legacy Planner call %q", forbidden)
		}
	}
}

func TestResolveBenchmarkLLMConfigUsesScopedEnvironment(t *testing.T) {
	got, err := resolveBenchmarkLLMConfig(t.TempDir(), mapEnv{
		"VULPINE_LLM_PROTOCOL": "openai",
		"VULPINE_LLM_BASE_URL": "http://127.0.0.1:11434/v1",
		"VULPINE_LLM_MODEL":    "local-model",
		"VULPINE_LLM_AUTH":     llmconfig.AuthNone,
		"ZHIPU_API_KEY":        "legacy-key",
	}.Lookup)
	if err != nil {
		t.Fatalf("resolveBenchmarkLLMConfig() error = %v", err)
	}
	if got.Protocol != llmconfig.ProtocolOpenAI || got.BaseURL != "http://127.0.0.1:11434/v1" || got.Model != "local-model" {
		t.Fatalf("resolved config = %+v, want scoped env values", got)
	}
	if got.APIKey != "" {
		t.Fatal("APIKey was resolved despite auth none")
	}
}

/* TestBenchmarkEmptyOverride rejects a blank input alongside a configured endpoint. */
func TestBenchmarkEmptyOverride(t *testing.T) {
	_, err := resolveBenchmarkLLMConfig(t.TempDir(), mapEnv{
		"VULPINE_LLM_PROTOCOL": "openai",
		"VULPINE_LLM_BASE_URL": "http://127.0.0.1:11434/v1",
		"VULPINE_LLM_MODEL":    "local-model",
		"VULPINE_LLM_AUTH":     llmconfig.AuthNone,
		"VULPINE_LLM_PROVIDER": "",
	}.Lookup)
	if err == nil || !strings.Contains(err.Error(), "VULPINE_LLM_PROVIDER") {
		t.Fatal("empty override ignored", err)
	}
}

func TestResolveBenchmarkLLMConfigMissingConfigDoesNotMentionLegacyDefaults(t *testing.T) {
	_, err := resolveBenchmarkLLMConfig(t.TempDir(), mapEnv{
		"VULPINE_MODEL": "legacy-model",
		"ZHIPU_API_KEY": "legacy-key",
	}.Lookup)
	if err == nil {
		t.Fatal("resolveBenchmarkLLMConfig() error = nil, want missing config")
	}
	if strings.Contains(err.Error(), "ZHIPU_API_KEY") || strings.Contains(err.Error(), "glm-4.5-air") {
		t.Fatalf("error = %q, want no legacy fallback guidance", err.Error())
	}
}

/* setBenchmarkTestEnvironment isolates the real harness from caller settings and credentials. */
func setBenchmarkTestEnvironment(t *testing.T, baseURL, model string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, key := range []string{"VULPINE_LLM_PROVIDER", "VULPINE_LLM_API_KEY", "VULPINE_LLM_API_KEY_ENV"} {
		// Setenv registers cleanup. LookupEnv must see absence, not an empty override.
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("VULPINE_LLM_PROTOCOL", "openai")
	t.Setenv("VULPINE_LLM_BASE_URL", baseURL)
	t.Setenv("VULPINE_LLM_MODEL", model)
	t.Setenv("VULPINE_LLM_AUTH", llmconfig.AuthNone)
}

func TestBuildHarnessReportsRuntimeFidelity(t *testing.T) {
	setBenchmarkTestEnvironment(t, "http://127.0.0.1:11434/v1", "local-model")

	harness, err := buildHarness(context.Background(), t.TempDir(), &benchmark.Case{ID: "case-1", MaxTurns: 1})
	if err != nil {
		t.Fatalf("buildHarness() error = %v", err)
	}
	defer harness.Session.Close(context.Background())
	if harness.RuntimeFidelity.Warning == "" {
		t.Fatalf("RuntimeFidelity warning missing: %+v", harness.RuntimeFidelity)
	}
	if !contains(harness.RuntimeFidelity.SharedInvariants, "todo tool surface") {
		t.Fatalf("SharedInvariants = %+v, want todo tool surface", harness.RuntimeFidelity.SharedInvariants)
	}
	if !contains(harness.RuntimeFidelity.SharedInvariants, "context compaction") {
		t.Fatalf("SharedInvariants = %+v, want context compaction", harness.RuntimeFidelity.SharedInvariants)
	}
	if !contains(harness.RuntimeFidelity.SharedInvariants, "structured tool failure semantics") {
		t.Fatalf("SharedInvariants = %+v, want structured tool failure semantics", harness.RuntimeFidelity.SharedInvariants)
	}
	if !contains(harness.RuntimeFidelity.IntentionalDifferences, "no interactive approval surface") {
		t.Fatalf("IntentionalDifferences = %+v, want no interactive approval surface", harness.RuntimeFidelity.IntentionalDifferences)
	}
	if !contains(harness.RuntimeFidelity.IntentionalDifferences, "no TUI ask_user_question surface") {
		t.Fatalf("IntentionalDifferences = %+v, want no TUI ask_user_question surface", harness.RuntimeFidelity.IntentionalDifferences)
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

type mapEnv map[string]string

func (m mapEnv) Lookup(name string) (string, bool) {
	value, present := m[name]
	return value, present
}
