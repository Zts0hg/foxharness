package extension

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
)

/* TestClientPreservesCorePartialOutcome exercises typed failures in both directions. */
func TestClientPreservesCorePartialOutcome(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	left, right := net.Pipe()
	defer left.Close()
	defer right.Close()
	r := Registration{Package: "sample", Entries: []EntryRegistration{{Name: "run", ArgumentsSchema: json.RawMessage(`{}`), Run: func(ctx context.Context, _ Invocation, core Core) (json.RawMessage, error) {
		result, err := core.Run(ctx, agent.RunRequest{Prompt: "stage"})
		if result.RunID != "known" || !result.Partial || err == nil {
			t.Errorf("stage lost partial evidence: %+v %v", result, err)
		}
		return json.RawMessage(`{"available":true}`), err
	}}}}
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, right, right, r) }()
	client := NewClient(ctx, left, left, HostCallbacks{RunStage: func(context.Context, CoreRunRequest) (agent.RunResult, error) {
		return agent.RunResult{RunID: "known", Partial: true, Status: agent.StatusFailed}, &agent.Failure{Code: agent.CodeExecutionFailed, Message: "stage failed", Cause: errors.New("private detail")}
	}})
	defer client.Close()
	descriptor, err := r.Descriptor()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Initialize(ctx, Initialization{WireVersion: 1, HostAPI: agent.APIVersion, Package: "sample", Expected: descriptor}); err != nil {
		t.Fatal(err)
	}
	output, err := client.Invoke(ctx, Invocation{InvocationID: "inv", SessionID: "s", Entry: "run", Token: "token", Arguments: json.RawMessage(`{}`)})
	if err == nil || string(output) != `{"available":true}` {
		t.Fatalf("partial workflow=%s %v", output, err)
	}
	client.Close()
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("worker did not close")
	}
}

/* TestClientProgressRejectionKeepsPeerOpen distinguishes a declined observation from malformed wire data. */
func TestClientProgressRejectionKeepsPeerOpen(t *testing.T) {
	for _, code := range []agent.ErrorCode{agent.CodePermissionDenied, agent.CodeSessionBusy} {
		t.Run(string(code), func(t *testing.T) {
			left, right := net.Pipe()
			defer right.Close()
			client := NewClient(context.Background(), left, left, HostCallbacks{Progress: func(context.Context, Progress) error {
				return &agent.Failure{Code: code}
			}})
			defer client.Close()
			client.handle(frame{Method: "scenario.progress", Params: json.RawMessage(`{"invocationID":"old","data":{}}`)})
			if err := client.Err(); err != nil {
				t.Fatalf("declined progress terminated the peer: %v", err)
			}
			client.handle(frame{Method: "scenario.progress", Params: json.RawMessage(`{"invocationID":"old"}`)})
			if client.Err() == nil {
				t.Fatal("malformed progress left the peer open")
			}
		})
	}
}

/* TestClientConcurrentToolCallsAndCancellation verifies distinct framed correlations. */
func TestClientConcurrentToolCallsAndCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	left, right := net.Pipe()
	defer right.Close()
	r := Registration{Package: "sample", Tools: []ToolRegistration{{Name: "echo", InputSchema: json.RawMessage(`{}`), Execute: func(_ context.Context, call agent.ToolCall) (agent.ToolResult, error) {
		return agent.ToolResult{Text: call.CallID}, nil
	}}}}
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, right, right, r) }()
	client := NewClient(ctx, left, left, HostCallbacks{})
	defer client.Close()
	descriptor, err := r.Descriptor()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Initialize(ctx, Initialization{WireVersion: 1, HostAPI: agent.APIVersion, Package: "sample", Expected: descriptor}); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 20)
	for i := range 20 {
		go func() {
			id := fmt.Sprintf("call-%d", i)
			result, err := client.Execute(ctx, Execution{ExecutionID: id, Tool: "echo", Call: agent.ToolCall{SessionID: "s", RunID: "r", CallID: id, Arguments: json.RawMessage(`{}`)}})
			if err == nil && result.Text != id {
				err = fmt.Errorf("response mixed: %s instead of %s", result.Text, id)
			}
			results <- err
		}()
	}
	for range 20 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	client.Close()
	<-done
}
