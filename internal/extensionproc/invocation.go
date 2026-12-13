package extensionproc

import (
	"context"
	"errors"
	"fmt"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
)

/* invocationBinding confines a stage capability to one active invocation lifetime. */
type invocationBinding struct {
	ctx                context.Context
	cancel             context.CancelFunc
	id, session, token string
	busy               bool
	stageDone          chan struct{}
}

/* bindInvocation rejects overlapping identities before granting a stage token. */
func (w *Worker) bindInvocation(ctx context.Context, invocation extension.Invocation) (*invocationBinding, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if invocation.InvocationID == "" || invocation.SessionID == "" || invocation.Token == "" {
		return nil, fmt.Errorf("invocation identity, session and token are required")
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	for token, binding := range w.invocations {
		if token == invocation.Token || binding.id == invocation.InvocationID {
			return nil, fmt.Errorf("invocation identity or capability is already active")
		}
	}
	operation, cancel := context.WithCancel(ctx)
	binding := &invocationBinding{ctx: operation, cancel: cancel, id: invocation.InvocationID, session: invocation.SessionID, token: invocation.Token}
	w.invocations[invocation.Token] = binding
	return binding, nil
}

/*
releaseInvocation revokes admission and cancels the owning stage before return.
An admitted host callback finishes under cancellation before outer invocation
ownership is released; its canonical result remains owned by the dispatcher.
*/
func (w *Worker) releaseInvocation(binding *invocationBinding) {
	w.mu.Lock()
	delete(w.invocations, binding.token)
	binding.cancel()
	var stageDone <-chan struct{}
	if binding.busy {
		stageDone = binding.stageDone
	}
	w.mu.Unlock()
	if stageDone != nil {
		<-stageDone
	}
}

/* runStage admits only one stage of a current capability and binds cancellation. */
func (w *Worker) runStage(ctx context.Context, request extension.CoreRunRequest) (agent.RunResult, error) {
	w.mu.Lock()
	binding := w.invocations[request.Token]
	if w.probe || binding == nil || binding.id != request.InvocationID || binding.ctx.Err() != nil || binding.busy || w.callbacks.RunStage == nil {
		w.mu.Unlock()
		return agent.RunResult{}, &agent.Failure{Code: agent.CodePermissionDenied, Message: "unknown, expired or currently executing stage capability", InvocationID: request.InvocationID}
	}
	binding.busy = true
	binding.stageDone = make(chan struct{})
	done := binding.stageDone
	w.mu.Unlock()
	defer func() { w.mu.Lock(); binding.busy = false; close(done); w.mu.Unlock() }()
	operation, cancel := context.WithCancel(binding.ctx)
	defer cancel()
	stop := context.AfterFunc(ctx, cancel)
	defer stop()
	// The dispatcher records every admitted stage, including cancellation
	// that arrived before the asynchronous callback began.
	if ctx.Err() != nil {
		cancel()
	}
	result, err := w.callbacks.RunStage(operation, request)
	return result, errors.Join(err, operation.Err())
}

/* progress permits observations only while their invocation remains active. */
func (w *Worker) progress(ctx context.Context, progress extension.Progress) error {
	w.mu.Lock()
	active := false
	for _, binding := range w.invocations {
		if binding.id == progress.InvocationID && binding.ctx.Err() == nil {
			active = true
			break
		}
	}
	w.mu.Unlock()
	if w.probe {
		return fmt.Errorf("candidate probe does not permit progress")
	}
	if !active {
		return &agent.Failure{Code: agent.CodePermissionDenied, Message: "progress refers to an inactive invocation", InvocationID: progress.InvocationID}
	}
	if w.callbacks.Progress != nil {
		return w.callbacks.Progress(ctx, progress)
	}
	return nil
}
