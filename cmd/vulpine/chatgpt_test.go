package main

import (
	"context"
	"github.com/Zts0hg/vulpine/internal/chatgpt"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/provider"
	"github.com/Zts0hg/vulpine/internal/settings"
	"github.com/Zts0hg/vulpine/internal/testsupport/entryfixture"
	"github.com/Zts0hg/vulpine/internal/tui"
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

/* boundAccounts keeps both registrations valid while a saved profile changes. */
type boundAccounts struct{ fixtureAccounts }

func (*boundAccounts) Accounts(context.Context) ([]chatgpt.Account, error) {
	return []chatgpt.Account{{ID: "one", SignedIn: true}, {ID: "test", SignedIn: true}}, nil
}

/* TestPlanGuardProfileRebind exercises actual promotion with a changed registration. */
func TestPlanGuardProfileRebind(t *testing.T) {
	h := t.TempDir()
	s := &settings.Settings{}
	profile := llmconfig.Profile{Protocol: "openai-responses", Model: "new", Auth: "chatgpt", ChatGPTAccount: "test"}
	if err := settings.SetProvider(s, "work", profile); err != nil {
		t.Fatal(err)
	}
	if err := settings.Save(h, s); err != nil {
		t.Fatal(err)
	}
	lookup := func(string) string { return "" }
	cfg, err := resolveLLMConfig(h, llmconfig.CLIOverrides{ProviderID: "work"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	selected := cfg.WithModel("old")
	selected.ChatGPTAccount = "one"
	service := connections{home: h, lookup: lookup, accounts: &boundAccounts{}, current: func() llmconfig.ResolvedConfig { return selected }}
	r := defaultRequest(t, &service)
	if _, err := service.perform(t.Context(), r, nil); err == nil {
		t.Fatal("saved after account rebind")
	}
	got, err := settings.LoadStrict(h)
	if err != nil || got.LLM.Providers["work"].Model != "new" || got.LLM.DefaultProvider != "" {
		t.Fatal("changed rebound profile", err)
	}
	selected = cfg.WithModel("valid")
	requestOK(t, &service, defaultRequest(t, &service))
	got, err = settings.LoadStrict(h)
	if err != nil || got.LLM.Providers["work"].Model != "valid" || got.LLM.DefaultProvider != "work" || got.LLM.Providers["work"].ChatGPTAccount != "test" {
		t.Fatal("missing selected account and model", err)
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

/* TestPlanLoginRecovery uses the live connection service for both bound and new accounts. */
func TestPlanLoginRecovery(t *testing.T) {
	for _, id := range []string{"", "test"} {
		s := testLogin(t)
		for _, broken := range []bool{false, true} {
			s.accounts.(*fixtureAccounts).broken = broken
			result, e := s.perform(t.Context(), tui.ConnectionRequest{Action: "chatgpt", Account: id}, nil)
			msg := result.Message
			if broken != (e != nil) {
				t.Fatal("wrong catalog outcome", e)
			}
			if e != nil {
				msg = e.Error()
			}
			if !strings.Contains(msg, "/model") || strings.Contains(msg, "Restart") || !strings.Contains(msg, "Account") || !strings.Contains(msg, "credits") || (broken && !strings.Contains(msg, "catalog unavailable")) {
				t.Error("lost live recovery", msg)
			}
		}
	}
}
