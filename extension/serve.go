package extension

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"sync"
	"time"

	"github.com/Zts0hg/foxharness/agent"
)

/* activeExecution retains cancellation without granting stage capability. */
type activeExecution struct {
	cancel     context.CancelFunc
	invocation string
}

/* worker binds immutable registrations and active handler cancellation. */
type worker struct {
	peer         *peer
	registration Registration
	descriptor   Descriptor
	initialized  bool
	probe        bool
	mu           sync.Mutex
	invocations  map[string]context.CancelFunc
	executions   map[string]activeExecution
}

/*
Serve owns and closes both streams when cancelled or the protocol terminates.
Handlers run independently of the reader, must honor their contexts, and must
not write protocol bytes or logs to output. Cancellation cannot forcibly stop
arbitrary handler code; the host separately owns bounded process termination.
*/
func Serve(ctx context.Context, input io.ReadCloser, output io.WriteCloser, registration Registration) error {
	if input == nil || output == nil {
		return fmt.Errorf("protocol input and output are required")
	}
	descriptor, err := registration.Descriptor()
	if err != nil {
		return err
	}
	registration.Entries = append([]EntryRegistration(nil), registration.Entries...)
	registration.Tools = append([]ToolRegistration(nil), registration.Tools...)
	p := newPeer(ctx, input, output, "w:")
	w := &worker{peer: p, registration: registration, descriptor: descriptor, invocations: map[string]context.CancelFunc{}, executions: map[string]activeExecution{}}
	p.handle = w.handle
	p.start()
	<-p.done
	return p.failure()
}

/* handle admits execution before reading later cancellation notifications. */
func (w *worker) handle(f frame) {
	if f.Method == "initialize" {
		var init Initialization
		err := decodeStrict(f.Params, &init)
		if f.ID == "" {
			w.peer.stop(fmt.Errorf("initialize requires a request identity"))
			return
		}
		if err == nil && (w.initialized || init.WireVersion != WireVersion || init.HostAPI == "" || init.Package != w.registration.Package || !reflect.DeepEqual(init.Expected, w.descriptor)) {
			err = fmt.Errorf("unsupported or mismatched worker initialization")
		}
		if err == nil {
			w.initialized = true
			w.probe = init.Probe
		}
		go w.peer.respond(f.ID, w.descriptor, err, PartialOutcome{})
		return
	}
	if !w.initialized {
		if f.ID != "" {
			go w.peer.respond(f.ID, nil, fmt.Errorf("worker has not initialized"), PartialOutcome{})
		} else {
			w.peer.stop(fmt.Errorf("notification before initialization"))
		}
		return
	}
	if f.Method == "invocation.cancel" || f.Method == "execution.cancel" {
		var cancel Cancellation
		if f.ID != "" || decodeStrict(f.Params, &cancel) != nil || cancel.ID == "" {
			w.peer.stop(fmt.Errorf("invalid cancellation notification"))
			return
		}
		w.mu.Lock()
		defer w.mu.Unlock()
		if f.Method == "execution.cancel" {
			if active, ok := w.executions[cancel.ID]; ok {
				active.cancel()
			}
		} else {
			if active := w.invocations[cancel.ID]; active != nil {
				active()
			}
			for _, active := range w.executions {
				if active.invocation == cancel.ID {
					active.cancel()
				}
			}
		}
		return
	}
	if f.ID == "" {
		w.peer.stop(fmt.Errorf("execution requires a request identity"))
		return
	}
	if w.probe {
		go w.peer.respond(f.ID, nil, fmt.Errorf("candidate probe does not permit execution"), PartialOutcome{})
		return
	}
	switch f.Method {
	case "scenario.invoke":
		w.invoke(f)
	case "tool.execute":
		w.execute(f)
	default:
		go w.peer.respond(f.ID, nil, fmt.Errorf("unsupported worker method"), PartialOutcome{})
	}
}

/* invoke binds a fresh cancellable workflow and its lifetime-bound Core adapter. */
func (w *worker) invoke(f frame) {
	var invocation Invocation
	err := decodeStrict(f.Params, &invocation)
	if err == nil && (invocation.InvocationID == "" || invocation.SessionID == "" || invocation.Token == "" || len(invocation.Arguments) > MaxValueBytes || !json.Valid(invocation.Arguments)) {
		err = fmt.Errorf("invalid workflow invocation")
	}
	var handler WorkflowFunc
	for _, entry := range w.registration.Entries {
		if entry.Name == invocation.Entry {
			handler = entry.Run
			break
		}
	}
	if err == nil && handler == nil {
		err = fmt.Errorf("unknown workflow entry")
	}
	w.mu.Lock()
	if err == nil && w.invocations[invocation.InvocationID] != nil {
		err = fmt.Errorf("invocation is already active")
	}
	if err != nil {
		w.mu.Unlock()
		go w.peer.respond(f.ID, nil, err, PartialOutcome{})
		return
	}
	ctx, cancel := context.WithCancel(w.peer.ctx)
	w.invocations[invocation.InvocationID] = cancel
	w.mu.Unlock()
	go func() {
		output, err := handler(ctx, invocation, &boundCore{peer: w.peer, ctx: ctx, invocation: invocation.InvocationID, token: invocation.Token})
		err = errors.Join(err, ctx.Err())
		cancel()
		w.mu.Lock()
		delete(w.invocations, invocation.InvocationID)
		w.mu.Unlock()
		if output == nil {
			output = json.RawMessage(`null`)
		}
		w.peer.respond(f.ID, output, err, PartialOutcome{Output: output, Failure: executionFailure(err, invocation.InvocationID)})
	}()
}

/* execute routes a run-owned tool without exposing a Core implementation. */
func (w *worker) execute(f frame) {
	var execution Execution
	err := decodeStrict(f.Params, &execution)
	if err == nil && (execution.ExecutionID == "" || execution.Call.SessionID == "" || execution.Call.RunID == "" || execution.Call.CallID == "" || len(execution.Call.Arguments) > MaxValueBytes || !json.Valid(execution.Call.Arguments)) {
		err = fmt.Errorf("invalid tool execution")
	}
	var handler agent.ToolFunc
	for _, tool := range w.registration.Tools {
		if tool.Name == execution.Tool {
			handler = tool.Execute
			break
		}
	}
	if err == nil && handler == nil {
		err = fmt.Errorf("unknown tool")
	}
	w.mu.Lock()
	if _, exists := w.executions[execution.ExecutionID]; err == nil && exists {
		err = fmt.Errorf("execution is already active")
	}
	if err != nil {
		w.mu.Unlock()
		go w.peer.respond(f.ID, nil, err, PartialOutcome{})
		return
	}
	ctx, cancel := context.WithCancel(w.peer.ctx)
	w.executions[execution.ExecutionID] = activeExecution{cancel: cancel, invocation: execution.Call.InvocationID}
	w.mu.Unlock()
	go func() {
		result, err := handler(ctx, execution.Call)
		err = errors.Join(err, ctx.Err())
		cancel()
		w.mu.Lock()
		delete(w.executions, execution.ExecutionID)
		w.mu.Unlock()
		w.peer.respond(f.ID, result, err, PartialOutcome{Tool: &result, Failure: executionFailure(err, execution.Call.InvocationID)})
	}()
}

/* executionFailure keeps public attributed errors while omitting local causes. */
func executionFailure(err error, invocation string) *agent.Failure {
	if err == nil {
		return nil
	}
	var failure *agent.Failure
	if errors.As(err, &failure) {
		copy := *failure
		copy.Cause = nil
		return &copy
	}
	code := agent.CodeExecutionFailed
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		code = agent.CodeCancelled
	}
	return &agent.Failure{Code: code, Message: err.Error(), InvocationID: invocation}
}

/* boundCore grants stages only while its originating invocation remains active. */
type boundCore struct {
	peer              *peer
	ctx               context.Context
	invocation, token string
}

/* Run combines caller cancellation with invocation lifetime and preserves partial runs. */
func (c *boundCore) Run(ctx context.Context, request agent.RunRequest) (agent.RunResult, error) {
	operation, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(c.ctx, cancel)
	defer stop()
	if err := c.ctx.Err(); err != nil {
		return agent.RunResult{}, err
	}
	response, err := c.peer.callWithCancellation(operation, "core.run", CoreRunRequest{InvocationID: c.invocation, Token: c.token, Request: request}, func(id string) error {
		if c.ctx.Err() != nil {
			return nil
		}
		delivery, stop := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer stop()
		return c.peer.notify(delivery, "core.cancel", Cancellation{ID: id})
	})
	if err != nil {
		if response.Error != nil && response.Error.Data.Run != nil {
			return *response.Error.Data.Run, err
		}
		return agent.RunResult{}, err
	}
	var result agent.RunResult
	if err := decodeStrict(response.Result, &result); err != nil {
		return result, err
	}
	return result, nil
}

/* Progress emits only bounded nonterminal data from an active invocation. */
func (c *boundCore) Progress(ctx context.Context, data json.RawMessage) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	if len(data) > MaxValueBytes || !json.Valid(data) {
		return fmt.Errorf("invalid progress JSON")
	}
	return c.peer.notify(ctx, "scenario.progress", Progress{InvocationID: c.invocation, Data: data})
}
