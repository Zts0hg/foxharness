package tui

import (
	"context"
	"errors"
	"github.com/Zts0hg/foxharness/internal/app"
	"reflect"
	"strings"
	"testing"
)

/* TestScenarioLaterCanonicalMessageSurvivesEarlierTurn reconciles the latest response without relying on one flag per run. */
func TestScenarioLaterCanonicalMessageSurvivesEarlierTurn(t *testing.T) {
	for _, status := range []string{"failed", "cancelled", "succeeded"} {
		for _, streamed := range []bool{false, true} {
			name := status + "/without-deltas"
			if streamed {
				name = status + "/partial-stream"
			}
			t.Run(name, func(t *testing.T) {
				runner := newScenarioTestRunner()
				runner.invoke = func(ctx context.Context, c app.ScenarioCommand, sink app.ScenarioSink) (app.ScenarioOutcome, error) {
					facts := []app.Notification{{Kind: app.NotificationMessage, RunID: "same-run", Content: "Checking the files"}}
					if streamed {
						facts = append(facts,
							app.Notification{Kind: app.NotificationMessageDelta, RunID: "same-run", Content: "Final "},
							app.Notification{Kind: "scenario_progress", Content: "working"},
							app.Notification{Kind: app.NotificationMessageDelta, RunID: "same-run", Content: "answer"})
					}
					facts = append(facts, app.Notification{Kind: "stage_completed", RunID: "same-run"})
					for i, fact := range facts {
						sink.NotifyScenario(ctx, app.ScenarioNotification{InvocationID: "inv", EntryID: c.EntryID, Sequence: uint64(i + 1), Fact: fact})
					}
					return app.ScenarioOutcome{InvocationID: "inv", EntryID: c.EntryID, Status: status, Runs: []app.ScenarioRunResult{{Status: status, Run: app.RunOutcome{
						RunID: "same-run", TurnCount: 2, FinalMessage: "Final answer with canonical suffix", CommittedMessage: "Checking the files",
					}}}}, nil
				}
				m := NewModel(context.Background(), runner, Config{})
				next, run := m.handleSlashCommand("/scenario fixture:workflow {}")
				m = next.(Model)
				next, _ = m.Update(run())
				m = next.(Model)
				var bodies []string
				for _, e := range m.entries {
					if e.role == "assistant" {
						bodies = append(bodies, e.body)
					}
				}
				if !reflect.DeepEqual(bodies, []string{"Checking the files", "Final answer with canonical suffix"}) {
					t.Fatalf("canonical messages=%q", bodies)
				}
			})
		}
	}
}

/* TestScenarioPartialTurnKeepsEarlierCanonicalMessage preserves unfinished text and already-presented later turns. */
func TestScenarioPartialTurnKeepsEarlierCanonicalMessage(t *testing.T) {
	for _, final := range []bool{false, true} {
		name := "partial"
		if final {
			name = "completed"
		}
		t.Run(name, func(t *testing.T) {
			m := NewModel(context.Background(), newScenarioTestRunner(), Config{})
			next, _ := m.handleSlashCommand("/scenario fixture:workflow {}")
			m = next.(Model)
			id := m.activeOperationID
			m.applyRunEvent(runEventMsg{operationID: id, runID: "same-run", role: "assistant", body: "first answer"})
			m.applyRunEvent(runEventMsg{operationID: id, runID: "same-run", delta: true, body: "second "})
			next, _ = m.handleSlashCommand("/help")
			m = next.(Model)
			m.applyRunEvent(runEventMsg{operationID: id, runID: "same-run", delta: true, body: "partial"})
			canonical, second := "first answer", "second partial"
			if final {
				canonical, second = "second answer", "second answer"
				m.applyRunEvent(runEventMsg{operationID: id, runID: "same-run", streamFinal: true, body: canonical})
			}
			next, _ = m.Update(scenarioFinishedMsg{operationID: id, result: app.ScenarioOutcome{EntryID: "fixture:workflow", Status: "failed", Runs: []app.ScenarioRunResult{{Status: "failed", Run: app.RunOutcome{
				RunID: "same-run", TurnCount: 2, FinalMessage: canonical, CommittedMessage: canonical, Partial: !final,
			}}}}})
			m = next.(Model)
			var bodies []string
			for _, e := range m.entries {
				if e.role == "assistant" {
					bodies = append(bodies, e.body)
				}
			}
			if !reflect.DeepEqual(bodies, []string{"first answer", second}) {
				t.Fatalf("canonical fallback overwrote or duplicated a turn: %q", bodies)
			}
		})
	}
}

/* TestScenarioStreamSurvivesInterleavedProgress retains one message through transcript insertion. */
func TestScenarioStreamSurvivesInterleavedProgress(t *testing.T) {
	for _, ending := range []string{"final_notification", "canonical_fallback", "failed", "cancelled"} {
		t.Run(ending, func(t *testing.T) {
			runner := newScenarioTestRunner()
			runner.invoke = func(ctx context.Context, c app.ScenarioCommand, sink app.ScenarioSink) (app.ScenarioOutcome, error) {
				facts := []app.Notification{
					{Kind: app.NotificationMessageDelta, RunID: "first", Content: "alpha "},
					{Kind: "scenario_progress", Content: "first progress"},
					{Kind: app.NotificationMessageDelta, RunID: "first", Content: "beta "},
					{Kind: "scenario_progress", Content: "second progress"},
					{Kind: app.NotificationMessageDelta, RunID: "first", Content: "gamma"},
				}
				status, text := "succeeded", "alpha beta gamma"
				if ending == "final_notification" {
					facts = append(facts, app.Notification{Kind: app.NotificationMessage, RunID: "first", Content: text})
				} else if ending == "failed" || ending == "cancelled" {
					status, text = ending, ""
				}
				facts = append(facts,
					app.Notification{Kind: "stage_completed", RunID: "first"},
					app.Notification{Kind: app.NotificationMessage, RunID: "second", Content: "next answer"},
					app.Notification{Kind: "stage_completed", RunID: "second"})
				for i, fact := range facts {
					sink.NotifyScenario(ctx, app.ScenarioNotification{InvocationID: "inv", EntryID: c.EntryID, Sequence: uint64(i + 1), Fact: fact})
				}
				return app.ScenarioOutcome{InvocationID: "inv", EntryID: c.EntryID, Status: status, Runs: []app.ScenarioRunResult{
					{Status: status, Run: app.RunOutcome{RunID: "first", FinalMessage: text}},
					{Status: "succeeded", Run: app.RunOutcome{RunID: "second", FinalMessage: "next answer"}},
				}}, nil
			}
			m := NewModel(context.Background(), runner, Config{})
			next, run := m.handleSlashCommand("/scenario fixture:workflow {}")
			m = next.(Model)
			next, _ = m.Update(run())
			m = next.(Model)
			var bodies []string
			progress := 0
			for _, e := range m.entries {
				if e.role == "assistant" {
					bodies = append(bodies, e.body)
					if e.title == "stream" {
						t.Error("terminal scenario retained a live stream")
					}
				}
				if e.title == "scenario progress" {
					progress++
				}
			}
			if !reflect.DeepEqual(bodies, []string{"alpha beta gamma", "next answer"}) || progress != 2 {
				t.Fatalf("messages=%q; progress=%d", bodies, progress)
			}
		})
	}
}

/* TestScenarioStageStreamsRemainDistinct preserves per-stage progress and outer ownership. */
func TestScenarioStageStreamsRemainDistinct(t *testing.T) {
	for _, firstStatus := range []string{"failed", "cancelled", "succeeded"} {
		for _, secondStreams := range []bool{false, true} {
			name := firstStatus + "/nonstream"
			if secondStreams {
				name = firstStatus + "/stream"
			}
			t.Run(name, func(t *testing.T) {
				r := newScenarioTestRunner()
				firstText := "first partial"
				cause := errors.New("provider stream failed")
				if firstStatus == "cancelled" {
					cause = context.Canceled
				}
				if firstStatus == "succeeded" {
					firstText = "first answer"
					cause = nil
				}
				r.invoke = func(ctx context.Context, c app.ScenarioCommand, sink app.ScenarioSink) (app.ScenarioOutcome, error) {
					facts := []app.Notification{{Kind: app.NotificationRunStarted, RunID: "first"}, {Kind: app.NotificationMessageDelta, RunID: "first", Content: "first partial"}}
					if cause != nil {
						facts = append(facts, app.Notification{Kind: app.NotificationRunError, RunID: "first", Content: cause.Error(), IsError: true})
					} else {
						facts = append(facts, app.Notification{Kind: app.NotificationMessage, RunID: "first", Content: firstText}, app.Notification{Kind: app.NotificationRunCompleted, RunID: "first"})
					}
					facts = append(facts, app.Notification{Kind: "stage_completed", RunID: "first"}, app.Notification{Kind: "stage_started"}, app.Notification{Kind: app.NotificationRunStarted, RunID: "second"})
					if secondStreams {
						facts = append(facts, app.Notification{Kind: app.NotificationMessageDelta, RunID: "second", Content: "second"})
					}
					facts = append(facts, app.Notification{Kind: app.NotificationMessage, RunID: "second", Content: "second answer"}, app.Notification{Kind: app.NotificationRunCompleted, RunID: "second"}, app.Notification{Kind: "stage_completed", RunID: "second"})
					for i, fact := range facts {
						sink.NotifyScenario(ctx, app.ScenarioNotification{InvocationID: "inv", EntryID: c.EntryID, Sequence: uint64(i + 1), Fact: fact})
					}
					first := app.RunOutcome{RunID: "first"}
					if cause == nil {
						first.FinalMessage = firstText
					} else {
						first.Error = cause.Error()
					}
					return app.ScenarioOutcome{InvocationID: "inv", EntryID: c.EntryID, Status: firstStatus, Runs: []app.ScenarioRunResult{
						{Status: firstStatus, Run: first}, {Status: "succeeded", Run: app.RunOutcome{RunID: "second", FinalMessage: "second answer"}},
					}}, cause
				}
				m := NewModel(context.Background(), r, Config{})
				next, run := m.handleSlashCommand("/scenario fixture:workflow {}")
				m = next.(Model)
				terminal := run()
				next, _ = m.Update(terminal)
				m = next.(Model)
				var bodies []string
				for _, e := range m.entries {
					if e.role == "assistant" {
						bodies = append(bodies, e.body)
						if e.title == "stream" {
							t.Errorf("completed stage retains live stream: %q", e.body)
						}
					}
				}
				if !reflect.DeepEqual(bodies, []string{firstText, "second answer"}) {
					t.Fatalf("stage output=%q", bodies)
				}
				if m.running || m.activeScenario != "" || m.cancelRun != nil {
					t.Fatal("outer operation did not finish")
				}
				if !strings.Contains(m.status, firstStatus) {
					t.Fatalf("canonical status=%s", m.status)
				}
				count := len(m.entries)
				again, cmd := m.Update(terminal)
				if cmd != nil || len(again.(Model).entries) != count {
					t.Fatal("duplicate terminal changed presentation")
				}
			})
		}
	}
}

/* TestScenarioTerminalResultReconcilesSealedStream restores a canonical result when its final notification was unavailable. */
func TestScenarioTerminalResultReconcilesSealedStream(t *testing.T) {
	r := newScenarioTestRunner()
	r.invoke = func(ctx context.Context, c app.ScenarioCommand, sink app.ScenarioSink) (app.ScenarioOutcome, error) {
		for i, fact := range []app.Notification{
			{Kind: app.NotificationMessageDelta, RunID: "first", Content: "first"},
			{Kind: "stage_completed", RunID: "first"},
			{Kind: app.NotificationMessage, RunID: "second", Content: "second answer"},
			{Kind: "stage_completed", RunID: "second"},
		} {
			sink.NotifyScenario(ctx, app.ScenarioNotification{InvocationID: "inv", EntryID: c.EntryID, Sequence: uint64(i + 1), Fact: fact})
		}
		return app.ScenarioOutcome{InvocationID: "inv", EntryID: c.EntryID, Status: "succeeded", Runs: []app.ScenarioRunResult{
			{Status: "succeeded", Run: app.RunOutcome{RunID: "first", FinalMessage: "first answer"}},
			{Status: "succeeded", Run: app.RunOutcome{RunID: "second", FinalMessage: "second answer"}},
		}}, nil
	}
	m := NewModel(context.Background(), r, Config{})
	next, run := m.handleSlashCommand("/scenario fixture:workflow {}")
	m = next.(Model)
	next, _ = m.Update(run())
	m = next.(Model)
	var bodies []string
	for _, e := range m.entries {
		if e.role == "assistant" {
			bodies = append(bodies, e.body)
		}
	}
	if !reflect.DeepEqual(bodies, []string{"first answer", "second answer"}) {
		t.Fatalf("canonical results=%q", bodies)
	}
}
