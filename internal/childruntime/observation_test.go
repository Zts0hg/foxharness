package childruntime

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/Zts0hg/vulpine/internal/engine"
	"github.com/Zts0hg/vulpine/internal/provider"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/schema"
	"github.com/Zts0hg/vulpine/internal/slash"
	"github.com/Zts0hg/vulpine/internal/subagent"
)

/* childModelFunc provides one deterministic model boundary. */
type childModelFunc func(context.Context, []schema.Message, []schema.ToolDefinition) (*provider.GenerateResponse, error)

/* Generate delegates a model invocation to its test-owned behavior. */
func (f childModelFunc) Generate(ctx context.Context, messages []schema.Message, definitions []schema.ToolDefinition) (*provider.GenerateResponse, error) {
	return f(ctx, messages, definitions)
}

/* childCleanupFunc injects an error after the actual process supervisor finishes. */
type childCleanupFunc func(context.Context) error

/* Cleanup executes the controlled terminal cleanup step. */
func (f childCleanupFunc) Cleanup(ctx context.Context) error { return f(ctx) }

/* TestChildObservationRetainsCanonicalOutcomeAndLiveFacts covers T020-S01. */
func TestChildObservationRetainsCanonicalOutcomeAndLiveFacts(t *testing.T) {
	model := childModelFunc(func(context.Context, []schema.Message, []schema.ToolDefinition) (*provider.GenerateResponse, error) {
		return &provider.GenerateResponse{Message: &schema.Message{Role: schema.RoleAssistant, Content: "child report"}, Usage: schema.Usage{InputTokens: 23, OutputTokens: 7}}, nil
	})
	runner := New(Config{Provider: model, HomeDir: t.TempDir(), WorkDir: t.TempDir(), ParentProfile: CLIExec})
	var result vulpineruntime.ChildRunResult
	var outer error
	var facts []vulpineruntime.RuntimeFact
	completed := 0
	ctx := WithChildObservation(context.Background(), ChildObservation{Observer: vulpineruntime.RunObserverFunc(func(_ context.Context, fact vulpineruntime.RuntimeFact) {
		if completed != 0 {
			t.Error("fact after terminal adapter result")
		}
		facts = append(facts, fact)
	}), Completed: func(value vulpineruntime.ChildRunResult, err error) { result = value; outer = err; completed++ }})
	legacy, err := runner.Run(ctx, subagent.Request{ParentSessionID: "parent", ParentRunID: "run", DelegationID: "delegation", Task: "inspect", Depth: 1})
	if err != nil || outer != nil || completed != 1 || legacy.Report != "child report" || result.Runtime.RunID == "" || string(result.Runtime.RunID) != legacy.RunID || result.Runtime.CommittedMessage != "child report" || result.Runtime.Outcome.FinalMessage != "child report" || result.Runtime.Outcome.Usage.InputTokens != 23 || result.Runtime.Outcome.Usage.OutputTokens != 7 {
		t.Fatalf("canonical=%+v legacy=%+v errors=%v/%v", result, legacy, err, outer)
	}
	if len(facts) < 2 || facts[0].Fact.Kind != engine.FactRunStarted || facts[len(facts)-1].Fact.Kind != engine.FactRunCompleted {
		t.Fatalf("live facts=%+v", facts)
	}
	sequence := 0
	for _, fact := range facts {
		if fact.RunID != result.RunID || fact.SessionID != result.SessionID || fact.Fact.Sequence <= sequence {
			t.Fatalf("uncorrelated fact=%+v", fact)
		}
		sequence = fact.Fact.Sequence
	}
}

/* TestChildObservationCopiesArtifactAndWarningEvidence retains optional canonical values. */
func TestChildObservationCopiesArtifactAndWarningEvidence(t *testing.T) {
	marker := errors.New("outer failure")
	original := vulpineruntime.ChildRunResult{Runtime: vulpineruntime.RunResult{RunID: "known", ArtifactPaths: []string{"known/artifact"}, Warnings: []vulpineruntime.RunWarning{{Sink: "sink", Operation: "operation", Error: "warning"}}, Outcome: engine.RunOutcome{Partial: true, Err: marker}}}
	observation := ChildObservation{Completed: func(result vulpineruntime.ChildRunResult, err error) {
		if result.Runtime.RunID != "known" || !result.Runtime.Outcome.Partial || !errors.Is(result.Runtime.Outcome.Err, marker) || !errors.Is(err, marker) || len(result.Runtime.ArtifactPaths) != 1 || result.Runtime.ArtifactPaths[0] != "known/artifact" || len(result.Runtime.Warnings) != 1 || result.Runtime.Warnings[0].Error != "warning" {
			t.Fatalf("incomplete evidence=%+v %v", result, err)
		}
		result.Runtime.ArtifactPaths[0] = "changed"
		result.Runtime.Warnings[0].Error = "changed"
	}}
	observation.complete(original, marker)
	if original.Runtime.ArtifactPaths[0] != "known/artifact" || original.Runtime.Warnings[0].Error != "warning" {
		t.Fatal("observer changed canonical slices")
	}
}

/* TestChildObservationRetainsFailuresAfterModelCompletion covers T020-S02. */
func TestChildObservationRetainsFailuresAfterModelCompletion(t *testing.T) {
	for _, mode := range []string{"model", "cancel", "cleanup"} {
		t.Run(mode, func(t *testing.T) {
			marker := errors.New("controlled " + mode + " failure")
			config := Config{Provider: &captureProvider{}, HomeDir: t.TempDir(), WorkDir: t.TempDir(), ParentProfile: CLIExec}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if mode == "model" {
				config.Provider = childModelFunc(func(context.Context, []schema.Message, []schema.ToolDefinition) (*provider.GenerateResponse, error) {
					return nil, marker
				})
			}
			if mode == "cancel" {
				config.Provider = childModelFunc(func(ctx context.Context, _ []schema.Message, _ []schema.ToolDefinition) (*provider.GenerateResponse, error) {
					cancel()
					<-ctx.Done()
					return nil, ctx.Err()
				})
			}
			runner := New(config)
			if mode == "cleanup" {
				runner.wrapCleanup = func(cleanup vulpineruntime.ChildCleanup) vulpineruntime.ChildCleanup {
					return childCleanupFunc(func(ctx context.Context) error { return errors.Join(cleanup.Cleanup(ctx), marker) })
				}
			}
			var captured vulpineruntime.ChildRunResult
			var observedErr error
			count := 0
			ctx = WithChildObservation(ctx, ChildObservation{Completed: func(result vulpineruntime.ChildRunResult, err error) { captured = result; observedErr = err; count++ }})
			legacy, err := runner.Run(ctx, subagent.Request{ParentSessionID: "parent", ParentRunID: "run", Task: "inspect", Depth: 1})
			if err == nil || observedErr == nil || count != 1 || captured.RunID == "" || captured.Runtime.RunID != captured.RunID || captured.Runtime.Outcome.Err == nil || legacy.RunID != string(captured.RunID) {
				t.Fatalf("lost failed canonical result=%+v legacy=%+v %v/%v", captured, legacy, err, observedErr)
			}
			if mode == "cancel" {
				if captured.Status != vulpineruntime.ChildCancelled || !errors.Is(observedErr, context.Canceled) {
					t.Fatalf("cancelled=%+v %v", captured, observedErr)
				}
			} else if !errors.Is(observedErr, marker) {
				t.Fatalf("cause lost: %v", observedErr)
			}
			if mode == "cleanup" && (captured.Status != vulpineruntime.ChildFailed || captured.Runtime.Outcome.FinalMessage != "child report" || !captured.Runtime.Outcome.Partial || captured.Report != "child report") {
				t.Fatalf("cleanup relabeled successful model outcome: %+v", captured)
			}
		})
	}
}

/* TestChildObservationsAreLocalAndDoNotInventRejectedRuns covers T020-S03. */
func TestChildObservationsAreLocalAndDoNotInventRejectedRuns(t *testing.T) {
	model := childModelFunc(func(context.Context, []schema.Message, []schema.ToolDefinition) (*provider.GenerateResponse, error) {
		return &provider.GenerateResponse{Message: &schema.Message{Role: schema.RoleAssistant, Content: "complete"}}, nil
	})
	runner := New(Config{Provider: model, HomeDir: t.TempDir(), WorkDir: t.TempDir(), ParentProfile: CLIExec})
	var group sync.WaitGroup
	for _, parent := range []string{"first", "second"} {
		group.Add(1)
		go func() {
			defer group.Done()
			var observed vulpineruntime.ChildRunResult
			count := 0
			ctx := WithChildObservation(context.Background(), ChildObservation{Completed: func(result vulpineruntime.ChildRunResult, _ error) { observed = result; count++ }})
			legacy, err := runner.Run(ctx, subagent.Request{ParentSessionID: parent, ParentRunID: parent + "-run", Task: "inspect", Depth: 1})
			if err != nil || count != 1 || string(observed.ParentSessionID) != parent || string(observed.RunID) != legacy.RunID {
				t.Errorf("crossed observation=%+v legacy=%+v %v", observed, legacy, err)
			}
		}()
	}
	group.Wait()
	var rejected vulpineruntime.ChildRunResult
	var rejection error
	ctx := WithChildObservation(context.Background(), ChildObservation{Completed: func(result vulpineruntime.ChildRunResult, err error) { rejected = result; rejection = err }})
	_, err := runner.Run(ctx, subagent.Request{ParentSessionID: "parent", ParentRunID: "run", Task: "nested", Depth: 2})
	if err == nil || rejection == nil || rejected.Status != vulpineruntime.ChildRejected || rejected.RunID != "" || rejected.Runtime.RunID != "" || rejected.ParentSessionID != "parent" {
		t.Fatalf("rejected result invented work: %+v %v/%v", rejected, err, rejection)
	}
}

/* TestObservedForkUsesFrozenBindingAndRunsOnce covers T020-S01/S04 through slash. */
func TestObservedForkUsesFrozenBindingAndRunsOnce(t *testing.T) {
	work := t.TempDir()
	config := Config{Provider: &captureProvider{}, HomeDir: t.TempDir(), WorkDir: work, ParentProfile: CLIExec, Model: "frozen-model"}
	var captured vulpineruntime.ChildRunResult
	count := 0
	fork := NewForkRunner(config, ForkBinding{ParentSessionID: "frozen-session", ParentRunID: "frozen-run", DelegationID: "invocation"}, ChildObservation{Completed: func(result vulpineruntime.ChildRunResult, _ error) { captured = result; count++ }})
	config.Model = "future-model"
	config.Provider = nil
	executor := slash.NewExecutor(slash.WithWorkDir(work), slash.WithForkRunner(fork))
	plan, err := executor.PlanArguments(&slash.Command{Content: "task", Frontmatter: slash.Frontmatter{Context: "fork", Hooks: &slash.FrontmatterHooks{After: "printf once >> hook.log"}}}, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	result, err := executor.ExecutePrepared(context.Background(), plan)
	if err != nil || !result.Fork || result.Content != "child report" || result.AfterHook != nil || count != 1 || captured.ParentSessionID != "frozen-session" || captured.ParentRunID != "frozen-run" {
		t.Fatalf("fork=%+v child=%+v count=%d %v", result, captured, count, err)
	}
	data, err := os.ReadFile(filepath.Join(work, "hook.log"))
	if err != nil || string(data) != "once" {
		t.Fatalf("hook=%q %v", data, err)
	}
}
