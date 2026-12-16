package settings

import (
	"github.com/Zts0hg/foxharness/internal/llmconfig"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/* TestPlanSettingsConflict rejects an obsolete selection after a rebind. */
func TestPlanSettingsConflict(t *testing.T) {
	h := t.TempDir()
	a, _ := Load(h)
	if err := SetProvider(a, "p", llmconfig.Profile{Auth: "chatgpt", ChatGPTAccount: "A"}); err != nil {
		t.Fatal(err)
	}
	if err := Save(h, a); err != nil {
		t.Fatal(err)
	}
	stale, _ := Load(h)
	b, _ := Load(h)
	if err := SetProvider(b, "p", llmconfig.Profile{Auth: "chatgpt", ChatGPTAccount: "B"}); err != nil {
		t.Fatal(err)
	}
	if err := Save(h, b); err != nil {
		t.Fatal(err)
	}
	stale.LLM.DefaultProvider = "p"
	if err := Save(h, stale); err == nil {
		t.Error("accepted stale snapshot")
	}
	got, _ := Load(h)
	if got.LLM.Providers["p"].ChatGPTAccount != "B" {
		t.Error("restored stale account")
	}
}

/* TestPlanSettingsReplacement accepts every spelling the typed decoder accepts. */
func TestPlanSettingsReplacement(t *testing.T) {
	for _, key := range []string{"chatgpt_account", "CHATGPT_ACCOUNT", "ChatGPT_Account"} {
		h := t.TempDir()
		dir := filepath.Join(h, ".foxharness")
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "settings.json")
		raw := `{"llm":{"providers":{"p":{"AUTH":"chatgpt","` + key + `":"one","extra":"keep"}}}}`
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		s, _ := Load(h)
		if s.LLM.Providers["p"].ChatGPTAccount != "one" {
			t.Fatal("fixture")
		}
		s.LLM.Providers["p"] = llmconfig.Profile{Auth: "none", Model: "new"}
		if err := Save(h, s); err != nil {
			t.Fatal(err)
		}
		got, _ := Load(h)
		if p := got.LLM.Providers["p"]; p.ChatGPTAccount != "" || p.Auth != "none" || !strings.Contains(string(got.raw), "keep") {
			t.Error("incorrect replacement", key)
		}
	}
}

/* TestPlanSettingsWriter checks exclusion while the snapshot is being published. */
func TestPlanSettingsWriter(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".foxharness")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	held, err := lockSettings(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(home, &Settings{}); err == nil {
		t.Error("bypassed current writer")
	}
	if err := held.Close(); err != nil {
		t.Fatal(err)
	}
	if err := Save(home, &Settings{}); err != nil {
		t.Fatal(err)
	}
}

/* TestPlanSettingsRecovery allows the setup wizard to recover from a malformed file. */
func TestPlanSettingsRecovery(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".foxharness")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "settings.json")
	for _, bad := range []string{"{broken", "null"} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		s, _ := Load(home)
		if err := SetProvider(s, "p", llmconfig.Profile{Auth: "chatgpt", ChatGPTAccount: "one"}); err != nil {
			t.Fatal(err)
		}
		if err := Save(home, s); err != nil {
			t.Fatal(err)
		}
	}
}

/* TestPlanSettingsPrivate refuses to persist a credential file linked as settings. */
func TestPlanSettingsPrivate(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".foxharness", "chatgpt")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "accounts.json")
	if err := os.WriteFile(path, []byte(`{"fixture":"private"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path, filepath.Join(home, ".foxharness", "settings.json")); err != nil {
		t.Skip(err)
	}
	s, _ := Load(home)
	if len(s.raw) != 0 || Save(home, s) == nil {
		t.Fatal("private file used as settings")
	}
}

/* TestPlanMixedSettings verifies saves against case aliases written by earlier versions. */
func TestPlanMixedSettings(t *testing.T) {
	h := t.TempDir()
	dir := filepath.Join(h, ".foxharness")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "settings.json")
	raw := `{"LLM":{"future":"keep1","PROVIDERS":{"p":{"vendor":"keep2","api_key":"old"}}},"llm":{"PROVIDERS":{"p":{"vendor":"keep3","API_KEY":"old"}},"providers":{"p":{"vendor":"keep4","auth":"api-key","api_key":"old"}}}}`
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	s, _ := Load(h)
	s.TUI.Theme = "dark"
	for _, profile := range []llmconfig.Profile{s.LLM.Providers["p"], {Protocol: "openai-responses", Auth: "chatgpt", ChatGPTAccount: "one"}, {Auth: "none", Protocol: "openai", BaseURL: "https://example.test"}} {
		s.LLM.Providers["p"] = profile
		if err := Save(h, s); err != nil {
			t.Fatal(err)
		}
		s, _ = Load(h)
		if s.LLM.Providers["p"] != profile {
			t.Error("wrong effective profile")
		}
		for _, want := range []string{"keep1", "keep2", "keep3", "keep4"} {
			if !strings.Contains(string(s.raw), want) {
				t.Error("discarded", want)
			}
		}
		if profile.APIKey == "" && strings.Contains(string(s.raw), "old") {
			t.Error("kept obsolete key")
		}
	}
}
