package provider

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"

	"github.com/Zts0hg/vulpine/internal/effort"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/schema"
	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// ClaudeProvider implements LLMProvider using the Anthropic Messages protocol.
// It can talk to Claude-compatible endpoints through a configured base URL.
type ClaudeProvider struct {
	taskLogin
	apiKey     string
	imageInput string
	client     anthropic.Client
	model      string
	retry      RetryConfig
}

// NewClaudeProvider creates a Claude-compatible provider from resolved LLM
// configuration.
// NewClaudeProvider creates a Claude/Anthropic-compatible provider from
// resolved LLM configuration, using retry settings resolved from the
// environment.
func NewClaudeProvider(config llmconfig.ResolvedConfig) (*ClaudeProvider, error) {
	return newClaudeProviderWithRetry(config, retryConfigFromEnv())
}

// newClaudeProviderWithRetry builds a Claude-compatible provider with an
// explicit retry configuration, so callers such as the connectivity probe can
// request a single attempt.
func newClaudeProviderWithRetry(config llmconfig.ResolvedConfig, retry RetryConfig) (*ClaudeProvider, error) {
	clientOptions := []option.RequestOption{
		option.WithoutEnvironmentDefaults(),
		option.WithBaseURL(config.BaseURL),
		option.WithMaxRetries(0),
	}
	if config.APIKeySource == "stored" {
		clientOptions = append(clientOptions, option.WithHTTPClient(boundKeyClient()))
	}
	switch config.Auth {
	case llmconfig.AuthAPIKey:
		if config.APIKey == "" {
			return nil, fmt.Errorf("missing API key for Claude-compatible provider")
		}
		clientOptions = append(clientOptions,
			option.WithAPIKey(config.APIKey),
			option.WithHeaderDel("Authorization"),
		)
	case llmconfig.AuthNone:
		clientOptions = append(clientOptions,
			option.WithAPIKey("vulpine-auth-none"),
			option.WithHeaderDel("X-Api-Key"),
			option.WithHeaderDel("Authorization"),
		)
	default:
		return nil, fmt.Errorf("unsupported auth %q for Claude-compatible provider", config.Auth)
	}
	if retry.RequestTimeout > 0 {
		clientOptions = append(clientOptions, option.WithRequestTimeout(retry.RequestTimeout))
	}

	return &ClaudeProvider{
		apiKey:     config.APIKey,
		imageInput: config.ImageInput,
		client:     anthropic.NewClient(clientOptions...),
		model:      config.Model,
		retry:      retry,
	}, nil
}

func (p *ClaudeProvider) ProviderProtocol() string {
	return ProviderProtocolClaude
}

func (p *ClaudeProvider) ModelName() string {
	return p.model
}

// Generate translates vulpine messages/tools into Anthropic Messages API
// requests and normalizes text/tool_use response blocks back to schema.Message.
func (p *ClaudeProvider) Generate(ctx context.Context, messages []schema.Message, availableTools []schema.ToolDefinition) (*GenerateResponse, error) {
	return p.GenerateWithOptions(ctx, messages, availableTools, GenerateOptions{})
}

// GenerateWithOptions translates vulpine messages/tools into Anthropic
// Messages API requests with optional per-call user-run generation settings.
func (p *ClaudeProvider) GenerateWithOptions(ctx context.Context, messages []schema.Message, availableTools []schema.ToolDefinition, options GenerateOptions) (*GenerateResponse, error) {
	anthropicMessages, systemBlocks := toAnthropicMessages(messages)
	anthropicTools := toAnthropicTools(availableTools)

	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(p.model),
		MaxTokens: 4096,
		Messages:  anthropicMessages,
	}
	if len(systemBlocks) > 0 {
		params.System = systemBlocks
	}
	if len(anthropicTools) > 0 {
		params.Tools = anthropicTools
	}
	if explicitEffort, err := effort.ExplicitForProvider(effort.ProtocolClaude, options.Effort); err != nil {
		return nil, err
	} else if explicitEffort != "" {
		params.OutputConfig = anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffort(explicitEffort)}
	}
	if options.StructuredOutput != nil {
		params.OutputConfig.Format = anthropic.JSONOutputFormatParam{Schema: options.StructuredOutput.Schema}
	}

	resp, err := p.messagesNewWithRetry(ctx, params)
	if err != nil {
		if options.StructuredOutput != nil {
			err = normalizeStructuredOutputError(err)
		}
		return nil, err
	}

	return anthropicMessageToGenerateResponse(resp), nil
}

func anthropicMessageToGenerateResponse(resp *anthropic.Message) *GenerateResponse {
	result := &schema.Message{
		Role: schema.RoleAssistant,
	}
	for _, block := range resp.Content {
		switch block.Type {
		case "text":
			result.Content += block.Text
		case "tool_use":
			result.ToolCalls = append(result.ToolCalls, schema.ToolCall{
				ID:        block.ID,
				Name:      block.Name,
				Arguments: schema.NormalizeToolArguments(block.Input),
			})
		}
	}

	normalized := schema.NormalizeMessage(*result)
	usage := schema.Usage{
		InputTokens:         resp.Usage.InputTokens,
		OutputTokens:        resp.Usage.OutputTokens,
		CacheCreationTokens: resp.Usage.CacheCreationInputTokens,
		CacheReadTokens:     resp.Usage.CacheReadInputTokens,
	}
	return &GenerateResponse{
		Message: &normalized,
		Usage:   usage,
	}
}

func (p *ClaudeProvider) messagesNewWithRetry(ctx context.Context, params anthropic.MessageNewParams) (*anthropic.Message, error) {
	retry := p.retry.normalized()
	var lastErr error
	for attempt := 1; attempt <= retry.MaxAttempts; attempt++ {
		resp, err := p.client.Messages.New(ctx, params)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if !shouldRetryProviderError(ctx, err) || attempt == retry.MaxAttempts {
			break
		}

		delay := retry.delay(attempt)
		log.Printf("[Provider] Claude-compatible API request failed, retrying attempt %d/%d in %s", attempt+1, retry.MaxAttempts, delay)
		if err := sleepWithContext(ctx, delay); err != nil {
			return nil, fmt.Errorf("Claude-compatible API 请求取消: %w", err)
		}
	}

	retryable := shouldRetryProviderError(ctx, lastErr)
	lastErr = safeProviderError(lastErr, p.apiKey)
	if retry.MaxAttempts > 1 && retryable {
		return nil, fmt.Errorf("Claude-compatible API 请求失败（已尝试 %d 次）: %w", retry.MaxAttempts, lastErr)
	}
	return nil, fmt.Errorf("Claude-compatible API 请求失败: %w", lastErr)
}

// GenerateStream streams visible Claude-compatible text deltas and returns the
// normalized final assistant message.
func (p *ClaudeProvider) GenerateStream(ctx context.Context, messages []schema.Message, availableTools []schema.ToolDefinition, options GenerateOptions, callbacks StreamCallbacks) (*GenerateResponse, error) {
	if options.StructuredOutput != nil {
		return p.GenerateWithOptions(ctx, messages, availableTools, options)
	}
	anthropicMessages, systemBlocks := toAnthropicMessages(messages)
	anthropicTools := toAnthropicTools(availableTools)

	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(p.model),
		MaxTokens: 4096,
		Messages:  anthropicMessages,
	}
	if len(systemBlocks) > 0 {
		params.System = systemBlocks
	}
	if len(anthropicTools) > 0 {
		params.Tools = anthropicTools
	}
	if explicitEffort, err := effort.ExplicitForProvider(effort.ProtocolClaude, options.Effort); err != nil {
		return nil, err
	} else if explicitEffort != "" {
		params.OutputConfig = anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffort(explicitEffort)}
	}

	stream := p.client.Messages.NewStreaming(ctx, params)
	defer stream.Close()

	var message anthropic.Message
	receivedEvent := false
	for stream.Next() {
		receivedEvent = true
		event := stream.Current()
		if deltaEvent, ok := event.AsAny().(anthropic.ContentBlockDeltaEvent); ok {
			if delta, ok := deltaEvent.Delta.AsAny().(anthropic.TextDelta); ok {
				callbacks.EmitTextDelta(delta.Text)
			}
		}
		if err := message.Accumulate(event); err != nil {
			return nil, safeProviderError(err, p.apiKey)
		}
	}
	if err := stream.Err(); err != nil {
		return nil, safeProviderError(err, p.apiKey)
	}
	if !receivedEvent {
		return nil, fmt.Errorf("%w: claude stream ended without events", ErrEmptyStream)
	}
	return anthropicMessageToGenerateResponse(&message), nil
}

func toAnthropicMessages(messages []schema.Message) ([]anthropic.MessageParam, []anthropic.TextBlockParam) {
	anthropicMessages := make([]anthropic.MessageParam, 0, len(messages))
	var systemBlocks []anthropic.TextBlockParam

	for _, msg := range messages {
		switch msg.Role {
		case schema.RoleSystem:
			if msg.Content != "" {
				systemBlocks = append(systemBlocks, anthropic.TextBlockParam{Text: msg.Content})
			}
		case schema.RoleUser:
			if msg.ToolCallID != "" {
				block := anthropic.NewToolResultBlock(msg.ToolCallID, msg.Content, msg.IsError)
				for _, part := range msg.ContentParts {
					if part.Type == "image" && len(part.Data) > 0 {
						img := anthropic.NewImageBlockBase64(part.MIMEType, base64.StdEncoding.EncodeToString(part.Data))
						block.OfToolResult.Content = append(block.OfToolResult.Content, anthropic.ToolResultBlockParamContentUnion{OfImage: img.OfImage})
					}
				}
				anthropicMessages = append(anthropicMessages, anthropic.NewUserMessage(
					block,
				))
				continue
			}
			anthropicMessages = append(anthropicMessages, anthropic.NewUserMessage(
				anthropic.NewTextBlock(msg.Content),
			))
		case schema.RoleAssistant:
			blocks := make([]anthropic.ContentBlockParamUnion, 0, 1+len(msg.ToolCalls))
			if msg.Content != "" {
				blocks = append(blocks, anthropic.NewTextBlock(msg.Content))
			}
			for _, call := range msg.ToolCalls {
				blocks = append(blocks, anthropic.NewToolUseBlock(call.ID, rawJSONToMap(call.Arguments), call.Name))
			}
			if len(blocks) > 0 {
				anthropicMessages = append(anthropicMessages, anthropic.NewAssistantMessage(blocks...))
			}
		}
	}

	return anthropicMessages, systemBlocks
}

func toAnthropicTools(tools []schema.ToolDefinition) []anthropic.ToolUnionParam {
	anthropicTools := make([]anthropic.ToolUnionParam, 0, len(tools))
	for _, toolDef := range tools {
		tool := anthropic.ToolParam{
			Name:        toolDef.Name,
			Description: anthropic.String(toolDef.Description),
			InputSchema: toAnthropicToolInputSchema(toolDef.InputSchema),
		}
		anthropicTools = append(anthropicTools, anthropic.ToolUnionParam{OfTool: &tool})
	}
	return anthropicTools
}

func toAnthropicToolInputSchema(inputSchema any) anthropic.ToolInputSchemaParam {
	schemaMap := map[string]any{}
	switch typed := inputSchema.(type) {
	case map[string]any:
		schemaMap = typed
	default:
		data, err := json.Marshal(inputSchema)
		if err == nil {
			_ = json.Unmarshal(data, &schemaMap)
		}
	}

	result := anthropic.ToolInputSchemaParam{}
	if properties, ok := schemaMap["properties"]; ok {
		result.Properties = properties
	}
	result.Required = stringSliceFromAny(schemaMap["required"])

	extra := make(map[string]any)
	for key, value := range schemaMap {
		switch key {
		case "type", "properties", "required":
			continue
		default:
			extra[key] = value
		}
	}
	if len(extra) > 0 {
		result.ExtraFields = extra
	}
	return result
}

func rawJSONToMap(raw json.RawMessage) map[string]any {
	raw = schema.NormalizeToolArguments(raw)
	var input map[string]any
	if err := json.Unmarshal(raw, &input); err != nil || input == nil {
		return map[string]any{}
	}
	return input
}

func stringSliceFromAny(value any) []string {
	switch typed := value.(type) {
	case []string:
		return append([]string(nil), typed...)
	case []any:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

var _ LLMProvider = (*ClaudeProvider)(nil)
var _ StreamGenerator = (*ClaudeProvider)(nil)
