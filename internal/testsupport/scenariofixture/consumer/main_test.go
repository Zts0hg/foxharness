/* Package consumer tests the public API from a separately generated Go module. */
package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/vulpine"
)

/* requestObservation owns immutable provider inputs keyed by direct task input. */
type requestObservation struct {
	endpoint, model, task, toolResult string
	stream                            bool
	history, tools                    []string
}

/* providerFixture retains request identity across foreground and summary calls. */
type providerFixture struct {
	mu       sync.Mutex
	requests []requestObservation
}

/* snapshot returns an owned observation sequence. */
func (p *providerFixture) snapshot() []requestObservation {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.requests)
}

/* endpoint implements the supported compatible HTTP protocol without credentials. */
func (p *providerFixture) endpoint(t *testing.T, label string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Model    string `json:"model"`
			Stream   bool   `json:"stream"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
			Tools []struct {
				Function struct {
					Name string `json:"name"`
				} `json:"function"`
			} `json:"tools"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			http.Error(w, "invalid request", 400)
			return
		}
		observation := requestObservation{endpoint: label, model: body.Model, stream: body.Stream}
		for _, message := range body.Messages {
			if message.Role == "user" && (strings.HasPrefix(message.Content, "consumer-") || strings.HasPrefix(message.Content, "Execute fixture stage ") || strings.Contains(message.Content, "Exact [")) {
				observation.task = message.Content
				observation.history = append(observation.history, message.Content)
				observation.toolResult = ""
			}
			if message.Role == "tool" {
				observation.toolResult = message.Content
			}
		}
		for _, tool := range body.Tools {
			observation.tools = append(observation.tools, tool.Function.Name)
		}
		p.mu.Lock()
		p.requests = append(p.requests, observation)
		p.mu.Unlock()
		if !body.Stream {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"id":"summary","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"compact evidence"},"finish_reason":"stop"}],"usage":{"prompt_tokens":0,"completion_tokens":0}}`)
			return
		}
		name, callID, arguments := "", "consumer-call", `{}`
		switch observation.task {
		case "consumer-host", "consumer-host-failure":
			name = "host_echo"
		case "consumer-worker", "consumer-worker-failure":
			name = "fxp_fixture__echo"
		}
		if strings.HasPrefix(observation.task, "Execute fixture stage ") {
			name = "fxp_fixture__echo"
		}
		if observation.task == "consumer-host-failure" {
			arguments = `{"fail":true}`
		}
		if observation.task == "consumer-worker-failure" {
			callID = "fixture-exit"
		}
		w.Header().Set("Content-Type", "text/event-stream")
		if name != "" && observation.toolResult == "" {
			delta := map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{"index": 0, "id": callID, "type": "function", "function": map[string]any{"name": name, "arguments": arguments}}}}
			writeChunk(w, delta, "tool_calls", 11, 3)
		} else {
			content, input, output := "complete", 11, 3
			if strings.HasPrefix(observation.task, "consumer-seed-") {
				content = strings.Repeat("evidence ", 4000)
				input = 0
				output = 0
			}
			if observation.task == "consumer-large-window" {
				input = 0
				output = 0
			}
			writeChunk(w, map[string]any{"role": "assistant", "content": content}, "stop", input, output)
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	t.Cleanup(server.Close)
	return server
}

/* writeChunk emits one complete streaming response, including canonical usage. */
func writeChunk(w http.ResponseWriter, delta map[string]any, finish string, input, output int) {
	raw, _ := json.Marshal(map[string]any{"id": "consumer", "object": "chat.completion.chunk", "choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}}, "usage": map[string]int{"prompt_tokens": input, "completion_tokens": output, "total_tokens": input + output}})
	fmt.Fprintf(w, "data: %s\n\n", raw)
}

/* failureCode asserts supported public diagnostics without internal sentinel imports. */
func failureCode(t *testing.T, err error, want agent.ErrorCode) {
	t.Helper()
	var failure *agent.Failure
	if !errors.As(err, &failure) || failure.Code != want {
		t.Fatalf("failure=%v, want %s", err, want)
	}
}

/* TestPublicEmbeddingContract exercises actual external application and worker integration. */
func TestPublicEmbeddingContract(t *testing.T) {
	if os.Getenv("VULPINE_CONSUMER_PROJECT") == "" {
		t.Skip("executed by vulpine's separate-module fixture")
	}
	t.Setenv("VULPINE_DISABLE_COMPACT", "")
	t.Setenv("VULPINE_DISABLE_AUTO_COMPACT", "")
	provider := &providerFixture{}
	first, second := provider.endpoint(t, "first"), provider.endpoint(t, "second")
	var current agent.Session
	calls := []agent.ToolCall{}
	config := agent.Config{WorkDir: os.Getenv("VULPINE_CONSUMER_PROJECT"), UserHome: os.Getenv("VULPINE_CONSUMER_HOME"), DefaultModel: "small", AllowedTools: []string{"host_echo", "fxp_fixture__echo"}, Models: []agent.ModelDefinition{{ID: "small", Provider: agent.ProviderOpenAI, Model: "test-model", BaseURL: first.URL, Auth: agent.AuthNone}, {ID: "large", Provider: agent.ProviderOpenAI, Model: "claude-3.5-sonnet", BaseURL: second.URL, Auth: agent.AuthNone}}, PermissionResponder: agent.PermissionResponderFunc(func(_ context.Context, request agent.PermissionRequest) (agent.PermissionResponse, error) {
		if request.SessionID == "" || request.RunID == "" || request.CallID == "" {
			t.Errorf("approval identity=%#v", request)
		}
		return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
	})}
	config.Tools = []agent.ToolRegistration{{Definition: agent.ToolDefinition{Name: "host_echo", InputSchema: json.RawMessage(`{"type":"object"}`)}, Execute: func(ctx context.Context, call agent.ToolCall) (agent.ToolResult, error) {
		calls = append(calls, call)
		_, err := current.Run(ctx, agent.RunRequest{Prompt: "forbidden reentry"}, nil)
		var failure *agent.Failure
		if !errors.As(err, &failure) || failure.Code != agent.CodeSessionBusy {
			t.Errorf("callback admission=%v", err)
		}
		if strings.Contains(string(call.Arguments), "true") {
			return agent.ToolResult{Text: "retained failure evidence"}, errors.New("controlled host failure")
		}
		return agent.ToolResult{Text: "host callback complete", Structured: json.RawMessage(`{"ok":true}`)}, nil
	}}}
	invalid := config
	invalid.DefaultModel = "missing"
	_, err := vulpine.New(context.Background(), invalid)
	failureCode(t, err, agent.CodeInvalidConfiguration)
	h, err := vulpine.New(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(context.Background())
	if catalog := h.Catalog(); len(catalog.Entries) != 3 || catalog.Entries[0].ID != "fixture:run" || len(catalog.Tools) != 1 {
		t.Fatalf("catalog=%#v", catalog)
	}
	current, err = h.CreateSession(context.Background(), agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	info := current.Info()
	if info.ID == "" || info.TranscriptPath == "" {
		t.Fatalf("session=%#v", info)
	}
	for index := 0; index < 2; index++ {
		events := []agent.Event{}
		result, err := current.Run(context.Background(), agent.RunRequest{Prompt: fmt.Sprintf("consumer-history-%d", index), Options: agent.RunOptions{AllowedTools: []string{}}}, agent.ObserverFunc(func(_ context.Context, event agent.Event) { events = append(events, event) }))
		if err != nil || result.SessionID != info.ID || result.RunID == "" || result.FinalMessage != "complete" || result.CommittedMessage != "complete" || result.FinishReason != "stop" || result.Usage.InputTokens != 11 || result.Usage.OutputTokens != 3 {
			t.Fatalf("run=%#v/%v", result, err)
		}
		for i, event := range events {
			if event.Sequence != uint64(i+1) || event.RunID != result.RunID || event.SessionID != info.ID {
				t.Fatalf("event=%#v", event)
			}
		}
		if len(events) < 3 || events[0].Kind != agent.EventRunStarted || events[len(events)-1].Kind != agent.EventRunCompleted {
			t.Fatalf("boundaries=%#v", events)
		}
	}
	if err := current.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	current, err = h.OpenSession(context.Background(), info.ID, agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := current.Run(context.Background(), agent.RunRequest{Prompt: "consumer-continued", Options: agent.RunOptions{Model: "large", AllowedTools: []string{}}}, nil); err != nil {
		t.Fatal(err)
	}
	observations := provider.snapshot()
	last := observations[len(observations)-1]
	if last.endpoint != "second" || last.model != "claude-3.5-sonnet" || !slices.Equal(last.history, []string{"consumer-history-0", "consumer-history-1", "consumer-continued"}) || len(last.tools) != 0 {
		t.Fatalf("continued=%#v", last)
	}
	before := len(observations)
	_, err = current.Run(context.Background(), agent.RunRequest{Prompt: "consumer-invalid", Options: agent.RunOptions{Model: "missing"}}, nil)
	failureCode(t, err, agent.CodeInvalidArguments)
	_, err = current.InvokeScenario(context.Background(), agent.ScenarioRequest{EntryID: "missing:entry"}, nil)
	failureCode(t, err, agent.CodeUnknownEntry)
	if len(provider.snapshot()) != before {
		t.Fatal("invalid selection caused provider effects")
	}
	for _, task := range []string{"consumer-host", "consumer-host-failure", "consumer-worker"} {
		result, err := current.Run(context.Background(), agent.RunRequest{Prompt: task}, nil)
		if err != nil || result.Status != agent.StatusSucceeded || result.TurnCount != 2 {
			t.Fatalf("tool task %s: %#v/%v", task, result, err)
		}
		observations = provider.snapshot()
		last = observations[len(observations)-1]
		want := "host callback complete"
		if task == "consumer-host-failure" {
			want = "controlled host failure"
		}
		if task == "consumer-worker" {
			want = "consumer-call"
		}
		if !strings.Contains(last.toolResult, want) {
			t.Fatalf("tool evidence for %s=%s", task, last.toolResult)
		}
	}
	if len(calls) != 2 || calls[0].SessionID != info.ID || calls[0].RunID == "" || calls[0].CallID != "consumer-call" {
		t.Fatalf("callbacks=%#v", calls)
	}
	scenario, err := current.InvokeScenario(context.Background(), agent.ScenarioRequest{EntryID: "fixture:run", Arguments: json.RawMessage(`{}`)}, nil)
	if err != nil || len(scenario.Runs) != 2 || scenario.Status != agent.StatusSucceeded {
		t.Fatalf("scenario=%#v/%v", scenario, err)
	}
	for _, run := range scenario.Runs {
		if run.SessionID != info.ID || run.RunID == "" || run.TurnCount != 2 {
			t.Fatalf("nested stage=%#v", run)
		}
	}
	cancelled, err := current.Run(context.Background(), agent.RunRequest{Prompt: "consumer-cancel"}, agent.ObserverFunc(func(_ context.Context, event agent.Event) {
		if event.Kind == agent.EventRunStarted {
			current.Cancel()
		}
	}))
	failureCode(t, err, agent.CodeCancelled)
	if cancelled.RunID == "" || cancelled.Status != agent.StatusCancelled {
		t.Fatalf("cancellation=%#v", cancelled)
	}
	if err := current.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	verifyModelMatchedCompaction(t, h, provider)
	current, err = h.CreateSession(context.Background(), agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := current.Run(context.Background(), agent.RunRequest{Prompt: "consumer-worker-failure"}, nil); err != nil {
		t.Fatal(err)
	}
	_, err = current.InvokeScenario(context.Background(), agent.ScenarioRequest{EntryID: "fixture:run", Arguments: json.RawMessage(`{}`)}, nil)
	failureCode(t, err, agent.CodeEntryUnavailable)
	if catalog := h.Catalog(); catalog.Packages[0].Status != agent.PackageUnavailable || catalog.Packages[0].Failure == nil {
		t.Fatalf("worker diagnosis=%#v", catalog)
	}
	if err := current.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := h.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
}

/* TestPublicScenarioSkillContract verifies independent skill packages through public imports only. */
func TestPublicScenarioSkillContract(t *testing.T) {
	if os.Getenv("VULPINE_CONSUMER_PROJECT") == "" {
		t.Skip("executed by vulpine's separate-module fixture")
	}
	for _, kind := range []string{"inline", "fork"} {
		for _, cancelled := range []bool{false, true} {
			name := kind + map[bool]string{false: "/success", true: "/cancelled"}[cancelled]
			t.Run(name, func(t *testing.T) {
				p := &providerFixture{}
				endpoint := p.endpoint(t, "skill")
				config := agent.Config{WorkDir: os.Getenv("VULPINE_CONSUMER_PROJECT"), UserHome: os.Getenv("VULPINE_CONSUMER_HOME"), DefaultModel: "fixture", AllowedTools: []string{}, Models: []agent.ModelDefinition{{ID: "fixture", Provider: agent.ProviderOpenAI, Model: "test-model", BaseURL: endpoint.URL, Auth: agent.AuthNone}}, PermissionResponder: agent.PermissionResponderFunc(func(context.Context, agent.PermissionRequest) (agent.PermissionResponse, error) {
					return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
				})}
				h, err := vulpine.New(context.Background(), config)
				if err != nil {
					t.Fatal(err)
				}
				defer h.Close(context.Background())
				s, err := h.CreateSession(context.Background(), agent.SessionOptions{})
				if err != nil {
					t.Fatal(err)
				}
				marker := filepath.Join(config.WorkDir, "consumer-hooks")
				before, _ := os.ReadFile(marker)
				var facts []agent.Event
				result, err := s.InvokeScenario(context.Background(), agent.ScenarioRequest{EntryID: "guides:" + kind, Arguments: json.RawMessage(`["","two words","literal\"quote"]`)}, agent.ObserverFunc(func(_ context.Context, event agent.Event) {
					facts = append(facts, event)
					if cancelled && event.Kind == agent.EventRunStarted {
						s.Cancel()
					}
				}))
				if len(result.Runs) != 1 || result.Runs[0].RunID == "" || result.Runs[0].SessionID == "" {
					t.Fatalf("missing full outcome: %+v %v", result, err)
				}
				if cancelled {
					failureCode(t, err, agent.CodeCancelled)
					if result.Status != agent.StatusCancelled || result.Runs[0].Status != agent.StatusCancelled {
						t.Fatal("cancelled run became successful")
					}
				} else {
					if err != nil || result.Status != agent.StatusSucceeded {
						t.Fatalf("skill: %+v %v", result, err)
					}
					observed := 0
					for _, request := range p.snapshot() {
						if strings.Contains(request.task, `Exact [][two words][literal"quote]`) {
							observed++
							if len(request.tools) != 0 {
								t.Fatal("empty restriction enlarged")
							}
						}
					}
					if observed != 1 {
						t.Fatalf("structured task lost or repeated: %d", observed)
					}
					after, _ := os.ReadFile(marker)
					if string(after) != string(before)+"after" {
						t.Fatal("after hook duplicated or omitted")
					}
				}
				if len(result.Warnings) != 2 || !strings.Contains(result.Warnings[0].Message, "exit status 7") {
					t.Fatalf("raw hook warnings lost: %+v", result.Warnings)
				}
				if (kind == "fork") == (result.Runs[0].SessionID == s.Info().ID) {
					t.Fatal("incorrect inline/fork session ownership")
				}
				starts := 0
				for i, event := range facts {
					if event.Sequence != uint64(i+1) || event.InvocationID != result.InvocationID {
						t.Fatal("observation order changed")
					}
					if event.Kind == agent.EventRunStarted {
						starts++
					}
				}
				if starts != 1 {
					t.Fatal("model stage repeated")
				}
				if err := s.Close(context.Background()); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

/* verifyModelMatchedCompaction observes public compaction facts and actual summary transport after model selection. */
func verifyModelMatchedCompaction(t *testing.T, h agent.Host, provider *providerFixture) {
	t.Helper()
	s, err := h.CreateSession(context.Background(), agent.SessionOptions{Defaults: agent.RunOptions{Model: "large", AllowedTools: []string{}}})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())
	compactions := 0
	observer := agent.ObserverFunc(func(_ context.Context, event agent.Event) {
		if event.Kind == agent.EventContextCompacted {
			compactions++
		}
	})
	for i := 0; i < 10; i++ {
		if _, err := s.Run(context.Background(), agent.RunRequest{Prompt: fmt.Sprintf("consumer-seed-%d", i)}, observer); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Run(context.Background(), agent.RunRequest{Prompt: "consumer-large-window"}, observer); err != nil {
		t.Fatal(err)
	}
	if compactions != 0 {
		t.Fatalf("large model compacted below its window: %d", compactions)
	}
	before := len(provider.snapshot())
	if _, err := s.Run(context.Background(), agent.RunRequest{Prompt: "consumer-small-window", Options: agent.RunOptions{Model: "small"}}, observer); err != nil {
		t.Fatal(err)
	}
	if compactions == 0 {
		t.Fatal("selecting the smaller model did not update compaction behavior")
	}
	summary := false
	for _, request := range provider.snapshot()[before:] {
		if request.endpoint != "first" || request.model != "test-model" {
			t.Fatalf("model/compactor mismatch=%#v", request)
		}
		if !request.stream {
			summary = true
		}
	}
	if !summary {
		t.Fatal("compaction did not use the selected provider")
	}
}
