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

/* TestWorkerInvocationCancellationRetiresStage cancels a waiting workflow without deadlock. */
func TestWorkerInvocationCancellationRetiresStage(t *testing.T) {
	r := Registration{Package: "sample", Entries: []EntryRegistration{{Name: "run", ArgumentsSchema: json.RawMessage(`{}`), Run: func(ctx context.Context, _ Invocation, core Core) (json.RawMessage, error) {
		_, err := core.Run(ctx, agent.RunRequest{Prompt: "wait"})
		return nil, err
	}}}, Tools: []ToolRegistration{{Name: "echo", InputSchema: json.RawMessage(`{}`), Execute: func(context.Context, agent.ToolCall) (agent.ToolResult, error) {
		return agent.ToolResult{Text: "alive"}, nil
	}}}}
	h := serveFixture(t, r)
	initializeFixture(t, h, r)
	h.send(t, "h:2", "scenario.invoke", Invocation{InvocationID: "inv", SessionID: "s", Entry: "run", Token: "token", Arguments: json.RawMessage(`{}`)})
	stage := h.receive(t)
	h.send(t, "", "invocation.cancel", Cancellation{ID: "inv"})
	response := h.receive(t)
	if response["error"] == nil {
		t.Fatal("cancelled workflow succeeded")
	}
	late := map[string]any{"jsonrpc": "2.0", "id": stage["id"], "result": agent.RunResult{RunID: "old", Status: agent.StatusSucceeded}}
	raw, err := json.Marshal(late)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.conn.Write(append(raw, '\n')); err != nil {
		t.Fatal(err)
	}
	h.send(t, "h:3", "tool.execute", Execution{ExecutionID: "next", Tool: "echo", Call: agent.ToolCall{SessionID: "s", RunID: "next", CallID: "next", Arguments: json.RawMessage(`{}`)}})
	if response := h.receive(t); response["error"] != nil || string(response["id"]) != `"h:3"` {
		t.Fatalf("late response corrupted next execution: %v", response)
	}
}

/* TestSchemaIdentityIsDeterministic preserves numeric spelling without claiming RFC 8785. */
func TestSchemaIdentityIsDeterministic(t *testing.T) {
	a, err := SchemaDigest(json.RawMessage(`{"type":"object", "minimum":1.0}`))
	if err != nil {
		t.Fatal(err)
	}
	b, err := SchemaDigest(json.RawMessage(`{ "minimum":1.0, "type":"object" }`))
	if err != nil {
		t.Fatal(err)
	}
	c, err := SchemaDigest(json.RawMessage(`{"type":"object","minimum":1}`))
	if err != nil {
		t.Fatal(err)
	}
	if a != b || a == c {
		t.Fatalf("schema identity convention: %s %s %s", a, b, c)
	}
}

/* TestPeerCancellationInterruptsBlockedWrite bounds an unresponsive reader. */
func TestPeerCancellationInterruptsBlockedWrite(t *testing.T) {
	local, remote := net.Pipe()
	defer remote.Close()
	started := make(chan struct{})
	p := newPeer(context.Background(), local, &observedWriter{Conn: local, started: started}, "w:")
	p.handle = func(frame) {}
	p.start()
	defer p.stop(context.Canceled)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := p.call(ctx, "core.run", CoreRunRequest{}); done <- err }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("write did not start")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("lost cancellation: %v", err)
		}
	case <-time.After(time.Second):
		remote.Close()
		<-done
		t.Fatal("cancelled write stayed blocked")
	}
}

/* observedWriter signals that the actual stream write has started. */
type observedWriter struct {
	net.Conn
	started chan struct{}
}

/* Write exposes deterministic cancellation timing before a blocked pipe write. */
func (w *observedWriter) Write(data []byte) (int, error) { close(w.started); return w.Conn.Write(data) }
