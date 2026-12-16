package configcmd

import (
	"context"
	"errors"
	"github.com/Zts0hg/foxharness/internal/chatgpt"
	"github.com/Zts0hg/foxharness/internal/llmconfig"
	"github.com/Zts0hg/foxharness/internal/provider"
	"github.com/Zts0hg/foxharness/internal/settings"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type planStub struct {
	fail          bool
	login, logout string
}

func (s *planStub) Accounts(context.Context) ([]chatgpt.Account, error) {
	return []chatgpt.Account{{ID: "id", Label: "work id", SignedIn: true}}, nil
}
func (s *planStub) Login(ctx context.Context, id string, show func(string)) (chatgpt.Account, error) {
	s.login = id
	return chatgpt.Account{ID: "id", Label: "work id", SignedIn: true}, nil
}
func (s *planStub) Logout(ctx context.Context, id string) error { s.logout = id; return nil }
func (s *planStub) Models(context.Context, string) ([]chatgpt.Model, error) {
	if s.fail {
		return nil, errors.New("unavailable")
	}
	return []chatgpt.Model{{ID: "new", Name: "New"}}, nil
}
func TestPlanWizard(t *testing.T) {
	w, out := newTestWizard(t, &fakePrompter{choices: []int{len(Catalog) + 1, 0, 0}, lines: []string{"myplan"}, yesnos: []bool{false, true}})
	s := &planStub{}
	w.plans = s
	w.NewProvider = func(llmconfig.ResolvedConfig) (provider.LLMProvider, error) {
		t.Fatal("unexpected probe")
		return nil, nil
	}
	if err := w.AddProfile(); err != nil {
		t.Fatal(err)
	}
	saved := loadPersisted(t, w.HomeDir)
	if saved.LLM.DefaultProvider != "myplan" || saved.LLM.Providers["myplan"].ChatGPTAccount != "id" || saved.LLM.Providers["myplan"].Model != "new" || !strings.Contains(out.String(), "remote") {
		t.Fatal(saved, out)
	}
	out.Reset()
	if err := w.SetDefault("myplan"); err != nil || !strings.Contains(out.String(), "remote") {
		t.Fatal(out, err)
	}
	s.fail = true
	w.Prompter = &fakePrompter{choices: []int{len(Catalog) + 1, 0}}
	if err := w.AddProfile(); err == nil || !strings.Contains(err.Error(), "fox config login") || loadPersisted(t, w.HomeDir).LLM.DefaultProvider != "myplan" {
		t.Fatal("catalog failure changed settings or omitted recovery", err)
	}
}

type freshPlan struct {
	planStub
	signedIn bool
	deny     bool
}

func (s *freshPlan) Accounts(context.Context) ([]chatgpt.Account, error) { return nil, nil }
func (s *freshPlan) Login(ctx context.Context, id string, _ func(string)) (chatgpt.Account, error) {
	s.signedIn = true
	if s.deny {
		return chatgpt.Account{}, context.Canceled
	}
	return chatgpt.Account{ID: "new-id", SignedIn: true}, nil
}

func TestPlanNewAccount(t *testing.T) {
	for _, deny := range []bool{true, false} {
		w, out := newTestWizard(t, &fakePrompter{yesnos: []bool{false, false}})
		client := &freshPlan{deny: deny}
		w.plans = client
		w.NewProvider = func(llmconfig.ResolvedConfig) (provider.LLMProvider, error) {
			t.Fatal("probe ran without consent")
			return nil, nil
		}
		err := w.accountAction("login", "")
		saved := loadPersisted(t, w.HomeDir)
		if !client.signedIn {
			t.Fatal("no sign-in")
		}
		if deny {
			if !errors.Is(err, context.Canceled) || len(saved.LLM.Providers) != 0 {
				t.Fatal(err, saved)
			}
		} else if err != nil || saved.LLM.Providers["chatgpt"].ChatGPTAccount != "new-id" || !strings.Contains(out.String(), "probe") {
			t.Fatal("missing probe notice or selection", err, out)
		}
	}
}

func TestPlanControls(t *testing.T) {
	w, out := newTestWizard(t, &fakePrompter{})
	s := &planStub{}
	w.plans = s
	if err := w.accountAction("status", ""); err != nil || !strings.Contains(out.String(), "work id") {
		t.Fatal(out, err)
	}
	if err := w.accountAction("login", "id"); err != nil || s.login != "id" {
		t.Fatal(err)
	}
	if err := w.accountAction("logout", "id"); err != nil || s.logout != "id" {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "secret") {
		t.Fatal(out)
	}
}

func TestPlanGuardDefault(t *testing.T) {
	w, out := newTestWizard(t, &fakePrompter{})
	s := loadPersisted(t, w.HomeDir)
	if err := settings.SetProvider(s, "work", llmconfig.Profile{Auth: " CHATGPT ", ChatGPTAccount: "one", Protocol: "openai-responses", Model: "new"}); err != nil {
		t.Fatal(err)
	}
	if err := settings.Save(w.HomeDir, s); err != nil {
		t.Fatal(err)
	}
	if err := w.SetDefault(" work "); err != nil || !strings.Contains(out.String(), "remote") {
		t.Fatal("missing default warning", err)
	}
	out.Reset()
	if err := w.ListProfiles(); err != nil || !strings.Contains(out.String(), "ChatGPT plan") {
		t.Fatal("wrong label", err)
	}
}

/* TestPlanDeclineDefault keeps the old default intact when reuse is declined. */
func TestPlanDeclineDefault(t *testing.T) {
	api := llmconfig.Profile{Auth: "none", Protocol: "openai", Model: "paid"}
	plan := llmconfig.Profile{Auth: "chatgpt", Protocol: "openai-responses", Model: "next", ChatGPTAccount: "one"}
	for _, pair := range [][2]llmconfig.Profile{{api, plan}, {plan, api}} {
		w, _ := newTestWizard(t, &fakePrompter{yesnos: []bool{true, false}})
		s := loadPersisted(t, w.HomeDir)
		if err := settings.SetProvider(s, "work", pair[0]); err != nil {
			t.Fatal(err)
		}
		s.LLM.DefaultProvider = "work"
		if err := settings.Save(w.HomeDir, s); err != nil {
			t.Fatal(err)
		}
		if err := w.finishProfile(" work ", pair[1]); err == nil {
			t.Error("silent default replacement")
		}
		got := loadPersisted(t, w.HomeDir)
		if got.LLM.Providers["work"].Auth != pair[0].Auth {
			t.Error("changed default billing mode")
		}
	}
}

/* TestPlanWizardSettingsRecovery verifies the actual default after a declined change. */
func TestPlanWizardSettingsRecovery(t *testing.T) {
	for _, before := range []string{
		`{"llm":{"default_provider":"work","providers":{"work":{"model":123}}}}`,
		`{"llm":{"default_provider":"work","providers":{"old":{"model":123}}}}`,
		`{"llm":{"default_provider":"work","DEFAULT_PROVIDER":""}}`,
	} {
		w, _ := newTestWizard(t, &fakePrompter{yesnos: []bool{false}})
		dir := filepath.Join(w.HomeDir, ".foxharness")
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(before), 0600); err != nil {
			t.Fatal(err)
		}
		plan := llmconfig.Profile{Auth: "chatgpt", Protocol: "openai-responses", Model: "next", ChatGPTAccount: "one"}
		if err := w.finishProfile("work", plan); err != nil {
			t.Fatal(err)
		}
		got := loadPersisted(t, w.HomeDir)
		if got.LLM.DefaultProvider != "" || got.LLM.Providers["work"] != plan {
			t.Error("declined default restored or new profile unreadable", before)
		}
	}
}

/* TestLegacyDefaultOverwrite preserves confirmed edits without reselecting the default. */
func TestLegacyDefaultOverwrite(t *testing.T) {
	for _, id := range []string{"ollama", "openai"} {
		t.Run(id, func(t *testing.T) {
			preset, ok := PresetByID(id)
			if !ok {
				t.Fatal("unknown preset")
			}
			w, _ := newTestWizard(t, &fakePrompter{yesnos: []bool{true, false}})
			s := loadPersisted(t, w.HomeDir)
			p := llmconfig.Profile{Protocol: preset.Protocol, Model: preset.Model, BaseURL: preset.BaseURL, Auth: preset.Auth, APIKeyEnv: preset.APIKeyEnv}
			if err := settings.SetProvider(s, id, p); err != nil {
				t.Fatal(err)
			}
			s.LLM.DefaultProvider = id
			if err := settings.Save(w.HomeDir, s); err != nil {
				t.Fatal(err)
			}
			p.Model = "updated"
			if err := w.finishProfile(id, p); err != nil {
				t.Fatal(err)
			}
			got := loadPersisted(t, w.HomeDir)
			if got.LLM.DefaultProvider != id || got.LLM.Providers[id].Model != p.Model {
				t.Error("lost profile update or default")
			}
		})
	}
}
