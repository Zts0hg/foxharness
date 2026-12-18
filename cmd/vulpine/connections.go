package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Zts0hg/vulpine/internal/chatgpt"
	"github.com/Zts0hg/vulpine/internal/configcmd"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/llmresolve"
	"github.com/Zts0hg/vulpine/internal/settings"
	"github.com/Zts0hg/vulpine/internal/tui"
	"os"
	"sort"
	"strings"
	"time"
)

const catalogAvailability = "ChatGPT model availability may differ from Codex."

/* accountClient separates account authorization from model activation. */
type accountClient interface {
	Accounts(context.Context) ([]chatgpt.Account, error)
	Login(context.Context, string, func(string)) (chatgpt.Account, error)
	Models(context.Context, string) ([]chatgpt.Model, error)
	Logout(context.Context, string) error
}

/* connections owns connection operations for one interactive terminal. */
type connections struct {
	home          string
	lookup        llmconfig.EnvLookup
	accounts      accountClient
	current       func() llmconfig.ResolvedConfig
	activate      func(llmconfig.ResolvedConfig, string, func() error) error
	effort        string
	sessionEffort func(string) (string, bool)
	open          func(context.Context, string)
}

/* newConnections binds after the application has opened its session. */
func newConnections(home, effort string, current func() *tuiRuntimeComposition) *connections {
	return &connections{home: home, effort: effort, accounts: chatgpt.New(home), lookup: os.Getenv, open: chatgpt.OpenBrowser,
		sessionEffort: func(protocol string) (string, bool) {
			c := current()
			c.mu.Lock()
			defer c.mu.Unlock()
			value, ok := c.sessionEfforts[protocol]
			return value, ok
		},
		current: func() llmconfig.ResolvedConfig { return current().launchConfig().ResolvedLLM },
		activate: func(c llmconfig.ResolvedConfig, e string, prepare func() error) error {
			return current().replace(c, e, prepare)
		}}
}

/* checkLogin retires a confirmed missing login between tasks, preserving the binding on read errors. */
func (s *connections) checkLogin(ctx context.Context) (bool, error) {
	c := s.current()
	if c.Model == "" {
		return false, nil
	}
	err := llmresolve.CheckLogin(ctx, s.home, c, s.accounts)
	if !errors.Is(err, llmresolve.ErrLoginRemoved) {
		return false, err
	}
	if err := s.activate(llmconfig.ResolvedConfig{}, "", nil); err != nil {
		return false, err
	}
	return true, nil
}

/* removedLogin reports a committed retirement even if the catalog was dismissed. */
func removedLogin(out tui.ConnectionResult, err error) (tui.ConnectionResult, error) {
	out.Changed = true
	out.OfferDefault = false
	if err != nil && !errors.Is(err, context.Canceled) {
		out.Message = strings.TrimSpace(out.Message + " " + err.Error())
	}
	out.Message = strings.TrimSpace(out.Message + " Current login removed. Use /login or /model.")
	return out, nil
}

/* perform keeps credential resolution outside the terminal model. */
func (s *connections) perform(ctx context.Context, r tui.ConnectionRequest, display func(string)) (tui.ConnectionResult, error) {
	if err := ctx.Err(); err != nil {
		return tui.ConnectionResult{}, err
	}
	if r.Action == "direct" {
		if removed, err := s.checkLogin(ctx); err != nil {
			return tui.ConnectionResult{}, err
		} else if removed {
			return removedLogin(tui.ConnectionResult{}, nil)
		}
	}
	out, err := s.execute(ctx, r, display)
	if out.Changed || s.current().Model == "" {
		return out, err
	}
	// A denied refresh can remove a grant even if the user cancelled the catalog.
	// Use a bounded local status check independent of the cancelled request.
	check, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if removed, _ := s.checkLogin(check); removed {
		if ctx.Err() != nil {
			out.Options = nil
		}
		return removedLogin(out, err)
	}
	return out, err
}

/* execute resolves and applies the requested action only. */
func (s *connections) execute(ctx context.Context, r tui.ConnectionRequest, display func(string)) (tui.ConnectionResult, error) {
	var out tui.ConnectionResult
	if err := ctx.Err(); err != nil {
		return out, err
	}
	cfg, err := settings.LoadStrict(s.home)
	if err != nil {
		return out, err
	}
	active := s.current()
	switch r.Action {
	case "login":
		out.Options = append(out.Options, tui.ConnectionOption{Label: "ChatGPT · sign in or reuse an account", Request: tui.ConnectionRequest{Action: "accounts"}})
		for _, p := range configcmd.Catalog {
			action := "key"
			if p.Auth == llmconfig.AuthNone || strings.TrimSpace(s.lookup(p.APIKeyEnv)) != "" {
				action = "api"
			}
			out.Options = append(out.Options, tui.ConnectionOption{Label: p.ID + " · " + p.Model, Request: tui.ConnectionRequest{Action: action, Preset: p.ID}})
		}
		out.Options = append(out.Options, tui.ConnectionOption{Label: "Custom", Request: tui.ConnectionRequest{Action: "custom"}})
		return out, nil
	case "accounts", "logout", "models":
		return s.options(ctx, cfg, r.Action)
	case "chatgpt", "renew":
		return s.authorize(ctx, r, display)
	case "api":
		p := llmconfig.Profile{Protocol: r.Protocol, BaseURL: strings.TrimSpace(r.Endpoint), Model: strings.TrimSpace(r.Model), Auth: llmconfig.AuthNone}
		name := "custom"
		if r.Preset != "" {
			preset, ok := configcmd.PresetByID(r.Preset)
			if !ok {
				return out, errors.New("unknown provider preset")
			}
			name = preset.ID
			p = llmconfig.Profile{Protocol: preset.Protocol, BaseURL: preset.BaseURL, Model: preset.Model, Auth: preset.Auth, APIKeyEnv: preset.APIKeyEnv}
		}
		if r.Secret != "" {
			p.APIKeyEnv = ""
			p.Auth = llmconfig.AuthAPIKey
		}
		return s.add(ctx, cfg, name, p, r.Secret, false)
	case "direct":
		if active.Model == "" {
			return out, errors.New("choose a provider with /model or /login first")
		}
		if active.Auth == llmconfig.AuthChatGPT {
			models, e := s.accounts.Models(ctx, active.ChatGPTAccount)
			if e != nil {
				return out, e
			}
			found := false
			for _, m := range models {
				if m.ID == r.Model {
					found = true
					break
				}
			}
			if !found {
				return out, errors.New("Model unavailable for this account. Use /model. " + catalogAvailability)
			}
		}
		if err := ctx.Err(); err != nil {
			return out, err
		}
		return s.selectModel(ctx, cfg.LLM, active.WithModel(r.Model))
	case "choose", "register":
		if r.Provider != "" && r.Snapshot != profileSnapshot(cfg.LLM.Providers[r.Provider]) {
			return out, errors.New("connection changed, reopen /model")
		}
		if r.Account != "" {
			if err := s.requireAccount(ctx, r.Account); err != nil {
				return out, err
			}
		}
		if r.CreatesAccountProfile() {
			p := llmconfig.Profile{Protocol: llmconfig.ProtocolResponses, Auth: llmconfig.AuthChatGPT, ChatGPTAccount: r.Account, Model: r.Model}
			return s.add(ctx, cfg, "chatgpt", p, "", r.Action == "choose")
		}
		var next llmconfig.ResolvedConfig
		if r.Preset != "" {
			preset, ok := configcmd.PresetByID(r.Preset)
			if !ok {
				return out, errors.New("missing provider preset")
			}
			next, err = presetConnection(s.home, preset, s.lookup)
		} else {
			next, err = llmresolve.Resolve(s.home, cfg.LLM, llmconfig.EnvOverrides{}, llmconfig.CLIOverrides{ProviderID: r.Provider}, s.lookup)
		}
		if err != nil {
			return out, err
		}
		if r.Model != "" {
			next = next.WithModel(r.Model)
		}
		if next.Auth != llmconfig.AuthChatGPT {
			if e := localConnection(s.home, next); e != nil {
				return out, e
			}
		} else if next.ChatGPTAccount != r.Account {
			return out, errors.New("account changed, reopen /model")
		}
		if err := ctx.Err(); err != nil {
			return out, err
		}
		return s.selectModel(ctx, cfg.LLM, next)
	case "default":
		id := active.SettingsProviderID
		if id == "" || active.Model == "" {
			return out, errors.New("save a connection with /login first")
		}
		if r.Snapshot != defaultSnapshot(cfg.LLM, active) {
			return out, errors.New("shared selection changed, reopen /model before setting a default")
		}
		saved, e := llmresolve.Resolve(s.home, cfg.LLM, llmconfig.EnvOverrides{}, llmconfig.CLIOverrides{ProviderID: id}, s.lookup)
		if e != nil || !saved.WithModel(active.Model).Equal(active) {
			return out, errors.New("connection changed or overridden, select its saved profile before setting a default")
		}
		if e = llmresolve.CheckLogin(ctx, s.home, active, s.accounts); e != nil {
			return out, e
		}
		if e = settings.SetProviderModel(cfg, id, active.Model); e != nil {
			return out, e
		}
		if e = settings.SetDefaultProvider(cfg, id); e != nil {
			return out, e
		}
		// Once the atomic save starts, report its actual outcome even after Esc.
		if e = ctx.Err(); e != nil {
			return out, e
		}
		if e = settings.Save(s.home, cfg); e != nil {
			return out, e
		}
		out.Message = "Global default saved: " + id + " / " + active.Model
		return out, nil
	case "forget":
		return s.forget(ctx, cfg, r, active)
	}
	return out, errors.New("unknown connection action")
}

/* defaultSnapshot binds confirmation to both the proposed profile and the default it would replace. */
func defaultSnapshot(cfg llmconfig.Settings, c llmconfig.ResolvedConfig) [32]byte {
	id := strings.TrimSpace(cfg.DefaultProvider)
	b, _ := json.Marshal(struct {
		Target, Model, Previous string
		Profile, Default        [32]byte
	}{c.SettingsProviderID, c.Model, id, profileSnapshot(cfg.Providers[c.SettingsProviderID]), profileSnapshot(cfg.Providers[id])})
	return sha256.Sum256(b)
}

/* profileSnapshot binds the picker to one immutable route without copying its key to the view. */
func profileSnapshot(p llmconfig.Profile) [32]byte {
	b, _ := json.Marshal(p)
	return sha256.Sum256(b)
}

/* requireAccount rejects a model selection after the grant has disappeared. */
func (s *connections) requireAccount(ctx context.Context, id string) error {
	_, signedIn, err := llmresolve.SignedInAccount(ctx, s.accounts, id)
	if err != nil {
		return err
	}
	if !signedIn {
		return errors.New("ChatGPT account changed, use /login")
	}
	return ctx.Err()
}

/* forget admits retirement before removing a credential used by the active provider. */
func (s *connections) forget(ctx context.Context, cfg *settings.Settings, r tui.ConnectionRequest, active llmconfig.ResolvedConfig) (tui.ConnectionResult, error) {
	var out tui.ConnectionResult
	var err error
	message := "Signed out."
	removeActive := r.Account != "" && active.ChatGPTAccount == r.Account
	if r.Account == "" {
		if r.KeyRef == "" || r.Snapshot != keySnapshot(cfg.LLM, r.KeyRef) {
			return out, errors.New("login changed, reopen /logout")
		}
		removeActive = active.APIKeySource == "stored" && active.APIKeyRef == r.KeyRef
	}
	remove := func() error {
		if r.Account == "" {
			return settings.RemoveKey(s.home, r.KeyRef)
		}
		if err = s.accounts.Logout(ctx, r.Account); err != nil {
			// Revocation can fail after local credentials have been removed.
			check, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
			defer cancel()
			_, signedIn, e := llmresolve.SignedInAccount(check, s.accounts, r.Account)
			if e != nil {
				return errors.Join(err, e)
			}
			if signedIn {
				return err
			}
			message = err.Error()
		}

		return nil
	}
	if removeActive {
		err = s.activate(llmconfig.ResolvedConfig{}, "", remove)
		out.Changed = err == nil
		message += " Use /login or /model to continue."
	} else {
		err = remove()
	}
	if err != nil {
		return tui.ConnectionResult{}, err
	}
	out.Message = message
	return out, nil
}

/* add validates a draft before storing a fresh profile, never overwriting an existing route. */
func (s *connections) add(ctx context.Context, cfg *settings.Settings, name string, p llmconfig.Profile, secret string, force bool) (tui.ConnectionResult, error) {
	var out tui.ConnectionResult
	id := name
	for i := 2; ; i++ {
		if _, ok := cfg.LLM.Providers[id]; !ok && strings.TrimSpace(cfg.LLM.DefaultProvider) != id {
			break
		}
		id = fmt.Sprintf("%s-%d", name, i)
	}
	draft := p
	draft.APIKey = secret
	resolved, err := llmresolve.Resolve(s.home, llmconfig.Settings{Providers: map[string]llmconfig.Profile{id: draft}, DefaultProvider: id}, llmconfig.EnvOverrides{}, llmconfig.CLIOverrides{}, s.lookup)
	if err != nil {
		return out, err
	}
	if p.Auth != llmconfig.AuthChatGPT {
		if e := localConnection(s.home, resolved); e != nil {
			return out, e
		}
	}
	if err = ctx.Err(); err != nil {
		return out, err
	}
	ref, err := settings.SaveLogin(s.home, cfg, id, p, secret)
	if err != nil {
		return out, err
	}
	if ref != "" {
		resolved.APIKeySource = "stored"
		resolved.APIKeyRef = ref
	}
	if active := s.current(); !force && active.Model != "" {
		// An unverified login may still be usable. Only confirmed loss permits activation.
		if err := llmresolve.CheckLogin(ctx, s.home, active, s.accounts); !errors.Is(err, llmresolve.ErrLoginRemoved) {
			out.Message = "Saved " + id + ". Use /model to switch."
			return out, nil
		}
	}
	out, err = s.selectModel(ctx, cfg.LLM, resolved)
	if errors.Is(err, context.Canceled) {
		// The profile was saved, but the session did not switch.
		return tui.ConnectionResult{Message: "Saved " + id + ". Selection cancelled. Use /model to switch."}, nil
	}
	if err != nil {
		return out, fmt.Errorf("saved %s, use /model to retry: %w", id, err)
	}
	return out, nil
}

/* selectModel activates one route and returns its public presentation. */
func (s *connections) selectModel(ctx context.Context, profiles llmconfig.Settings, c llmconfig.ResolvedConfig) (tui.ConnectionResult, error) {
	var out tui.ConnectionResult
	next := vulpineConfig{EffortOverride: s.effort}
	if c.Model != "" {
		applyPersistedEffort(s.home, &next, c)
		if s.sessionEffort != nil {
			if value, ok := s.sessionEffort(c.Protocol); ok {
				next.EffortOverride = value
			}
		}
		if err := validateEffortConfig(&next, c); err != nil {
			return out, err
		}
	} else {
		next.EffortOverride = ""
	}
	// Recheck after provider construction, inside the run admission gate.
	if err := s.activate(c, next.EffortOverride, func() error {
		if err := llmresolve.CheckLogin(ctx, s.home, c, s.accounts); err != nil {
			return err
		}
		return ctx.Err()
	}); err != nil {
		return out, err
	}
	out = tui.ConnectionResult{Changed: true, Provider: c.ProviderID, Profile: c.SettingsProviderID, Protocol: c.Protocol, Account: c.ChatGPTAccount, Model: c.Model, Effort: next.EffortOverride, OfferDefault: c.SettingsProviderID != ""}
	if out.OfferDefault {
		out.DefaultSnapshot = defaultSnapshot(profiles, c)
	}
	out.Message = "Selected " + c.ProviderID + " / " + c.Model
	if c.ChatGPTAccount != "" {
		out.Message += " · ChatGPT plan may use credits. " + chatgpt.UsageURL
	}
	return out, nil
}

/* authorize preserves a completed grant if model discovery fails. */
func (s *connections) authorize(ctx context.Context, r tui.ConnectionRequest, display func(string)) (tui.ConnectionResult, error) {
	var out tui.ConnectionResult
	accounts, err := s.accounts.Accounts(ctx)
	if err != nil {
		return out, err
	}
	label := r.Account
	if r.Account != "" {
		found := false
		wantSignedIn := !r.SignIn
		for _, a := range accounts {
			if a.ID == r.Account && a.SignedIn == wantSignedIn {
				found = true
				label = a.Label
				break
			}
		}
		if !found {
			return out, errors.New("ChatGPT account status changed. Use /login to choose again")
		}
	}
	if r.Account == "" || r.SignIn || r.Action == "renew" {
		a, e := s.accounts.Login(ctx, r.Account, func(link string) {
			if display != nil {
				display(link)
			}
			if s.open != nil {
				s.open(ctx, link)
			}
		})
		if e != nil {
			return out, e
		}
		r.Account = a.ID
		label = a.Label
	}
	out.Message = "Signed in as " + label + ". ChatGPT plan usage may consume credits. " + chatgpt.UsageURL + " Use /model to choose a model."
	models, e := s.accounts.Models(ctx, r.Account)
	if e != nil || len(models) == 0 || ctx.Err() != nil {
		if failure := s.catalogError(ctx, r.Account, label, e); failure != nil {
			return tui.ConnectionResult{}, failure
		}
		return out, nil
	}
	out.Message += " " + catalogAvailability
	for _, m := range models {
		out.Options = append(out.Options, tui.ConnectionOption{Label: m.ID + " · " + m.Name, Request: tui.ConnectionRequest{Action: "register", Account: r.Account, Model: m.ID}})
	}

	return out, nil
}

/*
catalogError rechecks the committed grant independently of catalog cancellation.

	A nil error means the catalog was dismissed and the saved receipt is still accurate.
*/
func (s *connections) catalogError(ctx context.Context, id, label string, cause error) error {
	check, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	account, signedIn, e := llmresolve.SignedInAccount(check, s.accounts, id)
	if e != nil {
		return fmt.Errorf("ChatGPT login saved · %s. Current status unavailable (%v). Plan usage may consume credits. %s. Check /login or /model", label, e, chatgpt.UsageURL)
	}
	if cause == nil {
		cause = errors.New("no visible models")
	}
	if signedIn {
		if ctx.Err() != nil {
			return nil
		}
		return fmt.Errorf("ChatGPT login saved · %s. Plan usage may consume credits. %s. %v. Retry with /model or /login", account.Label, chatgpt.UsageURL, cause)
	}
	return fmt.Errorf("ChatGPT · %s. Authorization unavailable (%v). Sign in again with /login", label, cause)
}

/* keyProfiles returns all names attached to one protected login, including incomplete profiles. */
func keyProfiles(cfg llmconfig.Settings, ref string) []string {
	var names []string
	for id, p := range cfg.Providers {
		if p.APIKeyRef == ref {
			names = append(names, id)
		}
	}
	sort.Strings(names)
	return names
}

/* keySnapshot prevents a stale logout menu from addressing a replacement login. */
func keySnapshot(cfg llmconfig.Settings, ref string) [32]byte {
	b, _ := json.Marshal(append(keyProfiles(cfg, ref), ref))
	return sha256.Sum256(b)
}

/* options lists public account and model choices without resolving keys into the view. */
func (s *connections) options(ctx context.Context, cfg *settings.Settings, action string) (tui.ConnectionResult, error) {
	var out tui.ConnectionResult
	add := func(label string, r tui.ConnectionRequest) {
		out.Options = append(out.Options, tui.ConnectionOption{Label: label, Request: r})
	}
	active := s.current()
	addModel := func(label string, r tui.ConnectionRequest, c llmconfig.ResolvedConfig) {
		out.Options = append(out.Options, tui.ConnectionOption{Label: label, Request: r, Current: c.Model != "" && c.Equal(active)})
	}
	registered := map[string][]llmconfig.ResolvedConfig{}
	if action == "logout" {
		refs, e := settings.StoredKeyIDs(s.home)
		if e != nil {
			out.Message = "API login store unavailable. " + e.Error()
		}
		for _, ref := range refs {
			names := keyProfiles(cfg.LLM, ref)
			label := strings.Join(names, ", ")
			if len(names) == 0 {
				label = "Unlinked API login"
			}
			add(label+" · "+ref, tui.ConnectionRequest{Action: "forget", KeyRef: ref, Snapshot: keySnapshot(cfg.LLM, ref)})
		}
	}
	for _, id := range profileNames(cfg.LLM) {
		p, exists := cfg.LLM.Providers[id]
		if !exists || action != "models" {
			continue
		}
		if p.UsesChatGPT() {
			if c, e := llmresolve.Resolve(s.home, cfg.LLM, llmconfig.EnvOverrides{}, llmconfig.CLIOverrides{ProviderID: id}, s.lookup); e == nil {
				registered[c.ChatGPTAccount] = append(registered[c.ChatGPTAccount], c)
			}
			continue
		}

		c, err := savedConnection(s.home, cfg.LLM, id, s.lookup)
		if err != nil {
			continue
		}
		addModel(id+" / "+c.Model, tui.ConnectionRequest{Action: "choose", Provider: id, Model: c.Model, Snapshot: profileSnapshot(p)}, c)
	}
	if action == "models" {
		for _, p := range configcmd.Catalog {
			if p.APIKeyEnv == "" || strings.TrimSpace(s.lookup(p.APIKeyEnv)) == "" {
				continue
			}
			if c, e := presetConnection(s.home, p, s.lookup); e == nil {
				addModel(p.ID+" / "+p.Model+" · environment", tui.ConnectionRequest{Action: "choose", Preset: p.ID, Model: p.Model}, c)
			}
		}
	}
	accounts, e := s.accounts.Accounts(ctx)
	if e != nil {
		if len(out.Options) == 0 {
			return out, e
		}
		out.Message += " ChatGPT account store unavailable."
	}
	hasChatGPTModels := false
	for _, a := range accounts {
		switch action {
		case "accounts":
			status := "Signed out · Sign in"
			if a.SignedIn {
				status = "Signed in · Reuse"
			}
			add(status+" · "+a.Label, tui.ConnectionRequest{Action: "chatgpt", Account: a.ID, SignIn: !a.SignedIn})
			if a.SignedIn {
				add("Sign in again · "+a.Label, tui.ConnectionRequest{Action: "renew", Account: a.ID})
			}
		case "logout":
			if a.SignedIn {
				add(a.Label, tui.ConnectionRequest{Action: "forget", Account: a.ID})
			}
		case "models":
			if !a.SignedIn {
				continue
			}
			models, err := s.accounts.Models(ctx, a.ID)
			if err != nil || len(models) == 0 {
				if ctx.Err() != nil {
					return tui.ConnectionResult{}, ctx.Err()
				}
				if failure := s.catalogError(ctx, a.ID, a.Label, err); failure != nil {
					out.Message = strings.TrimSpace(out.Message + "\n" + failure.Error())
				}
				continue
			}
			hasChatGPTModels = true
			profiles := registered[a.ID]
			if len(profiles) == 0 {
				// A saved grant may predate its first named profile.
				profiles = []llmconfig.ResolvedConfig{{ChatGPTAccount: a.ID, Auth: llmconfig.AuthChatGPT, Protocol: llmconfig.ProtocolResponses}}
			}
			for _, profile := range profiles {
				id := profile.SettingsProviderID
				account := "ChatGPT · " + a.Label
				if id != "" {
					account = id + " · " + account
				}
				snapshot := profileSnapshot(cfg.LLM.Providers[id])
				for _, m := range models {
					addModel(m.ID+" · "+m.Name+" · "+account, tui.ConnectionRequest{Action: "choose", Provider: id, Account: a.ID, Model: m.ID, Snapshot: snapshot}, profile.WithModel(m.ID))
				}
			}
		}
	}
	if hasChatGPTModels {
		out.Message = strings.TrimSpace(out.Message + "\n" + catalogAvailability)
	}
	if action == "accounts" {
		add("Sign in with a new ChatGPT account", tui.ConnectionRequest{Action: "chatgpt"})
	}
	if ctx.Err() != nil {
		return tui.ConnectionResult{}, ctx.Err()
	}
	if len(out.Options) == 0 && out.Message == "" {
		out.Message = "No available logins. Use /login."
	}
	return out, nil
}
