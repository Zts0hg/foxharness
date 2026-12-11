package extension

import (
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
)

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
