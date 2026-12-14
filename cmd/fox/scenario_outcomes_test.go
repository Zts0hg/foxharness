package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/internal/app"
	"github.com/Zts0hg/foxharness/internal/childruntime"
	"github.com/Zts0hg/foxharness/internal/llmconfig"
	"github.com/Zts0hg/foxharness/internal/provider"
	"github.com/Zts0hg/foxharness/internal/subagent"
	"github.com/Zts0hg/foxharness/internal/tui"
)

/* scenarioChildRecorder observes actual child admission without replacing its runtime. */
type scenarioChildRecorder struct {
	subagent.Runner
	requests *[]subagent.Request
}

/* Run records immutable lineage then delegates exactly once. */
func (r scenarioChildRecorder) Run(ctx context.Context, request subagent.Request) (*subagent.Result, error) {
	*r.requests = append(*r.requests, request)
	return r.Runner.Run(ctx, request)
}

/* TestTUIScenarioInlineAndForkKeepCanonicalOutcomeAndOneHook exercises real child and inline pipelines. */
func TestTUIScenarioInlineAndForkKeepCanonicalOutcomeAndOneHook(t *testing.T) {
	for _, fork := range []bool{false, true} {
		for _, cancelled := range []bool{false, true} {
			name := map[bool]string{false: "inline", true: "fork"}[fork] + "/" + map[bool]string{false: "success", true: "cancelled"}[cancelled]
			t.Run(name, func(t *testing.T) {
				home, work := t.TempDir(), t.TempDir()
				t.Setenv("HOME", home)
				body := "---\ndescription: generic fixture\nallowed-tools: []\nhooks:\n  before: 'exit 7'\n  after: 'printf after >> hook-marker; exit 9'\n"
				if fork {
					body += "context: fork\nagent: general-purpose\n"
				}
				body += "---\nExact [$0][$1][$2]"
				installTUIScenarioFixture(t, home, work, "skill", body)
				model := &targetTUIProvider{}
				var children []subagent.Request
				cfg := foxConfig{WorkDir: work, Model: "fixture", MaxTurns: 4, ResolvedLLM: llmconfig.ResolvedConfig{Protocol: "openai", BaseURL: "https://example.test", Model: "fixture"}, NewChildRunner: func(config childruntime.Config) subagent.Runner {
					return scenarioChildRecorder{Runner: newChildRunner(config), requests: &children}
				}}
				startup, err := newTUIStartupWithProviderFactory(context.Background(), cfg, tui.Interactions{Permissions: allowMCPPort{}, Questions: cancelQuestionPort{}, PlanReview: cancelPlanPort{}}, func(llmconfig.ResolvedConfig) (provider.LLMProvider, error) { return model, nil }, nil)
				if err != nil {
					t.Fatal(err)
				}
				defer startup.Close(context.Background())
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				var facts []app.ScenarioNotification
				result, err := startup.Application.(app.ScenarioApplication).InvokeScenario(ctx, app.ScenarioCommand{EntryID: "fixture:run", Arguments: json.RawMessage(`["","two words","literal\"quote"]`)}, scenarioSinkFunc(func(_ context.Context, event app.ScenarioNotification) {
					facts = append(facts, event)
					if cancelled && event.Fact.Kind == app.NotificationRunStarted {
						cancel()
					}
				}))
				if len(result.Runs) != 1 || result.Runs[0].Run.RunID == "" || result.Runs[0].Run.SessionID == "" {
					t.Fatalf("canonical outcome lost: %+v %v", result, err)
				}
				if cancelled {
					if !errors.Is(err, context.Canceled) || result.Status != "cancelled" || result.Runs[0].Status != "cancelled" {
						t.Fatalf("cancelled outcome: %+v %v", result, err)
					}
				} else {
					if err != nil || result.Status != "succeeded" || !strings.Contains(result.Runs[0].Run.FinalMessage, `Exact [][two words][literal"quote]`) {
						t.Fatalf("result: %+v %v", result, err)
					}
					marker, err := os.ReadFile(filepath.Join(work, "hook-marker"))
					if err != nil || string(marker) != "after" {
						t.Fatalf("hook repeated/missing: %q %v", marker, err)
					}
				}
				if len(result.Warnings) != 2 || !strings.Contains(result.Warnings[0].Error, "exit status 7") {
					t.Fatalf("hook diagnostics lost: %+v", result.Warnings)
				}
				starts, terminals := 0, 0
				for i, fact := range facts {
					if fact.Fact.Kind == app.NotificationRunError {
						terminals++
						if !cancelled || fact.Failure == nil || fact.Failure.Code != "cancelled" || !errors.Is(fact.Failure, context.Canceled) {
							t.Fatalf("terminal cancellation classification lost: %+v failure=%+v", fact, fact.Failure)
						}
					}
					if fact.InvocationID != result.InvocationID || fact.Sequence != uint64(i+1) {
						t.Fatal("lost progress correlation")
					}
					if fact.Fact.Kind == app.NotificationRunStarted {
						starts++
					}
				}
				if cancelled && terminals != 1 || !cancelled && terminals != 0 {
					t.Fatalf("unexpected terminal errors: %d; cancelled=%v", terminals, cancelled)
				}
				if starts != 1 {
					t.Fatalf("core replayed or missing: starts=%d", starts)
				}
				if fork {
					if len(children) != 1 || children[0].DelegationID != result.InvocationID || children[0].ParentSessionID != startup.Application.State().Session.ID {
						t.Fatalf("child lineage=%+v invocation=%s", children, result.InvocationID)
					}
					if result.Runs[0].Run.SessionID == startup.Application.State().Session.ID {
						t.Fatal("fork reused parent runtime")
					}
				} else if len(children) != 0 {
					t.Fatal("inline launched child")
				}
			})
		}
	}
}
