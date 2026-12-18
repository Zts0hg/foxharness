package main

import (
	"context"
	"errors"
	"github.com/Zts0hg/vulpine/internal/chatgpt"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/settings"
	"github.com/Zts0hg/vulpine/internal/tui"
	"strings"
	"testing"
)

/* fixtureAccounts supplies a saved grant and a retryable catalog. */
type fixtureAccounts struct {
	broken    bool
	signedOut bool
	logins    int
}

func (f *fixtureAccounts) Accounts(context.Context) ([]chatgpt.Account, error) {
	return []chatgpt.Account{{ID: "test", Label: "Account", SignedIn: !f.signedOut}}, nil
}
func (f *fixtureAccounts) Login(context.Context, string, func(string)) (chatgpt.Account, error) {
	f.logins++
	return chatgpt.Account{ID: "test", Label: "Account", SignedIn: true}, nil
}
func (f *fixtureAccounts) Models(context.Context, string) ([]chatgpt.Model, error) {
	if f.broken {
		return nil, errors.New("catalog unavailable")
	}
	return []chatgpt.Model{{ID: "a"}, {ID: "b"}}, nil
}
func (f *fixtureAccounts) Logout(context.Context, string) error {
	f.signedOut = true
	return errors.New("remote revocation unconfirmed")
}

/* TestCatalogAvailability explains the official account list and preserves the active model on rejection. */
func TestCatalogAvailability(t *testing.T) {
	s := testLogin(t)
	for _, r := range []tui.ConnectionRequest{{Action: "chatgpt"}, {Action: "chatgpt", Account: "test"}, {Action: "renew", Account: "test"}} {
		out := requestOK(t, s, r)
		if len(out.Options) != 2 || !strings.Contains(out.Message, "Codex") || !strings.Contains(out.Message, chatgpt.UsageURL) {
			t.Errorf("%s lost the catalog or usage notice", r.Action)
		}
	}
	out := requestOK(t, s, tui.ConnectionRequest{Action: "models"})
	if strings.Count(out.Message, "Codex") != 1 {
		t.Error("missing or duplicated model list notice")
	}
	for _, opt := range out.Options {
		if opt.Request.Account == "test" && opt.Request.Model == "a" {
			requestOK(t, s, opt.Request)
			break
		}
	}
	before := s.current()
	if before.Auth != llmconfig.AuthChatGPT || before.Model != "a" {
		t.Fatal("account model not selected")
	}
	result, err := s.perform(t.Context(), tui.ConnectionRequest{Action: "direct", Model: "absent"}, nil)
	if err == nil || !strings.Contains(err.Error(), "Codex") || !strings.Contains(err.Error(), "/model") || result.Changed || s.current() != before {
		t.Error("unlisted ID lost the explanation or changed the current model")
	}
	s.accounts.(*fixtureAccounts).signedOut = true
	if got := requestOK(t, s, tui.ConnectionRequest{Action: "models"}); strings.Contains(got.Message, "Codex") {
		t.Error("API-only picker showed ChatGPT catalog advice")
	}
}

/* TestAccountRecovery keeps an expired or locally revoked account recoverable. */
func TestAccountRecovery(t *testing.T) {
	a := &fixtureAccounts{}
	active := llmconfig.ResolvedConfig{ChatGPTAccount: "test", Model: "a"}
	svc := connections{home: t.TempDir(), accounts: a, current: func() llmconfig.ResolvedConfig { return active }, activate: func(c llmconfig.ResolvedConfig, _ string, prepare func() error) error {
		if prepare != nil {
			if e := prepare(); e != nil {
				return e
			}
		}
		active = c
		return nil
	}}
	ctx := context.Background()
	opts, err := svc.perform(ctx, tui.ConnectionRequest{Action: "accounts"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range opts.Options {
		if o.Request.Action == "renew" {
			_, err = svc.perform(ctx, o.Request, nil)
		}
	}
	if err != nil || a.logins != 1 {
		t.Error("renew login unavailable", err)
	}
	result, err := svc.perform(ctx, tui.ConnectionRequest{Action: "forget", Account: "test"}, nil)
	if err != nil || active.Model != "" || !result.Changed || !strings.Contains(result.Message, "revocation unconfirmed") {
		t.Error("local outcome lost", result.Message, err)
	}
}

/* TestConnections checks reusable logins and shared versus current selection. */
func TestConnections(t *testing.T) {
	t.Run("S4.1", func(t *testing.T) {
		svc := testLogin(t)
		h := svc.home

		s, _ := settings.Load(h)
		if svc.current().APIKey != "fake" || s.LLM.DefaultProvider != "" || s.LLM.Providers["openai"].APIKeyRef == "" {
			t.Fatal("preset not activated independently")
		}

	})
	t.Run("S4.2", func(t *testing.T) {
		svc := testLogin(t)
		ctx := context.Background()
		call := func(r tui.ConnectionRequest) tui.ConnectionResult { return requestOK(t, svc, r) }

		r := tui.ConnectionRequest{Action: "api", Protocol: "claude", Endpoint: "https://local.invalid", Model: "private"}
		call(r)
		r.Secret = "custom"
		call(r)
		if svc.current().ProviderID != "openai" {
			t.Fatal("additional login switched active model")
		}
		r.Endpoint = "bad"
		if _, e := svc.perform(ctx, r, nil); e == nil {
			t.Fatal("accepted invalid endpoint")
		}

	})
	t.Run("S4.3", func(t *testing.T) {
		svc := testLogin(t)
		accounts := svc.accounts.(*fixtureAccounts)
		ctx := context.Background()
		call := func(r tui.ConnectionRequest) tui.ConnectionResult { return requestOK(t, svc, r) }

		accounts.broken = true
		r := tui.ConnectionRequest{Action: "chatgpt", Account: "test"}
		if _, e := svc.perform(ctx, r, nil); e == nil {
			t.Fatal("ignored catalog failure")
		}
		accounts.broken = false
		res := call(r)
		if len(res.Options) != 2 || accounts.logins != 0 {
			t.Fatal("retry lost catalog")
		}
		call(res.Options[1].Request)
		if svc.current().ProviderID != "openai" {
			t.Fatal("ChatGPT registration stole current model")
		}

	})
	t.Run("S4.4", func(t *testing.T) {
		svc := testLogin(t)
		h := svc.home
		call := func(r tui.ConnectionRequest) tui.ConnectionResult { return requestOK(t, svc, r) }

		call(defaultRequest(t, svc))
		c, e := resolveLLMConfig(h, llmconfig.CLIOverrides{}, nil)
		if e != nil || c.APIKey != "fake" {
			t.Fatal("default", e)
		}

	})
	t.Run("S4.5", func(t *testing.T) {
		svc := testLogin(t)
		h := svc.home
		call := func(r tui.ConnectionRequest) tui.ConnectionResult { return requestOK(t, svc, r) }
		call(defaultRequest(t, svc))

		for _, o := range call(tui.ConnectionRequest{Action: "logout"}).Options {
			if strings.HasPrefix(o.Label, "openai ·") {
				call(o.Request)
				break
			}
		}
		if svc.current().Model != "" {
			t.Fatal("logged out connection still active")
		}
		if _, e := resolveLLMConfig(h, llmconfig.CLIOverrides{}, nil); e == nil {
			t.Fatal("removed credential still resolves")
		}
		if len(call(tui.ConnectionRequest{Action: "models"}).Options) < 2 {
			t.Fatal("lost unrelated profiles")
		}

	})
	t.Run("S4.6", func(t *testing.T) {
		svc := testLogin(t)
		h := svc.home
		ctx := context.Background()
		call := func(r tui.ConnectionRequest) tui.ConnectionResult { return requestOK(t, svc, r) }
		call(requestOK(t, svc, tui.ConnectionRequest{Action: "logout"}).Options[0].Request)

		cancelled, stop := context.WithCancel(ctx)
		stop()
		if _, e := svc.perform(cancelled, tui.ConnectionRequest{Action: "api", Preset: "openai", Secret: "private"}, nil); !errors.Is(e, context.Canceled) {
			t.Fatal(e)
		}
		snapshot, e := settings.LoadStrict(h)
		if e != nil {
			t.Fatal(e)
		}
		concurrent, e := settings.LoadStrict(h)
		if e != nil {
			t.Fatal(e)
		}
		concurrent.TUI.Theme = "dark"
		if e := settings.Save(h, concurrent); e != nil {
			t.Fatal(e)
		}
		if _, e := svc.add(ctx, snapshot, "stale", llmconfig.Profile{Protocol: "openai", Model: "test", BaseURL: "https://example.invalid"}, "secret", true); e == nil {
			t.Fatal("stale profile was saved")
		}
		if svc.current().Model != "" {
			t.Fatal("cancelled selection became active")
		}

	})
}
