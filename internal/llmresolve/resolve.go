package llmresolve

import (
	"errors"
	"fmt"

	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/settings"
)

// FromUserSettings resolves LLM configuration from ~/.vulpine/settings.json,
// environment overrides, and optional CLI overrides.
func FromUserSettings(homeDir string, cli llmconfig.CLIOverrides, lookup llmconfig.EnvLookup) (llmconfig.ResolvedConfig, error) {
	loaded, err := settings.Load(homeDir)
	if err != nil {
		return llmconfig.ResolvedConfig{}, err
	}
	env := llmconfig.EnvOverridesFromLookup(lookup)
	resolved, err := llmconfig.Resolve(loaded.LLM, env, cli, lookup)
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
