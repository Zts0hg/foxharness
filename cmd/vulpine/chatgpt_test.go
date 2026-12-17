package main

import (
	"errors"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/provider"
	"github.com/Zts0hg/vulpine/internal/settings"
	"github.com/Zts0hg/vulpine/internal/testsupport/entryfixture"
	"strings"
	"testing"
)

/* TestChatGPTSelection checks the real vulpine entry with a missing renewable grant. */
func TestChatGPTSelection(t *testing.T) {
	home := entryfixture.PlanHome(t)
	cfg, err := resolveLLMConfig(home, llmconfig.CLIOverrides{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateCLILLM(vulpineConfig{ResolvedLLM: cfg}); err != nil {
		t.Fatal("exec refused a resolved plan", err)
	}
	mixed := cfg
	mixed.BaseURL = "https://example.org"
	if err := validateCLILLM(vulpineConfig{ResolvedLLM: mixed}); err == nil {
		t.Fatal("exec accepted a custom plan endpoint")
	}
	p, err := provider.NewProvider(cfg)
	if err != nil {
		t.Fatal(err)
	}
	entryfixture.CheckMissingPlan(t, p)
	c := tuiRuntimeComposition{config: vulpineConfig{ResolvedLLM: cfg}, providers: map[string]provider.LLMProvider{}, providerFactory: func(v llmconfig.ResolvedConfig) (provider.LLMProvider, error) {
		if v.ChatGPTAccount != "saved" || v.Model != "new-model" {
			t.Fatal("lost scenario account")
		}
		return provider.NewProvider(v)
	}}
	if err := c.changeModel("new-model"); err != nil {
		t.Fatal(err)
	}
	p2, err := c.providerFor("new-model")
	if err != nil || p2 != c.currentProvider() {
		t.Fatal("lost shared scenario provider")
	}
	state, err := newAutodevProviderState(cfg, provider.NewProvider)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.setModel("new-model"); err != nil || state.configSnapshot().ChatGPTAccount != "saved" {
		t.Fatal("lost automated account", err)
	}
	if _, err := state.Generate(t.Context(), nil, nil); err == nil || !strings.Contains(err.Error(), "vulpine config login") {
		t.Fatal(err)
	}
}

func TestPlanGuardProfileRebind(t *testing.T) {
	h := t.TempDir()
	cfg := llmconfig.ResolvedConfig{SettingsProviderID: "work", ChatGPTAccount: "one"}
	s := &settings.Settings{}
	if err := settings.SetProvider(s, "work", llmconfig.Profile{Protocol: "openai-responses", Model: "new", Auth: "chatgpt", ChatGPTAccount: "two"}); err != nil {
		t.Fatal(err)
	}
	if err := settings.Save(h, s); err != nil {
		t.Fatal(err)
	}
	if err := saveSelectedModel(h, cfg, "old"); err == nil {
		t.Error("saved after account rebind")
	}
	got, err := settings.Load(h)
	if err != nil || got.LLM.Providers["work"].Model != "new" {
		t.Fatal(err)
	}
	cfg.ChatGPTAccount = "two"
	if err := saveSelectedModel(h, cfg, "valid"); err != nil {
		t.Fatal(err)
	}
	got, err = settings.Load(h)
	if err != nil || got.LLM.Providers["work"].Model != "valid" {
		t.Fatal(err)
	}
}

/* TestPlanFlagGuidance shows the registration prerequisite on the actual CLI. */
func TestPlanFlagGuidance(t *testing.T) {
	var out strings.Builder
	_, _, _ = parseArgs([]string{"-h"}, &out)
	for _, word := range []string{"openai-responses", "chatgpt", "vulpine config login"} {
		if !strings.Contains(out.String(), word) {
			t.Error("missing help", word)
		}
	}
}

/* TestPlanLoginRecovery uses only commands available in the active session. */
func TestPlanLoginRecovery(t *testing.T) {
	for _, err := range []error{nil, errors.New("catalog unavailable")} {
		fresh := planLoginMessage("work", "", 2, err)
		bound := planLoginMessage("work", "existing", 2, err)
		if strings.Contains(fresh, "/model") || !strings.Contains(fresh, "vulpine config login") || !strings.Contains(fresh, "Restart Vulpine") {
			t.Error("unbound session guidance", fresh)
		}
		if !strings.Contains(bound, "/model") || strings.Contains(bound, "Restart Vulpine") {
			t.Error("bound session guidance", bound)
		}
		for _, msg := range []string{fresh, bound} {
			if !strings.Contains(msg, "Signed in as work") || !strings.Contains(msg, "credits") || (err != nil && !strings.Contains(msg, err.Error())) {
				t.Error("login outcome missing", msg)
			}
		}
	}
}
