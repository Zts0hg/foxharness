package scenarioexec

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
)

/* Router associates process callbacks with one host's active invocation capabilities. */
type Router struct {
	mu     sync.Mutex
	tokens map[string]*invocation
	ids    map[string]*invocation
}

/* NewRouter creates independent callback ownership for a host before workers start. */
func NewRouter() *Router {
	return &Router{tokens: make(map[string]*invocation), ids: make(map[string]*invocation)}
}

/* Callbacks supplies the existing process transport with lifetime-bound host handlers. */
func (r *Router) Callbacks() extension.HostCallbacks {
	return extension.HostCallbacks{RunStage: r.runStage, Progress: r.progress}
}

/* register publishes only a validated invocation with fresh identity and capability. */
func (r *Router) register(i *invocation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.tokens[i.workflow.token] != nil || r.ids[i.result.InvocationID] != nil {
		return fmt.Errorf("scenario capability is already active")
	}
	r.tokens[i.workflow.token], r.ids[i.result.InvocationID] = i, i
	return nil
}

/* retire revokes admission, cancels owned work and waits before returning its evidence. */
func (r *Router) retire(i *invocation) {
	r.mu.Lock()
	delete(r.tokens, i.workflow.token)
	delete(r.ids, i.result.InvocationID)
	r.mu.Unlock()
	w := i.workflow
	w.mu.Lock()
	w.closed = true
	w.cancel()
	var done <-chan struct{}
	if w.busy {
		done = w.stageDone
	}
	w.mu.Unlock()
	if done != nil {
		<-done
	}
}

/* runStage resolves exact invocation and token ownership before core admission. */
func (r *Router) runStage(ctx context.Context, request extension.CoreRunRequest) (agent.RunResult, error) {
	r.mu.Lock()
	i := r.tokens[request.Token]
	r.mu.Unlock()
	if i == nil {
		return agent.RunResult{}, &agent.Failure{Code: agent.CodePermissionDenied, Message: "unknown or expired scenario capability"}
	}
	return i.runStage(ctx, request)
}

/* progress serializes nonterminal worker data and rejects late or malformed observations. */
func (r *Router) progress(ctx context.Context, progress extension.Progress) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(progress.Data) > extension.MaxValueBytes || !json.Valid(progress.Data) {
		return fmt.Errorf("scenario progress must contain valid bounded JSON")
	}
	r.mu.Lock()
	i := r.ids[progress.InvocationID]
	r.mu.Unlock()
	if i == nil {
		return &agent.Failure{Code: agent.CodePermissionDenied, Message: "progress refers to an inactive scenario"}
	}
	if i.observing.Load() {
		return &agent.Failure{Code: agent.CodeSessionBusy, Message: "a scenario observation is already being delivered"}
	}
	i.observeMu.Lock()
	defer i.observeMu.Unlock()
	i.workflow.mu.Lock()
	active := !i.workflow.closed && i.workflow.ctx.Err() == nil
	i.workflow.mu.Unlock()
	if !active {
		return &agent.Failure{Code: agent.CodePermissionDenied, Message: "progress refers to an inactive scenario"}
	}
	i.emitLocked(i.workflow.ctx, agent.Event{Kind: agent.EventScenarioProgress, Data: progress.Data})
	return nil
}
