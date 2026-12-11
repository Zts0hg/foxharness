package extensionproc

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
)

/* TestToolMarkerWaitsForContent separates file creation from publication of the process correlation. */
func TestToolMarkerWaitsForContent(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "marker")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	done := make(chan string, 1)
	go func() { done <- waitForToolMarker(t, ctx, path) }()
	select {
	case got := <-done:
		t.Fatalf("read marker before content publication: %q", got)
	case <-time.After(25 * time.Millisecond):
	}
	if _, err := file.WriteString("session/run"); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-done:
		if got != "session/run" {
			t.Fatalf("published marker = %q", got)
		}
	case <-ctx.Done():
		t.Fatal("published content was not observed")
	}
}

/* waitForToolMarker waits for an actual process handler, not a scheduling guess. */
func waitForToolMarker(t *testing.T, ctx context.Context, path string) string {
	t.Helper()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			t.Fatal("tool did not start")
			return ""
		case <-ticker.C:
			if raw, err := os.ReadFile(path); err == nil && len(raw) != 0 {
				return string(raw)
			}
		}
	}
}

/* TestOrdinaryAndChildToolCancellation covers T014-S02/S03 without workflow tokens. */
func TestOrdinaryAndChildToolCancellation(t *testing.T) {
	for _, session := range []string{"ordinary", "child"} {
		t.Run(session, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			w, err := Start(ctx, workerConfig(t, "serve"), extension.HostCallbacks{})
			if err != nil {
				t.Fatal(err)
			}
			defer w.Close()
			marker := filepath.Join(t.TempDir(), "started")
			args, _ := json.Marshal(map[string]string{"marker": marker})
			operation, stop := context.WithCancel(ctx)
			defer stop()
			done := make(chan error, 1)
			request := extension.Execution{ExecutionID: "execution", Tool: "echo", Call: agent.ToolCall{SessionID: session, RunID: "run", CallID: "wait", Arguments: args}}
			go func() { _, err := w.Execute(operation, request); done <- err }()
			if got := waitForToolMarker(t, ctx, marker); got != session+"/run" {
				t.Fatalf("tool correlation=%q", got)
			}
			stop()
			if err := <-done; !errors.Is(err, context.Canceled) {
				t.Fatalf("tool cancellation=%v", err)
			}
			request.ExecutionID = "next"
			request.Call.CallID = "next"
			request.Call.Arguments = json.RawMessage(`{}`)
			if result, err := w.Execute(ctx, request); err != nil || result.Text != "next" {
				t.Fatalf("cancelled call affected next run: %+v %v", result, err)
			}
		})
	}
}

/* TestScenarioCancellationCancelsNestedTool covers the complete same-worker cancellation chain. */
func TestScenarioCancellationCancelsNestedTool(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	marker := filepath.Join(t.TempDir(), "started")
	args, _ := json.Marshal(map[string]string{"marker": marker})
	var w *Worker
	callbacks := extension.HostCallbacks{RunStage: func(ctx context.Context, request extension.CoreRunRequest) (agent.RunResult, error) {
		_, err := w.Execute(ctx, extension.Execution{ExecutionID: "nested", Tool: "echo", Call: agent.ToolCall{SessionID: "scenario-child", RunID: "stage", CallID: "wait", InvocationID: request.InvocationID, Arguments: args}})
		return agent.RunResult{RunID: "stage", Status: agent.StatusCancelled}, err
	}}
	var err error
	w, err = Start(ctx, workerConfig(t, "serve"), callbacks)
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
	if got := waitForToolMarker(t, ctx, marker); got != "scenario-child/stage" {
		t.Fatalf("nested correlation=%s", got)
	}
	stop()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("scenario cancellation=%v", err)
	}
	if _, err := w.runStage(ctx, extension.CoreRunRequest{InvocationID: "inv", Token: "token"}); err == nil {
		t.Fatal("cancelled scenario retained stage authority")
	}
}
