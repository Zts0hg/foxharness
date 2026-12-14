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

/* HostCallbacks binds protocol requests to host-owned execution authority. */
type HostCallbacks struct {
	/* RunStage validates the token and resolves the originating active session. */
	RunStage func(context.Context, CoreRunRequest) (agent.RunResult, error)
	/* Progress validates active attribution and observes nonterminal data promptly. */
	Progress func(context.Context, Progress) error
}

/* clientInvocation owns the stages received before one workflow response. */
type clientInvocation struct {
	ctx       context.Context
	token     string
	cancelled bool
}

/* clientStage retains the original owner even if a later call reuses an identity. */
type clientStage struct {
	owner  *clientInvocation
	cancel context.CancelFunc
}

/* Client is the typed host side of a connection; it does not own a process. */
type Client struct {
	peer        *peer
	callbacks   HostCallbacks
	mu          sync.Mutex
	invocations map[string]*clientInvocation
	stages      map[string]clientStage
}

/* NewClient starts independent dispatch and takes ownership of both streams. */
func NewClient(ctx context.Context, input io.ReadCloser, output io.WriteCloser, callbacks HostCallbacks) *Client {
	p := newPeer(ctx, input, output, "h:")
	client := &Client{peer: p, callbacks: callbacks, invocations: make(map[string]*clientInvocation), stages: make(map[string]clientStage)}
	p.handle = client.handle
	p.start()
	return client
}

/* Done closes when the protocol connection terminates. */
func (c *Client) Done() <-chan struct{} { return c.peer.done }

/* Err returns the terminal protocol cause, or nil while connected. */
func (c *Client) Err() error { return c.peer.failure() }

/* Close fails pending calls and releases streams; process cleanup belongs to the host. */
func (c *Client) Close() error { c.peer.stop(context.Canceled); return nil }

/* Initialize verifies the returned exact registration after wire negotiation. */
func (c *Client) Initialize(ctx context.Context, initialization Initialization) (Descriptor, error) {
	f, err := c.peer.call(ctx, "initialize", initialization)
	if err != nil {
		return Descriptor{}, err
	}
	var descriptor Descriptor
	if err := decodeStrict(f.Result, &descriptor); err != nil {
		c.peer.stop(err)
		return descriptor, err
	}
	if !reflect.DeepEqual(descriptor, initialization.Expected) {
		err := fmt.Errorf("worker registration differs from manifest")
		c.peer.stop(err)
		return descriptor, err
	}
	return descriptor, nil
}

/* Invoke returns supplemental workflow output even when execution also fails. */
func (c *Client) Invoke(ctx context.Context, invocation Invocation) (json.RawMessage, error) {
	stages, stop := context.WithCancel(c.peer.ctx)
	defer stop()
	owner := &clientInvocation{ctx: stages, token: invocation.Token}
	c.mu.Lock()
	if c.invocations[invocation.InvocationID] != nil {
		c.mu.Unlock()
		return nil, fmt.Errorf("invocation identity is already active")
	}
	c.invocations[invocation.InvocationID] = owner
	c.mu.Unlock()
	f, err := c.peer.call(ctx, "scenario.invoke", invocation)
	c.mu.Lock()
	delete(c.invocations, invocation.InvocationID)
	cancelled := owner.cancelled
	c.mu.Unlock()
	if ctx.Err() != nil {
		err = errors.Join(err, c.cancel("invocation.cancel", invocation.InvocationID))
	}
	if cancelled {
		err = errors.Join(err, context.Canceled)
	}
	if f.Error != nil {
		return f.Error.Data.Output, err
	}
	return f.Result, err
}

/* Execute retains run-owned tool outcomes and forwards execution cancellation. */
func (c *Client) Execute(ctx context.Context, execution Execution) (agent.ToolResult, error) {
	f, err := c.peer.call(ctx, "tool.execute", execution)
	if ctx.Err() != nil {
		err = errors.Join(err, c.cancel("execution.cancel", execution.ExecutionID))
	}
	if err != nil {
		if f.Error != nil && f.Error.Data.Tool != nil {
			return *f.Error.Data.Tool, err
		}
		return agent.ToolResult{}, err
	}
	var result agent.ToolResult
	if err := decodeStrict(f.Result, &result); err != nil {
		c.peer.stop(err)
		return result, err
	}
	return result, nil
}

/* cancel uses a fresh bounded delivery context and never authorizes new work. */
func (c *Client) cancel(method, id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	return c.peer.notify(ctx, method, Cancellation{ID: id})
}

/* handle routes only supported workflow capabilities and observations. */
func (c *Client) handle(f frame) {
	switch f.Method {
	case "core.run":
		var request CoreRunRequest
		if f.ID == "" || decodeStrict(f.Params, &request) != nil {
			c.peer.stop(fmt.Errorf("invalid core stage request"))
			return
		}
		if c.callbacks.RunStage == nil {
			go c.peer.respond(f.ID, nil, fmt.Errorf("core stage capability unavailable"), PartialOutcome{})
			return
		}
		c.mu.Lock()
		owner := c.invocations[request.InvocationID]
		parent := c.peer.ctx
		if owner != nil && owner.token == request.Token {
			parent = owner.ctx
		} else {
			owner = nil
		}
		operation, cancel := context.WithCancel(parent)
		c.stages[f.ID] = clientStage{owner: owner, cancel: cancel}
		c.mu.Unlock()
		go func() {
			defer cancel()
			result, err := c.callbacks.RunStage(operation, request)
			c.mu.Lock()
			delete(c.stages, f.ID)
			c.mu.Unlock()
			err = errors.Join(err, operation.Err())
			c.peer.respond(f.ID, result, err, PartialOutcome{Run: &result, Failure: executionFailure(err, request.InvocationID)})
		}()
	case "core.cancel":
		var request Cancellation
		if f.ID != "" || decodeStrict(f.Params, &request) != nil || request.ID == "" {
			c.peer.stop(fmt.Errorf("invalid core cancellation notification"))
			return
		}
		c.mu.Lock()
		if stage, ok := c.stages[request.ID]; ok {
			/* The workflow response can arrive before RunStage starts. */
			if stage.owner != nil {
				stage.owner.cancelled = true
			}
			stage.cancel()
		}
		c.mu.Unlock()
	case "scenario.progress":
		var progress Progress
		if f.ID != "" || decodeStrict(f.Params, &progress) != nil || progress.InvocationID == "" || len(progress.Data) > MaxValueBytes || !json.Valid(progress.Data) {
			c.peer.stop(fmt.Errorf("invalid progress notification"))
			return
		}
		if c.callbacks.Progress != nil {
			if err := c.callbacks.Progress(c.peer.ctx, progress); err != nil {
				// A queued notification can outlive its invocation or race an
				// observer. Declining it must leave other sessions connected.
				var failure *agent.Failure
				if errors.As(err, &failure) && (failure.Code == agent.CodePermissionDenied || failure.Code == agent.CodeSessionBusy) {
					return
				}
				c.peer.stop(err)
			}
		}
	default:
		if f.ID != "" {
			go c.peer.respond(f.ID, nil, fmt.Errorf("unsupported host method"), PartialOutcome{})
		} else {
			c.peer.stop(fmt.Errorf("unsupported host notification"))
		}
	}
}
