package provider

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/internal/chatgpt"
	"github.com/Zts0hg/foxharness/internal/llmconfig"
	"github.com/Zts0hg/foxharness/internal/schema"
)

type fakeResponses struct {
	t      *testing.T
	stream string
	calls  int
	body   string
}

func (f *fakeResponses) Responses(ctx context.Context, id string, body []byte) (io.ReadCloser, error) {
	if id != "one" {
		f.t.Fatal("changed registration")
	}
	f.body = string(body)
	f.calls++
	return io.NopCloser(strings.NewReader(f.stream)), ctx.Err()
}
func TestChatGPTResponses(t *testing.T) {
	cfg := llmconfig.ResolvedConfig{Protocol: llmconfig.ProtocolResponses, Auth: llmconfig.AuthChatGPT, ChatGPTAccount: "one", Model: "next", UserHome: t.TempDir()}
	for _, factory := range []func(llmconfig.ResolvedConfig) (LLMProvider, error){NewProvider, NewProbeProvider} {
		p, err := factory(cfg)
		if err != nil {
			t.Fatal(err)
		}
		data := &fakeResponses{t: t, stream: `data: {"type":"response.output_text.delta","delta":"Hi"}

data: {"type":"response.completed","response":{"status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":"Hi"}]},{"type":"function_call","namespace":"fox","name":"read","call_id":"after","arguments":"{}"}],"usage":{"input_tokens":42,"output_tokens":3,"input_tokens_details":{"cached_tokens":10}}}}

`}
		rp := p.(*responsesProvider)
		rp.client = data
		var delta string
		messages := []schema.Message{{Role: schema.RoleSystem, Content: "instructions"}, {Role: schema.RoleUser, Content: "task", ContentParts: []schema.ContentPart{{Type: "image", MIMEType: "image/png", Data: []byte("test")}}}, {Role: schema.RoleAssistant, ToolCalls: []schema.ToolCall{{ID: "before", Name: "read", Arguments: json.RawMessage("{}")}}}, {Role: schema.RoleUser, ToolCallID: "before", Content: "result"}}
		tools := []schema.ToolDefinition{{Name: "read", InputSchema: map[string]any{"type": "object"}}}
		got, err := rp.GenerateStream(t.Context(), messages, tools, GenerateOptions{Effort: "high", StructuredOutput: &StructuredOutputOptions{Name: "example", Schema: map[string]any{"type": "object"}, Strict: true}}, StreamCallbacks{OnTextDelta: func(d string) { delta += d }})
		if err != nil || delta != "Hi" || got.Message.Content != "Hi" || len(got.Message.ToolCalls) != 1 || got.Message.ToolCalls[0].ID != "after" || got.Usage.InputTokens+got.Usage.CacheReadTokens != 42 || got.Usage.CacheReadTokens != 10 || got.Usage.OutputTokens != 3 {
			t.Fatal(got, err)
		}
		for _, part := range []string{`"model":"next"`, `"store":false`, `"stream":true`, `"role":"developer"`, "data:image/png;base64,dGVzdA==", "function_call_output", `"call_id":"before"`, `"type":"namespace"`, `"effort":"high"`, `"type":"json_schema"`} {
			if !strings.Contains(data.body, part) {
				t.Fatal(part, data.body)
			}
		}
		aggregated, err := rp.Generate(t.Context(), messages, tools)
		if err != nil || aggregated.Message.Content != "Hi" || strings.Contains(data.body, "effort") {
			t.Fatal(aggregated, err, data.body)
		}
		for _, bad := range []string{"oops", `{"type":"response.failed","response":{"error":{"message":"secret"}}}`, `{"type":"response.incomplete"}`, `{"type":"response.output_text.delta","delta":"text"}`, `{"type":"response.completed","response":{"output":[{"type":"function_call","arguments":"{"}]}}`} {
			data.stream = "data: " + bad + "\n\n"
			before := data.calls
			if out, err := rp.Generate(t.Context(), messages, tools); err == nil || out != nil || strings.Contains(err.Error(), "secret") || data.calls != before+1 {
				t.Fatal("unsafe stream failure", out, err)
			}
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err := rp.Generate(ctx, messages, tools); err == nil {
			t.Fatal("cancellation lost")
		}
	}
}
func TestPlanFailedStreamUsesErrorOnly(t *testing.T) {
	stream := `data: {"type":"response.failed","response":{"model":"example","output":[{"text":"image"}],"error":{"code":"server_error"}}}`
	_, err := readResponses(t.Context(), strings.NewReader(stream), StreamCallbacks{})
	if err == nil || !strings.Contains(err.Error(), "retry") || strings.Contains(err.Error(), "200") {
		t.Fatal(err)
	}
}

func TestPlanRecoveryMessages(t *testing.T) {
	for _, tc := range []struct {
		status       int
		detail, want string
	}{{401, "", "login"}, {429, "usage_limit_reached", "usage"}, {429, "", "retry"}, {403, "", "access"}, {400, "schema", "structured"}, {503, "", "retry"}} {
		msg := chatgpt.Failure(tc.status, tc.detail+" secret").Error()
		if strings.Contains(msg, "secret") || !strings.Contains(msg, tc.want) {
			t.Fatal(msg)
		}
	}
}

func TestPlanGuardStreams(t *testing.T) {
	for _, status := range []string{"incomplete", "in_progress", "failed", "completed", ""} {
		s := ""
		if status != "" {
			s = `,"status":"` + status + `"`
		}
		event := `data: {"type":"response.completed","response":{"status":"completed","output":[{"type":"function_call","name":"read","arguments":"{}","call_id":"one"},{"type":"function_call","name":"read","arguments":"{}","call_id":"two"` + s + `}]}}`
		got, err := readResponses(t.Context(), strings.NewReader(event), StreamCallbacks{})
		if status == "" || status == "completed" {
			if err != nil || len(got.Message.ToolCalls) != 2 {
				t.Fatal(err)
			}
		} else if err == nil || got != nil {
			t.Error("accepted unfinished tool", status)
		}
	}
}
func TestPlanGuardRecovery(t *testing.T) {
	for _, x := range []struct {
		status        int
		code          string
		image, length bool
	}{
		{400, "context_length_exceeded", false, true}, {400, "model does not support image input", true, false}, {400, "invalid image", false, false}, {403, "does not support images", false, false}, {0, "context_length_exceeded", false, false}, {0, "does not support image input", false, false}} {
		err := chatgpt.Failure(x.status, `{"error":{"message":"secret","code":"`+x.code+`"}}`)
		if strings.Contains(err.Error(), "secret") || IsPromptTooLong(err) != x.length || IsImageInputUnsupported(err) != x.image {
			t.Error(x.code, err)
		}
	}
}

/* TestPlanToolScope rejects unsolicited calls even in otherwise complete turns. */
func TestPlanToolScope(t *testing.T) {
	p := &responsesProvider{config: llmconfig.ResolvedConfig{Protocol: llmconfig.ProtocolResponses, Model: "next", ChatGPTAccount: "one"}, client: &fakeResponses{t: t, stream: `data: {"type":"response.completed","response":{"status":"completed","output":[{"type":"function_call","call_id":"one","name":"other","arguments":"{}"}]}}
`}}
	for _, tools := range [][]schema.ToolDefinition{nil, {{Name: "allowed"}}} {
		if got, err := p.Generate(t.Context(), nil, tools); err == nil || got != nil {
			t.Error("undeclared call admitted")
		}
	}
	for _, build := range []func(llmconfig.ResolvedConfig) (LLMProvider, error){NewProvider, NewProbeProvider} {
		if _, err := build(llmconfig.ResolvedConfig{Protocol: "unknown"}); err == nil || !strings.Contains(err.Error(), "openai-responses") {
			t.Error("incomplete protocol help")
		}
	}
}

/* TestPlanFinalOutput requires the full batch to succeed before any call is returned. */
func TestPlanFinalOutput(t *testing.T) {
	data := &fakeResponses{t: t}
	p := &responsesProvider{config: llmconfig.ResolvedConfig{Protocol: llmconfig.ProtocolResponses, Model: "next", ChatGPTAccount: "one"}, client: data}
	tools := []schema.ToolDefinition{{Name: "read"}}
	const prefix = `data: {"type":"response.output_text.delta","delta":"yes"}

data: {"type":"response.completed","response":{"status":"completed",`
	const call = `{"type":"function_call","name":"read","arguments":"{}","call_id":"c"}`
	const message = `{"type":"message","content":[{"type":"output_text","text":"yes"}]}`
	for _, tc := range []struct{ name, tail string }{
		{"message", `"output":[` + call + `,{"type":"message","status":"incomplete","content":[{"type":"output_text","text":"yes"}]}]`},
		{"progress", `"output":[{"type":"message","status":"in_progress","content":[{"type":"output_text","text":"yes"}]}]`},
		{"reasoning", `"output":[{"type":"reasoning","status":"incomplete"},` + call + `]`},
		{"empty", `"output":[]`},
		{"empty message", `"output":[{"type":"message","content":[]},` + call + `]`},
		{"unexpected content", `"output":[{"type":"message","content":[{"type":"unknown"}]},` + call + `]`},
		{"error", `"error":{"message":"secret"},"output":[` + message + `]`},
		{"incomplete details", `"incomplete_details":{"reason":"max_output_tokens"},"output":[` + message + `]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data.stream = prefix + tc.tail + "}}"
			got, err := p.Generate(t.Context(), nil, tools)
			if err == nil || got != nil {
				t.Error("accepted incomplete aggregate")
			}
			got, err = p.GenerateStream(t.Context(), nil, tools, GenerateOptions{}, StreamCallbacks{})
			if err == nil || got != nil {
				t.Error("accepted incomplete stream")
			}
		})
	}
}

type probeDeadline struct {
	stream bool
	calls  int
}

/* Responses simulates a blocked connection or response stream until the probe expires. */
func (p *probeDeadline) Responses(ctx context.Context, _ string, _ []byte) (io.ReadCloser, error) {
	p.calls++
	<-ctx.Done()
	if p.stream {
		return io.NopCloser(strings.NewReader("")), nil
	}
	return nil, ctx.Err()
}

/* TestPlanProbeDeadline checks the single-request probe's recovery message. */
func TestPlanProbeDeadline(t *testing.T) {
	for _, stream := range []bool{false, true} {
		client := &probeDeadline{stream: stream}
		p := &responsesProvider{client: client, timeout: 10 * time.Millisecond, config: llmconfig.ResolvedConfig{Protocol: llmconfig.ProtocolResponses}}
		_, err := p.Generate(t.Context(), nil, nil)
		if client.calls != 1 || !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "test") || !strings.Contains(err.Error(), "try again") {
			t.Errorf("missing probe guidance (stream=%v): %v", stream, err)
		}
	}
}
