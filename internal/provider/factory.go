package provider

import (
	"context"
	"errors"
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

/* taskLogin belongs to the client created at startup. It never changes in flight. */
type taskLogin struct{ check func(context.Context) error }

/* clientLogin preserves the concrete client's stream, option and metadata interfaces. */
func clientLogin(p LLMProvider) *taskLogin {
	switch client := p.(type) {
	case *OpenAIProvider:
		if client != nil {
			return &client.taskLogin
		}
	case *ClaudeProvider:
		if client != nil {
			return &client.taskLogin
		}
	case *responsesProvider:
		if client != nil {
			return &client.taskLogin
		}
	}
	return nil
}

/* NewTaskProvider binds a local credential check to the original client for long-running services. */
func NewTaskProvider(config llmconfig.ResolvedConfig, check func(context.Context) error) (LLMProvider, error) {
	p, err := NewProvider(config)
	if err != nil {
		return nil, err
	}
	login := clientLogin(p)
	if login == nil {
		return nil, unsupportedProtocol(config.Protocol)
	}
	login.check = check
	return p, nil
}

/* CheckTaskLogin runs only at admission, never in the middle of a task or a retry. */
func CheckTaskLogin(ctx context.Context, p LLMProvider) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	login := clientLogin(p)
	if login == nil || login.check == nil {
		return nil
	}
	err := login.check(ctx)
	// A cancelled lookup says nothing about the registration. The services
	// include this error in the terminal message for the task.
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.Is(err, context.DeadlineExceeded):
		return context.DeadlineExceeded
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case err != nil:
		return fmt.Errorf("check saved login with vulpine config before retrying: %w", err)
	default:
		return nil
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
