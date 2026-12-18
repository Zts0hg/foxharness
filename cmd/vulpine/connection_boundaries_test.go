package main

import (
	"context"
	"errors"
	"github.com/Zts0hg/vulpine/internal/chatgpt"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/settings"
	"github.com/Zts0hg/vulpine/internal/tui"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/* testLogin creates an independent service with one active API login. */
func testLogin(t *testing.T) *connections {
	t.Helper()
	var active llmconfig.ResolvedConfig
	s := &connections{home: t.TempDir(), lookup: func(string) string { return "" }, accounts: &fixtureAccounts{}, current: func() llmconfig.ResolvedConfig { return active }, activate: func(c llmconfig.ResolvedConfig, _ string, prepare func() error) error {
		if prepare != nil {
			if e := prepare(); e != nil {
				return e
			}
		}
		active = c
		return nil
	}}
	requestOK(t, s, tui.ConnectionRequest{Action: "api", Preset: "openai", Secret: "fake"})
	return s
}

/* requestOK drives the same action as a confirmed entry. */
func requestOK(t *testing.T, s *connections, r tui.ConnectionRequest) tui.ConnectionResult {
	t.Helper()
	o, e := s.perform(context.Background(), r, nil)
	if e != nil {
		t.Fatal(e)
	}
	return o
}

/* changeProfiles simulates concurrent wizard edits. */
func changeProfiles(t *testing.T, s *connections, edit func(*llmconfig.Settings)) {
	t.Helper()
	cfg, e := settings.LoadStrict(s.home)
	if e != nil {
		t.Fatal(e)
	}
	edit(&cfg.LLM)
	if e = settings.Save(s.home, cfg); e != nil {
		t.Fatal(e)
	}
}

/* defaultRequest simulates confirmation against the currently displayed settings. */
func defaultRequest(t *testing.T, s *connections) tui.ConnectionRequest {
	t.Helper()
	cfg, err := settings.LoadStrict(s.home)
	if err != nil {
		t.Fatal(err)
	}
	return tui.ConnectionRequest{Action: "default", Snapshot: defaultSnapshot(cfg.LLM, s.current())}
}

/* TestCancelBeforePublication cancels during preparation, before the next side effect. */
func TestCancelBeforePublication(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		s := testLogin(t)
		requestOK(t, s, defaultRequest(t, s))
		original := s.current()
		lookup := func(name string) string {
			if name == "OPENAI_API_KEY" {
				return "fixture"
			}
			return ""
		}
		s.lookup = lookup
		requestOK(t, s, tui.ConnectionRequest{Action: "api", Preset: "openai"})
		for _, o := range requestOK(t, s, tui.ConnectionRequest{Action: "models"}).Options {
			if o.Request.Provider == "openai-2" {
				requestOK(t, s, o.Request)
				break
			}
		}
		if s.current().SettingsProviderID != "openai-2" {
			t.Fatal("no saved environment profile")
		}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		s.lookup = func(name string) string { cancel(); return lookup(name) }
		_, err := s.perform(ctx, defaultRequest(t, s), nil)
		got, loadErr := settings.LoadStrict(s.home)
		if loadErr != nil {
			t.Fatal(loadErr)
		}
		if !errors.Is(err, context.Canceled) || got.LLM.DefaultProvider != original.SettingsProviderID {
			t.Fatalf("cancelled while resolving, default is %q, err %v", got.LLM.DefaultProvider, err)
		}
	})
	for _, action := range []string{"direct", "choose", "activate", "api", "register", "first-account-model"} {
		t.Run(action, func(t *testing.T) {
			s := testLogin(t)
			r := tui.ConnectionRequest{Action: "direct", Model: "another"}
			saves := false
			switch action {
			case "choose":
				r = requestOK(t, s, tui.ConnectionRequest{Action: "models"}).Options[0].Request
				r.Model = "another"
			case "api", "register", "first-account-model":
				saves = true
				requestOK(t, s, requestOK(t, s, tui.ConnectionRequest{Action: "logout"}).Options[0].Request)
				r = tui.ConnectionRequest{Action: "api", Preset: "openai", Secret: "second"}
				if action != "api" {
					r = tui.ConnectionRequest{Action: "register", Account: "test", Model: "a"}
					if action == "first-account-model" {
						r.Action = "choose"
					}
				}
			}
			before := s.current()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if action == "activate" {
				activate := s.activate
				s.activate = func(c llmconfig.ResolvedConfig, effort string, prepare func() error) error {
					cancel()
					return activate(c, effort, prepare)
				}
			} else {
				s.sessionEffort = func(string) (string, bool) { cancel(); return "", false }
			}
			res, err := s.perform(ctx, r, nil)
			if ctx.Err() == nil || s.current() != before || res.Changed || res.OfferDefault {
				t.Fatalf("selection changed after cancellation or hook missed, model %q, err %v", s.current().Model, err)
			}
			if saves {
				cfg, e := settings.LoadStrict(s.home)
				if e != nil || len(cfg.LLM.Providers) != 2 || cfg.LLM.DefaultProvider != "" || err != nil || !strings.Contains(res.Message, "Saved") || !strings.Contains(res.Message, "/model") {
					t.Fatal("missing saved login receipt", res.Message, err, e)
				}
			} else if !errors.Is(err, context.Canceled) {
				t.Fatal("missing cancellation", err)
			}
		})
	}
}

/* TestInactiveLogin checks credential loss across terminal actions and independent sessions. */
func TestInactiveLogin(t *testing.T) {
	t.Run("S5.3", func(t *testing.T) {
		s := testLogin(t)
		admitted := s.current()
		if err := settings.RemoveKey(s.home, admitted.APIKeyRef); err != nil {
			t.Fatal(err)
		}
		res, err := s.perform(t.Context(), tui.ConnectionRequest{Action: "direct", Model: "other"}, nil)
		if s.current().Model != "" || !res.Changed || res.Model != "" || !strings.Contains(res.Message, "/login") || err != nil {
			t.Error("stale key remained selected", res.Model, err)
		}
		if admitted.APIKey != "fake" {
			t.Error("admitted snapshot lost")
		}
		next := requestOK(t, s, tui.ConnectionRequest{Action: "api", Preset: "openai", Secret: "new"})
		if !next.Changed || s.current().APIKey != "new" {
			t.Error("new login not active")
		}
	})
	for _, action := range []string{"models", "direct", "renew", "chatgpt", "cancel", "temporary"} {
		t.Run(action, func(t *testing.T) {
			s := testLogin(t)
			requestOK(t, s, tui.ConnectionRequest{Action: "choose", Account: "test", Model: "a"})
			active := s.current()
			if active.ChatGPTAccount != "test" {
				t.Fatal("missing initial registration")
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			r := tui.ConnectionRequest{Action: action, Account: "test", Model: "b"}
			s.accounts = &catalogFault{fixtureAccounts: &fixtureAccounts{}}
			switch action {
			case "cancel":
				s.accounts = &grantRace{stop: cancel}
				r.Action = "models"
			case "temporary":
				s.accounts = &fixtureAccounts{broken: true}
				r.Action = "models"
			}
			res, err := s.perform(ctx, r, nil)
			if action == "temporary" {
				if res.Changed || s.current() != active {
					t.Fatal("cleared on catalog outage")
				}
				return
			}
			if s.current().Model != "" || !res.Changed || res.Model != "" || !strings.Contains(res.Message, "/login") || err != nil {
				t.Errorf("lost grant still active: model %q err %v", s.current().Model, err)
			}
			if action == "cancel" && len(res.Options) != 0 {
				t.Error("cancelled list reopened")
			}
			requestOK(t, s, tui.ConnectionRequest{Action: "api", Preset: "openai", Secret: "new"})
			if s.current().APIKey != "new" {
				t.Error("new login not active")
			}
		})
	}
}

/* TestStalePromotion checks a second terminal changing settings while the confirmation is open. */
func TestStalePromotion(t *testing.T) {
	for _, field := range []string{"model", "default"} {
		t.Run(field, func(t *testing.T) {
			s := testLogin(t)
			selected := requestOK(t, s, tui.ConnectionRequest{Action: "direct", Model: "session-only"})
			if !selected.OfferDefault {
				t.Fatal("no offer")
			}
			r := tui.ConnectionRequest{Action: "default", Snapshot: selected.DefaultSnapshot}
			changeProfiles(t, s, func(c *llmconfig.Settings) {
				p := c.Providers["openai"]
				if field == "model" {
					p.Model = "newer"
					c.Providers["openai"] = p
				} else {
					c.Providers["second"] = p
					c.DefaultProvider = "second"
				}
			})
			if _, err := s.perform(t.Context(), r, nil); err == nil {
				t.Error("stale offer accepted")
			}
			got, err := settings.LoadStrict(s.home)
			if err != nil || got.LLM.Providers["openai"].Model == "session-only" || got.LLM.DefaultProvider == "openai" {
				t.Error("concurrent settings overwritten", err)
			}
		})
	}
}

/* TestUnconfiguredEffort checks the actual post-resolution launch validation. */
func TestUnconfiguredEffort(t *testing.T) {
	for _, value := range []string{"auto", "high", "minimal", "max", "unsupported"} {
		cfg, mode, e := parseArgs([]string{"-effort", value}, nil)
		if e != nil {
			t.Fatal(e)
		}
		h := t.TempDir()
		resolved, _, e := launchModel(h, cfg.LLM, terminalEnv{}.lookup, mode, true)
		if e != nil {
			t.Fatal(e)
		}
		applyPersistedEffort(h, &cfg, resolved)
		e = validateEffortConfig(&cfg, resolved)
		if (e != nil) != (value == "unsupported") || cfg.EffortOverride != value {
			t.Error("preselection validation", value, e)
		}
		if value == "max" {
			s := testLogin(t)
			s.effort = value
			if _, e = s.perform(t.Context(), tui.ConnectionRequest{Action: "direct", Model: "another"}, nil); e == nil {
				t.Error("ignored actual protocol")
			}
		}
	}
}

/* TestSharedRegistrationProfiles exercises policies and independent promotion under one saved grant. */
func TestSharedRegistrationProfiles(t *testing.T) {
	s := testLogin(t)
	changeProfiles(t, s, func(cfg *llmconfig.Settings) {
		for name, policy := range map[string]string{"text": "disabled", "vision": "enabled"} {
			cfg.Providers[name] = llmconfig.Profile{Auth: llmconfig.AuthChatGPT, ChatGPTAccount: "test", Protocol: llmconfig.ProtocolResponses, Model: "b", ImageInput: policy}
		}
	})
	for _, name := range []string{"text", "vision"} {
		opts := requestOK(t, s, tui.ConnectionRequest{Action: "models"})
		seen := map[string]string{}
		var chosen tui.ConnectionRequest
		for _, o := range opts.Options {
			if o.Request.Account == "" {
				continue
			}
			if !strings.Contains(o.Label, o.Request.Provider) {
				t.Error("profile not searchable", o.Label)
			}
			if o.Current != (s.current().ProviderID == o.Request.Provider && s.current().Model == o.Request.Model) {
				t.Error("wrong current marker")
			}
			seen[o.Request.Provider] += o.Request.Model
			if o.Request.Model == "b" && o.Request.Provider == name {
				chosen = o.Request
			}
		}
		if seen["text"] != "ab" || seen["vision"] != "ab" || chosen.Provider == "" {
			t.Fatal("missing named catalog", seen)
		}
		requestOK(t, s, chosen)
		if s.current().SettingsProviderID != name || (name == "vision") != (s.current().ImageInput == "enabled") {
			t.Fatal("wrong policy")
		}
		requestOK(t, s, defaultRequest(t, s))
		cfg, e := settings.LoadStrict(s.home)
		if e != nil || cfg.LLM.DefaultProvider != name {
			t.Fatal("wrong default", e)
		}
	}
}

/* TestCurrentRouteMarker compares actual route and billing identity before displaying current. */
func TestCurrentRouteMarker(t *testing.T) {
	s := testLogin(t)
	active := s.current()
	s.current = func() llmconfig.ResolvedConfig { return active }
	s.lookup = func(name string) string {
		if name == "OPENAI_API_KEY" {
			return "environment"
		}
		return ""
	}
	check := func(expected int) {
		t.Helper()
		count := 0
		for _, o := range requestOK(t, s, tui.ConnectionRequest{Action: "models"}).Options {
			if o.Current {
				count++
			}
		}
		if count != expected {
			t.Fatalf("got %d current routes, want %d", count, expected)
		}
	}
	check(1)
	active.APIKey = "override"
	active.APIKeySource = "cli"
	active.APIKeyRef = ""
	check(0)
	active.SettingsProviderID = ""
	active.BaseURL = "http://localhost:9999"
	check(0)
}

/* grantRace simulates refresh denial or an unavailable store during recovery. */
type grantRace struct {
	fixtureAccounts
	stop       func()
	storeFault bool
	reads      int
}

/* Accounts can fail on the post-catalog status check. */
func (f *grantRace) Accounts(ctx context.Context) ([]chatgpt.Account, error) {
	f.reads++
	if f.reads > 1 && f.storeFault {
		return nil, errors.New("account store unavailable")
	}
	return f.fixtureAccounts.Accounts(ctx)
}

/* Models revokes a rejected grant while cancellation is in flight. */
func (f *grantRace) Models(context.Context, string) ([]chatgpt.Model, error) {
	if !f.storeFault {
		f.signedOut = true
		f.stop()
	}
	return nil, errors.New("catalog unavailable")
}

/* TestGrantReceiptRecovery distinguishes confirmed loss from unverified current status. */
func TestGrantReceiptRecovery(t *testing.T) {
	for _, fault := range []bool{false, true} {
		s := testLogin(t)
		ctx, cancel := context.WithCancel(t.Context())
		s.accounts = &grantRace{stop: cancel, storeFault: fault}
		out, e := s.perform(ctx, tui.ConnectionRequest{Action: "renew", Account: "test"}, nil)
		cancel()
		text := out.Message
		if e != nil {
			text = e.Error()
		}
		if !strings.Contains(text, "Account") || !strings.Contains(text, "/login") || strings.Contains(text, "Signed in as") {
			t.Error("wrong grant outcome", text)
		}
		if fault && (!strings.Contains(text, "saved") || !strings.Contains(text, chatgpt.UsageURL) || !strings.Contains(text, "unavailable")) {
			t.Error("missing saved receipt", text)
		}
	}
}

/* TestCommittedCatalogCancel observes the grant after authorization has already succeeded. */
func TestCommittedCatalogCancel(t *testing.T) {
	s := testLogin(t)
	for _, action := range []string{"renew", "chatgpt"} {
		ctx, stop := context.WithCancel(context.Background())
		s.accounts = &catalogFault{fixtureAccounts: &fixtureAccounts{}, stop: stop}
		o, e := s.perform(ctx, tui.ConnectionRequest{Action: action}, nil)
		stop()
		if e != nil || len(o.Options) != 0 || !strings.Contains(o.Message, "Account") || !strings.Contains(o.Message, chatgpt.UsageURL) || !strings.Contains(o.Message, "/model") {
			t.Error("lost login receipt", action, o.Message, e)
		}
	}
}

/* TestLoginBoundaries checks removal, stale choices, saved defaults and grant loss. */
func TestLoginBoundaries(t *testing.T) {
	ctx := context.Background()
	t.Run("home", func(t *testing.T) {
		for _, h := range []string{"", ".", "relative"} {
			if _, _, e := interactiveModel(h, llmconfig.CLIOverrides{}, terminalEnv{}.lookup); e == nil {
				t.Error("accepted relative home", h)
			}
		}
	})
	for _, action := range []string{"models", "logout"} {
		t.Run("changed-"+action, func(t *testing.T) {
			s := testLogin(t)
			r := requestOK(t, s, tui.ConnectionRequest{Action: action}).Options[0].Request
			changeProfiles(t, s, func(cfg *llmconfig.Settings) {
				p := cfg.Providers["openai"]
				p.BaseURL = "https://different.invalid"
				var e error
				p.APIKeyRef, e = settings.StoreKey(s.home, p, "replacement")
				if e != nil {
					t.Fatal(e)
				}
				cfg.Providers["openai"] = p
			})
			if _, e := s.perform(ctx, r, nil); e == nil || s.current().APIKey != "fake" {
				t.Fatal("accepted stale choice")
			}
		})
	}
	t.Run("alias", func(t *testing.T) {
		s := testLogin(t)
		changeProfiles(t, s, func(cfg *llmconfig.Settings) { cfg.Providers["alias"] = cfg.Providers["openai"] })
		requestOK(t, s, requestOK(t, s, tui.ConnectionRequest{Action: "logout"}).Options[0].Request)
		if s.current().Model != "" {
			t.Fatal("alias retained a deleted key")
		}
	})
	t.Run("busy", func(t *testing.T) {
		s := testLogin(t)
		pick := requestOK(t, s, tui.ConnectionRequest{Action: "logout"}).Options[0].Request
		s.activate = func(llmconfig.ResolvedConfig, string, func() error) error { return errors.New("busy") }
		if _, e := s.perform(ctx, pick, nil); e == nil {
			t.Fatal("retired busy route")
		}
		if len(requestOK(t, s, tui.ConnectionRequest{Action: "logout"}).Options) != 2 {
			t.Fatal("deleted before retirement")
		}
	})
	t.Run("padded-default", func(t *testing.T) {
		s := testLogin(t)
		changeProfiles(t, s, func(cfg *llmconfig.Settings) { cfg.DefaultProvider = " openai-2 " })
		requestOK(t, s, tui.ConnectionRequest{Action: "api", Preset: "openai", Secret: "additional"})
		if _, e := resolveLLMConfig(s.home, llmconfig.CLIOverrides{}, nil); e == nil {
			t.Fatal("unrequested global promotion")
		}
	})
	for _, missing := range []bool{false, true} {
		t.Run("unusable", func(t *testing.T) {
			s := testLogin(t)
			changeProfiles(t, s, func(cfg *llmconfig.Settings) {
				p := cfg.Providers["openai"]
				p.Model = ""
				if missing {
					cfg.Providers["openai"] = llmconfig.Profile{Model: "replaced"}
				} else {
					cfg.Providers["openai"] = p
				}
			})
			opts := requestOK(t, s, tui.ConnectionRequest{Action: "logout"})
			if len(opts.Options) != 2 {
				t.Fatal("login missing from removal list")
			}
			requestOK(t, s, opts.Options[0].Request)
			if s.current().Model != "" {
				t.Fatal("active key retained")
			}
		})
	}
	t.Run("damaged-after-load", func(t *testing.T) {
		s := testLogin(t)
		snapshot, _ := settings.LoadStrict(s.home)
		dir := filepath.Join(s.home, ".vulpine")
		path := filepath.Join(dir, "credentials", "keys.json")
		before, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(dir, "settings.json"), []byte("{"), 0600); e != nil {
			t.Fatal(e)
		}
		p := snapshot.LLM.Providers["openai"]
		p.APIKeyRef = ""
		if _, e = s.add(ctx, snapshot, "extra", p, "uncommitted", false); e == nil {
			t.Fatal("ignored damage")
		}
		after, e := os.ReadFile(path)
		if e != nil || string(before) != string(after) {
			t.Fatal("credential file changed", e)
		}
	})
	t.Run("account-alias", func(t *testing.T) {
		s := testLogin(t)
		changeProfiles(t, s, func(cfg *llmconfig.Settings) {
			p := llmconfig.Profile{Protocol: llmconfig.ProtocolResponses, Auth: llmconfig.AuthChatGPT, ChatGPTAccount: "test"}
			cfg.Providers["a"] = p
			p.Model = "a"
			cfg.Providers["b"] = p
		})
		opts := requestOK(t, s, tui.ConnectionRequest{Action: "models"})
		r := opts.Options[len(opts.Options)-1].Request
		if r.Provider != "b" {
			t.Error("incomplete alias chosen", r.Provider)
		}
		s.accounts.(*fixtureAccounts).signedOut = true
		r.Provider = ""
		if _, e := s.perform(ctx, r, nil); e == nil {
			t.Fatal("accepted removed grant")
		}
	})
	t.Run("mixed", func(t *testing.T) {
		p := llmconfig.Profile{Protocol: llmconfig.ProtocolResponses, Auth: llmconfig.AuthChatGPT, ChatGPTAccount: "test", APIKeyRef: "mixed", Model: "a"}
		if _, e := llmconfig.Resolve(llmconfig.Settings{DefaultProvider: "a", Providers: map[string]llmconfig.Profile{"a": p}}, llmconfig.EnvOverrides{}, llmconfig.CLIOverrides{}, nil); e == nil {
			t.Fatal("mixed credentials")
		}
	})
	t.Run("cancel", func(t *testing.T) {
		s := testLogin(t)
		wait, stop := context.WithCancel(ctx)
		defer stop()
		s.accounts = &catalogFault{fixtureAccounts: &fixtureAccounts{}, stop: stop}
		if _, e := s.perform(wait, tui.ConnectionRequest{Action: "models"}, nil); !errors.Is(e, context.Canceled) {
			t.Fatal("partial result after cancel", e)
		}
	})
	t.Run("expired", func(t *testing.T) {
		s := testLogin(t)
		s.accounts = &catalogFault{fixtureAccounts: &fixtureAccounts{}}
		_, e := s.perform(ctx, tui.ConnectionRequest{Action: "chatgpt", Account: "test"}, nil)
		if e == nil || strings.Contains(e.Error(), "login saved") || !strings.Contains(e.Error(), "Account") || !strings.Contains(e.Error(), "/login") {
			t.Fatal("wrong expired grant guidance", e)
		}
	})
	t.Run("grant-saved", func(t *testing.T) {
		s := testLogin(t)
		s.accounts.(*fixtureAccounts).broken = true
		_, e := s.perform(ctx, tui.ConnectionRequest{Action: "chatgpt", Account: "test"}, nil)
		if e == nil || !strings.Contains(e.Error(), chatgpt.UsageURL) || !strings.Contains(e.Error(), "catalog unavailable") {
			t.Fatal("missing usage or recovery", e)
		}
	})
}

/* catalogFault simulates terminal grant denial or cancellation during listing. */
type catalogFault struct {
	*fixtureAccounts
	stop func()
}

/* Models changes account state while fetching a catalog. */
func (f *catalogFault) Models(context.Context, string) ([]chatgpt.Model, error) {
	if f.stop != nil {
		f.stop()
		return nil, context.Canceled
	}
	f.signedOut = true
	return nil, errors.New("authorization expired")
}

/* mixedAccounts represents two local registrations for the same email address. */
type mixedAccounts struct{ fixtureAccounts }

func (*mixedAccounts) Accounts(context.Context) ([]chatgpt.Account, error) {
	return []chatgpt.Account{{ID: "one", Label: "user@example.invalid one", SignedIn: true}, {ID: "two", Label: "user@example.invalid two"}}, nil
}

/* TestLoginAccountStatus checks identity and action on the main choice for each registration. */
func TestLoginAccountStatus(t *testing.T) {
	s := testLogin(t)
	s.accounts = &mixedAccounts{}
	opts := requestOK(t, s, tui.ConnectionRequest{Action: "accounts"}).Options
	want := map[string]string{"one": "Signed in · Reuse", "two": "Signed out · Sign in"}
	renew := 0
	for _, o := range opts {
		id := o.Request.Account
		if id == "" {
			continue
		}
		if o.Request.Action == "renew" {
			renew++
			if id != "one" {
				t.Fatal("renewal offered on signed-out registration")
			}
			continue
		}
		if o.Request.Action != "chatgpt" || want[id] == "" || !strings.Contains(o.Label, want[id]) || !strings.Contains(o.Label, "user@example.invalid "+id) {
			t.Errorf("ambiguous account choice %q", o.Label)
		}
		delete(want, id)
	}
	if len(want) != 0 || renew != 1 {
		t.Error("missing account choices")
	}
}

/* TestAccountChoiceAfterPeerChange binds reuse and sign-in to the displayed state. */
func TestAccountChoiceAfterPeerChange(t *testing.T) {
	for _, signedOut := range []bool{false, true} {
		s := testLogin(t)
		a := s.accounts.(*fixtureAccounts)
		a.signedOut = signedOut
		choices := requestOK(t, s, tui.ConnectionRequest{Action: "accounts"})
		choice := choices.Options[0].Request
		if choice.Account != "test" {
			t.Fatal("wrong account")
		}
		a.signedOut = !signedOut
		res, err := s.perform(t.Context(), choice, nil)
		if err == nil || !strings.Contains(err.Error(), "/login") || a.logins != 0 || len(res.Options) != 0 {
			t.Errorf("changed operation after peer update, originally signed out %t, logins %d, err %v", signedOut, a.logins, err)
		}
		a.signedOut = signedOut
		a.logins = 0
		res = requestOK(t, s, choice)
		if len(res.Options) != 2 || (a.logins == 1) != signedOut {
			t.Error("incorrect original action", a.logins)
		}
	}
}

/* TestAccountFieldNormalization compares explicit resolution and selection from the same list. */
func TestAccountFieldNormalization(t *testing.T) {
	for _, field := range []string{"", "  ", "  test  "} {
		t.Run("account="+field, func(t *testing.T) {
			s := testLogin(t)
			p := llmconfig.Profile{Protocol: llmconfig.ProtocolOpenAI, BaseURL: "http://localhost:9876/v1", Model: "api", Auth: llmconfig.AuthNone, ChatGPTAccount: field}
			account := strings.TrimSpace(field)
			if account != "" {
				p = llmconfig.Profile{Protocol: llmconfig.ProtocolResponses, Auth: llmconfig.AuthChatGPT, ChatGPTAccount: field, Model: "a"}
			}
			changeProfiles(t, s, func(cfg *llmconfig.Settings) { cfg.DefaultProvider = "openai"; cfg.Providers["another"] = p })
			selected, err := resolveLLMConfig(s.home, llmconfig.CLIOverrides{ProviderID: "another"}, terminalEnv{}.lookup)
			if err != nil || selected.ChatGPTAccount != account {
				t.Fatal("explicit selection", err)
			}
			opts := requestOK(t, s, tui.ConnectionRequest{Action: "models"})
			for _, option := range opts.Options {
				if option.Request.Provider != "another" || option.Request.Model != p.Model {
					continue
				}
				if option.Request.Account != account {
					t.Fatal("wrong account")
				}
				res := requestOK(t, s, option.Request)
				if !res.Changed || s.current() != selected {
					t.Fatal("selection differed from explicit resolution")
				}
				return
			}
			t.Fatal("missing usable profile")
		})
	}
}
