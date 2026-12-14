package scenarioexec

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
	"github.com/Zts0hg/foxharness/internal/schema"
)

/* Worker is the existing process transport's narrow workflow invocation port. */
type Worker interface {
	/* Invoke returns supplemental worker JSON and preserves transport/execution failure. */
	Invoke(context.Context, extension.Invocation) (json.RawMessage, error)
}

/* invocationKey carries scenario attribution without exposing execution authority. */
type invocationKey struct{}

/* InvocationID returns optional attribution for new tool adapters on a bound stage context. */
func InvocationID(ctx context.Context) string {
	id, _ := ctx.Value(invocationKey{}).(string)
	return id
}

/* workflowState freezes one stage capability and owns serial callback admission. */
type workflowState struct {
	ctx          context.Context
	cancel       context.CancelFunc
	token        string
	options      agent.RunOptions
	instructions string
	mu           sync.Mutex
	busy, closed bool
	stageDone    chan struct{}
	failure      error
}

/* executeWorkflow validates before worker effects and waits for all admitted stage evidence. */
func (i *invocation) executeWorkflow(ctx context.Context, entry Entry, request agent.ScenarioRequest) error {
	if len(request.Arguments) > extension.MaxValueBytes || !json.Valid(request.Arguments) || bytes.TrimSpace(request.Arguments)[0] != '{' {
		return i.fail(fmt.Errorf("worker arguments must be a JSON object of at most 1 MiB"), agent.CodeInvalidArguments, "arguments")
	}
	arguments := bytes.TrimSpace(request.Arguments)
	if entry.Schema == nil || entry.Worker == nil || i.binding.Router == nil || i.binding.Run == nil || i.binding.SessionID == "" {
		return i.fail(fmt.Errorf("worker execution binding is unavailable"), agent.CodeEntryUnavailable, "worker")
	}
	if _, err := schema.CheckToolArgumentKeys(arguments); err != nil {
		return i.fail(err, agent.CodeInvalidArguments, "arguments")
	}
	if err := entry.Schema.Validate(arguments); err != nil {
		return i.fail(err, agent.CodeInvalidArguments, "arguments")
	}
	options, err := effectiveOptions(i.binding.Options, entry.Options, request.Options, nil, "")
	if err == nil && i.binding.ResolveOptions != nil {
		options, err = i.binding.ResolveOptions(ctx, cloneOptions(options))
	}
	if err != nil {
		return i.fail(err, agent.CodeInvalidArguments, "options")
	}
	if i.binding.ValidateOptions == nil {
		return i.fail(fmt.Errorf("scenario option validation is unavailable"), agent.CodeInvalidConfiguration, "options")
	}
	if err := i.binding.ValidateOptions(ctx, cloneOptions(options)); err != nil {
		return i.fail(err, agent.CodeInvalidArguments, "options")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	operation, cancel := context.WithCancel(ctx)
	if options.Timeout != nil {
		cancel()
		operation, cancel = context.WithTimeout(ctx, *options.Timeout)
	}
	i.workflow = &workflowState{ctx: operation, cancel: cancel, token: rand.Text(), options: cloneOptions(options), instructions: entry.Instructions}
	defer cancel()
	if err := i.binding.Router.register(i); err != nil {
		return err
	}
	output, workerErr := entry.Worker.Invoke(operation, extension.Invocation{InvocationID: i.result.InvocationID, SessionID: i.binding.SessionID, Entry: entry.Info.Name, Token: i.workflow.token, Arguments: slices.Clone(arguments), Options: cloneOptions(options)})
	i.binding.Router.retire(i)
	i.result.Output = slices.Clone(output)
	if len(output) != 0 && !json.Valid(output) {
		workerErr = errors.Join(workerErr, fmt.Errorf("worker output is not valid JSON"))
	}
	i.workflow.mu.Lock()
	stageErr := i.workflow.failure
	i.workflow.mu.Unlock()
	return errors.Join(stageErr, workerErr)
}

/* runStage admits one callback and preserves a failed/cancelled stage even when a worker catches its error. */
func (i *invocation) runStage(ctx context.Context, request extension.CoreRunRequest) (agent.RunResult, error) {
	w := i.workflow
	w.mu.Lock()
	if request.Token != w.token || request.InvocationID != i.result.InvocationID || w.closed || w.ctx.Err() != nil {
		w.mu.Unlock()
		return agent.RunResult{}, &agent.Failure{Code: agent.CodePermissionDenied, Message: "unknown or expired scenario capability"}
	}
	if w.busy || i.observing.Load() {
		w.mu.Unlock()
		return agent.RunResult{}, &agent.Failure{Code: agent.CodeSessionBusy, Message: "a scenario stage is already executing"}
	}
	w.busy, w.stageDone = true, make(chan struct{})
	done := w.stageDone
	w.mu.Unlock()
	defer func() { w.mu.Lock(); w.busy = false; close(done); w.mu.Unlock() }()
	operation, cancel := context.WithCancel(w.ctx)
	defer cancel()
	stop := context.AfterFunc(ctx, cancel)
	defer stop()
	if err := errors.Join(ctx.Err(), operation.Err()); err != nil {
		return agent.RunResult{}, i.recordStageError(err)
	}
	options, err := narrowedStage(w.options, request.Request.Options)
	if err != nil {
		return agent.RunResult{}, i.recordStageError(i.fail(err, agent.CodeInvalidArguments, "stage_options"))
	}
	if strings.TrimSpace(request.Request.Prompt) == "" {
		return agent.RunResult{}, i.recordStageError(i.fail(fmt.Errorf("stage prompt is required"), agent.CodeInvalidArguments, "stage_arguments"))
	}
	if err := i.binding.ValidateOptions(operation, cloneOptions(options)); err != nil {
		return agent.RunResult{}, i.recordStageError(i.fail(err, agent.CodeInvalidArguments, "stage_options"))
	}
	if err := operation.Err(); err != nil {
		return agent.RunResult{}, i.recordStageError(err)
	}
	stage := agent.RunRequest{Prompt: supplement(w.instructions, request.Request.Prompt), DisplayPrompt: request.Request.DisplayPrompt, Options: options}
	i.emit(operation, agent.Event{Kind: agent.EventStageStarted})
	result, runErr := i.binding.Run(operation, stage, agent.ObserverFunc(i.emit))
	if result.RunID != "" {
		i.retainRun(result)
	}
	i.emit(operation, agent.Event{Kind: agent.EventStageCompleted, SessionID: result.SessionID, RunID: result.RunID, Failure: result.Failure})
	runErr = errors.Join(runErr, operation.Err())
	if runErr == nil && result.Status != agent.StatusSucceeded {
		if result.Failure != nil {
			runErr = result.Failure
		} else {
			code := agent.CodeExecutionFailed
			if result.Status == agent.StatusCancelled {
				code = agent.CodeCancelled
			}
			runErr = &agent.Failure{Code: code, Message: "core stage did not succeed", SessionID: result.SessionID, RunID: result.RunID}
		}
	}
	return copyRun(result), i.recordStageError(runErr)
}

/* recordStageError retains the first unsuccessful stage independently of worker output. */
func (i *invocation) recordStageError(err error) error {
	if err == nil {
		return nil
	}
	i.workflow.mu.Lock()
	if i.workflow.failure == nil {
		i.workflow.failure = err
	}
	i.workflow.mu.Unlock()
	return err
}
