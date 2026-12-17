package provider

import (
	"fmt"
	"strings"
	"time"

	"github.com/Zts0hg/vulpine/internal/llmconfig"
)

const (
	ProviderProtocolOpenAI = "openai"
	ProviderProtocolClaude = "claude"
)

// NewProvider returns an LLM provider for the resolved protocol and connection
// fields.
func NewProvider(config llmconfig.ResolvedConfig) (LLMProvider, error) {
	switch normalizeProviderProtocol(config.Protocol) {
	case ProviderProtocolOpenAI:
		return NewOpenAIProvider(config)
	case llmconfig.ProtocolResponses:
		return newResponses(config, 0)
	case ProviderProtocolClaude:
		return NewClaudeProvider(config)
	default:
		return nil, unsupportedProtocol(config.Protocol)
	}
}

// NewProbeProvider builds a provider configured for a single connectivity-check
// request: one attempt (no retries) with a short per-request timeout. It is
// used by the `vulpine config` wizard to verify a provider works before saving, so
// a misconfigured or unauthorized endpoint fails fast instead of retrying with
// backoff like a production request.
func NewProbeProvider(config llmconfig.ResolvedConfig) (LLMProvider, error) {
	probeRetry := RetryConfig{MaxAttempts: 1, RequestTimeout: 15 * time.Second}
	switch normalizeProviderProtocol(config.Protocol) {
	case ProviderProtocolOpenAI:
		return newOpenAIProviderWithRetry(config, probeRetry)
	case llmconfig.ProtocolResponses:
		return newResponses(config, probeRetry.RequestTimeout)
	case ProviderProtocolClaude:
		return newClaudeProviderWithRetry(config, probeRetry)
	default:
		return nil, unsupportedProtocol(config.Protocol)
	}
}

func normalizeProviderProtocol(protocol string) string {
	return strings.TrimSpace(strings.ToLower(protocol))
}

/* unsupportedProtocol keeps normal and probe diagnostics aligned. */
func unsupportedProtocol(protocol string) error {
	return fmt.Errorf("unsupported provider protocol %q, expected %q, %q or %q (use vulpine config login for ChatGPT profiles)", protocol, ProviderProtocolOpenAI, ProviderProtocolClaude, llmconfig.ProtocolResponses)
}
