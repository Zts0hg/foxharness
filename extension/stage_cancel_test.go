package extension

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
)

/* TestCoreCancellationBeforeStageDispatch keeps an early cancellation attached to its exact invocation. */
func TestCoreCancellationBeforeStageDispatch(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	left, right := net.Pipe()
	defer right.Close()
	deadline, _ := ctx.Deadline()
	if err := right.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	defer close(release)
	client := NewClient(ctx, left, left, HostCallbacks{RunStage: func(stage context.Context, _ CoreRunRequest) (agent.RunResult, error) {
		/* Hold the callback before host admission until the outer calls have returned. */
		select {
		case <-release:
		case <-ctx.Done():
		}
		return agent.RunResult{}, stage.Err()
	}})
	defer client.Close()
	encoder, decoder := json.NewEncoder(right), json.NewDecoder(right)
	send := func(f frame) {
		t.Helper()
		f.JSONRPC = "2.0"
		if err := encoder.Encode(f); err != nil {
			t.Fatal(err)
		}
	}
	invoke := func(id string) (string, <-chan error) {
		t.Helper()
		done := make(chan error, 1)
		go func() {
			output, err := client.Invoke(ctx, Invocation{InvocationID: id, Token: id + "-token", SessionID: id, Entry: "task", Arguments: json.RawMessage(`{}`)})
			if string(output) != `{"caught":true}` {
				t.Errorf("invocation %s lost supplemental output: %s", id, output)
			}
			done <- err
		}()
		var request frame
		if err := decoder.Decode(&request); err != nil {
			t.Fatal(err)
		}
		return request.ID, done
	}
	first, firstDone := invoke("first")
	other, otherDone := invoke("other")
	send(frame{ID: "w:1", Method: "core.run", Params: json.RawMessage(`{"invocationID":"first","token":"first-token","request":{"prompt":"stage"}}`)})
	send(frame{Method: "core.cancel", Params: json.RawMessage(`{"id":"w:1"}`)})
	send(frame{ID: "w:2", Method: "core.run", Params: json.RawMessage(`{"invocationID":"other","token":"first-token","request":{"prompt":"wrong token"}}`)})
	send(frame{Method: "core.cancel", Params: json.RawMessage(`{"id":"w:2"}`)})
	send(frame{ID: first, Result: json.RawMessage(`{"caught":true}`)})
	send(frame{ID: other, Result: json.RawMessage(`{"caught":true}`)})
	if err := <-otherDone; err != nil {
		t.Fatalf("unrelated workflow interrupted: %v", err)
	}
	if err := <-firstDone; !errors.Is(err, context.Canceled) {
		t.Fatalf("workflow reported success despite queued stage cancellation: %v", err)
	}
	later, laterDone := invoke("first")
	send(frame{Method: "core.cancel", Params: json.RawMessage(`{"id":"w:1"}`)})
	send(frame{ID: later, Result: json.RawMessage(`{"caught":true}`)})
	if err := <-laterDone; err != nil {
		t.Fatalf("late notification affected the next workflow: %v", err)
	}
}

/* TestCoreCancellationUsesRequestIdentity covers immediate admission and stale cancellation without touching a later stage. */
func TestCoreCancellationUsesRequestIdentity(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	left, right := net.Pipe()
	defer right.Close()
	if err := right.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	second := make(chan context.Context, 1)
	release := make(chan struct{})
	client := NewClient(ctx, left, left, HostCallbacks{RunStage: func(ctx context.Context, request CoreRunRequest) (agent.RunResult, error) {
		switch request.Request.Prompt {
		case "first":
			<-ctx.Done()
			return agent.RunResult{RunID: "first", Status: agent.StatusCancelled}, ctx.Err()
		case "second":
			second <- ctx
			select {
			case <-release:
			case <-ctx.Done():
			}
			return agent.RunResult{RunID: "second", Status: agent.StatusSucceeded}, ctx.Err()
		default:
			return agent.RunResult{RunID: "barrier", Status: agent.StatusSucceeded}, nil
		}
	}})
	defer client.Close()
	encoder, decoder := json.NewEncoder(right), json.NewDecoder(right)
	send := func(id, method string, params any) {
		t.Helper()
		if err := encoder.Encode(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}); err != nil {
			t.Fatal(err)
		}
	}
	receive := func() frame {
		t.Helper()
		var f frame
		if err := decoder.Decode(&f); err != nil {
			t.Fatal(err)
		}
		return f
	}
	request := func(prompt string) CoreRunRequest {
		return CoreRunRequest{InvocationID: "same-invocation", Token: "same-token", Request: agent.RunRequest{Prompt: prompt}}
	}
	send("w:1", "core.run", request("first"))
	send("", "core.cancel", Cancellation{ID: "w:1"})
	if f := receive(); f.ID != "w:1" || f.Error == nil {
		t.Fatalf("first cancellation = %+v", f)
	}
	send("w:2", "core.run", request("second"))
	stage := <-second
	send("", "core.cancel", Cancellation{ID: "w:1"})
	send("w:3", "core.run", request("barrier"))
	if f := receive(); f.ID != "w:3" || f.Error != nil {
		t.Fatalf("stale cancellation interfered = %+v", f)
	}
	if stage.Err() != nil {
		t.Fatalf("stale notification cancelled second stage: %v", stage.Err())
	}
	close(release)
	if f := receive(); f.ID != "w:2" || f.Error != nil {
		t.Fatalf("second stage = %+v", f)
	}
}
