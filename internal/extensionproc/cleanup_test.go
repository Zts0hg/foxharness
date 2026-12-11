package extensionproc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
)

/* TestWorkerReapsDescendantAfterLeaderExit keeps process ownership after direct exit. */
func TestWorkerReapsDescendantAfterLeaderExit(t *testing.T) {
	config := workerConfig(t, "descendant")
	marker := filepath.Join(t.TempDir(), "heartbeat")
	config.Command = append(config.Command, marker)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	w, err := Start(ctx, config, extension.HostCallbacks{})
	if w != nil {
		w.Close()
	}
	if err == nil {
		t.Fatal("exited worker accepted")
	}
	before, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	timer := time.NewTimer(50 * time.Millisecond)
	<-timer.C
	after, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("descendant kept changing content after cleanup")
	}
}

/* failingTree injects terminal ownership failure without leaking a real process. */
type failingTree struct{ failure error }

/* Signal accepts the test-owned termination request. */
func (f failingTree) Signal(bool) error { return nil }

/* Release rejects accidental survival permission during terminal cleanup. */
func (f failingTree) Release(time.Duration) error {
	return errors.New("must not release surviving descendants")
}

/* Close returns controlled unresolved ownership evidence. */
func (f failingTree) Close(time.Duration) error { return f.failure }

/* TestWorkerCleanupFailureRetainsTypedEvidence makes failed cleanup observable. */
func TestWorkerCleanupFailureRetainsTypedEvidence(t *testing.T) {
	left, right := net.Pipe()
	defer right.Close()
	marker := errors.New("injected reap failure")
	w := &Worker{client: extension.NewClient(context.Background(), left, left, extension.HostCallbacks{}), tree: failingTree{failure: marker}, waitDone: make(chan struct{}), closing: make(chan struct{}), done: make(chan struct{})}
	close(w.waitDone)
	err := w.Close()
	var cleanup *CleanupError
	if !errors.As(err, &cleanup) || !errors.Is(err, marker) || !errors.Is(w.Err(), marker) {
		t.Fatalf("lost cleanup evidence: %v", err)
	}
	if err := w.Close(); !errors.Is(err, marker) {
		t.Fatalf("second close erased evidence: %v", err)
	}
}

/* TestWorkerRemainsUnavailableAfterUnexpectedExit rejects later calls without restart. */
func TestWorkerRemainsUnavailableAfterUnexpectedExit(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()
	w, err := Start(ctx, workerConfig(t, "serve"), extension.HostCallbacks{})
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	request := extension.Execution{ExecutionID: "execution", Tool: "echo", Call: agent.ToolCall{SessionID: "s", RunID: "r", CallID: "exit", Arguments: json.RawMessage(`{}`)}}
	if _, err := w.Execute(ctx, request); err == nil {
		t.Fatal("exited tool succeeded")
	}
	select {
	case <-w.Done():
	case <-ctx.Done():
		t.Fatal("unexpected exit was not cleaned")
	}
	request.ExecutionID = "next"
	request.Call.CallID = "next"
	if _, err := w.Execute(ctx, request); err == nil {
		t.Fatal("failed worker restarted")
	}
}
