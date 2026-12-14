package tui

import (
	"context"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/internal/app"
	"github.com/Zts0hg/foxharness/internal/collaboration"
	tea "github.com/charmbracelet/bubbletea"
)

/* TestScenarioStageCancellationReleasesInteraction exercises the three blocking ports while the outer scenario stays active. */
func TestScenarioStageCancellationReleasesInteraction(t *testing.T) {
	for _, kind := range []string{"approval", "question", "plan"} {
		for _, order := range []string{"open", "before presentation", "decision first"} {
			t.Run(kind+"/"+order, func(t *testing.T) {
				runner := newScenarioTestRunner()
				runner.collaborationMode = collaboration.ModeFormalPlan
				m := NewModel(t.Context(), runner, Config{Permissions: NewPermissionBridge(), Asker: NewAsker(), PlanReviewer: NewPlanReviewer()})
				next, _ := m.handleSlashCommand("/scenario fixture:workflow {}")
				m = next.(Model)
				defer m.cancelRun()
				m.queuedPrompts = testQueuedPrompts("after workflow")
				before := len(m.entries)
				var listener tea.Cmd
				var invoke func(context.Context, app.InteractionCorrelation) error
				switch kind {
				case "approval":
					bridge := m.permissionBridge
					listener = listenForPermissionRequest(m.ctx, bridge)
					invoke = func(ctx context.Context, correlation app.InteractionCorrelation) error {
						_, err := bridge.RequestPermission(ctx, app.PermissionRequest{Correlation: correlation, Action: "write"})
						return err
					}
				case "question":
					asker := m.asker
					listener = listenForAsk(m.ctx, asker)
					invoke = func(ctx context.Context, correlation app.InteractionCorrelation) error {
						_, err := asker.AskQuestions(ctx, app.QuestionRequest{Correlation: correlation,
							Questions: []app.Question{{Prompt: "Pick", Options: []app.QuestionOption{{Label: "A"}, {Label: "B"}}}}})
						return err
					}
				case "plan":
					reviewer := m.planReviewer
					listener = listenForPlanReview(m.ctx, reviewer)
					invoke = func(ctx context.Context, correlation app.InteractionCorrelation) error {
						_, err := reviewer.ReviewPlan(ctx, app.PlanReviewRequest{Correlation: correlation, PlanMarkdown: "# Plan"})
						return err
					}
				}
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				first := make(chan error, 1)
				go func() { first <- invoke(ctx, app.InteractionCorrelation{ID: "A"}) }()
				request := runCommandWithTimeout(t, listener)
				var watch, decision, rearm tea.Cmd
				if order != "before presentation" {
					m, watch = update(t, m, request)
					if !m.hasBlockingInteraction() {
						t.Fatal("first request did not open")
					}
					m, decision = update(t, m, keyEnter())
				}
				cancel()
				waitForContextCancellation(t, first)
				var stale []tea.Msg
				switch order {
				case "before presentation":
					m, rearm = update(t, m, request)
				case "decision first":
					m, rearm = update(t, m, decision())
				case "open":
					if watch == nil {
						t.Fatal("the cancelled stage left an active overlay with no cancellation listener")
					}
					cancelled := runCommandWithTimeout(t, watch)
					m, rearm = update(t, m, cancelled)
					stale = []tea.Msg{cancelled, decision()}
				}
				if len(m.entries) != before || !m.collaborationMode.PlanEnabled() || !runner.collaborationMode.PlanEnabled() {
					t.Fatal("recorded a cancelled decision or changed Formal Plan mode")
				}
				if m.hasBlockingInteraction() || rearm == nil || !m.running || len(m.queuedPrompts) != 1 {
					t.Fatal("stage cancellation must release the overlay and rearm its listener without advancing the queue")
				}
				second := make(chan error, 1)
				go func() { second <- invoke(t.Context(), app.InteractionCorrelation{ID: "B"}) }()
				m, _ = update(t, m, runCommandWithTimeout(t, rearm))
				for _, msg := range stale {
					var cmd tea.Cmd
					m, cmd = update(t, m, msg)
					if !m.hasBlockingInteraction() || cmd != nil {
						t.Fatalf("late %T consumed the second request or started an extra listener", msg)
					}
				}
				m, decision = update(t, m, keyEnter())
				if decision == nil {
					t.Fatal("second request cannot accept input")
				}
				m, _ = update(t, m, decision())
				select {
				case err := <-second:
					if err != nil || m.hasBlockingInteraction() || !m.running || len(m.queuedPrompts) != 1 {
						t.Fatalf("second request did not complete within the active workflow: %v", err)
					}
				case <-time.After(time.Second):
					t.Fatal("second request never received its answer")
				}
			})
		}
	}
}
