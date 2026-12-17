package agenthost

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/effort"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/packageconfig"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
)

/* resolveConfig freezes explicit configuration without consulting provider environment or settings. */
func resolveConfig(config agent.Config) (agent.Config, map[string]llmconfig.ResolvedConfig, error) {
	var err error
	if config.WorkDir == "" {
		return config, nil, fmt.Errorf("working directory is required")
	}
	config.WorkDir, err = filepath.Abs(config.WorkDir)
	if err != nil {
		return config, nil, err
	}
	config.ProjectRoot, err = packageconfig.ResolveProjectRoot(config.WorkDir, config.ProjectRoot)
	if err != nil {
		return config, nil, err
	}
	if config.UserHome == "" {
		config.UserHome, err = os.UserHomeDir()
		if err != nil {
			return config, nil, err
		}
	}
	config.UserHome, err = filepath.Abs(config.UserHome)
	if err != nil {
		return config, nil, err
	}
	for _, directory := range []string{config.WorkDir, config.ProjectRoot, config.UserHome} {
		info, err := os.Stat(directory)
		if err != nil {
			return config, nil, err
		}
		if !info.IsDir() {
			return config, nil, fmt.Errorf("configured path is not a directory: %s", directory)
		}
	}
	config.Models = slices.Clone(config.Models)
	config.AllowedTools = slices.Clone(config.AllowedTools)
	config.Tools = slices.Clone(config.Tools)
	for i := range config.Tools {
		config.Tools[i].Definition.InputSchema = slices.Clone(config.Tools[i].Definition.InputSchema)
	}
	models := make(map[string]llmconfig.ResolvedConfig, len(config.Models))
	for _, model := range config.Models {
		if model.ID == "" || strings.TrimSpace(model.ID) != model.ID {
			return config, nil, fmt.Errorf("model selection ID must be nonempty and trimmed")
		}
		if _, exists := models[model.ID]; exists {
			return config, nil, fmt.Errorf("duplicate model selection %q", model.ID)
		}
		if model.Provider == agent.ProviderResponses || model.Auth == agent.AuthChatGPT || model.ChatGPTAccount != "" {
			plan := llmconfig.Profile{Protocol: string(model.Provider), Auth: string(model.Auth), ChatGPTAccount: model.ChatGPTAccount, BaseURL: model.BaseURL, APIKey: model.APIKey, Model: model.Model}
			resolved, err := llmconfig.Resolve(llmconfig.Settings{DefaultProvider: model.ID, Providers: map[string]llmconfig.Profile{model.ID: plan}}, llmconfig.EnvOverrides{}, llmconfig.CLIOverrides{}, nil)
			if err != nil {
				return config, nil, fmt.Errorf("model %q: %w", model.ID, err)
			}
			resolved.UserHome = config.UserHome
			models[model.ID] = resolved
			continue
		}
		endpoint, err := url.Parse(model.BaseURL)
		if err != nil || endpoint.Host == "" || (endpoint.Scheme != "http" && endpoint.Scheme != "https") || endpoint.User != nil {
			return config, nil, fmt.Errorf("model %q requires an HTTP(S) base URL without user credentials", model.ID)
		}
		resolved, err := llmconfig.Resolve(llmconfig.Settings{}, llmconfig.EnvOverrides{}, llmconfig.CLIOverrides{Protocol: string(model.Provider), Model: model.Model, BaseURL: model.BaseURL, Auth: string(model.Auth), APIKey: model.APIKey}, nil)
		if err != nil {
			return config, nil, fmt.Errorf("model %q: %w", model.ID, err)
		}
		models[model.ID] = resolved
	}
	if _, ok := models[config.DefaultModel]; !ok {
		return config, nil, fmt.Errorf("default model must name a configured selection")
	}
	return config, models, nil
}

/* resolveOptions selects one configured provider and validates all supported bounds before runtime admission. */
func (c *composition) resolveOptions(options agent.RunOptions) (llmconfig.ResolvedConfig, vulpineruntime.RunSpec, error) {
	id := options.Model
	if id == "" {
		id = c.config.DefaultModel
	}
	model, ok := c.models[id]
	if !ok {
		return llmconfig.ResolvedConfig{}, vulpineruntime.RunSpec{}, fmt.Errorf("model selection %q is unavailable", id)
	}
	reasoning, err := effort.Validate(model.Protocol, options.Effort)
	if err != nil {
		return model, vulpineruntime.RunSpec{}, err
	}
	spec := vulpineruntime.RunSpec{ProviderProtocol: model.Protocol, Model: model.Model, Effort: reasoning, WorkDir: c.config.WorkDir, AllowedTools: intersectTools(c.config.AllowedTools, options.AllowedTools), MaxTurns: options.MaxTurns, TaskTimeout: options.Timeout}
	profile, err := vulpineruntime.ResolveProfile(vulpineruntime.Embedded)
	if err != nil {
		return model, spec, err
	}
	if _, err = profile.Resolve(spec); err != nil {
		return model, spec, err
	}
	if spec.MaxTurns != nil {
		value := *spec.MaxTurns
		spec.MaxTurns = &value
	}
	if spec.TaskTimeout != nil {
		value := *spec.TaskTimeout
		spec.TaskTimeout = &value
	}
	return model, spec, nil
}

/* intersectTools preserves inheritance and explicit deny-all while narrowing caller selections. */
func intersectTools(host, requested []string) []string {
	if host == nil {
		return slices.Clone(requested)
	}
	if requested == nil {
		return slices.Clone(host)
	}
	result := make([]string, 0, len(requested))
	for _, name := range requested {
		if slices.Contains(host, name) && !slices.Contains(result, name) {
			result = append(result, name)
		}
	}
	return result
}
