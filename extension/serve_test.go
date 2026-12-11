package extension

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/agent"
)

/* wireHarness owns a raw host endpoint independently from the helper transport. */
type wireHarness struct {
	conn net.Conn
	read *bufio.Reader
	done <-chan error
	next int
}

/* serveFixture starts a worker with deterministic pipe ownership and deadlines. */
func serveFixture(t *testing.T, registration Registration) *wireHarness {
	t.Helper()
	host, worker := net.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, worker, worker, registration) }()
	if err := host.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	h := &wireHarness{conn: host, read: bufio.NewReader(host), done: done}
	t.Cleanup(func() {
		cancel()
		host.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Error("worker serve did not close")
		}
	})
	return h
}

/* send writes a JSON-RPC fixture frame without relying on helper framing. */
func (h *wireHarness) send(t *testing.T, id, method string, params any) {
	t.Helper()
	frame := map[string]any{"jsonrpc": "2.0", "method": method, "params": params}
	if id != "" {
		frame["id"] = id
	}
	raw, err := json.Marshal(frame)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.conn.Write(append(raw, '\n')); err != nil {
		t.Fatal(err)
	}
}

/* receive reads one correlated frame from the independent host endpoint. */
func (h *wireHarness) receive(t *testing.T) map[string]json.RawMessage {
	t.Helper()
	raw, err := h.read.ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}
	var frame map[string]json.RawMessage
	if err := json.Unmarshal(raw, &frame); err != nil {
		t.Fatal(err)
	}
	return frame
}

/* initializeFixture negotiates the exact registered identities before execution. */
func initializeFixture(t *testing.T, h *wireHarness, r Registration) {
	t.Helper()
	descriptor, err := r.Descriptor()
	if err != nil {
		t.Fatal(err)
	}
	h.send(t, "h:1", "initialize", Initialization{WireVersion: 1, HostAPI: agent.APIVersion, Package: r.Package, Generation: "fixture", Expected: descriptor})
	frame := h.receive(t)
	if frame["error"] != nil {
		t.Fatalf("initialization failed: %s", frame["error"])
	}
	var got Descriptor
	if err := json.Unmarshal(frame["result"], &got); err != nil {
		t.Fatal(err)
	}
	want, _ := json.Marshal(descriptor)
	actual, _ := json.Marshal(got)
	if string(want) != string(actual) {
		t.Fatalf("registration mismatch: %s / %s", want, actual)
	}
}

/* TestWorkerInitializationAndNestedStage covers T012-S01/S03 bidirectional dispatch. */
func TestWorkerInitializationAndNestedStage(t *testing.T) {
	r := Registration{Package: "sample", Entries: []EntryRegistration{{Name: "run", ArgumentsSchema: json.RawMessage(`{"type":"object"}`), Run: func(ctx context.Context, inv Invocation, core Core) (json.RawMessage, error) {
		result, err := core.Run(ctx, agent.RunRequest{Prompt: "stage"})
		if err != nil {
			return nil, err
		}
		return json.Marshal(result.RunID)
	}}}, Tools: []ToolRegistration{{Name: "echo", InputSchema: json.RawMessage(`{"type":"object"}`), Execute: func(_ context.Context, call agent.ToolCall) (agent.ToolResult, error) {
		return agent.ToolResult{Text: call.RunID}, nil
	}}}}
	h := serveFixture(t, r)
	initializeFixture(t, h, r)
	h.send(t, "h:2", "scenario.invoke", Invocation{InvocationID: "inv", SessionID: "session", Entry: "run", Token: "capability", Arguments: json.RawMessage(`{}`)})
	stage := h.receive(t)
	if string(stage["method"]) != `"core.run"` {
		t.Fatalf("stage=%v", stage)
	}
	var request CoreRunRequest
	if err := json.Unmarshal(stage["params"], &request); err != nil {
		t.Fatal(err)
	}
	if request.Token != "capability" || request.InvocationID != "inv" {
		t.Fatalf("lost invocation binding: %+v", request)
	}
	h.send(t, "h:3", "tool.execute", Execution{ExecutionID: "execution", Tool: "echo", Call: agent.ToolCall{SessionID: "session", RunID: "run", CallID: "call", Name: "fxp_sample__echo", Arguments: json.RawMessage(`{}`)}})
	tool := h.receive(t)
	if string(tool["id"]) != `"h:3"` || tool["error"] != nil {
		t.Fatalf("nested tool=%v", tool)
	}
	response := map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(stage["id"]), "result": agent.RunResult{RunID: "run", Status: agent.StatusSucceeded}}
	raw, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.conn.Write(append(raw, '\n')); err != nil {
		t.Fatal(err)
	}
	result := h.receive(t)
	if string(result["id"]) != `"h:2"` || string(result["result"]) != `"run"` {
		t.Fatalf("workflow result=%v", result)
	}
}

/* TestWorkerRejectsRegistrations covers malformed, duplicate and mismatched identities. */
func TestWorkerRejectsRegistrations(t *testing.T) {
	handler := func(context.Context, Invocation, Core) (json.RawMessage, error) { return json.RawMessage(`null`), nil }
	for _, r := range []Registration{
		{Package: "sample", Entries: []EntryRegistration{{Name: "bad:name", ArgumentsSchema: json.RawMessage(`{}`), Run: handler}}},
		{Package: "sample", Entries: []EntryRegistration{{Name: "same", ArgumentsSchema: json.RawMessage(`{}`), Run: handler}, {Name: "same", ArgumentsSchema: json.RawMessage(`{}`), Run: handler}}},
		{Package: "sample", Entries: []EntryRegistration{{Name: "run", ArgumentsSchema: json.RawMessage(`{}`)}}},
	} {
		if _, err := r.Descriptor(); err == nil {
			t.Fatalf("invalid registration accepted: %+v", r)
		}
	}
	r := Registration{Package: "sample", Entries: []EntryRegistration{{Name: "run", ArgumentsSchema: json.RawMessage(`{}`), Run: handler}}}
	for _, kind := range []string{"wire", "registration"} {
		t.Run(kind, func(t *testing.T) {
			h := serveFixture(t, r)
			descriptor, err := r.Descriptor()
			if err != nil {
				t.Fatal(err)
			}
			init := Initialization{WireVersion: 1, HostAPI: agent.APIVersion, Package: "sample", Expected: descriptor}
			if kind == "wire" {
				init.WireVersion = 9
			} else {
				init.Expected.Entries[0].SchemaDigest = "different"
			}
			h.send(t, "h:1", "initialize", init)
			if response := h.receive(t); response["error"] == nil {
				t.Fatalf("bad initialization accepted: %v", response)
			}
		})
	}
}

/* TestWorkerToolCancellation covers ordinary executions without workflow capability. */
func TestWorkerToolCancellation(t *testing.T) {
	started, cancelled := make(chan struct{}), make(chan struct{})
	r := Registration{Package: "sample", Tools: []ToolRegistration{{Name: "wait", InputSchema: json.RawMessage(`{}`), Execute: func(ctx context.Context, call agent.ToolCall) (agent.ToolResult, error) {
		close(started)
		<-ctx.Done()
		close(cancelled)
		return agent.ToolResult{Text: call.CallID}, ctx.Err()
	}}}}
	h := serveFixture(t, r)
	initializeFixture(t, h, r)
	h.send(t, "h:2", "tool.execute", Execution{ExecutionID: "execution", Tool: "wait", Call: agent.ToolCall{SessionID: "s", RunID: "r", CallID: "call", Name: "fxp_sample__wait", Arguments: json.RawMessage(`{}`)}})
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("tool did not start")
	}
	h.send(t, "", "execution.cancel", Cancellation{ID: "execution"})
	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Fatal("tool context not cancelled")
	}
	response := h.receive(t)
	if response["error"] == nil {
		t.Fatal("cancellation relabelled as success")
	}
	var failure RPCError
	if err := json.Unmarshal(response["error"], &failure); err != nil {
		t.Fatal(err)
	}
	if failure.Data.Tool == nil || failure.Data.Tool.Text != "call" {
		t.Fatalf("partial tool result lost: %+v", failure)
	}
}
