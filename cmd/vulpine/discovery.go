package main

import (
	"context"
	"errors"
	"github.com/Zts0hg/vulpine/internal/chatgpt"
	"github.com/Zts0hg/vulpine/internal/configcmd"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/llmresolve"
	"github.com/Zts0hg/vulpine/internal/settings"
	"net/url"
	"sort"
	"strings"
)

/* launchModel limits fallback to an interactive terminal. */
func launchModel(home string, cli llmconfig.CLIOverrides, env func(string) (string, bool), mode launchMode, terminal bool) (llmconfig.ResolvedConfig, string, error) {
	if mode == launchTUI && terminal {
		return interactiveModel(home, cli, env)
	}
	c, err := resolveLLMConfig(home, cli, env)
	return c, "", err
}

/* interactiveModel searches locally only when no launch override specifies a route. */
func interactiveModel(home string, cli llmconfig.CLIOverrides, getenv func(string) (string, bool)) (llmconfig.ResolvedConfig, string, error) {
	var empty llmconfig.ResolvedConfig
	s, err := settings.LoadStrict(home)
	if err != nil {
		return empty, "", err
	}
	lookup := func(name string) string { v, _ := getenv(name); return v }
	env, err := llmconfig.LookupEnvOverrides(getenv, cli)
	if err != nil {
		return empty, "", err
	}
	if cli != (llmconfig.CLIOverrides{}) || env != (llmconfig.EnvOverrides{}) {
		c, e := llmresolve.Resolve(home, s.LLM, env, cli, lookup)
		if e == nil {
			e = localConnection(home, c)
		}
		return c, "", e
	}
	s.LLM.DefaultProvider = strings.TrimSpace(s.LLM.DefaultProvider)
	reason := "No models available."
	if s.LLM.DefaultProvider == "" && len(s.LLM.Providers) > 0 {
		reason = "No usable provider or default model."
	}
	for _, name := range profileNames(s.LLM) {
		c, e := savedConnection(home, s.LLM, name, lookup)
		if e == nil {
			return c, "", nil
		}
		if errors.Is(e, settings.ErrKeyRotation) || errors.Is(e, llmconfig.ErrCredentialConflict) {
			return empty, "", e
		}
		if name == s.LLM.DefaultProvider || s.LLM.DefaultProvider == "" {
			reason = e.Error()
		}
	}
	for _, p := range configcmd.Catalog {
		if p.APIKeyEnv == "" || strings.TrimSpace(lookup(p.APIKeyEnv)) == "" {
			continue
		}
		c, e := presetConnection(home, p, lookup)
		if e == nil {
			return c, "", nil
		}
	}
	return empty, reason, nil
}

/* profileNames gives the selected profile priority and orders remaining candidates deterministically. */
func profileNames(s llmconfig.Settings) []string {
	s.DefaultProvider = strings.TrimSpace(s.DefaultProvider)
	var names []string
	for id := range s.Providers {
		if id != "" && id == strings.TrimSpace(id) && id != s.DefaultProvider {
			names = append(names, id)
		}
	}
	sort.Strings(names)
	if s.DefaultProvider != "" {
		names = append([]string{s.DefaultProvider}, names...)
	}
	return names
}

/* savedConnection evaluates only the requested profile. */
func savedConnection(home string, s llmconfig.Settings, id string, lookup llmconfig.EnvLookup) (llmconfig.ResolvedConfig, error) {
	s.DefaultProvider = id
	c, e := llmresolve.Resolve(home, s, llmconfig.EnvOverrides{}, llmconfig.CLIOverrides{}, lookup)
	if e == nil {
		e = localConnection(home, c)
	}
	return c, e
}

/* presetConnection is an ephemeral choice, even when its ID resembles a saved profile. */
func presetConnection(home string, p configcmd.Preset, lookup llmconfig.EnvLookup) (llmconfig.ResolvedConfig, error) {
	return llmresolve.Resolve(home, llmconfig.Settings{}, llmconfig.EnvOverrides{}, llmconfig.CLIOverrides{ProviderID: p.ID, Protocol: p.Protocol, BaseURL: p.BaseURL, Model: p.Model, Auth: p.Auth, APIKeyEnv: p.APIKeyEnv}, lookup)
}

/* localConnection checks endpoints and saved grants without probing a remote model. */
func localConnection(home string, c llmconfig.ResolvedConfig) error {
	if c.Auth == llmconfig.AuthChatGPT {
		_, signedIn, err := llmresolve.SignedInAccount(context.Background(), chatgpt.New(home), c.ChatGPTAccount)
		if err != nil {
			return err
		}
		if !signedIn {
			return errors.New("ChatGPT sign-in required")
		}
		return nil
	}
	u, e := url.Parse(c.BaseURL)
	if e != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return errors.New("expected an HTTP or HTTPS model endpoint without embedded credentials")
	}
	return nil
}
