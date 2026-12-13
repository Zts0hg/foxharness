package extensionproc

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/scenarioexec"
)

/* cancelledStageWorker models a core.cancel received before the registered callback runs. */
type cancelledStageWorker struct{ *Worker }

/* Invoke catches the cancelled stage error and supplies successful supplemental output. */
func (w cancelledStageWorker) Invoke(ctx context.Context, call extension.Invocation) (json.RawMessage, error) {
	binding, err := w.bindInvocation(ctx, call)
	if err != nil {
		return nil, err
	}
	defer w.releaseInvocation(binding)
	stage, cancel := context.WithCancel(ctx)
	cancel()
	_, err = w.runStage(stage, extension.CoreRunRequest{InvocationID: call.InvocationID, Token: call.Token, Request: agent.RunRequest{Prompt: "stage"}})
	if !errors.Is(err, context.Canceled) || ctx.Err() != nil {
		return nil, errors.New("expected cancellation of only the admitted stage")
	}
	return json.RawMessage(`{"caught":true}`), nil
}

/* TestAdmittedStageCancellationReachesDispatcher preserves cancellation without starting a core run. */
func TestAdmittedStageCancellationReachesDispatcher(t *testing.T) {
	router := scenarioexec.NewRouter()
	worker := cancelledStageWorker{&Worker{callbacks: router.Callbacks(), invocations: map[string]*invocationBinding{}}}
	schema, err := packageconfig.CompileSchema(json.RawMessage(`{"type":"object"}`))
	if err != nil {
		t.Fatal(err)
	}
	dispatcher := scenarioexec.New(func(id string) (scenarioexec.Entry, error) {
		return scenarioexec.Entry{Info: agent.EntryInfo{ID: id, Kind: agent.EntryWorker, Name: "task"}, Worker: worker, Schema: schema}, nil
	}, scenarioexec.Binding{
		Router: router, SessionID: "session",
		ValidateOptions: func(context.Context, agent.RunOptions) error { return nil },
		Run: func(context.Context, agent.RunRequest, agent.Observer) (agent.RunResult, error) {
			t.Fatal("cancelled stage started a core run")
			return agent.RunResult{}, nil
		},
	})
	result, err := dispatcher.Invoke(t.Context(), agent.ScenarioRequest{EntryID: "sample:task", Arguments: json.RawMessage(`{}`)}, nil)
	if !errors.Is(err, context.Canceled) || result.Status != agent.StatusCancelled || len(result.Runs) != 0 || string(result.Output) != `{"caught":true}` {
		t.Fatalf("admitted stage cancellation lost: %+v / %v", result, err)
	}
}

/* TestLateProgressAfterCancelKeepsOtherInvocationAlive delivers two queued frames across cancellation. */
func TestLateProgressAfterCancelKeepsOtherInvocationAlive(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	first, stop := context.WithCancel(ctx)
	defer stop()
	seen := make(chan string, 3)
	w := &Worker{invocations: map[string]*invocationBinding{
		"one": {ctx: first, id: "first"},
		"two": {ctx: ctx, id: "second"},
	}}
	w.callbacks.Progress = func(_ context.Context, p extension.Progress) error {
		if p.InvocationID == "first" {
			stop()
		}
		seen <- p.InvocationID
		return nil
	}
	left, right := net.Pipe()
	defer right.Close()
	client := extension.NewClient(ctx, left, left, extension.HostCallbacks{Progress: w.progress})
	defer client.Close()
	payload := func(id string) string {
		return `{"jsonrpc":"2.0","method":"scenario.progress","params":{"invocationID":"` + id + `","data":{}}}` + "\n"
	}
	if _, err := right.Write([]byte(payload("first") + payload("first") + payload("second"))); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"first", "second"} {
		select {
		case got := <-seen:
			if got != want {
				t.Fatalf("got progress for %q, want %q", got, want)
			}
		case <-client.Done():
			t.Fatalf("worker connection closed: %v", client.Err())
		}
	}
	if err := client.Err(); err != nil {
		t.Fatalf("late progress closed the shared peer: %v", err)
	}
}

/* TestNestedStageCallsSameWorkerTool covers T014-S01 without a second agent loop. */
func TestNestedStageCallsSameWorkerTool(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var worker *Worker
	callbacks := extension.HostCallbacks{RunStage: func(ctx context.Context, request extension.CoreRunRequest) (agent.RunResult, error) {
		tool, err := worker.Execute(ctx, extension.Execution{ExecutionID: "nested", Tool: "echo", Call: agent.ToolCall{SessionID: "s", RunID: "r", CallID: "nested", InvocationID: request.InvocationID, Arguments: json.RawMessage(`{}`)}})
		if err != nil {
			return agent.RunResult{}, err
		}
		return agent.RunResult{RunID: tool.Text, Status: agent.StatusSucceeded}, nil
	}}
	var err error
	worker, err = Start(ctx, workerConfig(t, "serve"), callbacks)
	if err != nil {
		t.Fatal(err)
	}
	defer worker.Close()
	output, err := worker.Invoke(ctx, extension.Invocation{InvocationID: "inv", SessionID: "s", Entry: "run", Token: "token", Arguments: json.RawMessage(`{}`)})
	if err != nil || string(output) != `"nested"` {
		t.Fatalf("nested dispatch=%s %v", output, err)
	}
}

/* TestStageCapabilitiesRejectUnknownConcurrentAndExpired covers T014-S04 authority. */
func TestStageCapabilitiesRejectUnknownConcurrentAndExpired(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	entered, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	w, err := Start(ctx, workerConfig(t, "serve"), extension.HostCallbacks{RunStage: func(ctx context.Context, _ extension.CoreRunRequest) (agent.RunResult, error) {
		if calls.Add(1) == 1 {
			close(entered)
		}
		select {
		case <-release:
			return agent.RunResult{RunID: "stage", Status: agent.StatusSucceeded}, nil
		case <-ctx.Done():
			return agent.RunResult{}, ctx.Err()
		}
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	request := extension.CoreRunRequest{InvocationID: "inv", Token: "token", Request: agent.RunRequest{Prompt: "stage"}}
	if _, err := w.runStage(ctx, request); err == nil {
		t.Fatal("unknown capability accepted")
	}
	done := make(chan error, 1)
	go func() {
		_, err := w.Invoke(ctx, extension.Invocation{InvocationID: "inv", SessionID: "s", Entry: "run", Token: "token", Arguments: json.RawMessage(`{}`)})
		done <- err
	}()
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal("stage did not start")
	}
	if _, err := w.runStage(ctx, request); err == nil {
		t.Fatal("concurrent parent stage accepted")
	}
	if calls.Load() != 1 {
		t.Fatal("rejected stage reached core")
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if _, err := w.runStage(ctx, request); err == nil {
		t.Fatal("expired capability accepted")
	}
}

/* TestInvocationCancellationReachesHostStage covers T014-S03 lifetime propagation. */
func TestInvocationCancellationReachesHostStage(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	entered, ended := make(chan struct{}), make(chan struct{})
	w, err := Start(ctx, workerConfig(t, "serve"), extension.HostCallbacks{RunStage: func(ctx context.Context, _ extension.CoreRunRequest) (agent.RunResult, error) {
		close(entered)
		<-ctx.Done()
		close(ended)
		return agent.RunResult{RunID: "cancelled", Status: agent.StatusCancelled}, ctx.Err()
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	operation, stop := context.WithCancel(ctx)
	defer stop()
	done := make(chan error, 1)
	go func() {
		_, err := w.Invoke(operation, extension.Invocation{InvocationID: "inv", SessionID: "s", Entry: "run", Token: "token", Arguments: json.RawMessage(`{}`)})
		done <- err
	}()
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal("stage did not start")
	}
	stop()
	select {
	case <-ended:
	case <-time.After(time.Second):
		t.Fatal("host stage outlived cancelled invocation")
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation lost: %v", err)
	}
}
