package agenthost

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Zts0hg/vulpine/agent"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/runtimejournal"
)

/* modelObservation retains each immutable HTTP request by direct user input. */
type modelObservation struct {
	endpoint string
	model    string
	prompt   string
	system   string
	history  []string
}

/* modelEndpoint serves deterministic streaming responses without credentials or external networking. */
func modelEndpoint(t *testing.T, name string, observations chan<- modelObservation) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Stream   bool   `json:"stream"`
			Model    string `json:"model"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			http.Error(w, "invalid request", 400)
			return
		}
		prompt := ""
		system := ""
		history := []string{}
		for _, message := range body.Messages {
			if message.Role == "system" {
				system += message.Content
			}
			if message.Role == "user" {
				prompt = message.Content
				history = append(history, message.Content)
			}
		}
		observations <- modelObservation{endpoint: name, model: body.Model, prompt: prompt, system: system, history: history}
		if !body.Stream {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"id":"fixture","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"complete"},"finish_reason":"stop"}],"usage":{"prompt_tokens":11,"completion_tokens":3,"total_tokens":14}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"id\":\"fixture\",\"object\":\"chat.completion.chunk\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"complete\"},\"finish_reason\":null}]}\n\n")
		fmt.Fprint(w, "data: {\"id\":\"fixture\",\"object\":\"chat.completion.chunk\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":11,\"completion_tokens\":3,\"total_tokens\":14}}\n\ndata: [DONE]\n\n")
	}))
	t.Cleanup(server.Close)
	return server
}

/* embeddedConfig uses only test-owned storage and explicitly configured compatible endpoints. */
func embeddedConfig(t *testing.T, endpoint string) agent.Config {
	t.Helper()
	return agent.Config{WorkDir: t.TempDir(), UserHome: t.TempDir(), DefaultModel: "first", AllowedTools: []string{}, Models: []agent.ModelDefinition{{ID: "first", Provider: agent.ProviderOpenAI, Model: "test-model", BaseURL: endpoint, Auth: agent.AuthNone}}}
}

/* TestCompositionMatchesConfiguredProviderAndCompactor checks actual endpoint selection and per-run context windows. */
func TestCompositionMatchesConfiguredProviderAndCompactor(t *testing.T) {
	requests := make(chan modelObservation, 20)
	first, second := modelEndpoint(t, "one", requests), modelEndpoint(t, "two", requests)
	config := embeddedConfig(t, first.URL)
	config.Models = append(config.Models,
		agent.ModelDefinition{ID: "second", Provider: agent.ProviderOpenAI, Model: "claude-3.5-sonnet", BaseURL: second.URL, Auth: agent.AuthNone},
		agent.ModelDefinition{ID: "same-remote", Provider: agent.ProviderOpenAI, Model: "test-model", BaseURL: second.URL, Auth: agent.AuthNone})
	c, err := newComposition(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer c.close(context.Background())
	s, err := c.harness.CreateSession(context.Background(), vulpineruntime.Embedded, vulpineruntime.SessionOptions{WorkDir: config.WorkDir})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())
	journals := map[*runtimejournal.Journal]bool{}
	for _, tc := range []struct {
		id, endpoint, remote string
		window               int
	}{{"first", "one", "test-model", 128000}, {"second", "two", "claude-3.5-sonnet", 200000}, {"same-remote", "two", "test-model", 128000}} {
		var journal *runtimejournal.Journal
		window := 0
		observer := vulpineruntime.RunObserverFunc(func(ctx context.Context, fact vulpineruntime.RuntimeFact) {
			if resources := runResourcesFrom(ctx); resources != nil && resources.compactor != nil {
				window = resources.compactor.ContextWindow()
				journal = resources.journal
			}
		})
		result, err := c.run(context.Background(), s, agent.RunRequest{Prompt: tc.id, Options: agent.RunOptions{Model: tc.id}}, observer)
		if err != nil || result.RunID == "" || result.Outcome.FinalMessage != "complete" {
			t.Fatalf("run=%#v/%v", result, err)
		}
		request := <-requests
		if request.endpoint != tc.endpoint || request.model != tc.remote || request.prompt != tc.id {
			t.Fatalf("foreground request=%#v", request)
		}
		if strings.Contains(request.system, "Use bash to") || strings.Contains(request.system, "by editing the session file") {
			t.Fatal("deny-all context advertises unavailable effects")
		}
		if window != tc.window || journal == nil || journals[journal] {
			t.Fatalf("window=%d journal=%p reused=%v", window, journal, journals[journal])
		}
		journals[journal] = true
	}
}

/* TestCompositionKeepsConcurrentSessionsAndSuccessiveJournalsIndependent asserts reusable services and unique run-owned sinks. */
func TestCompositionKeepsConcurrentSessionsAndSuccessiveJournalsIndependent(t *testing.T) {
	requests := make(chan modelObservation, 20)
	config := embeddedConfig(t, modelEndpoint(t, "shared", requests).URL)
	c, err := newComposition(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer c.close(context.Background())
	var wg sync.WaitGroup
	var mu sync.Mutex
	seen := map[*runtimejournal.Journal]string{}
	for index := 0; index < 3; index++ {
		s, err := c.harness.CreateSession(context.Background(), vulpineruntime.Embedded, vulpineruntime.SessionOptions{WorkDir: config.WorkDir})
		if err != nil {
			t.Fatal(err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer s.Close(context.Background())
			for turn := 0; turn < 2; turn++ {
				var observed *runtimejournal.Journal
				observer := vulpineruntime.RunObserverFunc(func(ctx context.Context, fact vulpineruntime.RuntimeFact) {
					if resources := runResourcesFrom(ctx); resources != nil && resources.journal != nil {
						observed = resources.journal
					}
				})
				result, err := c.run(context.Background(), s, agent.RunRequest{Prompt: fmt.Sprintf("%s-%d", s.Snapshot().ID, turn)}, observer)
				if err != nil || result.SessionID != s.Snapshot().ID || result.RunID == "" || observed == nil {
					t.Errorf("run=%#v journal=%p/%v", result, observed, err)
					return
				}
				mu.Lock()
				previous := seen[observed]
				seen[observed] = string(result.RunID)
				mu.Unlock()
				if previous != "" {
					t.Errorf("journal shared across %s and %s", previous, result.RunID)
				}
			}
		}()
	}
	wg.Wait()
	if len(seen) != 6 {
		t.Fatalf("journals=%d", len(seen))
	}
}
