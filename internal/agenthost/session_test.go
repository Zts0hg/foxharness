package agenthost

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/engine"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/schema"
)

/* requireFailure checks the public stable code while retaining the underlying cause. */
func requireFailure(t *testing.T, err error, code agent.ErrorCode) *agent.Failure {
	t.Helper()
	var failure *agent.Failure
	if !errors.As(err, &failure) || failure.Code != code {
		t.Fatalf("failure=%v, want %s", err, code)
	}
	return failure
}

/* TestPublicSessionCreatesRunsAgainAndOpensHistory exercises only the public host/session interfaces. */
func TestPublicSessionCreatesRunsAgainAndOpensHistory(t *testing.T) {
	requests := make(chan modelObservation, 20)
	config := embeddedConfig(t, modelEndpoint(t, "public", requests).URL)
	concrete, err := newHost(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	var host agent.Host = concrete
	defer host.Close(context.Background())
	s, err := host.CreateSession(context.Background(), agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	info := s.Info()
	if info.ID == "" || info.Directory == "" || info.TranscriptPath == "" || info.WorkDir != config.WorkDir {
		t.Fatalf("info=%#v", info)
	}
	seen := map[string]bool{}
	for index := 0; index < 2; index++ {
		events := []agent.Event{}
		result, err := s.Run(context.Background(), agent.RunRequest{Prompt: fmt.Sprintf("public-%d", index)}, agent.ObserverFunc(func(ctx context.Context, event agent.Event) {
			events = append(events, event)
			event.Content = "mutated observer copy"
		}))
		if err != nil || result.Status != agent.StatusSucceeded || result.SessionID != info.ID || result.RunID == "" || seen[result.RunID] || result.FinalMessage != "complete" || result.CommittedMessage != "complete" || result.TurnCount != 1 || result.Usage.InputTokens != 11 || result.Usage.OutputTokens != 3 || result.FinishReason != "stop" {
			t.Fatalf("result=%#v/%v", result, err)
		}
		seen[result.RunID] = true
		if len(events) < 3 || events[0].Kind != agent.EventRunStarted || events[len(events)-1].Kind != agent.EventRunCompleted {
			t.Fatalf("events=%#v", events)
		}
		for n, event := range events {
			if event.Sequence != uint64(n+1) || event.SessionID != info.ID || event.RunID != result.RunID {
				t.Fatalf("event=%#v", event)
			}
		}
		request := <-requests
		if request.prompt != fmt.Sprintf("public-%d", index) || len(request.history) != index+1 {
			t.Fatalf("history=%#v", request)
		}
	}
	if err := s.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	opened, err := host.OpenSession(context.Background(), info.ID, agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close(context.Background())
	result, err := opened.Run(context.Background(), agent.RunRequest{Prompt: "continued"}, nil)
	if err != nil || result.SessionID != info.ID {
		t.Fatalf("continued=%#v/%v", result, err)
	}
	if request := <-requests; len(request.history) != 3 || request.history[0] != "public-0" || request.history[2] != "continued" {
		t.Fatalf("opened history=%#v", request)
	}
}

/* TestPublicSessionRejectsConcurrentAndObserverReentryAndCancelsNonblockingly uses synchronous barriers rather than timing assumptions. */
func TestPublicSessionRejectsConcurrentAndObserverReentryAndCancelsNonblockingly(t *testing.T) {
	requests := make(chan modelObservation, 20)
	host, err := newHost(context.Background(), embeddedConfig(t, modelEndpoint(t, "busy", requests).URL))
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close(context.Background())
	s, err := host.CreateSession(context.Background(), agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	type outcome struct {
		result agent.RunResult
		err    error
	}
	done := make(chan outcome, 1)
	go func() {
		result, err := s.Run(context.Background(), agent.RunRequest{Prompt: "blocked"}, agent.ObserverFunc(func(ctx context.Context, event agent.Event) {
			if event.Kind == agent.EventRunStarted {
				once.Do(func() {
					_, err := s.Run(ctx, agent.RunRequest{Prompt: "recursive"}, nil)
					if failure, ok := err.(*agent.Failure); !ok || failure.Code != agent.CodeSessionBusy {
						t.Errorf("recursive run=%v", err)
					}
					_, err = s.InvokeScenario(ctx, agent.ScenarioRequest{EntryID: "missing"}, nil)
					if failure, ok := err.(*agent.Failure); !ok || failure.Code != agent.CodeSessionBusy {
						t.Errorf("recursive scenario=%v", err)
					}
					close(entered)
					<-release
				})
			}
		}))
		done <- outcome{result, err}
	}()
	<-entered
	_, err = s.Run(context.Background(), agent.RunRequest{Prompt: "concurrent"}, nil)
	requireFailure(t, err, agent.CodeSessionBusy)
	s.Cancel()
	close(release)
	finished := <-done
	requireFailure(t, finished.err, agent.CodeCancelled)
	if finished.result.RunID == "" || finished.result.SessionID != s.Info().ID || finished.result.Status != agent.StatusCancelled {
		t.Fatalf("cancelled=%#v", finished.result)
	}
	if _, err := s.Run(context.Background(), agent.RunRequest{Prompt: "after cancellation"}, nil); err != nil {
		t.Fatal(err)
	}
}

/* TestPublicResultMappingRetainsCompleteCanonicalEvidence covers error results without legacy presentation filtering. */
func TestPublicResultMappingRetainsCompleteCanonicalEvidence(t *testing.T) {
	cause := errors.New("model failed after partial work")
	internal := vulpineruntime.RunResult{SessionID: "session", RunID: "run", Outcome: engine.RunOutcome{FinalMessage: "partial answer", FinishReason: "provider_error", TurnCount: 2, Usage: schema.Usage{InputTokens: 17, OutputTokens: 5, CacheCreationTokens: 3, CacheReadTokens: 7}, ErrorKind: "provider", Err: cause}, CommittedMessage: "committed text", ArtifactPaths: []string{"/artifact"}, Warnings: []vulpineruntime.RunWarning{{Sink: "transcript", Operation: "write", Error: "observational failure"}}}
	result, err := mapRunResult(internal, cause)
	failure := requireFailure(t, err, agent.CodeExecutionFailed)
	if result.RunID != "run" || result.SessionID != "session" || result.FinalMessage != "partial answer" || result.CommittedMessage != "committed text" || result.Partial || result.FinishReason != "provider_error" || result.Usage.CacheReadTokens != 7 || result.Usage.CacheCreationTokens != 3 || result.Artifacts[0].Path != "/artifact" || result.Warnings[0].Source != "transcript" || failure.RunID != "run" || !errors.Is(err, cause) {
		t.Fatalf("evidence=%#v/%v", result, err)
	}
	result.Artifacts[0].Path = "changed"
	result.Warnings[0].Message = "changed"
	if internal.ArtifactPaths[0] != "/artifact" || internal.Warnings[0].Error != "observational failure" {
		t.Fatal("public result mutated core evidence")
	}
	result, err = mapRunResult(vulpineruntime.RunResult{}, context.Canceled)
	requireFailure(t, err, agent.CodeCancelled)
	if result.RunID != "" || result.Status != agent.StatusCancelled {
		t.Fatalf("invented run=%#v", result)
	}
}
