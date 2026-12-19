package main

import (
	"encoding/json"
	"errors"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/settings"
	"github.com/Zts0hg/vulpine/internal/tui"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/* TestLaunchResolution covers interaction selection and missing credentials. */
func TestLaunchResolution(t *testing.T) {
	h := t.TempDir()
	none := terminalEnv{}.lookup
	t.Run("S6.1", func(t *testing.T) {
		cfg, mode, e := parseArgs([]string{"-continue", "hello"}, nil)
		if e != nil {
			t.Fatal(e)
		}
		c, msg, e := launchModel(h, cfg.LLM, none, mode, true)
		if e != nil || msg == "" || c.Model != "" || !cfg.ContinueSession || cfg.Prompt != "hello" {
			t.Fatal(msg, e)
		}
	})
	t.Run("S6.2", func(t *testing.T) {
		for _, mode := range []launchMode{launchAutodev, launchPrint, launchTUI} {
			if _, _, e := launchModel(h, llmconfig.CLIOverrides{}, none, mode, mode != launchTUI); e == nil {
				t.Fatal("unattended launch succeeded", mode)
			}
		}
	})
	t.Run("S6.3", func(t *testing.T) {
		cli := llmconfig.CLIOverrides{Protocol: "openai", Model: "x", BaseURL: "http://localhost:9/v1", Auth: "none"}
		for _, mode := range []launchMode{launchTUI, launchPrint, launchAutodev} {
			if c, _, e := launchModel(h, cli, none, mode, true); e != nil || c.Model != "x" {
				t.Fatal("configured launch", e)
			}
		}
		if _, _, e := parseArgs([]string{"-p", "-tui"}, nil); e == nil {
			t.Fatal("launch conflict accepted")
		}
	})
}

/* TestEmptyConnectionFlags distinguishes an empty override from an omitted flag. */
func TestEmptyConnectionFlags(t *testing.T) {
	home := t.TempDir()
	lookup := terminalEnv{"OPENAI_API_KEY": "fixture"}.lookup
	cfg, mode, err := parseArgs([]string{"-prompt="}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if c, _, err := launchModel(home, cfg.LLM, lookup, mode, true); err != nil || c.ProviderID != "openai" {
		t.Fatal("omitted connection flags should permit discovery", err)
	}
	for _, name := range []string{"-llm-provider", "-protocol", "-base-url", "-model", "-auth", "-api-key-env", "-api-key"} {
		for _, args := range [][]string{{name + "="}, {name, " \t"}, {"exec", name, ""}, {"-p", name + "="}, {"autodev", name + "="}} {
			if _, _, err := parseArgs(args, nil); err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("expected an explicit error for %q, got %v", args, err)
			}
		}
	}
}

/* terminalEnv distinguishes exported empty strings from missing variables. */
type terminalEnv map[string]string

func (e terminalEnv) lookup(name string) (string, bool) { value, ok := e[name]; return value, ok }

/* TestUnattendedSelection distinguishes saved profiles from a selected default. */
func TestUnattendedSelection(t *testing.T) {
	s := testLogin(t)
	for _, mode := range []launchMode{launchPrint, launchAutodev, launchTUI} {
		for _, cli := range []llmconfig.CLIOverrides{{}, {Model: "another"}} {
			c, _, err := launchModel(s.home, cli, terminalEnv{}.lookup, mode, false)
			if err == nil || c.APIKey != "" || !strings.Contains(err.Error(), "no default") ||
				!strings.Contains(err.Error(), "-llm-provider") || !strings.Contains(err.Error(), "vulpine config default") {
				t.Errorf("missing selection guidance for %v: %v", mode, err)
			}
		}
		c, _, err := launchModel(s.home, llmconfig.CLIOverrides{ProviderID: "openai"}, terminalEnv{}.lookup, mode, false)
		if err != nil || c.APIKeySource != "stored" {
			t.Fatal("explicit selection failed", err)
		}
		inline := llmconfig.CLIOverrides{Protocol: "openai", Model: "m", BaseURL: "http://localhost/v1", Auth: "none"}
		c, _, err = launchModel(s.home, inline, terminalEnv{}.lookup, mode, false)
		if err != nil || c.Model != "m" || c.APIKey != "" {
			t.Fatal("inline config rejected", err)
		}
	}
	changeProfiles(t, s, func(cfg *llmconfig.Settings) {
		cfg.DefaultProvider = "partial"
		cfg.Providers["partial"] = llmconfig.Profile{Model: "m"}
	})
	if _, err := resolveLLMConfig(s.home, llmconfig.CLIOverrides{}, nil); err == nil || !strings.Contains(err.Error(), "missing LLM protocol") {
		t.Fatal("lost field diagnostic", err)
	}
}

/* TestUnreadableSettings keeps unattended inline runs from hiding a settings read error. */
func TestUnreadableSettings(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, ".vulpine", "settings.json")
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	cli := llmconfig.CLIOverrides{Protocol: "openai", Model: "m", BaseURL: "http://localhost/v1", Auth: "none"}
	if _, err := resolveLLMConfig(home, cli, nil); err == nil || !strings.Contains(err.Error(), "settings.json") {
		t.Fatal("missed read error", err)
	}
}

/* TestDuplicateSettings rejects ambiguous settings before either launch path can use a key. */
func TestDuplicateSettings(t *testing.T) {
	s := testLogin(t)
	requestOK(t, s, defaultRequest(t, s))
	path := filepath.Join(s.home, ".vulpine", "settings.json")
	cfg, err := settings.LoadStrict(s.home)
	if err != nil {
		t.Fatal(err)
	}
	p := cfg.LLM.Providers["openai"]
	if p.APIKeyRef == "" {
		t.Fatal("missing fixture key")
	}
	fields := `"protocol":"openai","model":"m","base_url":"` + p.BaseURL + `","api_key_ref":"` + p.APIKeyRef + `"`
	providers := `"providers":{"p":{` + fields + `,"auth":null}}`
	other, err := settings.StoreKey(s.home, p, "other-fixture")
	if err != nil {
		t.Fatal(err)
	}
	otherFields := strings.Replace(fields, p.APIKeyRef, other, 1)
	for _, raw := range []string{
		`{"llm":{"default_provider":"p","providers":{"p":{` + fields + `,"API_KEY_REF":"` + other + `"}}}}`,
		`{"llm":{"default_provider":"p","providers":{"p":{` + fields + `}},"PROVIDERS":{"p":{` + otherFields + `}}}}`,
		`{"llm":{"default_provider":"p","providers":{"p":{` + fields + `}}},"LLM":{"providers":{"p":{` + otherFields + `}}}}`,
		`{"llm":{"default_provider":"p","DEFAULT_PROVIDER":"q","providers":{"p":{` + fields + `},"q":{` + otherFields + `}}}}`,
		`{"tui":{"theme":3},"TUI":{},"llm":{"default_provider":"p","providers":{"p":{` + fields + `}}}}`,
		`{"llm":{` + providers + `},"llm":{"default_provider":"p"}}`,
		`{"llm":{"default_provider":"p",` + providers + `,"providers":{}}}`,
		`{"llm":{"default_provider":"p",` + providers + `,"provi\u0064ers":{}}}`,
		`{"llm":{"default_provider":"p","providers":{"p":{` + fields + `,"auth":null,"auth":"api-key"}}}}`,
		`{"llm":{"default_provider":"p","providers":{"p":{` + fields + `,"model":"other"}}}}`,
	} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		for _, mode := range []launchMode{launchTUI, launchPrint, launchAutodev} {
			c, _, err := launchModel(s.home, llmconfig.CLIOverrides{}, terminalEnv{}.lookup, mode, true)
			if err == nil || c.APIKey != "" || !strings.Contains(err.Error(), "settings.json") {
				t.Errorf("mode %v accepted conflicting fields with key source %q: %v", mode, c.APIKeySource, err)
			}
		}
	}
	// Older settings used case aliases. The typed reader merges their non-conflicting fields.
	good := `{"LLM":{"PROVIDERS":{"p":{` + fields + `,"extension":null},"P":{` + otherFields + `}}},"llm":{"default_provider":"p","providers":{"p":{` + fields + `,"API_KEY_REF":"` + p.APIKeyRef + `"}}}}`
	if err := os.WriteFile(path, []byte(good), 0600); err != nil {
		t.Fatal(err)
	}
	if c, err := resolveLLMConfig(s.home, llmconfig.CLIOverrides{}, nil); err != nil || c.APIKeySource != "stored" || c.APIKeyRef != p.APIKeyRef {
		t.Fatal("lost case aliases or implicit auth", err)
	}
}

/* TestCorruptUnattendedProfile rejects corrupted bytes before resolving a stored login. */
func TestCorruptUnattendedProfile(t *testing.T) {
	s := testLogin(t)
	requestOK(t, s, defaultRequest(t, s))
	path := filepath.Join(s.home, ".vulpine", "settings.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, broken := range []string{
		strings.Replace(string(data), `"auth": "api-key"`, `"auth": null`, 1),
		strings.Replace(string(data), `"model": "`, "\"model\": \"\xff", 1),
		"{",
	} {
		if broken == string(data) {
			t.Fatal("fixture unchanged")
		}
		if err := os.WriteFile(path, []byte(broken), 0600); err != nil {
			t.Fatal(err)
		}
		for _, mode := range []launchMode{launchPrint, launchAutodev, launchTUI} {
			for _, cli := range []llmconfig.CLIOverrides{{}, {Protocol: "openai", Model: "m", BaseURL: "http://localhost/v1", Auth: "none"}} {
				c, _, e := launchModel(s.home, cli, terminalEnv{}.lookup, mode, false)
				if e == nil || c.APIKey != "" || !strings.Contains(e.Error(), "settings.json") || !strings.Contains(e.Error(), "JSON") {
					t.Errorf("mode %v resolved malformed settings or lost the cause: %v", mode, e)
				}
			}
		}
		if after, e := os.ReadFile(path); e != nil || string(after) != broken {
			t.Fatal("configuration changed", e)
		}
	}
}

/* TestUnattendedEmptyOverrides keeps blank inputs distinct from absent ones before and after setup. */
func TestUnattendedEmptyOverrides(t *testing.T) {
	empty := t.TempDir()
	s := testLogin(t)
	requestOK(t, s, defaultRequest(t, s))
	for _, mode := range []launchMode{launchPrint, launchAutodev, launchTUI} {
		launch := func(env terminalEnv, cli llmconfig.CLIOverrides) (llmconfig.ResolvedConfig, error) {
			c, _, e := launchModel(s.home, cli, env.lookup, mode, false)
			return c, e
		}
		if c, err := launch(nil, llmconfig.CLIOverrides{}); err != nil || c.APIKeySource != "stored" {
			t.Fatal("missing saved control", err)
		}
		for _, name := range []string{"PROVIDER", "PROTOCOL", "BASE_URL", "MODEL", "AUTH", "API_KEY_ENV", "API_KEY"} {
			key := "VULPINE_LLM_" + name
			for _, blank := range []string{"", " \t"} {
				if _, _, err := launchModel(empty, llmconfig.CLIOverrides{}, terminalEnv{key: blank}.lookup, mode, false); err == nil || !strings.Contains(err.Error(), key) || errors.Is(err, llmconfig.ErrNoProviderConfigured) {
					t.Errorf("first-run override %s in mode %v lost its diagnostic: %v", key, mode, err)
				}
				if c, err := launch(terminalEnv{key: blank}, llmconfig.CLIOverrides{}); err == nil || !strings.Contains(err.Error(), key) || c.APIKey != "" {
					t.Errorf("mode %v accepted blank %s, source %q, err %v", mode, key, c.APIKeySource, err)
				}
			}
		}
		if c, err := launch(terminalEnv{"VULPINE_LLM_API_KEY": ""}, llmconfig.CLIOverrides{APIKey: "preferred"}); err != nil || c.APIKey != "preferred" {
			t.Fatal("higher-priority CLI key", err)
		}
	}
}

/* TestWhitespaceEnvironment rejects a supplied blank override before discovery. */
func TestWhitespaceEnvironment(t *testing.T) {
	home := t.TempDir()
	for _, blank := range []string{"", " \t"} {
		for _, name := range []string{"PROVIDER", "PROTOCOL", "BASE_URL", "MODEL", "AUTH", "API_KEY_ENV", "API_KEY"} {
			key := "VULPINE_LLM_" + name
			env := terminalEnv{key: blank, "OPENAI_API_KEY": "fixture"}
			if c, _, err := launchModel(home, llmconfig.CLIOverrides{}, env.lookup, launchTUI, true); err == nil || !strings.Contains(err.Error(), key) {
				t.Errorf("%s was ignored: provider %q, err %v", key, c.ProviderID, err)
			}
		}
		cli := llmconfig.CLIOverrides{Protocol: "openai", BaseURL: "https://example.invalid/v1", Model: "m", Auth: "none"}
		env := terminalEnv{"VULPINE_LLM_MODEL": blank}
		if c, _, err := interactiveModel(home, cli, env.lookup); err != nil || c.Model != "m" {
			t.Fatal("CLI precedence", err)
		}
	}
}

/* TestDiscovery checks local-only interactive routing against configured execution. */
func TestDiscovery(t *testing.T) {
	home := t.TempDir()
	vars := terminalEnv{}
	load := func() (llmconfig.ResolvedConfig, string, error) {
		return interactiveModel(home, llmconfig.CLIOverrides{}, vars.lookup)
	}
	f := filepath.Join(home, ".vulpine", "settings.json")
	t.Run("S2.2", func(t *testing.T) {
		if c, reason, e := load(); e != nil || c.Model != "" || reason == "" {
			t.Fatal(reason, e)
		}
		if err := os.MkdirAll(filepath.Dir(f), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte("{"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, _, e := load(); e == nil {
			t.Fatal("accepted corrupt settings")
		}
		if err := os.Remove(f); err != nil {
			t.Fatal(err)
		}
	})
	vars["OPENAI_API_KEY"] = "fixture"
	t.Run("S2.4", func(t *testing.T) {
		if c, _, e := load(); e != nil || c.ProviderID != "openai" || c.SettingsProviderID != "" {
			t.Fatal("preset", e)
		}
		if _, e := resolveLLMConfig(home, llmconfig.CLIOverrides{}, vars.lookup); e == nil {
			t.Fatal("unattended discovery")
		}
		if _, e := os.Stat(f); !os.IsNotExist(e) {
			t.Fatal("discovery wrote settings")
		}
	})
	profiles := map[string]llmconfig.Profile{"a": {Protocol: "claude", Model: "a", BaseURL: "https://a.invalid", Auth: "none"}, "z": {Protocol: "openai", Model: "z", BaseURL: "https://z.invalid", APIKeyEnv: "Z_KEY"}}
	s := &settings.Settings{LLM: llmconfig.Settings{DefaultProvider: "z", Providers: profiles}}
	if err := settings.Save(home, s); err != nil {
		t.Fatal(err)
	}
	t.Run("S2.3", func(t *testing.T) {
		if c, _, e := load(); e != nil || c.Model != "a" {
			t.Fatal("alternate", e)
		}
		vars["Z_KEY"] = "fixture"
		if c, _, e := load(); e != nil || c.Model != "z" {
			t.Fatal("default", e)
		}
	})
	t.Run("S2.1", func(t *testing.T) {
		vars["VULPINE_LLM_PROVIDER"] = "missing"
		if _, _, e := load(); e == nil {
			t.Fatal("ignored override")
		}
		c, _, e := interactiveModel(home, llmconfig.CLIOverrides{ProviderID: "a"}, vars.lookup)
		if e != nil || c.Model != "a" {
			t.Fatal("precedence", e)
		}
		delete(vars, "VULPINE_LLM_PROVIDER")
		delete(vars, "Z_KEY")
		delete(vars, "OPENAI_API_KEY")
		profiles["a"] = llmconfig.Profile{}
		if err := settings.Save(home, s); err != nil {
			t.Fatal(err)
		}
		if c, h, e := load(); e != nil || c.Model != "" || !strings.Contains(h, "Z_KEY") {
			t.Fatal("missing key cause", h, e)
		}
	})
}

/* TestCompetingProfiles rejects ambiguous whole-profile replacements independent of object order. */
func TestCompetingProfiles(t *testing.T) {
	s := testLogin(t)
	requestOK(t, s, defaultRequest(t, s))
	cfg, err := settings.LoadStrict(s.home)
	if err != nil {
		t.Fatal(err)
	}
	p := cfg.LLM.Providers["openai"]
	path := filepath.Join(s.home, ".vulpine", "settings.json")
	shared := `"protocol":"openai","model":"m","base_url":"` + p.BaseURL + `"`
	ref := shared + `,"api_key_ref":"` + p.APIKeyRef + `"`
	env := terminalEnv{"DEMO_KEY": "fixture-env"}
	for _, alt := range []string{shared + `,"api_key_env":"DEMO_KEY"`, shared + `,"api_key":"fixture-inline"`, shared + `,"auth":"none"`, shared} {
		for _, pair := range [][2]string{{ref, alt}, {alt, ref}} {
			for _, raw := range []string{
				`{"llm":{"default_provider":"p","providers":{"p":{` + pair[0] + `}}},"LLM":{"providers":{"p":{` + pair[1] + `}}}}`,
				`{"llm":{"default_provider":"p","providers":{"p":{` + pair[0] + `}},"PROVIDERS":{"p":{` + pair[1] + `}}}}`,
			} {
				if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
					t.Fatal(err)
				}
				for _, mode := range []launchMode{launchTUI, launchPrint, launchAutodev} {
					c, _, err := launchModel(s.home, llmconfig.CLIOverrides{}, env.lookup, mode, true)
					if err == nil || !strings.Contains(err.Error(), "settings.json") || c.APIKey != "" {
						t.Errorf("mode %v did not reject competing profiles before selection", mode)
					}
				}
			}
		}
	}
}

/* TestEffectiveKeyConflict preserves precedence across layers without choosing between two keys in one. */
func TestEffectiveKeyConflict(t *testing.T) {
	s := testLogin(t)
	changeProfiles(t, s, func(c *llmconfig.Settings) {
		c.DefaultProvider = "missing"
		c.Providers["alternate"] = llmconfig.Profile{Protocol: "openai", Model: "m", BaseURL: "https://example.invalid", APIKey: "inline-fixture", APIKeyEnv: "KEY"}
	})
	env := terminalEnv{"KEY": "variable-fixture"}
	c, _, err := interactiveModel(s.home, llmconfig.CLIOverrides{}, env.lookup)
	if !errors.Is(err, llmconfig.ErrCredentialConflict) || c.ProviderID != "" {
		t.Error("discovery selected an ambiguous alternate")
	}
	changeProfiles(t, s, func(c *llmconfig.Settings) { c.DefaultProvider = "alternate" })
	both := terminalEnv{"VULPINE_LLM_API_KEY": "inline-fixture", "VULPINE_LLM_API_KEY_ENV": "KEY", "KEY": "variable-fixture"}
	for _, tc := range []struct {
		name       string
		env        terminalEnv
		cli        llmconfig.CLIOverrides
		wantSource string
	}{
		{"settings", env, llmconfig.CLIOverrides{}, "conflict"},
		{"environment", both, llmconfig.CLIOverrides{}, "conflict"},
		{"flags", env, llmconfig.CLIOverrides{APIKey: "inline-fixture", APIKeyEnv: "KEY"}, "conflict"},
		{"environment replaces settings", terminalEnv{"VULPINE_LLM_API_KEY_ENV": "KEY", "KEY": "variable-fixture"}, llmconfig.CLIOverrides{}, "env:KEY"},
		{"flags replace environment", both, llmconfig.CLIOverrides{APIKey: "explicit"}, "direct"},
		{"no authentication", both, llmconfig.CLIOverrides{Auth: "none"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range []launchMode{launchTUI, launchPrint, launchAutodev} {
				got, _, err := launchModel(s.home, tc.cli, tc.env.lookup, mode, true)
				if tc.wantSource == "conflict" {
					if !errors.Is(err, llmconfig.ErrCredentialConflict) || got.ProviderID != "" || strings.Contains(err.Error(), "-fixture") {
						t.Errorf("mode %v did not reject conflicting credentials safely", mode)
					}
				} else if err != nil || got.ProviderID != "alternate" || got.APIKeySource != tc.wantSource || (tc.wantSource == "" && got.APIKey != "") {
					t.Errorf("mode %v lost the higher-priority choice", mode)
				}
			}
		})
	}
}

/* TestDiscoveryCredentialConflicts distinguishes contradictory profiles from unavailable credentials. */
func TestDiscoveryCredentialConflicts(t *testing.T) {
	s := testLogin(t)
	requestOK(t, s, defaultRequest(t, s))
	path := filepath.Join(s.home, ".vulpine", "settings.json")
	cfg, err := settings.LoadStrict(s.home)
	if err != nil {
		t.Fatal(err)
	}
	base := cfg.LLM.Providers["openai"]
	if base.APIKeyRef == "" {
		t.Fatal("missing stored key")
	}
	plan := llmconfig.Profile{Protocol: llmconfig.ProtocolResponses, Auth: llmconfig.AuthChatGPT, ChatGPTAccount: "account", Model: "m"}
	for _, tc := range []struct {
		name    string
		profile llmconfig.Profile
		change  func(*llmconfig.Profile)
	}{
		{"direct", base, func(p *llmconfig.Profile) { p.APIKey = "private-fixture" }},
		{"variable", base, func(p *llmconfig.Profile) { p.APIKeyEnv = "KEY" }},
		{"endpoint", base, func(p *llmconfig.Profile) { p.BaseURL = "https://other.invalid/v1" }},
		{"protocol", base, func(p *llmconfig.Profile) { p.Protocol = "claude" }},
		{"invalid auth and address", base, func(p *llmconfig.Profile) { p.Auth = "bearer"; p.BaseURL = "https://other.invalid/v1" }},
		{"invalid auth and protocol", base, func(p *llmconfig.Profile) { p.Auth = "bearer"; p.Protocol = "claude" }},
		{"invalid auth and direct", base, func(p *llmconfig.Profile) { p.Auth = "bearer"; p.APIKey = "private-fixture" }},
		{"invalid auth and variable", base, func(p *llmconfig.Profile) { p.Auth = "bearer"; p.APIKeyEnv = "KEY" }},
		{"invalid auth and incomplete", base, func(p *llmconfig.Profile) { p.Auth = "bearer"; p.Model = ""; p.BaseURL = "https://other.invalid/v1" }},
		{"plan key", plan, func(p *llmconfig.Profile) { p.APIKey = "private-fixture" }},
		{"plan variable", plan, func(p *llmconfig.Profile) { p.APIKeyEnv = "KEY" }},
		{"plan reference", plan, func(p *llmconfig.Profile) { p.APIKeyRef = base.APIKeyRef }},
		{"plan endpoint", plan, func(p *llmconfig.Profile) { p.BaseURL = base.BaseURL }},
		{"plan protocol", plan, func(p *llmconfig.Profile) { p.Protocol = "openai" }},
		{"plan authentication", plan, func(p *llmconfig.Profile) { p.Auth = "none" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := tc.profile
			tc.change(&p)
			env := terminalEnv{"OPENAI_API_KEY": "preset", "KEY": "private-fixture"}
			for _, alternate := range []bool{false, true} {
				profiles := map[string]llmconfig.Profile{"openai": p}
				if alternate {
					profiles["other"] = llmconfig.Profile{Protocol: "openai", Model: "other", BaseURL: base.BaseURL, Auth: "none"}
				}
				before, err := json.Marshal(map[string]llmconfig.Settings{"llm": {DefaultProvider: "openai", Providers: profiles}})
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, before, 0600); err != nil {
					t.Fatal(err)
				}
				for _, mode := range []launchMode{launchTUI, launchPrint, launchAutodev} {
					c, _, err := launchModel(s.home, llmconfig.CLIOverrides{}, env.lookup, mode, true)
					if !errors.Is(err, llmconfig.ErrCredentialConflict) || c.ProviderID != "" || strings.Contains(err.Error(), "private-fixture") {
						t.Errorf("mode %v selected %q or lost safe error", mode, c.ProviderID)
					}
				}
				if tc.name == "direct" || tc.name == "variable" {
					c, _, err := interactiveModel(s.home, llmconfig.CLIOverrides{APIKey: "override"}, env.lookup)
					if err != nil || c.ProviderID != "openai" || c.APIKey != "override" {
						t.Error("valid override lost", err)
					}
				}
				if strings.HasPrefix(tc.name, "invalid auth") {
					cli := llmconfig.CLIOverrides{Auth: "none", Model: "m"}
					c, _, err := interactiveModel(s.home, cli, env.lookup)
					if err != nil || c.ProviderID != "openai" || c.APIKey != "" || c.APIKeySource != "" {
						t.Error("explicit no-auth override lost", err)
					}
					cli.Auth, cli.APIKey = "api-key", "override"
					c, _, err = interactiveModel(s.home, cli, env.lookup)
					if err != nil || c.ProviderID != "openai" || c.APIKey != "override" {
						t.Error("explicit key override lost", err)
					}
				}
				after, err := os.ReadFile(path)
				if err != nil || string(after) != string(before) {
					t.Fatal("file changed", err)
				}
			}
		})
	}
}

/* TestIncompleteSubscription keeps omitted authentication distinct from a conflicting API key selection. */
func TestIncompleteSubscription(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, ".vulpine", "settings.json")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	for _, fields := range []string{
		`"protocol":"openai-responses"`,
		`"chatgpt_account":"one"`,
		`"protocol":"openai-responses","chatgpt_account":"one","model":"m"`,
	} {
		write := func(extra string) {
			t.Helper()
			raw := `{"llm":{"default_provider":"p","providers":{"p":{` + fields + extra + `}}}}`
			if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
				t.Fatal(err)
			}
		}
		write("")
		vars := terminalEnv{}
		c, reason, err := interactiveModel(home, llmconfig.CLIOverrides{}, vars.lookup)
		if err != nil || c.Model != "" || reason == "" {
			t.Errorf("incomplete plan blocked the editor: %v", err)
		}
		vars["ANTHROPIC_API_KEY"] = "other"
		c, _, err = interactiveModel(home, llmconfig.CLIOverrides{}, vars.lookup)
		if err != nil || c.ProviderID != "anthropic" {
			t.Errorf("incomplete plan blocked discovery: %v", err)
		}
		if _, _, err = interactiveModel(home, llmconfig.CLIOverrides{ProviderID: "p"}, vars.lookup); err == nil {
			t.Error("accepted explicitly selected incomplete plan")
		}
		if _, err := resolveLLMConfig(home, llmconfig.CLIOverrides{}, vars.lookup); err == nil {
			t.Error("accepted incomplete plan in unattended mode")
		}
		write(`,"auth":"api-key"`)
		if _, _, err = interactiveModel(home, llmconfig.CLIOverrides{}, vars.lookup); !errors.Is(err, llmconfig.ErrCredentialConflict) {
			t.Error("explicit plan conflict ignored", err)
		}
		explicit := fields + `,"auth":"api-key"`
		for _, pair := range [][2]string{{fields, explicit}, {explicit, fields}} {
			raw := `{"llm":{"providers":{"p":{` + pair[0] + `}},"PROVIDERS":{"p":{` + pair[1] + `}}}}`
			if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := settings.LoadStrict(home); err == nil {
				t.Error("merged contradictory subscription aliases")
			}
		}
	}
}

/* TestIncompleteBinding checks supplied destination fields even when other settings are incomplete. */
func TestIncompleteBinding(t *testing.T) {
	s := testLogin(t)
	requestOK(t, s, defaultRequest(t, s))
	cfg, err := settings.LoadStrict(s.home)
	if err != nil {
		t.Fatal(err)
	}
	base := cfg.LLM.Providers["openai"]
	path := filepath.Join(s.home, ".vulpine", "settings.json")
	const other = "https://other.invalid/v1"
	for _, tc := range []struct {
		name                             string
		protocol, endpoint, model, image string
		conflict                         bool
	}{
		{"missing model", base.Protocol, base.BaseURL, "", "", false},
		{"missing address", base.Protocol, "", "m", "", false},
		{"missing protocol", "", base.BaseURL, "m", "", false},
		{"edited address", base.Protocol, other, "", "", true},
		{"edited protocol", "claude", base.BaseURL, "", "", true},
		{"address only", "", other, "", "", true},
		{"protocol only", "claude", "", "", "", true},
		{"bad image setting", base.Protocol, other, "m", "invalid", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := base
			p.Protocol, p.BaseURL, p.Model, p.ImageInput = tc.protocol, tc.endpoint, tc.model, tc.image
			cfg.LLM.Providers["openai"] = p
			data, err := json.Marshal(map[string]llmconfig.Settings{"llm": cfg.LLM})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			env := terminalEnv{"ANTHROPIC_API_KEY": "fixture"}
			c, _, err := interactiveModel(s.home, llmconfig.CLIOverrides{}, env.lookup)
			if tc.conflict {
				if !errors.Is(err, llmconfig.ErrCredentialConflict) || c.ProviderID != "" {
					t.Errorf("binding mismatch selected %q, error %v", c.ProviderID, err)
				}
			} else if err != nil || c.ProviderID != "anthropic" {
				t.Error("missing field blocked discovery", err)
			}
			if tc.protocol == "" || tc.endpoint == "" {
				if secret, err := settings.ReadKey(s.home, p.APIKeyRef, p); err == nil || secret != "" || errors.Is(err, llmconfig.ErrCredentialConflict) != tc.conflict {
					t.Error("wrong partial binding result", err)
				}
			}
			after, err := os.ReadFile(path)
			if err != nil || string(after) != string(data) {
				t.Fatal("settings changed", err)
			}
		})
	}
}

func TestEmptyInstallationPreview(t *testing.T) {
	_, reason, err := interactiveModel(t.TempDir(), llmconfig.CLIOverrides{}, terminalEnv{}.lookup)
	if err != nil || reason == "" {
		t.Fatal(reason, err)
	}
	first := tui.PreviewScenes()[0]
	frame, err := first.Render("empty", tui.PreviewOptions{Width: 120, Height: 36})
	if err != nil || !strings.Contains(frame, reason) {
		t.Fatalf("missing startup guidance %q: %v", reason, err)
	}
}
