package llmconfig

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"strings"
)

const (
	// ProtocolOpenAI selects the OpenAI-compatible adapter.
	ProtocolOpenAI = "openai"
	/* ProtocolResponses selects the Responses protocol for authorized plans. */
	ProtocolResponses = "openai-responses"
	/* AuthChatGPT selects a ChatGPT registration. */
	AuthChatGPT = "chatgpt"
	// ProtocolClaude selects the Claude/Anthropic Messages-compatible adapter.
	ProtocolClaude = "claude"

	// AuthAPIKey requires a resolvable API key source.
	AuthAPIKey = "api-key"
	// AuthNone disables API key resolution for no-key compatible endpoints.
	AuthNone = "none"
)

/* ErrCredentialConflict identifies contradictory choices that discovery must surface. */
var ErrCredentialConflict = errors.New("conflicting provider settings")

// ErrNoProviderConfigured is returned when no LLM provider configuration is
// supplied from settings, environment, or CLI inputs. Callers use it to offer
// onboarding guidance (for example, pointing the user at `vulpine config`) instead
// of surfacing the bare field-level error.
var ErrNoProviderConfigured = errors.New("no LLM provider configured")

// Profile contains one named LLM provider configuration from settings.
type Profile struct {
	ChatGPTAccount string `json:"chatgpt_account,omitempty"`
	ImageInput     string `json:"image_input,omitempty"`
	Protocol       string `json:"protocol,omitempty"`
	BaseURL        string `json:"base_url,omitempty"`
	Model          string `json:"model,omitempty"`
	Auth           string `json:"auth,omitempty"`
	APIKeyEnv      string `json:"api_key_env,omitempty"`
	APIKey         string `json:"api_key,omitempty"`
	APIKeyRef      string `json:"api_key_ref,omitempty"`
}

/* Equal compares the full saved profile, including any legacy inline key. */
func (p Profile) Equal(other Profile) bool {
	sameKey := equalAPIKeys(p.APIKey, other.APIKey)
	p.APIKey, other.APIKey = "", ""
	return sameKey && p == other
}

/* UsesChatGPT identifies subscription fields before applying API defaults. */
func (p Profile) UsesChatGPT() bool {
	return strings.ToLower(normalize(p.Protocol)) == ProtocolResponses ||
		strings.ToLower(normalize(p.Auth)) == AuthChatGPT ||
		normalize(p.ChatGPTAccount) != ""
}

// Settings contains the LLM section of ~/.vulpine/settings.json.
type Settings struct {
	DefaultProvider string             `json:"default_provider,omitempty"`
	Providers       map[string]Profile `json:"providers,omitempty"`
	Effort          map[string]string  `json:"effort,omitempty"`
}

// CLIOverrides contains LLM fields supplied by command-line flags.
type CLIOverrides struct {
	ProviderID string
	Protocol   string
	BaseURL    string
	Model      string
	Auth       string
	APIKeyEnv  string
	APIKey     string
}

// EnvOverrides contains LLM fields supplied by vulpine-scoped environment
// variables.
type EnvOverrides struct {
	ProviderID string
	Protocol   string
	BaseURL    string
	Model      string
	Auth       string
	APIKeyEnv  string
	APIKey     string
}

// ResolvedConfig is the complete, validated provider configuration used to
// construct an LLM provider.
type ResolvedConfig struct {
	ChatGPTAccount     string
	UserHome           string
	ImageInput         string
	ProviderID         string
	SettingsProviderID string
	Protocol           string
	BaseURL            string
	Model              string
	Auth               string
	APIKeyEnv          string
	APIKey             string
	APIKeySource       string
	APIKeyRef          string
}

/* equalAPIKeys compares same-length keys without short-circuiting on their contents. */
func equalAPIKeys(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

/* MatchesAPIKey checks the current credential against the resolved one. */
func (cfg ResolvedConfig) MatchesAPIKey(key string) bool {
	return equalAPIKeys(cfg.APIKey, key)
}

/* Equal compares all connection fields without using struct equality on key contents. */
func (cfg ResolvedConfig) Equal(other ResolvedConfig) bool {
	sameKey := cfg.MatchesAPIKey(other.APIKey)
	cfg.APIKey, other.APIKey = "", ""
	return sameKey && cfg == other
}

// EnvLookup returns the value of an environment variable name.
type EnvLookup func(name string) string

// EnvOverridesFromLookup reads all supported VULPINE_LLM_* overrides using
// lookup.
func EnvOverridesFromLookup(lookup EnvLookup) EnvOverrides {
	if lookup == nil {
		return EnvOverrides{}
	}
	env, _ := LookupEnvOverrides(func(name string) (string, bool) {
		raw := lookup(name)
		return raw, raw != ""
	}, CLIOverrides{})
	return env
}

/* LookupEnvOverrides validates explicit values before a process can select a provider. */
func LookupEnvOverrides(lookup func(string) (string, bool), cli CLIOverrides) (EnvOverrides, error) {
	var err error
	value := func(name string, overridden bool) string {
		raw, present := lookup(name)
		text := strings.TrimSpace(raw)
		if present && text == "" && !overridden && err == nil {
			err = fmt.Errorf("%s requires a non-blank value", name)
		}
		return text
	}
	keyOverride := cli.APIKey != "" || cli.APIKeyEnv != ""
	env := EnvOverrides{
		ProviderID: value("VULPINE_LLM_PROVIDER", cli.ProviderID != ""),
		Protocol:   value("VULPINE_LLM_PROTOCOL", cli.Protocol != ""),
		BaseURL:    value("VULPINE_LLM_BASE_URL", cli.BaseURL != ""),
		Model:      value("VULPINE_LLM_MODEL", cli.Model != ""),
		Auth:       value("VULPINE_LLM_AUTH", cli.Auth != ""),
		APIKeyEnv:  value("VULPINE_LLM_API_KEY_ENV", keyOverride),
		APIKey:     value("VULPINE_LLM_API_KEY", keyOverride),
	}
	return env, err
}

// Resolve applies settings, environment overrides, and CLI overrides in the
// configured priority order and returns a complete provider config.
func Resolve(settings Settings, env EnvOverrides, cli CLIOverrides, lookup EnvLookup) (ResolvedConfig, error) {
	return ResolveWithKeys(settings, env, cli, lookup, nil)
}

/* ResolveWithKeys resolves a protected key after applying all explicit overrides. */
func ResolveWithKeys(settings Settings, env EnvOverrides, cli CLIOverrides, lookup EnvLookup, read func(string, Profile) (string, error)) (ResolvedConfig, error) {
	if lookup == nil {
		lookup = func(string) string { return "" }
	}
	if hasNoConfigInput(settings, env, cli) {
		return ResolvedConfig{}, ErrNoProviderConfigured
	}

	providerID := strings.TrimSpace(settings.DefaultProvider)
	if strings.TrimSpace(env.ProviderID) != "" {
		providerID = strings.TrimSpace(env.ProviderID)
	}
	if strings.TrimSpace(cli.ProviderID) != "" {
		providerID = strings.TrimSpace(cli.ProviderID)
	}

	profile, found := selectedProfile(settings, providerID)
	applyEnvOverrides(&profile, env)
	applyCLIOverrides(&profile, cli)

	settingsProviderID := ""
	if providerID != "" && found {
		settingsProviderID = providerID
	}

	resolved := ResolvedConfig{
		ChatGPTAccount:     normalize(profile.ChatGPTAccount),
		ImageInput:         normalize(strings.ToLower(profile.ImageInput)),
		ProviderID:         providerID,
		SettingsProviderID: settingsProviderID,
		Protocol:           normalize(strings.ToLower(profile.Protocol)),
		BaseURL:            normalize(profile.BaseURL),
		Model:              normalize(profile.Model),
		Auth:               normalize(strings.ToLower(profile.Auth)),
		APIKeyEnv:          normalize(profile.APIKeyEnv),
		APIKey:             normalize(profile.APIKey),
		APIKeyRef:          profile.APIKeyRef,
	}
	if resolved.ImageInput == "" {
		resolved.ImageInput = "auto"
	}

	if profile.UsesChatGPT() {
		if err := resolved.ValidatePlan(); err != nil {
			return ResolvedConfig{}, err
		}
		return resolved, nil
	}
	// Establish the effective mode before deciding which credential checks apply.
	switch resolved.Auth {
	case "":
		resolved.Auth = AuthAPIKey
	case AuthAPIKey, AuthNone:
	default:
		return ResolvedConfig{}, fmt.Errorf("%w: unsupported auth, expected %q or %q", ErrCredentialConflict, AuthAPIKey, AuthNone)
	}
	if !found && providerID != "" && !hasCompleteInlineConfig(resolved) {
		return ResolvedConfig{}, fmt.Errorf("provider profile %q not found", providerID)
	}
	if resolved.Auth == AuthAPIKey && resolved.APIKey != "" && resolved.APIKeyEnv != "" {
		return ResolvedConfig{}, fmt.Errorf("%w: choose either a direct API key or a key environment variable", ErrCredentialConflict)
	}
	// Check the supplied destination even if another field is missing.
	// Only a confirmed conflict takes priority over the field diagnostic.
	var keyErr error
	if resolved.Auth == AuthAPIKey && resolved.APIKeyRef != "" {
		if resolved.APIKey != "" || resolved.APIKeyEnv != "" {
			return ResolvedConfig{}, fmt.Errorf("%w: choose one API key source in settings.json", ErrCredentialConflict)
		}
		if read == nil {
			keyErr = errors.New("missing API key reader")
		} else {
			resolved.APIKey, keyErr = read(resolved.APIKeyRef, profile)
		}
		if errors.Is(keyErr, ErrCredentialConflict) {
			return ResolvedConfig{}, keyErr
		}
		resolved.APIKeySource = "stored"
	}
	if err := validateRequired(resolved); err != nil {
		return ResolvedConfig{}, err
	}
	if keyErr != nil {
		return ResolvedConfig{}, keyErr
	}
	if resolved.APIKeySource == "stored" {
		return resolved, nil
	}
	if err := resolveAPIKey(&resolved, lookup); err != nil {
		return ResolvedConfig{}, err
	}
	return resolved, nil
}

/* ValidatePlan rejects credentials and endpoint overrides incompatible with ChatGPT. */
func (cfg ResolvedConfig) ValidatePlan() error {
	if cfg.BaseURL != "" || cfg.APIKey != "" || cfg.APIKeyEnv != "" || cfg.APIKeyRef != "" {
		return fmt.Errorf("%w: remove base URL and API key overrides from the ChatGPT profile", ErrCredentialConflict)
	}
	if (cfg.Protocol != "" && cfg.Protocol != ProtocolResponses) || (cfg.Auth != "" && cfg.Auth != AuthChatGPT) {
		return fmt.Errorf("%w: ChatGPT requires openai-responses and chatgpt authentication", ErrCredentialConflict)
	}
	if cfg.Protocol == "" || cfg.Auth == "" || cfg.ChatGPTAccount == "" || cfg.Model == "" {
		return errors.New("ChatGPT requires openai-responses, chatgpt authentication, a registration and a model. Run vulpine config login")
	}
	if cfg.ImageInput != "" && cfg.ImageInput != "auto" && cfg.ImageInput != "enabled" && cfg.ImageInput != "disabled" {
		return errors.New("image_input must be auto, enabled, or disabled")
	}
	return nil
}

// WithModel returns cfg with a different model while preserving all connection
// fields.
func (cfg ResolvedConfig) WithModel(model string) ResolvedConfig {
	cfg.Model = strings.TrimSpace(model)
	return cfg
}

// hasNoConfigInput reports whether resolution inputs are entirely empty: no
// default provider, no configured profiles, and no environment or CLI override.
// Only this case yields ErrNoProviderConfigured; any partial input falls
// through to the existing field-specific validation errors.
func hasNoConfigInput(settings Settings, env EnvOverrides, cli CLIOverrides) bool {
	return settings.DefaultProvider == "" && len(settings.Providers) == 0 &&
		env == EnvOverrides{} && cli == CLIOverrides{}
}

func selectedProfile(settings Settings, providerID string) (Profile, bool) {
	if providerID == "" || settings.Providers == nil {
		return Profile{}, providerID == ""
	}
	profile, ok := settings.Providers[providerID]
	return profile, ok
}

func applyEnvOverrides(profile *Profile, env EnvOverrides) {
	if strings.TrimSpace(env.Protocol) != "" {
		profile.Protocol = env.Protocol
	}
	if strings.TrimSpace(env.BaseURL) != "" {
		profile.BaseURL = env.BaseURL
	}
	if strings.TrimSpace(env.Model) != "" {
		profile.Model = env.Model
	}
	if strings.TrimSpace(env.Auth) != "" {
		profile.Auth = env.Auth
	}
	applyAPIKeySourceOverride(profile, env.APIKeyEnv, env.APIKey)
}

func applyCLIOverrides(profile *Profile, cli CLIOverrides) {
	if strings.TrimSpace(cli.Protocol) != "" {
		profile.Protocol = cli.Protocol
	}
	if strings.TrimSpace(cli.BaseURL) != "" {
		profile.BaseURL = cli.BaseURL
	}
	if strings.TrimSpace(cli.Model) != "" {
		profile.Model = cli.Model
	}
	if strings.TrimSpace(cli.Auth) != "" {
		profile.Auth = cli.Auth
	}
	applyAPIKeySourceOverride(profile, cli.APIKeyEnv, cli.APIKey)
}

func applyAPIKeySourceOverride(profile *Profile, apiKeyEnv string, apiKey string) {
	apiKey = strings.TrimSpace(apiKey)
	apiKeyEnv = strings.TrimSpace(apiKeyEnv)
	// Replace the entire lower-priority source. Validate only the winning layer.
	if apiKey != "" || apiKeyEnv != "" {
		profile.APIKeyRef = ""
		profile.APIKey = apiKey
		profile.APIKeyEnv = apiKeyEnv
	}
}

func hasCompleteInlineConfig(cfg ResolvedConfig) bool {
	if cfg.Protocol == "" || cfg.BaseURL == "" || cfg.Model == "" {
		return false
	}
	if cfg.Auth == AuthNone {
		return true
	}
	return cfg.APIKey != "" || cfg.APIKeyEnv != ""
}

func validateRequired(cfg ResolvedConfig) error {
	if cfg.ImageInput != "auto" && cfg.ImageInput != "enabled" && cfg.ImageInput != "disabled" {
		return fmt.Errorf("image_input must be auto, enabled, or disabled")
	}
	switch {
	case cfg.Protocol == "":
		return fmt.Errorf("missing LLM protocol")
	case cfg.BaseURL == "":
		return fmt.Errorf("missing LLM base_url")
	case cfg.Model == "":
		return fmt.Errorf("missing LLM model")
	}

	switch cfg.Protocol {
	case ProtocolOpenAI, ProtocolClaude:
	default:
		return fmt.Errorf("unsupported protocol %q; expected %q or %q", cfg.Protocol, ProtocolOpenAI, ProtocolClaude)
	}
	return nil
}

func resolveAPIKey(cfg *ResolvedConfig, lookup EnvLookup) error {
	if cfg.Auth == AuthNone {
		cfg.APIKey = ""
		cfg.APIKeySource = ""
		return nil
	}
	if cfg.APIKey != "" {
		cfg.APIKeySource = "direct"
		return nil
	}
	if cfg.APIKeyEnv == "" {
		return fmt.Errorf("missing API key source: set api_key_env or api_key for auth %q", AuthAPIKey)
	}
	key := strings.TrimSpace(lookup(cfg.APIKeyEnv))
	if key == "" {
		return fmt.Errorf("API key environment variable %q is not set", cfg.APIKeyEnv)
	}
	cfg.APIKey = key
	cfg.APIKeySource = "env:" + cfg.APIKeyEnv
	return nil
}

func normalize(value string) string {
	return strings.TrimSpace(value)
}
