package llmresolve

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/settings"
)

// FromUserSettings resolves LLM configuration from ~/.vulpine/settings.json,
// environment overrides, and optional CLI overrides.
func FromUserSettings(homeDir string, cli llmconfig.CLIOverrides, lookup func(string) (string, bool)) (llmconfig.ResolvedConfig, error) {
	loaded, err := settings.LoadStrict(homeDir)
	if err != nil {
		return llmconfig.ResolvedConfig{}, err
	}
	if lookup == nil {
		lookup = func(string) (string, bool) { return "", false }
	}
	env, err := llmconfig.LookupEnvOverrides(lookup, cli)
	if err != nil {
		return llmconfig.ResolvedConfig{}, err
	}
	// A saved login without a default requires a choice unless the caller supplies an inline connection.
	if len(loaded.LLM.Providers) > 0 && strings.TrimSpace(loaded.LLM.DefaultProvider) == "" &&
		cli.ProviderID == "" && env.ProviderID == "" && cli.Protocol == "" && env.Protocol == "" {
		return llmconfig.ResolvedConfig{}, errors.New("no default LLM provider selected. Run vulpine config list, then use -llm-provider <id> for one CLI run or vulpine config default <id> to set the shared default")
	}
	return Resolve(homeDir, loaded.LLM, env, cli, func(name string) string {
		value, _ := lookup(name)
		return value
	})
}

/* Resolve binds a settings snapshot to the user's credential store. */
func Resolve(homeDir string, profiles llmconfig.Settings, env llmconfig.EnvOverrides, cli llmconfig.CLIOverrides, lookup llmconfig.EnvLookup) (llmconfig.ResolvedConfig, error) {
	resolved, err := llmconfig.ResolveWithKeys(profiles, env, cli, lookup, func(id string, p llmconfig.Profile) (string, error) { return settings.ReadKey(homeDir, id, p) })
	if errors.Is(err, llmconfig.ErrNoProviderConfigured) {
		return llmconfig.ResolvedConfig{}, fmt.Errorf("cannot resolve LLM configuration (%w). Run vulpine config to set up ~/.vulpine/settings.json", err)
	}
	if err != nil {
		return llmconfig.ResolvedConfig{}, fmt.Errorf("resolve LLM configuration: %w", err)
	}
	if resolved.Auth == llmconfig.AuthChatGPT {
		resolved.UserHome = homeDir
	}
	return resolved, nil
}
