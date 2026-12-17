package tui

import (
	"context"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/internal/app"
	tea "github.com/charmbracelet/bubbletea"
)

func TestModelOpensRoutesAndCompletesAskForm(t *testing.T) {
	runner := newFakeRunner()
	asker := NewAsker()
	m := NewModel(context.Background(), runner, Config{Asker: asker})
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})

	reply := make(chan answerResult, 1)
	req := askRequest{
		request: app.QuestionRequest{Questions: []app.Question{{Prompt: "Pick?", Options: []app.QuestionOption{{Label: "A"}, {Label: "B"}}}}},
		reply:   reply,
	}

	// askUserMsg opens the overlay.
	m, _ = update(t, m, askUserMsg{req: req})
	if m.askForm == nil {
		t.Fatal("askForm should be open after askUserMsg")
	}

	// View renders the overlay.
	if !strings.Contains(m.View(), "Pick?") {
		t.Fatalf("overlay not rendered in View: %q", m.View())
	}

	// Keys route to the overlay, not the prompt input.
	m, _ = update(t, m, keyRunes("z"))
	if len(m.input) != 0 {
		t.Fatalf("keys leaked to prompt input: %q", string(m.input))
	}

	// Enter selects the focused option (A) and completes the single-question form.
	m, cmd := update(t, m, keyEnter())
	if cmd == nil {
		t.Fatal("expected a command after overlay completion")
	}
	done := cmd()
	if _, ok := done.(askDoneMsg); !ok {
		t.Fatalf("expected askDoneMsg, got %T", done)
	}

	// Delivering askDoneMsg replies to the engine and clears the overlay.
	m, _ = update(t, m, done)
	if m.askForm != nil {
		t.Fatal("overlay should be cleared after askDoneMsg")
	}
	select {
	case res := <-reply:
		if res.cancelled || len(res.answers) != 1 || res.answers[0].Value != "A" {
			t.Fatalf("unexpected reply: %+v", res)
		}
	default:
		t.Fatal("model did not reply on the request channel")
	}
}

func TestAskFormRendersInlineWithTranscript(t *testing.T) {
	// The question card must render at the bottom while the conversation
	// transcript stays visible above it — not a full-screen takeover.
	runner := newFakeRunner()
	m := NewModel(context.Background(), runner, Config{Asker: NewAsker()})
	m.entries = nil
	m.appendEntry("assistant", "", "TRANSCRIPT_MARKER_42", false)
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})

	reply := make(chan answerResult, 1)
	req := askRequest{request: app.QuestionRequest{Questions: []app.Question{{Prompt: "Pick?", Options: []app.QuestionOption{{Label: "A"}, {Label: "B"}}}}}, reply: reply}
	m, _ = update(t, m, askUserMsg{req: req})

	out := m.View()
	if !strings.Contains(out, "TRANSCRIPT_MARKER_42") {
		t.Fatalf("transcript should remain visible while the question is shown:\n%s", out)
	}
	if !strings.Contains(out, "Pick?") {
		t.Fatalf("question card should be rendered:\n%s", out)
	}
}

func TestModelAskFormCancelReplies(t *testing.T) {
	runner := newFakeRunner()
	asker := NewAsker()
	m := NewModel(context.Background(), runner, Config{Asker: asker})
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})

	reply := make(chan answerResult, 1)
	req := askRequest{request: app.QuestionRequest{Questions: []app.Question{{Prompt: "Pick?", Options: []app.QuestionOption{{Label: "A"}, {Label: "B"}}}}}, reply: reply}
	m, _ = update(t, m, askUserMsg{req: req})

	m, cmd := update(t, m, key(tea.KeyEsc))
	if _, ok := cmd().(askDoneMsg); !ok {
		t.Fatalf("esc should produce askDoneMsg")
	}
	m, _ = update(t, m, askDoneMsg{})
	select {
	case res := <-reply:
		if !res.cancelled {
			t.Fatalf("expected cancelled reply, got %+v", res)
		}
	default:
		t.Fatal("model did not reply on cancellation")
	}
	if m.askForm != nil {
		t.Fatal("overlay should be cleared after cancel")
	}
}

func TestModelOtherInputThroughUpdate(t *testing.T) {
	m := NewModel(context.Background(), newFakeRunner(), Config{Asker: NewAsker()})
	req := askRequest{
		request: app.QuestionRequest{Questions: []app.Question{singleQ()}},
		reply:   make(chan answerResult, 1),
	}
	m, _ = update(t, m, askUserMsg{req: req})
	m, _ = update(t, m, keyDown())
	m, _ = update(t, m, keyDown())
	m, _ = update(t, m, keyRunes("Plan 2"))
	m, cmd := update(t, m, keyEnter())
	if cmd == nil {
		t.Fatal("Enter did not submit the free-text answer")
	}
	m, _ = update(t, m, cmd())
	if m.askForm != nil || len(m.input) != 0 {
		t.Fatalf("form still open or answer leaked into the prompt: %q", m.input)
	}
	select {
	case result := <-req.reply:
		if result.cancelled || len(result.answers) != 1 || result.answers[0].Value != "Plan 2" {
			t.Fatalf("unexpected free-text reply: %+v", result)
		}
	default:
		t.Fatal("free-text answer never reached the tool")
	}
}

func TestAskFormCancellationKeys(t *testing.T) {
	for _, focus := range []struct {
		name string
		keys []tea.KeyMsg
	}{
		{"option", nil},
		{"free text", []tea.KeyMsg{keyDown(), keyDown(), keyRunes("draft")}},
		{"review", []tea.KeyMsg{keyEnter(), keyEnter()}},
	} {
		for _, cancelKey := range []tea.KeyMsg{keyEsc(), keyCtrlC()} {
			t.Run(focus.name+"/"+cancelKey.String(), func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				m := NewModel(context.Background(), newFakeRunner(), Config{Asker: NewAsker()})
				m, _ = update(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
				m.running, m.cancelRun = true, cancel
				req := askRequest{
					request:  app.QuestionRequest{Questions: []app.Question{singleQ(), singleQ()}},
					reply:    make(chan answerResult, 1),
					lifetime: ctx.Done(),
				}
				m, _ = update(t, m, askUserMsg{req: req})
				for _, k := range focus.keys {
					m, _ = update(t, m, k)
				}
				m, cmd := update(t, m, cancelKey)
				if cancelKey.Type == tea.KeyEsc {
					if cmd == nil {
						t.Fatal("Esc did not finish the question")
					}
					m, cmd = update(t, m, cmd())
					if ctx.Err() != nil || m.pendingCancelRestore {
						t.Fatal("Esc interrupted the run")
					}
				} else if ctx.Err() != context.Canceled || !m.pendingCancelRestore {
					t.Fatal("one Ctrl+C should cancel the run and defer input restoration")
				}
				if m.askForm != nil || !m.running || cmd == nil {
					t.Fatal("expected the form to close and re-arm its listener while the run finalizes")
				}
				select {
				case result := <-req.reply:
					if !result.cancelled || len(result.answers) != 0 {
						t.Fatalf("unexpected cancellation reply: %+v", result)
					}
				default:
					t.Fatal("pending question was not resolved")
				}
			})
		}
	}
}

func TestAskFormCtrlCLeavesQueuedRunAndNextQuestionIntact(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := NewModel(context.Background(), newFakeRunner(), Config{Asker: NewAsker()})
	m.running, m.cancelRun = true, cancel
	m.queuedPrompts = testQueuedPrompts("next")
	req := askRequest{
		request:  app.QuestionRequest{Questions: []app.Question{singleQ()}},
		reply:    make(chan answerResult, 2),
		lifetime: ctx.Done(),
	}
	m, watch := update(t, m, askUserMsg{req: req})
	m, _ = update(t, m, keyCtrlC())
	if ctx.Err() == nil || len(m.queuedPrompts) != 1 {
		t.Fatal("Ctrl+C must cancel only the active run")
	}
	m, restore := update(t, m, runFinishedMsg{err: context.Canceled})
	if restore == nil || m.running {
		t.Fatal("expected input restoration before the next prompt starts")
	}
	m, _ = update(t, m, runCommandWithTimeout(t, restore))
	if !m.running || len(m.queuedPrompts) != 0 {
		t.Fatal("queued prompt did not start")
	}
	defer m.cancelRun()
	next := askRequest{request: req.request, reply: make(chan answerResult, 1), lifetime: make(chan struct{})}
	m, _ = update(t, m, askUserMsg{req: next})
	m, _ = update(t, m, runCommandWithTimeout(t, watch))
	if m.askForm == nil || m.askForm.req.lifetime != next.lifetime || len(next.reply) != 0 || len(req.reply) != 1 {
		t.Fatal("late cancellation replied twice or disturbed the next question")
	}
}

func TestAskFormShowsCancellationShortcuts(t *testing.T) {
	m := NewModel(context.Background(), newFakeRunner(), Config{})
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 80, Height: 20})
	m.running = true
	m.askForm = formFor(singleQ())
	view := stripANSI(m.View())
	for _, hint := range []string{"Esc cancel question", "Ctrl+C stop run"} {
		if !strings.Contains(view, hint) {
			t.Errorf("missing %q in question view:\n%s", hint, view)
		}
	}
}
