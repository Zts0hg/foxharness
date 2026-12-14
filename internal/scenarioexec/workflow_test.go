package scenarioexec

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
	"github.com/Zts0hg/foxharness/internal/extensionproc"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
)

/* workflowFunc is a deterministic worker collaborator with the production invocation signature. */
type workflowFunc func(context.Context, extension.Invocation) (json.RawMessage, error)

/* Invoke supplies a controlled worker workflow for policy and lifetime tests. */
func (f workflowFunc) Invoke(ctx context.Context, call extension.Invocation) (json.RawMessage, error) {
	return f(ctx, call)
}

/* workflowFixture selects a compiled object schema and a shared callback router. */
func workflowFixture(t *testing.T) (Entry, Binding, *Router) {
	t.Helper()
	entry, binding := skillFixture(t, "unused")
	entry.Info.Kind = agent.EntryWorker
	entry.Info.Name = "task"
	entry.Info.ArgumentsSchema = json.RawMessage(`{"type":"object","properties":{"mode":{"type":"string"}},"additionalProperties":false}`)
	var err error
	entry.Schema, err = packageconfig.CompileSchema(entry.Info.ArgumentsSchema)
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter()
	binding.Router = router
	return entry, binding, router
}

/* invokeWorkflow preserves object input rather than using the skill argument helper. */
func invokeWorkflow(ctx context.Context, entry Entry, binding Binding, observer agent.Observer) (agent.ScenarioResult, error) {
	return skillDispatcher(entry, binding).Invoke(ctx, agent.ScenarioRequest{EntryID: entry.Info.ID, Arguments: json.RawMessage(`{}`)}, observer)
}

/* TestWorkflowUsesSequentialFrozenStagesAndSupplementalOutput verifies scoped options, actual runs and progress order. */
func TestWorkflowUsesSequentialFrozenStagesAndSupplementalOutput(t *testing.T) {
	entry, binding, router := workflowFixture(t)
	entry.Instructions = "shared instructions"
	entry.Options = &agent.RunOptions{AllowedTools: []string{"read"}}
	var token, id string
	calls := 0
	binding.Run = func(ctx context.Context, req agent.RunRequest, observer agent.Observer) (agent.RunResult, error) {
		calls++
		if InvocationID(ctx) != id || !strings.Contains(req.Prompt, entry.Instructions) || req.Options.Model != "default" || len(req.Options.AllowedTools) != 0 || req.Options.AllowedTools == nil {
			t.Fatalf("request=%#v invocation=%s", req, InvocationID(ctx))
		}
		runID := fmt.Sprintf("run-%d", calls)
		observer.Observe(ctx, agent.Event{Kind: agent.EventRunStarted, SessionID: "parent", RunID: runID})
		observer.Observe(ctx, agent.Event{Kind: agent.EventToolResult, SessionID: "parent", RunID: runID, Content: "tool-level failure"})
		return agent.RunResult{SessionID: "parent", RunID: runID, Status: agent.StatusSucceeded, FinalMessage: runID}, nil
	}
	entry.Worker = workflowFunc(func(ctx context.Context, call extension.Invocation) (json.RawMessage, error) {
		token, id = call.Token, call.InvocationID
		if call.SessionID != "parent" || call.Entry != "task" || !reflect.DeepEqual(call.Options.AllowedTools, []string{"read"}) {
			t.Fatalf("call=%#v", call)
		}
		call.Options.AllowedTools[0] = "write"
		for n := 0; n < 2; n++ {
			if err := router.Callbacks().Progress(ctx, extension.Progress{InvocationID: call.InvocationID, Data: json.RawMessage(`{"phase":"step"}`)}); err != nil {
				return nil, err
			}
			result, err := router.Callbacks().RunStage(ctx, extension.CoreRunRequest{InvocationID: call.InvocationID, Token: call.Token, Request: agent.RunRequest{Prompt: fmt.Sprintf("stage-%d", n), Options: agent.RunOptions{AllowedTools: []string{}}}})
			if err != nil || result.RunID != fmt.Sprintf("run-%d", n+1) {
				t.Fatalf("stage=%#v/%v", result, err)
			}
		}
		return json.RawMessage(`{"ok":true}`), nil
	})
	var events []agent.Event
	result, err := invokeWorkflow(context.Background(), entry, binding, agent.ObserverFunc(func(_ context.Context, event agent.Event) { events = append(events, event) }))
	if err != nil || result.Status != agent.StatusSucceeded || len(result.Runs) != 2 || calls != 2 || string(result.Output) != `{"ok":true}` || token == "" || token == id {
		t.Fatalf("result=%#v calls=%d err=%v", result, calls, err)
	}
	want := []agent.EventKind{agent.EventInvocationStarted, agent.EventScenarioProgress, agent.EventStageStarted, agent.EventRunStarted, agent.EventToolResult, agent.EventStageCompleted, agent.EventScenarioProgress, agent.EventStageStarted, agent.EventRunStarted, agent.EventToolResult, agent.EventStageCompleted, agent.EventInvocationCompleted}
	var kinds []agent.EventKind
	for n, event := range events {
		kinds = append(kinds, event.Kind)
		if event.Sequence != uint64(n+1) || event.InvocationID != id || event.EntryID != entry.Info.ID {
			t.Fatalf("event=%#v", event)
		}
	}
	if !reflect.DeepEqual(kinds, want) {
		t.Fatalf("events=%v", kinds)
	}
	if _, err := router.Callbacks().RunStage(context.Background(), extension.CoreRunRequest{InvocationID: id, Token: token, Request: agent.RunRequest{Prompt: "expired"}}); err == nil {
		t.Fatal("expired stage accepted")
	}
	if err := router.Callbacks().Progress(context.Background(), extension.Progress{InvocationID: id, Data: json.RawMessage(`{}`)}); err == nil {
		t.Fatal("expired progress accepted")
	}
}

/* TestWorkflowRejectsEnlargementBeforeCoreAdmission exercises all frozen option dimensions. */
func TestWorkflowRejectsEnlargementBeforeCoreAdmission(t *testing.T) {
	largeTurns, zeroTurns := 21, 0
	largeTimeout, zeroTimeout := 2*time.Minute, time.Duration(0)
	for _, tc := range []struct {
		name    string
		options agent.RunOptions
	}{
		{"model", agent.RunOptions{Model: "other"}}, {"effort", agent.RunOptions{Effort: "high"}},
		{"tools", agent.RunOptions{AllowedTools: []string{"unregistered"}}}, {"turns", agent.RunOptions{MaxTurns: &largeTurns}},
		{"zero-turns", agent.RunOptions{MaxTurns: &zeroTurns}}, {"timeout", agent.RunOptions{Timeout: &largeTimeout}},
		{"zero-timeout", agent.RunOptions{Timeout: &zeroTimeout}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry, binding, router := workflowFixture(t)
			binding.Run = func(context.Context, agent.RunRequest, agent.Observer) (agent.RunResult, error) {
				t.Fatal("enlarged stage entered core")
				return agent.RunResult{}, nil
			}
			entry.Worker = workflowFunc(func(ctx context.Context, call extension.Invocation) (json.RawMessage, error) {
				_, err := router.Callbacks().RunStage(ctx, extension.CoreRunRequest{InvocationID: call.InvocationID, Token: call.Token, Request: agent.RunRequest{Prompt: "denied", Options: tc.options}})
				if err == nil {
					t.Fatal("enlargement accepted")
				}
				return json.RawMessage(`{"ok":true}`), nil
			})
			result, err := invokeWorkflow(context.Background(), entry, binding, nil)
			if err == nil || result.Status != agent.StatusFailed || len(result.Runs) != 0 {
				t.Fatalf("caught denial=%#v/%v", result, err)
			}
		})
	}
}

/* TestWorkflowRejectsConcurrentReentrantAndUnknownStages verifies one actual admission per active binding. */
func TestWorkflowRejectsConcurrentReentrantAndUnknownStages(t *testing.T) {
	entry, binding, router := workflowFixture(t)
	started, release := make(chan struct{}), make(chan struct{})
	var saved extension.Invocation
	var mu sync.Mutex
	calls := 0
	binding.Run = func(ctx context.Context, _ agent.RunRequest, observer agent.Observer) (agent.RunResult, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		observer.Observe(ctx, agent.Event{Kind: agent.EventRunStarted, RunID: "one"})
		close(started)
		<-release
		return agent.RunResult{RunID: "one", Status: agent.StatusSucceeded}, nil
	}
	entry.Worker = workflowFunc(func(ctx context.Context, call extension.Invocation) (json.RawMessage, error) {
		saved = call
		done := make(chan error, 1)
		go func() {
			_, err := router.Callbacks().RunStage(ctx, extension.CoreRunRequest{InvocationID: call.InvocationID, Token: call.Token, Request: agent.RunRequest{Prompt: "first"}})
			done <- err
		}()
		<-started
		for _, request := range []extension.CoreRunRequest{{InvocationID: call.InvocationID, Token: call.Token}, {InvocationID: "unknown", Token: call.Token}, {InvocationID: call.InvocationID, Token: "unknown"}} {
			request.Request.Prompt = "must not run"
			if _, err := router.Callbacks().RunStage(ctx, request); err == nil {
				t.Error("invalid parallel capability accepted")
			}
		}
		close(release)
		return json.RawMessage(`{}`), <-done
	})
	observer := agent.ObserverFunc(func(ctx context.Context, event agent.Event) {
		if event.Kind == agent.EventRunStarted {
			if _, err := router.Callbacks().RunStage(ctx, extension.CoreRunRequest{InvocationID: saved.InvocationID, Token: saved.Token, Request: agent.RunRequest{Prompt: "reentrant"}}); err == nil {
				t.Error("reentrant stage accepted")
			}
		}
	})
	_, _ = invokeWorkflow(context.Background(), entry, binding, observer)
	mu.Lock()
	defer mu.Unlock()
	if calls != 1 {
		t.Fatalf("calls=%d", calls)
	}
}

/* TestWorkflowRejectsCoreReentryFromProgressObserver avoids recursive stage admission during synchronous observation. */
func TestWorkflowRejectsCoreReentryFromProgressObserver(t *testing.T) {
	entry, binding, router := workflowFixture(t)
	var saved extension.Invocation
	binding.Run = func(context.Context, agent.RunRequest, agent.Observer) (agent.RunResult, error) {
		t.Error("progress observer admitted a stage")
		return agent.RunResult{}, nil
	}
	entry.Worker = workflowFunc(func(ctx context.Context, call extension.Invocation) (json.RawMessage, error) {
		saved = call
		return json.RawMessage(`{}`), router.Callbacks().Progress(ctx, extension.Progress{InvocationID: call.InvocationID, Data: json.RawMessage(`{}`)})
	})
	observed := false
	_, err := invokeWorkflow(context.Background(), entry, binding, agent.ObserverFunc(func(ctx context.Context, event agent.Event) {
		if event.Kind != agent.EventScenarioProgress {
			return
		}
		observed = true
		_, err := router.Callbacks().RunStage(ctx, extension.CoreRunRequest{InvocationID: saved.InvocationID, Token: saved.Token, Request: agent.RunRequest{Prompt: "reentrant"}})
		var failure *agent.Failure
		if !errors.As(err, &failure) || failure.Code != agent.CodeSessionBusy {
			t.Errorf("reentrant stage = %v", err)
		}
	}))
	if err != nil || !observed {
		t.Fatalf("observation=%v err=%v", observed, err)
	}
}

/* TestWorkflowCannotHideStageFailures preserves all canonical results even when worker output claims success. */
func TestWorkflowCannotHideStageFailures(t *testing.T) {
	for _, mode := range []string{"failed", "cancelled", "transport", "outer-error"} {
		t.Run(mode, func(t *testing.T) {
			entry, binding, router := workflowFixture(t)
			calls := 0
			binding.Run = func(_ context.Context, _ agent.RunRequest, _ agent.Observer) (agent.RunResult, error) {
				calls++
				r := agent.RunResult{SessionID: "parent", RunID: fmt.Sprintf("r%d", calls), Status: agent.StatusSucceeded, FinalMessage: "partial", Usage: agent.Usage{OutputTokens: 4}, Artifacts: []agent.Artifact{{Path: "known"}}}
				if calls == 2 {
					switch mode {
					case "failed":
						r.Status = agent.StatusFailed
						r.Partial = true
						return r, errors.New("model failed")
					case "cancelled":
						r.Status = agent.StatusCancelled
						r.Partial = true
						return r, context.Canceled
					case "outer-error":
						return r, errors.New("finish cleanup failed")
					}
				}
				return r, nil
			}
			entry.Worker = workflowFunc(func(ctx context.Context, call extension.Invocation) (json.RawMessage, error) {
				for n := 0; n < 2; n++ {
					_, _ = router.Callbacks().RunStage(ctx, extension.CoreRunRequest{InvocationID: call.InvocationID, Token: call.Token, Request: agent.RunRequest{Prompt: "stage"}})
				}
				if mode == "transport" {
					return json.RawMessage(`{"partial":true}`), errors.New("transport closed")
				}
				return json.RawMessage(`{"success":true}`), nil
			})
			result, err := invokeWorkflow(context.Background(), entry, binding, nil)
			if err == nil || result.Status == agent.StatusSucceeded || len(result.Runs) != 2 || result.Runs[1].Usage.OutputTokens != 4 || result.Runs[1].Artifacts[0].Path != "known" || len(result.Output) == 0 {
				t.Fatalf("result=%#v/%v", result, err)
			}
			if mode == "cancelled" && result.Status != agent.StatusCancelled {
				t.Fatalf("cancelled=%#v", result)
			}
			if mode == "outer-error" && result.Runs[1].Status != agent.StatusSucceeded {
				t.Fatal("outer failure rewrote canonical success")
			}
		})
	}
}

/* TestWorkflowCancellationAndEarlyReturnWaitForOwnedStage checks lifetime revocation and partial completion. */
func TestWorkflowCancellationAndEarlyReturnWaitForOwnedStage(t *testing.T) {
	for _, early := range []bool{false, true} {
		t.Run(fmt.Sprint(early), func(t *testing.T) {
			entry, binding, router := workflowFixture(t)
			started, finished := make(chan struct{}), make(chan struct{})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var saved extension.Invocation
			binding.Run = func(ctx context.Context, _ agent.RunRequest, _ agent.Observer) (agent.RunResult, error) {
				close(started)
				<-ctx.Done()
				close(finished)
				return agent.RunResult{RunID: "cancelled-run", Status: agent.StatusCancelled, Partial: true, FinalMessage: "partial"}, ctx.Err()
			}
			entry.Worker = workflowFunc(func(workerCtx context.Context, call extension.Invocation) (json.RawMessage, error) {
				saved = call
				done := make(chan struct{})
				go func() {
					defer close(done)
					_, _ = router.Callbacks().RunStage(workerCtx, extension.CoreRunRequest{InvocationID: call.InvocationID, Token: call.Token, Request: agent.RunRequest{Prompt: "wait"}})
				}()
				<-started
				if early {
					return json.RawMessage(`{"early":true}`), nil
				}
				cancel()
				<-done
				if _, err := router.Callbacks().RunStage(context.Background(), extension.CoreRunRequest{InvocationID: call.InvocationID, Token: call.Token, Request: agent.RunRequest{Prompt: "after cancel"}}); err == nil {
					t.Error("cancelled invocation accepted next stage")
				}
				return nil, workerCtx.Err()
			})
			result, err := invokeWorkflow(ctx, entry, binding, nil)
			if err == nil || result.Status != agent.StatusCancelled || len(result.Runs) != 1 || result.Runs[0].FinalMessage != "partial" {
				t.Fatalf("result=%#v/%v", result, err)
			}
			select {
			case <-finished:
			default:
				t.Fatal("invocation returned before owned stage finished")
			}
			if _, err := router.Callbacks().RunStage(context.Background(), extension.CoreRunRequest{InvocationID: saved.InvocationID, Token: saved.Token, Request: agent.RunRequest{Prompt: "expired"}}); err == nil {
				t.Fatal("expired capability accepted")
			}
		})
	}
}

/* TestWorkflowRejectsInvalidArgumentsBeforeWorkerEffects checks the compiled object contract. */
func TestWorkflowRejectsInvalidArgumentsBeforeWorkerEffects(t *testing.T) {
	for _, raw := range []string{`[]`, `null`, `{"mode":4}`, `{"unknown":true}`, `{} {}`, strings.Repeat(" ", extension.MaxValueBytes) + "{}", "\u00a0{}"} {
		entry, binding, _ := workflowFixture(t)
		entry.Worker = workflowFunc(func(context.Context, extension.Invocation) (json.RawMessage, error) {
			t.Fatal("invalid arguments entered worker")
			return nil, nil
		})
		result, err := skillDispatcher(entry, binding).Invoke(context.Background(), agent.ScenarioRequest{EntryID: entry.Info.ID, Arguments: json.RawMessage(raw)}, nil)
		if err == nil || result.Failure.Code != agent.CodeInvalidArguments || len(result.Runs) != 0 {
			t.Fatalf("arguments=%s result=%#v/%v", raw, result, err)
		}
	}
}

/* TestWorkflowRejectsDuplicateKeys prevents forwarding values lost during object schema validation. */
func TestWorkflowRejectsDuplicateKeys(t *testing.T) {
	entry, binding, _ := workflowFixture(t)
	var err error
	entry.Schema, err = packageconfig.CompileSchema([]byte(`{"type":"object","properties":{"options":{"type":"object","properties":{"count":{"minimum":1}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	entry.Worker = workflowFunc(func(context.Context, extension.Invocation) (json.RawMessage, error) {
		t.Error("ambiguous arguments reached worker")
		return nil, nil
	})
	for _, raw := range []string{
		`{"options":{"count":-1},"options":{}}`,
		`{"options":{"count":-1,"\u0063ount":2}}`,
	} {
		request := agent.ScenarioRequest{EntryID: entry.Info.ID, Arguments: json.RawMessage(raw)}
		result, err := skillDispatcher(entry, binding).Invoke(t.Context(), request, nil)
		if err == nil || result.Failure == nil || result.Failure.Code != agent.CodeInvalidArguments || result.Failure.Phase != "arguments" {
			t.Errorf("arguments=%s result=%+v err=%v", raw, result, err)
		}
	}
}

/* TestWorkflowUsesIndependentWorkerAndNestedTool exercises two real stdio stages with a same-worker tool response. */
func TestWorkflowUsesIndependentWorkerAndNestedTool(t *testing.T) {
	directory := t.TempDir()
	binary := filepath.Join(directory, "worker")
	build := exec.Command("go", "build", "-o", binary, "../testsupport/scenariofixture/worker")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	schema := json.RawMessage(`{"type":"object"}`)
	digest, err := extension.SchemaDigest(schema)
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	worker, err := extensionproc.Start(ctx, extensionproc.Config{Root: root, Command: []string{"./worker", "--two-stage"}, Initialization: extension.Initialization{WireVersion: extension.WireVersion, HostAPI: agent.APIVersion, Package: "fixture", Generation: "test", Expected: extension.Descriptor{Package: "fixture", Entries: []extension.Identity{{Name: "run", SchemaDigest: digest}}, Tools: []extension.Identity{{Name: "echo", SchemaDigest: digest}}}}}, router.Callbacks())
	if err != nil {
		t.Fatal(err)
	}
	defer worker.Close()
	entry, binding, _ := workflowFixture(t)
	entry.Info.Name = "run"
	entry.Worker = worker
	binding.Router = router
	calls := 0
	binding.Run = func(ctx context.Context, _ agent.RunRequest, _ agent.Observer) (agent.RunResult, error) {
		calls++
		runID := fmt.Sprintf("real-%d", calls)
		tool, err := worker.Execute(ctx, extension.Execution{ExecutionID: runID, Tool: "echo", Call: agent.ToolCall{SessionID: "parent", RunID: runID, InvocationID: InvocationID(ctx), CallID: runID, Arguments: json.RawMessage(`{"nested":true}`)}})
		if err != nil || tool.Text != runID || string(tool.Structured) != `{"nested":true}` {
			t.Fatalf("nested tool=%#v/%v", tool, err)
		}
		return agent.RunResult{SessionID: "parent", RunID: runID, Status: agent.StatusSucceeded, FinalMessage: tool.Text}, nil
	}
	result, err := invokeWorkflow(ctx, entry, binding, nil)
	if err != nil || calls != 2 || len(result.Runs) != 2 || result.Status != agent.StatusSucceeded || string(result.Output) != `["real-1","real-2"]` {
		t.Fatalf("real workflow=%#v calls=%d err=%v", result, calls, err)
	}
}
