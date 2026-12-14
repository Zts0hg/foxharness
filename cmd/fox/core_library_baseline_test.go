package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/internal/app"
	"github.com/Zts0hg/foxharness/internal/llmconfig"
	"github.com/Zts0hg/foxharness/internal/provider"
	"github.com/Zts0hg/foxharness/internal/schema"
	"github.com/Zts0hg/foxharness/internal/subagent"
	"github.com/Zts0hg/foxharness/internal/toolprotocol"
	"github.com/Zts0hg/foxharness/internal/tools"
	"github.com/Zts0hg/foxharness/internal/tui"
)

/* coreLibraryBaselineChildRunner supplies a controlled child terminal outcome
 * while retaining the actual command adapter under test. */
type coreLibraryBaselineChildRunner struct {
	result   *subagent.Result
	err      error
	requests []subagent.Request
}

/* Run records the forwarded child request and returns the configured outcome. */
func (r *coreLibraryBaselineChildRunner) Run(_ context.Context, request subagent.Request) (*subagent.Result, error) {
	r.requests = append(r.requests, request)
	return r.result, r.err
}

/* PermissionEnforced identifies the controlled runner's inherited boundary. */
func (*coreLibraryBaselineChildRunner) PermissionEnforced() bool { return true }

/* DelegationAllowed permits the controlled child invocation. */
func (*coreLibraryBaselineChildRunner) DelegationAllowed() bool { return true }

/* TestCoreLibraryBaselineRuntimeForkRunnerFailureProjection freezes the real
 * Fox adapter's failed/cancelled report, error identity and correlated request. */
func TestCoreLibraryBaselineRuntimeForkRunnerFailureProjection(t *testing.T) {
	for _, testCase := range []struct {
		name   string
		status subagent.OutcomeStatus
		err    error
	}{
		{name: "failed", status: subagent.OutcomeFailed, err: errors.New("controlled child failure")},
		{name: "cancelled", status: subagent.OutcomeCancelled, err: context.Canceled},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			outcome := &subagent.Result{
				InvocationID: "child-invocation",
				SessionID:    "child-session",
				RunID:        "child-run",
				Status:       testCase.status,
				Report:       "partial child report",
			}
			child := &coreLibraryBaselineChildRunner{result: outcome, err: testCase.err}
			runner := &runtimeForkRunner{runner: child, parentSessionID: "parent-session"}
			ctx := toolprotocol.WithToolCall(tools.WithRunContext(context.Background(), "parent-session", "parent-run"), "delegation-call")
			report, err := runner.Run(ctx, "controlled task", "general-purpose", []string{"read_file"})
			wantReport := "Subagent Invocation: child-invocation\nStatus: " + string(testCase.status) +
				"\nSession: child-session\nRun: child-run\n\nPartial Report:\npartial child report\n\nError:\n" + testCase.err.Error()
			if report != wantReport {
				t.Fatalf("failure report = %q, want %q", report, wantReport)
			}
			var outcomeErr *subagent.OutcomeError
			if !errors.Is(err, testCase.err) || !errors.As(err, &outcomeErr) || outcomeErr.Outcome != outcome {
				t.Fatalf("terminal error = %#v, want original cause and original typed outcome", err)
			}
			wantRequest := subagent.Request{
				ParentSessionID: "parent-session", ParentRunID: "parent-run",
				DelegationID: "delegation-call", Task: "controlled task",
				Agent: subagent.AgentGeneralPurpose, Depth: 1, AllowedTools: []string{"read_file"},
			}
			if len(child.requests) != 1 || !reflect.DeepEqual(child.requests[0], wantRequest) {
				t.Fatalf("forwarded requests = %#v, want one %#v", child.requests, wantRequest)
			}
		})
	}
	t.Run("failure_without_outcome", func(t *testing.T) {
		childErr := errors.New("child failed before an outcome")
		runner := &runtimeForkRunner{
			runner: &coreLibraryBaselineChildRunner{err: childErr}, parentSessionID: "parent-session",
		}
		report, err := runner.Run(context.Background(), "task", "", nil)
		var outcomeErr *subagent.OutcomeError
		if report != "" || err != childErr || errors.As(err, &outcomeErr) {
			t.Fatalf("failure without outcome = %q/%#v, want empty report and unchanged cause", report, err)
		}
	})
}

/* coreLibraryBaselineTUIObservation is one immutable foreground request. */
type coreLibraryBaselineTUIObservation struct {
	model  string
	effort string
}

/* coreLibraryBaselineTUIRecorder retains request identity across asynchronous
 * extraction calls and provides an explicit foreground-run readiness barrier. */
type coreLibraryBaselineTUIRecorder struct {
	mu           sync.Mutex
	observations map[string][]coreLibraryBaselineTUIObservation
	entered      chan struct{}
	release      chan struct{}
}

/* coreLibraryBaselineTUIProvider makes two controlled foreground turns while
 * preserving the model identity selected by the real composition factory. */
type coreLibraryBaselineTUIProvider struct {
	model    string
	recorder *coreLibraryBaselineTUIRecorder
}

/* Generate delegates to the options-aware controlled provider. */
func (p *coreLibraryBaselineTUIProvider) Generate(ctx context.Context, messages []schema.Message, definitions []schema.ToolDefinition) (*provider.GenerateResponse, error) {
	return p.GenerateWithOptions(ctx, messages, definitions, provider.GenerateOptions{})
}

/* GenerateWithOptions records per-input requests before its explicit barrier;
 * background calls cannot overwrite observations of either foreground run. */
func (p *coreLibraryBaselineTUIProvider) GenerateWithOptions(ctx context.Context, messages []schema.Message, _ []schema.ToolDefinition, options provider.GenerateOptions) (*provider.GenerateResponse, error) {
	prompt := lastDirectUserMessage(messages)
	if prompt == "core-library-in-flight" || prompt == "core-library-next" {
		p.recorder.mu.Lock()
		p.recorder.observations[prompt] = append(p.recorder.observations[prompt], coreLibraryBaselineTUIObservation{
			model: p.model, effort: options.Effort,
		})
		call := len(p.recorder.observations[prompt])
		p.recorder.mu.Unlock()
		if prompt == "core-library-in-flight" && call == 1 {
			close(p.recorder.entered)
			select {
			case <-p.recorder.release:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			return &provider.GenerateResponse{Message: &schema.Message{
				Role: schema.RoleAssistant,
				ToolCalls: []schema.ToolCall{{
					ID: "baseline-read", Name: "read_file", Arguments: []byte("{\"path\":\"baseline.txt\"}"),
				}},
			}}, nil
		}
	}
	return &provider.GenerateResponse{Message: &schema.Message{
		Role: schema.RoleAssistant, Content: "done:" + p.model + ":" + prompt,
	}}, nil
}

/* TestCoreLibraryBaselineTUIInFlightModelAndEffort freezes real composition
 * selection across turns while defaults are changed during the first turn. */
func TestCoreLibraryBaselineTUIInFlightModelAndEffort(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	workDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workDir, "baseline.txt"), []byte("controlled content\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	recorder := &coreLibraryBaselineTUIRecorder{
		observations: make(map[string][]coreLibraryBaselineTUIObservation),
		entered:      make(chan struct{}),
		release:      make(chan struct{}),
	}
	config := foxConfig{
		WorkDir: workDir, Model: "model-a", EffortOverride: "high", MaxTurns: 3,
		ResolvedLLM: llmconfig.ResolvedConfig{Protocol: "openai", BaseURL: "https://example.test", Model: "model-a"},
	}
	startup, err := newTUIStartupWithProviderFactory(ctx, config, tui.Interactions{
		Permissions: denyPermissionPort{}, Questions: cancelQuestionPort{}, PlanReview: cancelPlanPort{},
	}, func(config llmconfig.ResolvedConfig) (provider.LLMProvider, error) {
		return &coreLibraryBaselineTUIProvider{model: config.Model, recorder: recorder}, nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		cancel()
		closeCtx, closeCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer closeCancel()
		if err := startup.Close(closeCtx); err != nil {
			t.Errorf("close controlled TUI startup: %v", err)
		}
	}()
	type completion struct {
		outcome *app.RunOutcome
		err     error
	}
	completed := make(chan completion, 1)
	go func() {
		outcome, err := startup.Application.Run(ctx, app.RunCommand{Prompt: "core-library-in-flight"}, nil)
		completed <- completion{outcome: outcome, err: err}
	}()
	select {
	case <-recorder.entered:
	case <-ctx.Done():
		t.Fatal("foreground request did not reach the controlled barrier")
	}
	startup.Application.UpdateEffort(ctx, app.EffortCommand{Effort: "low"})
	state, err := startup.Application.UpdateModel(ctx, app.ModelCommand{Model: "model-b"})
	if err != nil || state.Model != "model-b" || state.Effort != "low" {
		t.Fatalf("future defaults = %#v/%v, want model-b/low", state, err)
	}
	close(recorder.release)
	select {
	case first := <-completed:
		if first.err != nil || first.outcome == nil || first.outcome.FinalMessage != "done:model-a:core-library-in-flight" {
			t.Fatalf("in-flight run = %#v/%v, want original model completion", first.outcome, first.err)
		}
	case <-ctx.Done():
		t.Fatal("in-flight run did not complete after releasing its barrier")
	}
	second, err := startup.Application.Run(ctx, app.RunCommand{Prompt: "core-library-next"}, nil)
	if err != nil || second == nil || second.FinalMessage != "done:model-b:core-library-next" {
		t.Fatalf("next run = %#v/%v, want updated model completion", second, err)
	}
	recorder.mu.Lock()
	firstObservations := append([]coreLibraryBaselineTUIObservation(nil), recorder.observations["core-library-in-flight"]...)
	secondObservations := append([]coreLibraryBaselineTUIObservation(nil), recorder.observations["core-library-next"]...)
	recorder.mu.Unlock()
	wantFirst := []coreLibraryBaselineTUIObservation{
		{model: "model-a", effort: "high"},
		{model: "model-a", effort: "high"},
	}
	wantSecond := []coreLibraryBaselineTUIObservation{{model: "model-b", effort: "low"}}
	if !reflect.DeepEqual(firstObservations, wantFirst) || !reflect.DeepEqual(secondObservations, wantSecond) {
		t.Fatalf("foreground observations = %#v / %#v, want %#v / %#v", firstObservations, secondObservations, wantFirst, wantSecond)
	}
}
