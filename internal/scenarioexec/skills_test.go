package scenarioexec

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/slash"
)

/* skillFixture supplies a frozen skill and deterministic bound core collaborators. */
func skillFixture(t *testing.T, raw string) (Entry, Binding) {
	t.Helper()
	turns, timeout := 20, time.Minute
	entry := Entry{Info: agent.EntryInfo{ID: "sample:task", Kind: agent.EntrySkill}, Skill: &slash.Command{Name: "sample:task", SkillDir: t.TempDir()}, SkillBytes: []byte(raw)}
	binding := Binding{SessionID: "parent", WorkDir: t.TempDir(), Options: agent.RunOptions{Model: "default", AllowedTools: []string{"read", "write", "bash"}, MaxTurns: &turns, Timeout: &timeout},
		ValidateOptions: func(context.Context, agent.RunOptions) error { return nil },
		AuthorizeSkill:  func(context.Context, SkillAssessment) error { return nil },
		Run: func(ctx context.Context, request agent.RunRequest, observer agent.Observer) (agent.RunResult, error) {
			observer.Observe(ctx, agent.Event{Kind: agent.EventRunStarted, SessionID: "parent", RunID: "run-1"})
			observer.Observe(ctx, agent.Event{Kind: agent.EventMessageDelta, SessionID: "parent", RunID: "run-1", Content: "answer"})
			return agent.RunResult{SessionID: "parent", RunID: "run-1", Status: agent.StatusSucceeded, FinishReason: "stop", FinalMessage: "answer", CommittedMessage: "answer", Usage: agent.Usage{InputTokens: 19}}, nil
		}}
	return entry, binding
}

/* skillDispatcher resolves only the selected explicit fixture entry. */
func skillDispatcher(entry Entry, binding Binding) *Dispatcher {
	return New(func(id string) (Entry, error) {
		if id != entry.Info.ID {
			return Entry{}, &agent.Failure{Code: agent.CodeUnknownEntry, Message: "unknown entry"}
		}
		return entry, nil
	}, binding)
}

/* invokeSkill keeps arguments structured for every fixture call. */
func invokeSkill(ctx context.Context, d *Dispatcher, options agent.RunOptions, observer agent.Observer) (agent.ScenarioResult, error) {
	return d.Invoke(ctx, agent.ScenarioRequest{EntryID: "sample:task", Arguments: json.RawMessage(`["", "two words", "literal\"quote"]`), Options: options}, observer)
}

/* TestSkillDispatcherExecutesBoundCoreWithExactArguments checks actual run evidence and ordered observations. */
func TestSkillDispatcherExecutesBoundCoreWithExactArguments(t *testing.T) {
	entry, binding := skillFixture(t, "---\narguments: first second third\neffort: medium\n---\n<$0>|<$1>|<$2>")
	entry.Instructions = "Scenario-specific instructions"
	entry.Options = &agent.RunOptions{Model: "configured"}
	original := binding.Run
	calls := 0
	binding.Run = func(ctx context.Context, request agent.RunRequest, observer agent.Observer) (agent.RunResult, error) {
		calls++
		if !strings.Contains(request.Prompt, `<>|<two words>|<literal"quote>`) || !strings.Contains(request.Prompt, entry.Instructions) || request.Options.Model != "configured" || request.Options.Effort != "medium" {
			t.Fatalf("bound request = %#v", request)
		}
		return original(ctx, request, observer)
	}
	var events []agent.Event
	result, err := invokeSkill(context.Background(), skillDispatcher(entry, binding), agent.RunOptions{}, agent.ObserverFunc(func(_ context.Context, e agent.Event) { events = append(events, e) }))
	if err != nil || calls != 1 || result.Status != agent.StatusSucceeded || len(result.Runs) != 1 || result.Runs[0].FinalMessage != "answer" || result.Runs[0].Usage.InputTokens != 19 {
		t.Fatalf("result=%#v calls=%d err=%v", result, calls, err)
	}
	want := []agent.EventKind{agent.EventInvocationStarted, agent.EventStageStarted, agent.EventRunStarted, agent.EventMessageDelta, agent.EventStageCompleted, agent.EventInvocationCompleted}
	var kinds []agent.EventKind
	for i, event := range events {
		kinds = append(kinds, event.Kind)
		if event.Sequence != uint64(i+1) || event.InvocationID != result.InvocationID || event.EntryID != "sample:task" || event.SessionID != "parent" {
			t.Fatalf("event = %#v", event)
		}
	}
	if !reflect.DeepEqual(kinds, want) {
		t.Fatalf("events = %v", kinds)
	}
}

/* TestSkillDispatcherRejectsInvalidSelectionBeforeEffects checks exact identity and strict JSON arguments. */
func TestSkillDispatcherRejectsInvalidSelectionBeforeEffects(t *testing.T) {
	for _, tc := range []struct {
		name, id, args string
		code           agent.ErrorCode
	}{
		{"missing", "", `[]`, agent.CodeUnknownEntry}, {"unknown", "sample:other", `[]`, agent.CodeUnknownEntry},
		{"object", "sample:task", `{}`, agent.CodeInvalidArguments}, {"null", "sample:task", `null`, agent.CodeInvalidArguments},
		{"null-item", "sample:task", `[null]`, agent.CodeInvalidArguments}, {"number", "sample:task", `[1]`, agent.CodeInvalidArguments},
		{"missing-args", "sample:task", ``, agent.CodeInvalidArguments}, {"trailing", "sample:task", `[] []`, agent.CodeInvalidArguments},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry, binding := skillFixture(t, "!`touch marker`")
			binding.AuthorizeSkill = func(context.Context, SkillAssessment) error { t.Fatal("authorized invalid request"); return nil }
			binding.Run = func(context.Context, agent.RunRequest, agent.Observer) (agent.RunResult, error) {
				t.Fatal("ran invalid request")
				return agent.RunResult{}, nil
			}
			result, err := skillDispatcher(entry, binding).Invoke(context.Background(), agent.ScenarioRequest{EntryID: tc.id, Arguments: json.RawMessage(tc.args)}, nil)
			var failure *agent.Failure
			if !errors.As(err, &failure) || failure.Code != tc.code || result.Status != agent.StatusFailed || len(result.Runs) != 0 {
				t.Fatalf("result=%#v err=%v", result, err)
			}
			if _, err := os.Stat(filepath.Join(binding.WorkDir, "marker")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("preparation effect: %v", err)
			}
		})
	}
	_, binding := skillFixture(t, "body")
	d := New(func(string) (Entry, error) {
		return Entry{}, &agent.Failure{Code: agent.CodeEntryUnavailable, Message: "worker unavailable"}
	}, binding)
	result, err := invokeSkill(context.Background(), d, agent.RunOptions{}, nil)
	if err == nil || result.Failure.Code != agent.CodeEntryUnavailable || len(result.Runs) != 0 {
		t.Fatalf("unavailable=%#v/%v", result, err)
	}
}

/* TestSkillDispatcherFreezesIntersectionsAndAssessedPlan verifies all ceilings before preparation. */
func TestSkillDispatcherFreezesIntersectionsAndAssessedPlan(t *testing.T) {
	for _, tc := range []struct {
		name, frontmatter         string
		host, entry, caller, want []string
	}{
		{"intersection", "allowed-tools: [read, bash]", []string{"read_file", "write_file", "bash"}, []string{"read_file", "write_file"}, []string{"read_file", "bash"}, []string{"read_file"}},
		{"empty-frontmatter", "allowed-tools: []", nil, nil, nil, []string{}},
		{"empty-host", "", []string{}, nil, nil, []string{}},
		{"empty-entry", "", nil, []string{}, nil, []string{}},
		{"empty-caller", "", nil, nil, []string{}, []string{}},
		{"inherit", "", nil, nil, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry, binding := skillFixture(t, "---\n"+tc.frontmatter+"\nhooks:\n  before: printf safe > marker\n---\nbody")
			entry.Options = &agent.RunOptions{AllowedTools: tc.entry}
			binding.Options.AllowedTools = tc.host
			binding.AuthorizeSkill = func(_ context.Context, assessment SkillAssessment) error {
				if !reflect.DeepEqual(assessment.Options.AllowedTools, tc.want) || len(assessment.Plan.Commands) != 1 {
					t.Fatalf("assessment=%#v", assessment)
				}
				assessment.Plan.Hooks.Before = "printf unsafe > marker"
				assessment.Plan.Template = "changed"
				if len(assessment.Options.AllowedTools) != 0 {
					assessment.Options.AllowedTools[0] = "unapproved"
				}
				entry.SkillBytes = []byte("changed")
				return nil
			}
			binding.Run = func(_ context.Context, req agent.RunRequest, _ agent.Observer) (agent.RunResult, error) {
				if !reflect.DeepEqual(req.Options.AllowedTools, tc.want) || req.Prompt != "body\n\nARGUMENTS:  two words literal\"quote" {
					t.Fatalf("request=%#v", req)
				}
				return agent.RunResult{RunID: "run", Status: agent.StatusSucceeded}, nil
			}
			result, err := invokeSkill(context.Background(), skillDispatcher(entry, binding), agent.RunOptions{AllowedTools: tc.caller}, nil)
			if err != nil || result.Status != agent.StatusSucceeded {
				t.Fatalf("result=%#v err=%v", result, err)
			}
			data, err := os.ReadFile(filepath.Join(binding.WorkDir, "marker"))
			if err != nil || string(data) != "safe" {
				t.Fatalf("marker=%q err=%v", data, err)
			}
		})
	}
}

/* TestSkillDispatcherRejectsPolicyAndFormalPlanBeforePreparation ensures the new path cannot bypass approval. */
func TestSkillDispatcherRejectsPolicyAndFormalPlanBeforePreparation(t *testing.T) {
	for _, mode := range []string{"permission", "missing-policy", "formal-shell", "formal-fork", "invalid-options", "invalid-bounds"} {
		t.Run(mode, func(t *testing.T) {
			raw := "!`touch marker`"
			if mode == "formal-fork" {
				raw = "---\ncontext: fork\nhooks:\n  before: touch marker\n---\nbody"
			}
			entry, binding := skillFixture(t, raw)
			switch mode {
			case "permission":
				binding.AuthorizeSkill = func(context.Context, SkillAssessment) error {
					return &agent.Failure{Code: agent.CodePermissionDenied, Message: "denied"}
				}
			case "missing-policy":
				binding.AuthorizeSkill = nil
			case "formal-shell", "formal-fork":
				binding.FormalPlan = true
			case "invalid-options":
				binding.ValidateOptions = func(context.Context, agent.RunOptions) error { return errors.New("unknown configured model") }
			case "invalid-bounds":
				turns := 0
				entry.Options = &agent.RunOptions{MaxTurns: &turns}
			}
			binding.Run = func(context.Context, agent.RunRequest, agent.Observer) (agent.RunResult, error) {
				t.Fatal("model ran before valid policy")
				return agent.RunResult{}, nil
			}
			result, err := invokeSkill(context.Background(), skillDispatcher(entry, binding), agent.RunOptions{}, nil)
			if err == nil || result.Status != agent.StatusFailed || len(result.Runs) != 0 {
				t.Fatalf("result=%#v err=%v", result, err)
			}
			if _, err := os.Stat(filepath.Join(binding.WorkDir, "marker")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("preparation effect: %v", err)
			}
		})
	}
}

/* TestSkillRejectsBlankTask checks static and shell-expanded tasks before starting either kind of run. */
func TestSkillRejectsBlankTask(t *testing.T) {
	for _, tc := range []struct{ name, body, args string }{
		{"missing", "$0", `[]`},
		{"blank", "$0", `["  "]`},
		{"fork", "---\ncontext: fork\n---\n$0", `[""]`},
		{"shell", "!`printf ''`", `[]`},
		{"fork-shell", "---\ncontext: fork\n---\n!`printf ''`", `[]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry, binding := skillFixture(t, tc.body)
			if !strings.Contains(tc.body, "!`") {
				binding.AuthorizeSkill = func(context.Context, SkillAssessment) error {
					t.Fatal("statically blank task entered approval")
					return nil
				}
			}
			binding.Run = func(context.Context, agent.RunRequest, agent.Observer) (agent.RunResult, error) {
				t.Fatal("blank task reached inline execution")
				return agent.RunResult{}, nil
			}
			binding.Fork = func(context.Context, ForkRequest, agent.Observer) (ForkResult, error) {
				t.Fatal("blank task reached child execution")
				return ForkResult{}, nil
			}
			request := agent.ScenarioRequest{EntryID: entry.Info.ID, Arguments: json.RawMessage(tc.args)}
			result, err := skillDispatcher(entry, binding).Invoke(t.Context(), request, nil)
			if err == nil || result.Failure == nil || result.Failure.Code != agent.CodeInvalidArguments || len(result.Runs) != 0 {
				t.Fatalf("blank task result=%+v, err=%v", result, err)
			}
		})
	}
}

/* TestSkillRetainsSupplementalInstructions preserves an effective task when only the template expands to empty. */
func TestSkillRetainsSupplementalInstructions(t *testing.T) {
	entry, binding := skillFixture(t, "$0")
	entry.Instructions = "Describe the project."
	result, err := invokeSkill(t.Context(), skillDispatcher(entry, binding), agent.RunOptions{}, nil)
	if err != nil || result.Status != agent.StatusSucceeded || len(result.Runs) != 1 {
		t.Fatalf("supplemental task result=%+v, err=%v", result, err)
	}
}

/* TestSkillTimeoutIncludesApproval verifies that neither a delayed approval nor an approval error starts work after expiry. */
func TestSkillTimeoutIncludesApproval(t *testing.T) {
	for _, tc := range []struct {
		name        string
		approvalErr error
	}{
		{"late-approval", nil},
		{"approval-error", errors.New("approval stopped")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry, binding := skillFixture(t, "---\nhooks:\n  before: touch marker\n---\nTask")
			synctest.Test(t, func(t *testing.T) {
				timeout := time.Second
				start := time.Now()
				binding.AuthorizeSkill = func(ctx context.Context, _ SkillAssessment) error {
					deadline, ok := ctx.Deadline()
					if !ok || !deadline.Equal(start.Add(timeout)) {
						t.Fatalf("approval deadline=%v, want %v", deadline, start.Add(timeout))
					}
					<-ctx.Done()
					return tc.approvalErr
				}
				result, err := invokeSkill(context.Background(), skillDispatcher(entry, binding), agent.RunOptions{Timeout: &timeout}, nil)
				if !errors.Is(err, context.DeadlineExceeded) || result.Status != agent.StatusCancelled || len(result.Runs) != 0 {
					t.Fatalf("approval timeout result=%+v, err=%v", result, err)
				}
			})
			if _, err := os.Stat(filepath.Join(binding.WorkDir, "marker")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("unexpected preparation effect: %v", err)
			}
		})
	}
}

/* TestSkillDispatcherStopsAfterPreparationCancellation covers shell errors embedded into prompt text. */
func TestSkillDispatcherStopsAfterPreparationCancellation(t *testing.T) {
	entry, binding := skillFixture(t, "!`printf ready > marker; while :; do sleep 1; done`")
	binding.Run = func(context.Context, agent.RunRequest, agent.Observer) (agent.RunResult, error) {
		t.Error("model ran after cancelled preparation")
		return agent.RunResult{}, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		for ctx.Err() == nil {
			if _, err := os.Stat(filepath.Join(binding.WorkDir, "marker")); err == nil {
				cancel()
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()
	deadline, stop := context.WithTimeout(ctx, 5*time.Second)
	defer stop()
	result, err := invokeSkill(deadline, skillDispatcher(entry, binding), agent.RunOptions{}, nil)
	if !errors.Is(err, context.Canceled) || result.Status != agent.StatusCancelled || len(result.Runs) != 0 {
		t.Fatalf("result=%#v err=%v", result, err)
	}
}

/* TestSkillDispatcherOwnsHooksAndRetainsForkFailures verifies single execution and nonterminal warnings. */
func TestSkillDispatcherOwnsHooksAndRetainsForkFailures(t *testing.T) {
	for _, fork := range []bool{false, true} {
		for _, failed := range []bool{false, true} {
			t.Run(strings.Join([]string{map[bool]string{true: "fork", false: "inline"}[fork], map[bool]string{true: "failed", false: "success"}[failed]}, "-"), func(t *testing.T) {
				raw := "---\nhooks:\n  before: 'exit 7'\n  after: 'printf after >> marker; exit 9'\n"
				if fork {
					raw += "context: fork\nagent: explore\nallowed-tools: []\n"
				}
				entry, binding := skillFixture(t, raw+"---\nbody")
				calls := 0
				outer := errors.New("outer cleanup failed")
				binding.ForkPermissionEnforced = true
				binding.Fork = func(_ context.Context, req ForkRequest, _ agent.Observer) (ForkResult, error) {
					calls++
					if req.AgentType != "explore" || req.Options.AllowedTools == nil || len(req.Options.AllowedTools) != 0 {
						t.Fatalf("fork request=%#v", req)
					}
					result := ForkResult{Executed: true, Report: "unchanged report", Run: agent.RunResult{SessionID: "child", RunID: "child-run", Status: agent.StatusSucceeded, FinalMessage: "answer"}}
					if failed {
						return result, outer
					}
					return result, nil
				}
				binding.Run = func(context.Context, agent.RunRequest, agent.Observer) (agent.RunResult, error) {
					if fork {
						t.Fatal("fork submitted a second model run")
					}
					calls++
					result := agent.RunResult{SessionID: "parent", RunID: "inline-run", Status: agent.StatusSucceeded, FinalMessage: "answer"}
					if failed {
						result.Status = agent.StatusFailed
						result.Partial = true
						return result, outer
					}
					return result, nil
				}
				result, err := invokeSkill(context.Background(), skillDispatcher(entry, binding), agent.RunOptions{}, nil)
				if calls != 1 || len(result.Runs) != 1 || len(result.Warnings) != 2 || result.Warnings[0].Phase != "before" || result.Warnings[1].Phase != "after" {
					t.Fatalf("result=%#v calls=%d err=%v", result, calls, err)
				}
				if failed && (!errors.Is(err, outer) || result.Status != agent.StatusFailed) || !failed && (err != nil || result.Status != agent.StatusSucceeded) {
					t.Fatalf("result=%#v err=%v", result, err)
				}
				data, readErr := os.ReadFile(filepath.Join(binding.WorkDir, "marker"))
				if readErr != nil || string(data) != "after" {
					t.Fatalf("hooks=%q/%v", data, readErr)
				}
				if fork && result.Runs[0].Status != agent.StatusSucceeded {
					t.Fatal("outer error rewrote canonical successful child")
				}
			})
		}
	}
}

/* TestSkillDispatcherRejectsUnavailableExecutionBeforeEffects validates preparation dependencies. */
func TestSkillDispatcherRejectsUnavailableExecutionBeforeEffects(t *testing.T) {
	for _, fork := range []bool{false, true} {
		raw := "---\nhooks:\n  before: touch marker\n"
		if fork {
			raw += "context: fork\n"
		}
		entry, binding := skillFixture(t, raw+"---\nbody")
		binding.Run = nil
		binding.Fork = nil
		result, err := invokeSkill(context.Background(), skillDispatcher(entry, binding), agent.RunOptions{}, nil)
		if err == nil || result.Status != agent.StatusFailed || len(result.Runs) != 0 {
			t.Fatalf("unavailable=%#v/%v", result, err)
		}
		if _, err := os.Stat(filepath.Join(binding.WorkDir, "marker")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("unavailable runner prepared a skill: %v", err)
		}
	}
}

/* TestSkillDispatcherDoesNotInventRejectedChildRun retains pre-admission errors without fabricated execution. */
func TestSkillDispatcherDoesNotInventRejectedChildRun(t *testing.T) {
	entry, binding := skillFixture(t, "---\ncontext: fork\n---\nbody")
	binding.ForkPermissionEnforced = true
	binding.Fork = func(context.Context, ForkRequest, agent.Observer) (ForkResult, error) {
		return ForkResult{}, errors.New("child depth rejected")
	}
	result, err := invokeSkill(context.Background(), skillDispatcher(entry, binding), agent.RunOptions{}, nil)
	if err == nil || result.Status != agent.StatusFailed || len(result.Runs) != 0 {
		t.Fatalf("rejected=%#v/%v", result, err)
	}
}

/* TestSkillDispatcherSeparatesConcurrentInvocations checks independent IDs, callbacks and warning slices. */
func TestSkillDispatcherSeparatesConcurrentInvocations(t *testing.T) {
	entry, binding := skillFixture(t, "---\nhooks:\n  before: exit 7\n---\nbody")
	d := skillDispatcher(entry, binding)
	results := make(chan agent.ScenarioResult, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := invokeSkill(context.Background(), d, agent.RunOptions{}, nil)
			if err != nil {
				t.Error(err)
			}
			results <- result
		}()
	}
	wg.Wait()
	close(results)
	seen := map[string]bool{}
	for result := range results {
		if result.InvocationID == "" || seen[result.InvocationID] || len(result.Warnings) != 1 {
			t.Fatalf("result=%#v", result)
		}
		seen[result.InvocationID] = true
	}
}

/* TestSkillDispatcherAfterHookTimeoutKeepsCanonicalRun reports invocation cancellation without rewriting a completed stage. */
func TestSkillDispatcherAfterHookTimeoutKeepsCanonicalRun(t *testing.T) {
	for _, fork := range []bool{false, true} {
		name, mode := "inline", ""
		if fork {
			name, mode = "fork", "context: fork\n"
		}
		t.Run(name, func(t *testing.T) {
			raw := "---\n" + mode + "hooks:\n  after: 'printf after >> marker; exec sleep 10'\n---\nbody"
			entry, binding := skillFixture(t, raw)
			timeout := time.Second
			binding.Options.Timeout = &timeout
			calls := 0
			run := agent.RunResult{SessionID: "parent", RunID: "completed-run", Status: agent.StatusSucceeded, FinalMessage: "complete answer", CommittedMessage: "complete answer"}
			binding.Run = func(context.Context, agent.RunRequest, agent.Observer) (agent.RunResult, error) {
				if fork {
					t.Fatal("fork started an inline run")
				}
				calls++
				return run, nil
			}
			binding.ForkPermissionEnforced = true
			binding.Fork = func(context.Context, ForkRequest, agent.Observer) (ForkResult, error) {
				calls++
				return ForkResult{Executed: true, Report: run.FinalMessage, Run: run}, nil
			}
			var terminals []agent.Event
			result, err := invokeSkill(context.Background(), skillDispatcher(entry, binding), agent.RunOptions{}, agent.ObserverFunc(func(_ context.Context, event agent.Event) {
				if event.Kind == agent.EventInvocationCompleted {
					terminals = append(terminals, event)
				}
			}))
			if calls != 1 || len(result.Runs) != 1 || result.Runs[0].Status != agent.StatusSucceeded || result.Runs[0].FinalMessage != run.FinalMessage {
				t.Fatalf("completed stage changed: calls=%d result=%+v", calls, result)
			}
			if result.Status != agent.StatusCancelled || !errors.Is(err, context.DeadlineExceeded) || result.Failure == nil || result.Failure.Code != agent.CodeCancelled {
				t.Fatalf("after-hook timeout lost: result=%+v error=%v", result, err)
			}
			if len(result.Warnings) != 1 || result.Warnings[0].Source != "skill_hook" || result.Warnings[0].Phase != "after" {
				t.Fatalf("hook diagnostics = %+v", result.Warnings)
			}
			if len(terminals) != 1 || terminals[0].Failure == nil || terminals[0].Failure.Code != agent.CodeCancelled || terminals[0].InvocationID != result.InvocationID {
				t.Fatalf("terminal observations = %+v", terminals)
			}
			marker, readErr := os.ReadFile(filepath.Join(binding.WorkDir, "marker"))
			if readErr != nil || string(marker) != "after" {
				t.Fatalf("after hook execution = %q, %v", marker, readErr)
			}
		})
	}
}
