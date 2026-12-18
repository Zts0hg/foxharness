package tui

import (
	"context"
	"errors"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"testing"
)

func TestChatGPTControls(t *testing.T) {
	var action string
	m := NewModel(t.Context(), newFakeRunner(), Config{Plan: PlanControls{Account: "id", Usage: "https://chatgpt.com/settings/usage", Authorize: func(ctx context.Context, cmd string, show func(string)) (string, error) {
		action = cmd
		return "done", ctx.Err()
	}}})
	if !strings.Contains(m.formatStatusOverview(), "ChatGPT") {
		t.Fatal("missing indicator")
	}
	for _, name := range []string{"/login", "/logout"} {
		next, cmd := m.handleSlashCommand(name)
		m, _ = update(t, next.(Model), cmd())
		if action != name || !entriesContain(m.entries, "command", "done") {
			t.Fatal(action)
		}
	}
	next, cmd := m.handleSlashCommand("/login")
	next, _ = next.(Model).handleSlashCommand("/login cancel")
	before := len(next.(Model).entries)
	m, _ = update(t, next.(Model), cmd())
	if before != len(m.entries) {
		t.Fatal("late result applied")
	}
}

/*
	TestChatGPTModelBeforeQueuedPrompt covers the legacy PlanControls callback.

The unified picker rejects pending input, as verified by TestPendingConnection.
*/
func TestChatGPTModelBeforeQueuedPrompt(t *testing.T) {
	r := newFakeRunner()
	m := NewModel(t.Context(), r, Config{Plan: PlanControls{Account: "one", Models: func(context.Context) ([]PlanModel, error) { return []PlanModel{{"new", "New"}}, nil }}})
	next, fetch := m.handleSlashCommand("/model new")
	m = next.(Model)
	m.input = []rune("first prompt")
	next, run := m.submitInput()
	m = next.(Model)
	if run != nil || m.running || len(m.queuedPrompts) != 1 {
		t.Fatal("sent a prompt to the previous model during selection")
	}
	m, run = update(t, m, fetch())
	if run == nil || !m.running || r.Model() != "new" {
		t.Fatal("queued prompt did not follow selection")
	}
}

func TestChatGPTModelCatalog(t *testing.T) {
	r := newFakeRunner()
	requests := 0
	m := NewModel(t.Context(), r, Config{Plan: PlanControls{Account: "one", Models: func(context.Context) ([]PlanModel, error) {
		requests++
		if requests == 4 {
			return nil, errors.New("catalog unavailable")
		}
		return []PlanModel{{"new", "New"}, {"other", "Other"}}, nil
	}}})
	run := func(command string) {
		t.Helper()
		next, cmd := m.handleSlashCommand(command)
		if cmd == nil {
			t.Fatal("missing catalog fetch")
		}
		m, _ = update(t, next.(Model), cmd())
	}
	run("/model")
	if m.planPicker == nil || !strings.Contains(stripANSI(m.View()), "New") {
		t.Fatal("catalog not visible")
	}
	m, _ = update(t, m, keyDown())
	m, _ = update(t, m, keyEnter())
	if r.Model() != "other" {
		t.Fatal(r.Model())
	}
	run("/model new")
	run("/model unavailable")
	run("/model")
	if requests != 4 || r.Model() != "new" || !entriesContain(m.entries, "error", "catalog unavailable") {
		t.Fatal(requests, r.Model())
	}
	next, cmd := m.handleSlashCommand("/model other")
	m = next.(Model)
	next, _ = m.handleSlashCommand("/login cancel")
	m, _ = update(t, next.(Model), cmd())
	if r.Model() != "new" {
		t.Fatal("stale update")
	}
}

func TestPlanGuardLogout(t *testing.T) {
	m := NewModel(t.Context(), newFakeRunner(), Config{Plan: PlanControls{Account: "one", Authorize: func(ctx context.Context, cmd string, show func(string)) (string, error) {
		return "", errors.New("signed out locally, remote revocation unconfirmed")
	}}})
	n, action := m.handleSlashCommand("/logout")
	for _, exit := range []string{"/exit", "/quit"} {
		if _, quit := n.(Model).handleSlashCommand(exit); quit != nil {
			t.Error("quit before logout", exit)
		}
	}
	first, _ := update(t, n.(Model), keyCtrlC())
	if _, quit := update(t, first, keyCtrlC()); quit != nil {
		t.Error("ctrl+c quit before logout")
	}
	n, _ = n.(Model).handleSlashCommand("/login cancel")
	m, _ = update(t, n.(Model), action())
	if !entriesContain(m.entries, "error", "remote revocation unconfirmed") {
		t.Fatal("lost revocation outcome")
	}
}

/* TestPlanQueueOrdering protects the model boundary even when other input is submitted. */
func TestPlanQueueOrdering(t *testing.T) {
	for _, input := range []string{"!true", "/new", "/compact"} {
		r := newFakeRunner()
		m := NewModel(t.Context(), r, Config{Plan: PlanControls{Account: "one", Models: func(context.Context) ([]PlanModel, error) { return []PlanModel{{"next", "Next"}}, nil }}})
		n, fetch := m.handleSlashCommand("/model next")
		m = n.(Model)
		m.queuePrompt("later")
		m.input = []rune(input)
		n, cmd := m.submitInput()
		m = n.(Model)
		if cmd != nil || m.running || len(m.queuedPrompts) != 1 {
			t.Error("interleaved", input)
			continue
		}
		m, cmd = update(t, m, fetch())
		if cmd == nil || !m.running || r.Model() != "next" {
			t.Error("wrong ordering", input)
		}
	}
}

/* TestPlanShutdownReceipt checks undelivered results from both control paths. */
func TestPlanShutdownReceipt(t *testing.T) {
	for _, path := range []string{"connections", "legacy"} {
		t.Run(path, func(t *testing.T) {
			started := make(chan struct{})
			interrupted := func(ctx context.Context) error {
				close(started)
				<-ctx.Done()
				return errors.New("remote unconfirmed")
			}
			cfg := Config{Initialize: func(context.Context, Interactions) (Startup, error) {
				return Startup{Application: newFakeRunner(), SessionLogDir: t.TempDir()}, nil
			}}
			if path == "connections" {
				cfg.Connections = func(ctx context.Context, _ ConnectionRequest, _ func(string)) (ConnectionResult, error) {
					return ConnectionResult{}, interrupted(ctx)
				}
			} else {
				cfg.Plan = PlanControls{Account: "one", Authorize: func(ctx context.Context, _ string, _ func(string)) (string, error) {
					return "", interrupted(ctx)
				}}
			}
			cfg.runProgram = func(m Model) error {
				var cmd tea.Cmd
				if path == "connections" {
					_, cmd = m.requestConnection(ConnectionRequest{Action: "forget", Account: "one"})
				} else {
					_, cmd = m.handleSlashCommand("/logout")
				}
				go cmd()
				<-started
				return nil
			}
			if err := Run(t.Context(), cfg); err == nil || !strings.Contains(err.Error(), "remote unconfirmed") {
				t.Error("lost undelivered warning", err)
			}
		})
	}
}

/* TestPlanLoginCommitted does not dismiss a sign-in while fetching the catalog. */
func TestPlanLoginCommitted(t *testing.T) {
	m := NewModel(t.Context(), newFakeRunner(), Config{Plan: PlanControls{Authorize: func(ctx context.Context, _ string, _ func(string)) (string, error) {
		return "Signed in. Plan credits apply. Model list unavailable.", nil
	}}})
	n, cmd := m.handleSlashCommand("/login")
	n, _ = n.(Model).handleSlashCommand("/login cancel")
	m, _ = update(t, n.(Model), cmd())
	if !entriesContain(m.entries, "command", "Plan credits") {
		t.Error("committed login hidden")
	}
}

/* TestPlanNarrowCatalog protects the full focused identity and current marker. */
func TestPlanNarrowCatalog(t *testing.T) {
	id := strings.Repeat("x", 26) + "9"
	p := &planPicker{models: []PlanModel{{id, strings.Repeat("N", 25)}, {strings.Repeat("x", 26) + "8", "Second"}}}
	view := stripANSI(p.view(59, 18, id))
	if !strings.Contains(view, id) || !strings.Contains(view, "current") {
		t.Errorf("hidden identity %q", view)
	}
	m := NewModel(t.Context(), newFakeRunner(), Config{})
	m.planPicker = p
	m.width = 60
	m.height = 14
	p.models[0].ID = strings.Repeat("x", 504) + "lastpart"
	for i := 0; i < 40; i++ {
		view = stripANSI(p.view(59, 14, p.models[0].ID))
		if !strings.Contains(view, "current") {
			t.Error("current marker lost")
			break
		}
		if strings.Contains(view, "lastpart") {
			return
		}
		n, _ := m.pickerKey(tea.KeyMsg{Type: tea.KeyRight})
		m = n.(Model)
	}
	t.Fatal("cannot inspect full model id")
}

/* TestPlanUnlistedModel distinguishes the active model from the focused candidate. */
func TestPlanUnlistedModel(t *testing.T) {
	r := newFakeRunner()
	r.model = "previous-model"
	m := NewModel(t.Context(), r, Config{Plan: PlanControls{Account: "one", Models: func(context.Context) ([]PlanModel, error) {
		return []PlanModel{{"next", "Next"}, {"other", "Other"}}, nil
	}}})
	next, fetch := m.handleSlashCommand("/model")
	m, _ = update(t, next.(Model), fetch())
	view := stripANSI(m.View())
	p := m.planPicker
	if p == nil || len(p.models) != 2 || p.models[0].ID != "next" || p.models[1].ID != "other" || r.Model() != "previous-model" {
		t.Fatal("changed active model or catalog")
	}
	if !strings.Contains(view, "previous-model") || !strings.Contains(view, "not listed") {
		t.Error("missing active model status", view)
	}
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.planPicker != nil || r.Model() != "previous-model" {
		t.Error("cancel changed the active model")
	}
}
