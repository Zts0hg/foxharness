package provider

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Zts0hg/vulpine/internal/chatgpt"
	"github.com/Zts0hg/vulpine/internal/effort"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/schema"
	"github.com/google/jsonschema-go/jsonschema"
	"io"
	"strings"
	"time"
)

type responseClient interface {
	Responses(context.Context, string, []byte) (io.ReadCloser, error)
}
type responsesProvider struct {
	taskLogin
	config  llmconfig.ResolvedConfig
	client  responseClient
	timeout time.Duration
}

/* newResponses binds a single registration without obtaining a token at startup. */
func newResponses(cfg llmconfig.ResolvedConfig, timeout time.Duration) (*responsesProvider, error) {
	if err := cfg.ValidatePlan(); err != nil {
		return nil, err
	}
	if cfg.UserHome == "" {
		return nil, errors.New("ChatGPT requires a user home")
	}
	return &responsesProvider{config: cfg, client: chatgpt.New(cfg.UserHome), timeout: timeout}, nil
}

/* ProviderProtocol identifies the protocol in runtime metadata. */
func (p *responsesProvider) ProviderProtocol() string { return llmconfig.ProtocolResponses }

/* ModelName reports the selected model. */
func (p *responsesProvider) ModelName() string { return p.config.Model }

/* ImageInput preserves the selection's image policy. */
func (p *responsesProvider) ImageInput() string { return p.config.ImageInput }

/* Generate collects an SSE response for callers expecting a complete result. */
func (p *responsesProvider) Generate(ctx context.Context, msg []schema.Message, tools []schema.ToolDefinition) (*GenerateResponse, error) {
	return p.GenerateWithOptions(ctx, msg, tools, GenerateOptions{})
}

/* GenerateWithOptions preserves per-call settings for non-streaming consumers. */
func (p *responsesProvider) GenerateWithOptions(ctx context.Context, msg []schema.Message, tools []schema.ToolDefinition, o GenerateOptions) (*GenerateResponse, error) {
	return p.GenerateStream(ctx, msg, tools, o, StreamCallbacks{})
}

/* GenerateStream sends a single stateless turn and consumes it through response.completed. */
func (p *responsesProvider) GenerateStream(ctx context.Context, msg []schema.Message, tools []schema.ToolDefinition, o GenerateOptions, cb StreamCallbacks) (result *GenerateResponse, err error) {
	if p.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, p.timeout)
		defer cancel()
		// Only a configuration probe sets a local deadline. It covers opening and reading the stream.
		defer func() {
			if errors.Is(err, context.DeadlineExceeded) {
				err = fmt.Errorf("ChatGPT connection test timed out, check your connection and try again (%w)", context.DeadlineExceeded)
			}
		}()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body, err := p.request(msg, tools, o)
	if err != nil {
		return nil, err
	}
	stream, err := p.client.Responses(ctx, p.config.ChatGPTAccount, body)
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	strict := o.StructuredOutput != nil && o.StructuredOutput.Strict
	result, err = readResponsesWithPolicy(ctx, stream, cb, strict)
	if err != nil {
		return nil, err
	}
	// Only calls actually offered for this request can defer the final answer.
	// In particular, an auxiliary call with no tools must always satisfy its schema.
	if len(result.Message.ToolCalls) > 0 {
		declared := make(map[string]bool, len(tools))
		for _, tool := range tools {
			declared[tool.Name] = true
		}
		for _, call := range result.Message.ToolCalls {
			if !declared[call.Name] {
				return nil, errors.New("ChatGPT returned an undeclared tool call")
			}
		}
	} else if strict {
		if !matchesResponseSchema(result.Message.Content, o.StructuredOutput.Schema) {
			return nil, errors.New("ChatGPT returned an invalid structured response")
		}
	}
	return result, nil
}

/* matchesResponseSchema checks the complete answer before any legacy JSON recovery path can infer a decision from a fragment or explanatory text. */
func matchesResponseSchema(content string, definition map[string]any) bool {
	var instance any
	var schema jsonschema.Schema
	encoded, err := json.Marshal(definition)
	if err != nil || json.Unmarshal(encoded, &schema) != nil || json.Unmarshal([]byte(content), &instance) != nil {
		return false
	}
	resolved, err := schema.Resolve(nil)
	return err == nil && resolved.Validate(instance) == nil
}

/* responseContent combines projected text with transient image data. */
func responseContent(m schema.Message) any {
	var parts []map[string]string
	if m.Content != "" {
		parts = append(parts, map[string]string{"type": "input_text", "text": m.Content})
	}
	images := false
	for _, part := range m.ContentParts {
		if part.Type == "image" && len(part.Data) > 0 {
			images = true
			parts = append(parts, map[string]string{"type": "input_image", "image_url": "data:" + part.MIMEType + ";base64," + base64.StdEncoding.EncodeToString(part.Data)})
		}
	}
	if images {
		return parts
	}
	return m.Content
}

/* request preserves the complete ordered conversation and Vulpine tool identities. */
func (p *responsesProvider) request(messages []schema.Message, tools []schema.ToolDefinition, options GenerateOptions) ([]byte, error) {
	input := make([]map[string]any, 0, len(messages))
	for _, m := range messages {
		if m.ToolCallID != "" {
			input = append(input, map[string]any{"type": "function_call_output", "call_id": m.ToolCallID, "output": responseContent(m)})
			continue
		}
		role := string(m.Role)
		if m.Role == schema.RoleSystem {
			role = "developer"
		}
		if m.Content != "" || len(m.ToolCalls) == 0 {
			input = append(input, map[string]any{"role": role, "content": responseContent(m)})
		}
		for _, call := range m.ToolCalls {
			input = append(input, map[string]any{"type": "function_call", "namespace": "vulpine", "name": call.Name, "call_id": call.ID, "arguments": string(call.Arguments)})
		}
	}
	body := map[string]any{"model": p.config.Model, "stream": true, "store": false, "input": input}
	if len(tools) > 0 {
		funcs := make([]map[string]any, 0, len(tools))
		for _, tool := range tools {
			funcs = append(funcs, map[string]any{"type": "function", "name": tool.Name, "description": tool.Description, "parameters": tool.InputSchema, "strict": false})
		}
		body["tools"] = []any{map[string]any{"type": "namespace", "name": "vulpine", "description": "Tools executed by Vulpine", "tools": funcs}}
	}
	level, err := effort.ExplicitForProvider(p.config.Protocol, options.Effort)
	if err != nil {
		return nil, err
	}
	if level != "" {
		body["reasoning"] = map[string]string{"effort": level}
	}
	if s := options.StructuredOutput; s != nil {
		body["text"] = map[string]any{"format": map[string]any{"type": "json_schema", "name": s.Name, "schema": s.Schema, "strict": s.Strict}}
	}
	return json.Marshal(body)
}

type responseEvent struct {
	Type, Delta, Code, Message string
	Error                      json.RawMessage
	Response                   struct {
		Status     string
		Error      *json.RawMessage
		Incomplete *json.RawMessage `json:"incomplete_details"`
		Output     []struct {
			Type, Namespace, Name, Arguments, Status string
			CallID                                   string `json:"call_id"`
			Content                                  []struct{ Type, Text, Refusal string }
		}
		Usage struct {
			In      int64 `json:"input_tokens"`
			Out     int64 `json:"output_tokens"`
			Details struct {
				Cached int64 `json:"cached_tokens"`
			} `json:"input_tokens_details"`
		}
	}
}

/* readResponses emits text immediately but admits tool calls only from completed output. */
func readResponses(ctx context.Context, r io.Reader, cb StreamCallbacks) (*GenerateResponse, error) {
	return readResponsesWithPolicy(ctx, r, cb, false)
}

/* ErrStructuredRefusal signals a declined request. Its text is never a structured answer. */
var ErrStructuredRefusal = errors.New("ChatGPT declined the structured response")

/* readResponsesWithPolicy separates ordinary refusal text from structured results. */
func readResponsesWithPolicy(ctx context.Context, r io.Reader, cb StreamCallbacks, strict bool) (*GenerateResponse, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 16<<10), 16<<20)
	for scanner.Scan() {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		line, ok := strings.CutPrefix(scanner.Text(), "data:")
		if !ok {
			continue
		}
		line = strings.TrimSpace(line)
		if line == "[DONE]" {
			break
		}
		var event responseEvent
		if json.Unmarshal([]byte(line), &event) != nil || event.Type == "" {
			return nil, errors.New("malformed ChatGPT response event")
		}
		switch event.Type {
		case "response.refusal.delta", "response.refusal.done":
			if strict {
				return nil, ErrStructuredRefusal
			}
		case "response.output_text.delta":
			cb.EmitTextDelta(event.Delta)
		case "response.failed", "error", "response.incomplete", "response.cancelled":
			detail := ""
			if event.Response.Error != nil {
				detail = string(*event.Response.Error)
			}
			return nil, chatgpt.Failure(0, string(event.Error)+" "+detail+" "+event.Code+" "+event.Message)
		case "response.completed":
			return event.complete(strict)
		}
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if scanner.Err() != nil {
		return nil, errors.New("ChatGPT response interrupted, check the connection")
	}
	return nil, errors.New("ChatGPT response ended before completion")
}

/* complete validates tool calls and normalizes the final text and reported usage. */
func (e responseEvent) complete(strict bool) (*GenerateResponse, error) {
	res := e.Response
	if res.Status != "completed" || res.Incomplete != nil || res.Error != nil {
		return nil, errors.New("incomplete ChatGPT response")
	}
	msg := &schema.Message{Role: schema.RoleAssistant}
	seen := map[string]bool{}
	for _, item := range res.Output {
		// An unfinished sibling invalidates the batch, including otherwise valid
		// calls and approval text. Deltas are for display only.
		if item.Status != "" && item.Status != "completed" {
			return nil, errors.New("incomplete ChatGPT output item")
		}
		switch item.Type {
		case "message":
			if len(item.Content) == 0 {
				return nil, errors.New("missing ChatGPT message content")
			}
			for _, part := range item.Content {
				switch part.Type {
				case "output_text":
					msg.Content += part.Text
				case "refusal":
					if strict {
						return nil, ErrStructuredRefusal
					}
					msg.Content += part.Refusal
				default:
					return nil, errors.New("unexpected ChatGPT message content")
				}
			}
		case "function_call":
			var args map[string]json.RawMessage
			if item.CallID == "" || seen[item.CallID] || item.Name == "" || (item.Namespace != "" && item.Namespace != "vulpine") || json.Unmarshal([]byte(item.Arguments), &args) != nil || args == nil {
				return nil, errors.New("invalid ChatGPT tool call")
			}
			seen[item.CallID] = true
			msg.ToolCalls = append(msg.ToolCalls, schema.ToolCall{ID: item.CallID, Name: item.Name, Arguments: json.RawMessage(item.Arguments)})
		case "reasoning", "compaction":
		default:
			return nil, fmt.Errorf("unexpected ChatGPT output type")
		}
	}
	if msg.Content == "" && len(msg.ToolCalls) == 0 {
		return nil, errors.New("ChatGPT returned no text or tool calls")
	}
	// Vulpine adds cache reads separately. Responses includes them in input_tokens.
	cached := min(max(res.Usage.Details.Cached, 0), max(res.Usage.In, 0))
	return &GenerateResponse{Message: msg, Usage: schema.Usage{InputTokens: res.Usage.In - cached, OutputTokens: res.Usage.Out, CacheReadTokens: cached}}, nil
}
