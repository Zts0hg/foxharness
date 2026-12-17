package agent

import "encoding/json"

/*
APIVersion is the public host-interface version, independent of module,
executable, manifest, wire and package release versions.
*/
const APIVersion = "1.0.0"

/* ProviderProtocol selects an existing supported provider protocol. */
type ProviderProtocol string

/* ProviderResponses selects the Responses protocol for ChatGPT. */
const ProviderResponses ProviderProtocol = "openai-responses"

const (
	/* ProviderOpenAI selects the existing OpenAI-compatible provider. */
	ProviderOpenAI ProviderProtocol = "openai"
	/* ProviderClaude selects the existing Claude-compatible provider. */
	ProviderClaude ProviderProtocol = "claude"
)

/* AuthMode selects the existing provider's authentication behavior. */
type AuthMode string

/* AuthChatGPT uses an explicit registration created by vulpine config login. */
const AuthChatGPT AuthMode = "chatgpt"

const (
	/* AuthAPIKey uses the explicit API key; it is the default when Auth is empty. */
	AuthAPIKey AuthMode = "api-key"
	/* AuthNone explicitly selects a compatible endpoint without authentication. */
	AuthNone AuthMode = "none"
)

/*
ModelDefinition names a configured selection and its existing provider settings.
An empty Auth means AuthAPIKey, not inference from a missing key. Credentials are
process-local and must be resupplied after JSON decoding.
*/
type ModelDefinition struct {
	/* ID is the local selection key used by DefaultModel and RunOptions.Model. */
	ID string `json:"id"`
	/* Provider selects the model protocol. */
	Provider ProviderProtocol `json:"provider"`
	/* Model is the actual remote provider model, independent of the local ID. */
	Model string `json:"model"`
	/* BaseURL is the existing provider's compatible endpoint base URL. */
	BaseURL string `json:"baseURL"`
	/* Auth defaults to api-key. */
	Auth AuthMode `json:"auth,omitempty"`
	/* ChatGPTAccount selects a registration under Config.UserHome. Leave BaseURL and APIKey empty for this mode. */
	ChatGPTAccount string `json:"chatGPTAccount,omitempty"`
	/* APIKey is the explicit provider credential and is never serialized. */
	APIKey string `json:"-"`
}

/*
Config is process-local input to the default host constructor. It is not a
package descriptor or worker request. Supported configuration is validated by
the host before model/tool effects; no arbitrary provider/storage/profile
replacement hooks are exposed here.
*/
type Config struct {
	/* WorkDir fixes the host's working directory. */
	WorkDir string `json:"workDir"`
	/* ProjectRoot optionally selects the package project scope explicitly. */
	ProjectRoot string `json:"projectRoot,omitempty"`
	/* UserHome is the operating-system home root, not its .vulpine child. */
	UserHome string `json:"userHome,omitempty"`
	/* Models declares selectable existing-provider configurations. */
	Models []ModelDefinition `json:"models,omitempty"`
	/* DefaultModel is a configured ModelDefinition.ID. */
	DefaultModel string `json:"defaultModel,omitempty"`
	/* AllowedTools narrows the host's supported tool ceiling. Nil inherits it; an explicit empty slice permits no tools, including registered tools. */
	AllowedTools []string `json:"allowedTools,omitempty"`
	/* Tools registers host callbacks and host-owned trust classification. These process-local capabilities are omitted from JSON entirely. */
	Tools []ToolRegistration `json:"-"`
	/* PermissionResponder supplies required user approval responses. Absence cannot grant implicit permission; the core denies or reports unavailability. */
	PermissionResponder PermissionResponder `json:"-"`
}

/*
MarshalJSON preserves omission versus an explicitly empty host tool ceiling.
It does not serialize credentials, callbacks or tool trust declarations.
*/
func (c Config) MarshalJSON() ([]byte, error) {
	type plain Config
	var tools *[]string
	if c.AllowedTools != nil {
		tools = &c.AllowedTools
	}
	return json.Marshal(struct {
		plain
		AllowedTools *[]string `json:"allowedTools,omitempty"`
	}{plain: plain(c), AllowedTools: tools})
}
