package tui

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/internal/app"
	tea "github.com/charmbracelet/bubbletea"
)

func TestRunOwnsInteractionInitializationProgramAndCleanup(t *testing.T) {
	logDir := t.TempDir()
	application := newFakeRunner()
	var initialized bool
	var started bool
	var closed bool
	previousWriter := log.Writer()

	err := Run(context.Background(), Config{
		Initialize: func(_ context.Context, interactions Interactions) (Startup, error) {
			initialized = true
			if interactions.Permissions == nil || interactions.Questions == nil || interactions.PlanReview == nil || interactions.InteractionNotices == nil {
				t.Fatalf("incomplete interaction capabilities = %#v", interactions)
			}
			return Startup{
				Application:   application,
				SessionLogDir: logDir,
				Close:         func(context.Context) error { closed = true; return nil },
			}, nil
		},
		runProgram: func(model Model) error {
			started = true
			if model.runner != application || model.asker == nil || model.planReviewer == nil || model.permissionBridge == nil {
				t.Fatalf("program model is not bound to initialized application and interactions")
			}
			if log.Writer() == previousWriter {
				t.Fatal("TUI log writer was not redirected before program start")
			}
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !initialized || !started || !closed {
		t.Fatalf("lifecycle initialized/started/closed = %v/%v/%v", initialized, started, closed)
	}
	if log.Writer() != previousWriter {
		t.Fatal("TUI log writer was not restored")
	}
	if _, err := os.Stat(filepath.Join(logDir, "tui.log")); err != nil {
		t.Fatalf("TUI log file: %v", err)
	}
}

/* TestRunStopsWorkBeforeSessionClose models a package tool waiting for cancellation in a live run. */
func TestRunStopsWorkBeforeSessionClose(t *testing.T) {
	for _, tc := range []struct{ input, exit string }{
		{"/scenario fixture:workflow {}", "/quit"},
		{"/scenario fixture:skill []", "/exit"},
		{"ordinary prompt", "/quit"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			r := &shutdownRunner{scenarioTestRunner: newScenarioTestRunner(), started: make(chan struct{}), finished: make(chan error, 1)}
			r.invoke = func(ctx context.Context, command app.ScenarioCommand, sink app.ScenarioSink) (app.ScenarioOutcome, error) {
				r.wait(ctx, func(terminal context.Context) {
					sink.NotifyScenario(terminal, app.ScenarioNotification{Fact: app.Notification{Kind: app.NotificationRunCompleted}})
				})
				return app.ScenarioOutcome{EntryID: command.EntryID, Status: "cancelled"}, ctx.Err()
			}
			done := make(chan struct{})
			err := Run(ctx, Config{
				Initialize: func(context.Context, Interactions) (Startup, error) {
					return Startup{Application: r, Close: func(cleanup context.Context) error {
						if cleanup.Err() != nil {
							t.Error("session cleanup received a cancelled context")
						}
						select {
						case err := <-r.finished:
							if err != nil {
								t.Errorf("terminal event waited for a stopped UI: %v", err)
							}
						default:
							t.Error("session closed before the operation finished")
						}
						return nil
					}}, nil
				},
				runProgram: func(m Model) error {
					m.events = make(chan tea.Msg)
					m, _ = update(t, m, keyRunes(tc.input))
					m, run := update(t, m, keyEnter())
					go func() { defer close(done); run() }()
					select {
					case <-r.started:
					case <-ctx.Done():
						t.Fatal("operation did not start")
					}
					m, _ = update(t, m, keyRunes(tc.exit))
					_, quit := update(t, m, keyEnter())
					assertQuitCommand(t, quit)
					return nil
				},
			})
			if err != nil || ctx.Err() != nil {
				t.Fatalf("shutdown failed: %v, deadline: %v", err, ctx.Err())
			}
			select {
			case <-done:
			case <-ctx.Done():
				t.Fatal("command still running after shutdown")
			}
		})
	}
}

/* shutdownRunner exposes the interval during which a run still owns session resources. */
type shutdownRunner struct {
	*scenarioTestRunner
	started  chan struct{}
	finished chan error
}

func (r *shutdownRunner) wait(ctx context.Context, notify func(context.Context)) {
	close(r.started)
	<-ctx.Done()
	/* The runtime reports terminal facts with a separate cleanup deadline. */
	terminal, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	notify(terminal)
	r.finished <- terminal.Err()
}

func (r *shutdownRunner) Run(ctx context.Context, _ app.RunCommand, sink app.NotificationSink) (*app.RunOutcome, error) {
	r.wait(ctx, func(terminal context.Context) {
		sink.Notify(terminal, app.Notification{Kind: app.NotificationRunError})
	})
	return nil, ctx.Err()
}

/* TestRunRejectsLateScenarioCommand covers a command scheduled before the program stops but started later. */
func TestRunRejectsLateScenarioCommand(t *testing.T) {
	r := newScenarioTestRunner()
	var delayed tea.Cmd
	err := Run(t.Context(), Config{
		Initialize: func(context.Context, Interactions) (Startup, error) { return Startup{Application: r}, nil },
		runProgram: func(m Model) error {
			_, delayed = m.handleSlashCommand("/scenario fixture:workflow {}")
			return nil
		},
	})
	if err != nil || delayed == nil {
		t.Fatalf("prepare scenario: %v", err)
	}
	delayed()
	if len(r.commands) != 0 {
		t.Fatal("a late command entered the closed application")
	}
}

func TestRunInitializationFailureDoesNotStartProgram(t *testing.T) {
	want := errors.New("initialize")
	started := false
	err := Run(context.Background(), Config{
		Initialize: func(context.Context, Interactions) (Startup, error) { return Startup{}, want },
		runProgram: func(Model) error { started = true; return nil },
	})
	if !errors.Is(err, want) || started {
		t.Fatalf("Run error/started = %v/%v", err, started)
	}
}

func TestRunRejectsTypedNilInitializedApplicationAndStillCleansUp(t *testing.T) {
	var application *fakeRunner
	closed := false
	err := Run(context.Background(), Config{
		Initialize: func(context.Context, Interactions) (Startup, error) {
			return Startup{Application: application, Close: func(context.Context) error { closed = true; return nil }}, nil
		},
		runProgram: func(Model) error { t.Fatal("program started"); return nil },
	})
	if err == nil || !closed {
		t.Fatalf("Run error/closed = %v/%v", err, closed)
	}
}

var _ app.InteractiveApplication = (*fakeRunner)(nil)
