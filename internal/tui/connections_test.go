package tui

import (
	"context"
	"errors"
	"github.com/Zts0hg/vulpine/internal/app"
	"github.com/Zts0hg/vulpine/internal/autodev"
	"github.com/Zts0hg/vulpine/internal/schema"
	"github.com/Zts0hg/vulpine/internal/session"
	"github.com/Zts0hg/vulpine/internal/slash"
	"github.com/Zts0hg/vulpine/internal/tui/selector"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"strings"
	"sync/atomic"
	"testing"
)

/* TestPendingConnection rejects new work while a connection may still change. */
func TestPendingConnection(t *testing.T) {
	r := newFakeRunner()
	r.model = "old"
	m := NewModel(context.Background(), r, Config{Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
		return ConnectionResult{Changed: true}, nil
	}})
	m.width = 80
	m.height = 24
	v, cmd := m.requestConnection(ConnectionRequest{Action: "forget"})
	m = v.(Model)
	if !strings.Contains(m.View(), "Signing out") {
		t.Error("progress hidden")
	}
	for _, line := range []string{"first", "second", "/model direct"} {
		m.input = []rune(line)
		m, _ = update(t, m, keyEnter())
		if len(m.queuedPrompts) != 0 || m.running {
			t.Error("queued", line)
		}
	}
	m, _ = update(t, m, cmd())
	if m.running || len(m.queuedPrompts) != 0 || m.modelName != "" {
		t.Error("replayed across logout")
	}
	m, _ = update(t, m, keyUp())
	if string(m.input) != "/model direct" {
		t.Error("lost recall")
	}
}

/* TestUnifiedPickerDetails exercises the production dialog on a narrow terminal. */
func TestUnifiedPickerDetails(t *testing.T) {
	m := NewModel(context.Background(), newFakeRunner(), Config{})
	m.width = 60
	m.height = 14
	m.modelName = "missing-id"
	m.plan.Account = "acct"
	m.planCancel = func() {}
	label := strings.Repeat("long", 60) + "-tail-id · " + strings.Repeat("a", 90) + "@domain.test"
	r := ConnectionResult{Options: []ConnectionOption{{Label: label, Request: ConnectionRequest{Action: "choose", Account: "acct", Model: "another"}}}}
	v, _ := m.finishConnection(connectionDone{seq: m.planSeq, action: "models", result: r})
	m = v.(Model)
	var pages string
	for i := 0; i < 25; i++ {
		pages += strings.Join(strings.Fields(m.View()), "")
		m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyRight})
	}
	for _, s := range []string{"notlisted", "missing-id", "tail-id", "domain.test"} {
		if !strings.Contains(pages, s) {
			t.Error("missing detail", s)
		}
	}
}

/* TestSmallConnectionViewport confirms that only visible, deliberate actions are accepted. */
func TestSmallConnectionViewport(t *testing.T) {
	for _, action := range []string{"default", "logout"} {
		for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 7}, {Width: 80, Height: 8}, {Width: 42, Height: 25}} {
			m := NewModel(t.Context(), newFakeRunner(), Config{Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
				return ConnectionResult{}, nil
			}})
			m.planCancel = func() {}
			result := ConnectionResult{OfferDefault: true, Changed: true, Provider: "pay", Model: "target"}
			if action == "logout" {
				result = ConnectionResult{Options: []ConnectionOption{{Label: "target · " + strings.Repeat("long", 35), Request: ConnectionRequest{Action: "forget"}}}}
			}
			next, _ := m.finishConnection(connectionDone{seq: m.planSeq, action: action, result: result})
			m, _ = update(t, next.(Model), size)
			m, _ = update(t, m, keyDown())
			before := m.View()
			if _, cmd := update(t, m, keyEnter()); cmd != nil && (size.Width < minWidth || !strings.Contains(before, "target") || (action == "default" && !strings.Contains(before, "incur charges"))) {
				t.Errorf("hidden action %s %v", action, size)
			}
			cancelled, _ := update(t, m, tea.KeyMsg{Type: tea.KeyEsc})
			if cancelled.connectionDialog != nil {
				t.Error("cannot cancel")
			}
			m, _ = update(t, m, tea.WindowSizeMsg{Width: 80, Height: 22})
			view := m.View()
			if !strings.Contains(view, "target") || (action == "default" && !strings.Contains(view, "incur charges")) {
				t.Error("incomplete resized dialog", view)
			}
			if action == "default" && m.connectionDialog.index == 0 {
				m, _ = update(t, m, keyDown())
			}
			if _, cmd := update(t, m, keyEnter()); cmd == nil {
				t.Error("visible action unavailable", action)
			}
		}
	}
}

/* TestFirstAccountSelectionReceipt preserves a saved profile on exit before delivery. */
func TestFirstAccountSelectionReceipt(t *testing.T) {
	const saved = "Saved chatgpt. Selection cancelled. Use /model to switch."
	m := NewModel(t.Context(), newFakeRunner(), Config{Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
		return ConnectionResult{Message: saved}, nil
	}})
	var receipt atomic.Pointer[planResult]
	m.accountOutcome = &receipt
	v, cmd := m.requestConnection(ConnectionRequest{Action: "choose", Account: "account", Model: "a"})
	done := cmd()
	if pending := receipt.Load(); pending == nil || pending.message != saved {
		t.Fatal("missing receipt before delivery")
	}
	m, _ = update(t, v.(Model), tea.KeyMsg{Type: tea.KeyEsc})
	m, _ = update(t, m, done)
	if receipt.Load() != nil || !strings.Contains(m.View(), "Selection cancelled") {
		t.Fatal("saved outcome lost or repeated after delivery")
	}
}

/* TestDismissAfterCommit keeps the selection without reopening a follow-up form. */
func TestDismissAfterCommit(t *testing.T) {
	m := NewModel(context.Background(), newFakeRunner(), Config{Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
		return ConnectionResult{Changed: true, Model: "done", Provider: "one", OfferDefault: true}, nil
	}})
	v, cmd := m.requestConnection(ConnectionRequest{Action: "choose"})
	done := cmd()
	m, _ = update(t, v.(Model), tea.KeyMsg{Type: tea.KeyEsc})
	m, _ = update(t, m, done)
	if m.modelName != "done" || m.connectionDialog != nil || m.planCancel != nil {
		t.Fatal("lost committed change or reopened a dismissed form")
	}
}

/* TestDismissBeforeDelivery checks cancelled successful reads and account receipts. */
func TestDismissBeforeDelivery(t *testing.T) {
	for _, action := range []string{"models", "chatgpt"} {
		m := NewModel(context.Background(), newFakeRunner(), Config{Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
			return ConnectionResult{Message: "Signed in as Example · /model", Options: []ConnectionOption{{Label: "stale"}}}, nil
		}})
		v, cmd := m.requestConnection(ConnectionRequest{Action: action})
		done := cmd()
		m, _ = update(t, v.(Model), tea.KeyMsg{Type: tea.KeyEsc})
		m, _ = update(t, m, done)
		if m.connectionDialog != nil || m.planCancel != nil {
			t.Error("dismissed result reopened", action)
		}
		if action == "chatgpt" && !strings.Contains(m.View(), "Signed in as Example") {
			t.Error("missing grant receipt")
		}
	}
}

/* TestAliasMarker checks that names alone cannot mark a different billing source. */
func TestAliasMarker(t *testing.T) {
	m := NewModel(context.Background(), newFakeRunner(), Config{})
	m.modelName = "same"
	m.providerProfileID = "local"
	m.planCancel = func() {}
	r := ConnectionResult{Options: []ConnectionOption{{Label: "saved", Request: ConnectionRequest{Provider: "local", Model: "same"}}}}
	next, _ := m.finishConnection(connectionDone{seq: m.planSeq, result: r, action: "models"})
	if !strings.Contains(next.View(), "not listed") {
		t.Error("matched by name alone")
	}
}

/* TestCancelledCatalog discards a successful read that races Esc. */
func TestCancelledCatalog(t *testing.T) {
	m := NewModel(context.Background(), newFakeRunner(), Config{Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
		return ConnectionResult{Options: []ConnectionOption{{Label: "stale"}}}, nil
	}})
	next, cmd := m.requestConnection(ConnectionRequest{Action: "models"})
	m, _ = update(t, next.(Model), tea.KeyMsg{Type: tea.KeyEsc})
	m, _ = update(t, m, cmd())
	if m.connectionDialog != nil || m.planCancel != nil {
		t.Fatal("late dialog reopened")
	}
}

/* TestConnectionDialog drives the terminal using the same commands as a live login. */
func TestConnectionDialog(t *testing.T) {
	runner := newFakeRunner()
	runner.model = ""
	var calls []string
	action := func(ctx context.Context, r ConnectionRequest, display func(string)) (ConnectionResult, error) {
		calls = append(calls, r.Action)
		switch r.Action {
		case "login":
			return ConnectionResult{Options: []ConnectionOption{{Label: "Example", Request: ConnectionRequest{Action: "key", Preset: "demo"}}, {Label: "Custom", Request: ConnectionRequest{Action: "custom"}}}}, nil
		case "api":
			if r.Secret != "hidden-test-key" {
				t.Fatal("secret missing")
			}
			runner.model = "first"
			return ConnectionResult{Changed: true, Provider: "demo", Model: "first", Protocol: "openai", OfferDefault: true, DefaultSnapshot: [32]byte{42}}, nil
		case "models":
			return ConnectionResult{Options: []ConnectionOption{{Label: "Alpha", Request: ConnectionRequest{Action: "choose", Model: "a"}}, {Label: "Beta", Request: ConnectionRequest{Action: "choose", Model: "b"}}}}, nil
		case "choose", "direct":
			runner.model = r.Model
			return ConnectionResult{Changed: true, Provider: "next", Model: r.Model, Protocol: "claude"}, nil
		case "logout":
			return ConnectionResult{Options: []ConnectionOption{{Label: "demo", Request: ConnectionRequest{Action: "forget", Provider: "demo"}}}}, nil
		case "forget":
			runner.model = ""
			return ConnectionResult{Changed: true}, nil
		case "default":
			if r.Snapshot != ([32]byte{42}) {
				t.Fatal("default offer lost snapshot")
			}
			return ConnectionResult{Message: "Saved"}, nil
		default:
			return ConnectionResult{}, errors.New("auth error")
		}
	}
	m := NewModel(context.Background(), runner, Config{Connections: action})
	run := func(cmd tea.Cmd) {
		if cmd == nil {
			t.Fatal("command missing")
		}
		m, _ = update(t, m, cmd())
	}
	slash := func(line string) { next, cmd := m.handleSlashCommand(line); m = next.(Model); run(cmd) }
	key := func(k tea.KeyMsg) tea.Cmd { var cmd tea.Cmd; m, cmd = update(t, m, k); return cmd }
	t.Run("S8.1", func(t *testing.T) {
		slash("/login")
		key(keyDown())
		key(keyEnter())
		if !strings.Contains(m.View(), "OpenAI") {
			t.Fatal("custom protocol selection missing")
		}
		key(tea.KeyMsg{Type: tea.KeyEsc})
		slash("/login")
		key(keyEnter())
		key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("hidden-test-key"), Paste: true})
		if strings.Contains(m.View()+string(m.input)+strings.Join(m.inputHistory, " "), "hidden-test-key") {
			t.Fatal("secret echoed")
		}
		run(key(keyEnter()))
		if m.modelName != "first" || !strings.Contains(m.View(), "automated") {
			t.Fatal("default choice missing")
		}
		key(keyEnter())
	})
	t.Run("S8.2", func(t *testing.T) {
		runner.model = "first"
		m.modelName = "first"
		next, cmd := m.requestConnection(ConnectionRequest{Action: "chatgpt"})
		m = next.(Model)
		stale := cmd()
		m, _ = update(t, m, stale)
		if m.planCancel != nil || !strings.Contains(m.View(), "auth error") {
			t.Fatal("failure left dialog blocked")
		}
		slash("/login")
		key(tea.KeyMsg{Type: tea.KeyEsc})
		m, _ = update(t, m, stale)
		if m.connectionDialog != nil || m.modelName != "first" {
			t.Fatal("stale completion")
		}
	})
	t.Run("S8.3", func(t *testing.T) {
		slash("/model")
		key(keyRunes("bet"))
		run(key(keyEnter()))
		if m.modelName != "b" || !strings.Contains(m.View(), "next") {
			t.Fatal("wrong route")
		}
		slash("/model manual")
		if m.modelName != "manual" {
			t.Fatal("direct model failed")
		}
	})
	t.Run("S8.4", func(t *testing.T) {
		slash("/login")
		key(keyEnter())
		key(keyRunes("hidden-test-key"))
		run(key(keyEnter()))
		key(keyDown())
		run(key(keyEnter()))
		if calls[len(calls)-1] != "default" {
			t.Fatal("explicit default missing")
		}
		slash("/logout")
		run(key(keyEnter()))
		if m.modelName != "" {
			t.Fatal("logout did not clear selection")
		}
	})
	t.Run("S8.5", func(t *testing.T) {
		runner.model = ""
		m.modelName = ""
		key(keyRunes("blocked"))
		if key(keyEnter()) != nil {
			t.Fatal("sent prematurely")
		}
		slash("/login")
		key(keyEnter())
		key(keyRunes("hidden-test-key"))
		run(key(keyEnter()))
		key(keyEnter())
		if m.running || len(m.queuedPrompts) > 0 {
			t.Fatal("replayed input")
		}
		key(keyRunes("send now"))
		if key(keyEnter()) == nil || !m.running {
			t.Fatal("fresh prompt rejected")
		}
	})
}

/* TestBusyPromptAdmission protects an existing local operation from inline or fork commands. */
func TestBusyPromptAdmission(t *testing.T) {
	for _, kind := range []string{"inline", "fork"} {
		t.Run(kind, func(t *testing.T) {
			r := newFakeRunner()
			r.model = "current"
			registry := newRegistryWithPromptCommandFrontmatter(t, "inspect", "check", slash.Frontmatter{Context: kind})
			m := NewModel(t.Context(), r, Config{Model: "current", Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
				t.Fatal("unexpected setup")
				return ConnectionResult{}, nil
			}}).WithRegistry(registry, slash.NewExecutor())
			m.checkLogin = func(context.Context) (bool, error) { return true, nil }
			m.input = []rune("!sleep 2")
			m, cmd := update(t, m, keyEnter())
			if cmd == nil || !m.running {
				t.Fatal("shell not dispatched")
			}
			active := m.activeOperationID
			defer m.cancelRun()
			m.input = []rune("/inspect file")
			m, cmd = update(t, m, keyEnter())
			if cmd != nil || !m.running || m.activeOperationID != active || len(m.queuedPrompts) != 0 || !strings.Contains(m.status, "Wait") {
				t.Fatal("prompt started during shell command", m.status)
			}
			m, _ = update(t, m, keyUp())
			if string(m.input) != "/inspect file" {
				t.Fatal("lost input")
			}
		})
	}
}

/* TestScenarioLoginRecovery keeps menu arguments bound to the original scenario across login. */
func TestScenarioLoginRecovery(t *testing.T) {
	for _, mode := range []string{"removed", "transient", "alias", "no model", "skill"} {
		t.Run(mode, func(t *testing.T) {
			r := newScenarioTestRunner()
			r.model = "old"
			m := NewModel(t.Context(), r, Config{Model: "old", Connections: func(_ context.Context, req ConnectionRequest, _ func(string)) (ConnectionResult, error) {
				if req.Action != "login" {
					t.Fatalf("unexpected request %s", req.Action)
				}
				r.model = "next"
				return ConnectionResult{Changed: true, Provider: "test", Model: "next"}, nil
			}})
			if mode == "alias" {
				m = m.WithRegistry(newRegistryWithPromptCommandFrontmatter(t, "other", "legacy", slash.Frontmatter{Aliases: []string{"scenario"}}), slash.NewExecutor())
			}
			id, raw := "fixture:workflow", `{"topic": "two  words"}`
			if mode == "skill" {
				id, raw = "fixture:skill", `["RPC", "two  words", ""]`
			}
			m, _ = update(t, m, keyRunes("/"+id))
			m, _ = update(t, m, keyEnter())
			if m.pendingScenario == nil || m.pendingScenario.ID != id {
				t.Fatal("missing scenario editor")
			}
			m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyCtrlU})
			m, _ = update(t, m, keyPaste(raw))
			m.checkLogin = func(context.Context) (bool, error) {
				if mode == "transient" {
					return false, errors.New("store unavailable")
				}
				r.model = ""
				return true, nil
			}
			if mode == "no model" {
				m.modelName, r.model = "", ""
			}
			m, cmd := update(t, m, keyEnter())
			if cmd != nil || m.running || len(m.queuedPrompts) != 0 || len(r.commands) != 0 || !strings.Contains(m.status, "/login") {
				t.Fatal("did not block", m.status)
			}
			if m.pendingScenario != nil || len(m.input) != 0 || len(m.inputHistory) == 0 {
				t.Fatal("login unavailable or scenario input lost")
			}
			m, _ = update(t, m, keyRunes("/login"))
			m, cmd = update(t, m, keyEnter())
			if cmd == nil {
				t.Fatal("login was not available")
			}
			m, _ = update(t, m, cmd())
			if m.modelName != "next" || m.running || len(r.commands) != 0 || len(m.queuedPrompts) != 0 {
				t.Fatal("login replayed or failed", m.status)
			}
			m.checkLogin = nil
			if mode == "skill" {
				other := m
				other.selectScenarioArguments(r.catalog.Entries[1])
				other.inputCursor = 0
				other.recallPreviousInput()
				other.recallPreviousInput()
				if other.pendingScenario == nil || other.pendingScenario.ID != id {
					t.Fatal("recalled arguments rebound to a different scenario")
				}
				other.recallNextInput()
				other.recallNextInput()
				if other.pendingScenario == nil || other.pendingScenario.ID != "fixture:workflow" || string(other.input) != "{}" {
					t.Fatal("unrelated draft lost")
				}
			}
			m, _ = update(t, m, keyUp())
			m, _ = update(t, m, keyUp())
			if m.pendingScenario == nil || m.pendingScenario.ID != id || string(m.input) != raw {
				t.Fatal("did not recall selected scenario and original arguments")
			}
			m, _ = update(t, m, keyDown())
			if m.pendingScenario != nil || string(m.input) != "/login" {
				t.Fatal("scenario leaked into ordinary history")
			}
			m, _ = update(t, m, keyUp())
			m, cmd = update(t, m, keyEnter())
			if cmd == nil || !m.running || m.activeScenario != id {
				t.Fatal("explicit retry did not start selected scenario")
			}
			cmd()
			if len(r.commands) != 1 || r.commands[0].EntryID != id || string(r.commands[0].Arguments) != raw || len(r.runs) != 0 {
				t.Fatal("wrong scenario or arguments")
			}
		})
	}
}

/* TestAdmissionAfterLogout covers admission before local hooks and stops queued replays. */
func TestAdmissionAfterLogout(t *testing.T) {
	for _, text := range []string{"draft", "/compact", "/autodev", "/scenario", "/effort", "queued", "transient"} {
		t.Run(text, func(t *testing.T) {
			r := newFakeRunner()
			r.model = "current"
			m := NewModel(t.Context(), r, Config{Model: "current", Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
				t.Fatal("unexpected setup")
				return ConnectionResult{}, nil
			}})
			m.checkLogin = func(context.Context) (bool, error) {
				if text == "transient" {
					return false, errors.New("read unavailable")
				}
				r.model = ""
				return true, nil
			}
			var cmd tea.Cmd
			if text == "queued" {
				m.queuePrompt("first")
				m.queuePrompt("second")
				m, cmd = m.startQueuedPromptIfReady()
			} else {
				m.input = []rune(text)
				m, cmd = update(t, m, keyEnter())
			}
			if m.running || cmd != nil || len(m.queuedPrompts) > 0 || !strings.Contains(m.status, "/login") || (m.modelName == "") != (text != "transient") {
				t.Fatal("admitted work or invalidated a working login", m.status)
			}
			if text == "draft" {
				m, _ = update(t, m, keyUp())
				if string(m.input) != text {
					t.Fatal("missing rejected input")
				}
			}
		})
	}
}

/* TestNoModelEditor exercises the ordinary terminal before the first connection. */
func TestNoModelEditor(t *testing.T) {
	r := newFakeRunner()
	r.model = ""
	m := NewModel(context.Background(), r, Config{ConnectionHint: "Missing TEST_KEY", InitialPrompt: "inspect this", Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
		t.Fatal("unexpected connection")
		return ConnectionResult{}, nil
	}})
	t.Run("S7.1", func(t *testing.T) {
		view := m.View()
		if !strings.Contains(view, "/login") || !strings.Contains(view, "TEST_KEY") || string(m.input) != "inspect this" {
			t.Fatal(view)
		}
	})
	t.Run("S7.2", func(t *testing.T) {
		next, cmd := update(t, m, keyEnter())
		if cmd != nil || next.running || len(next.queuedPrompts) != 0 || !strings.Contains(next.status, "/login") {
			t.Fatal("prompt admitted", next.status)
		}
		next, _ = update(t, next, keyUp())
		if string(next.input) != "inspect this" {
			t.Fatal("blocked input lost")
		}
	})
	t.Run("S7.3", func(t *testing.T) {
		for _, name := range []string{"/compact", "/autodev", "/effort", "/scenario test"} {
			next, cmd := m.handleSlashCommand(name)
			if cmd != nil || !strings.Contains(next.(Model).status, "/login") {
				t.Fatal("unguarded action", name)
			}
		}
		next, _ := m.handleSlashCommand("/help")
		if next.(Model).status != "Help" {
			t.Fatal("missing help")
		}
		if _, cmd := m.handleSlashCommand("/exit"); cmd == nil {
			t.Fatal("exit unavailable")
		}
	})
}

/* TestConnectionWarning requires the effective permission warning even during setup. */
func TestConnectionWarning(t *testing.T) {
	const warning = "[ full access ]"
	for _, field := range []string{"key", "models", "logout", "default"} {
		m := NewModel(t.Context(), newFakeRunner(), Config{})
		d := &connectionDialog{title: "Connect", field: field}
		if field != "key" {
			d.options = []ConnectionOption{{Label: "target"}}
		}
		m.connectionDialog = d
		m.width, m.height = 80, 24
		if strings.Contains(m.View(), warning) {
			t.Fatal("unexpected full access")
		}
		m.permissionSnapshot.EffectiveMode = app.PermissionModeFullAccess
		for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 60, Height: 8}, {Width: 42, Height: 12}, {Width: 42, Height: 1}} {
			m, _ = update(t, m, size)
			view := m.View()
			if !strings.Contains(view, warning) || lipgloss.Height(view) > size.Height || lipgloss.Width(view) > size.Width {
				t.Errorf("warning missing or clipped for %s at %v", field, size)
			}
			if _, visible := m.connectionCard(); size.Width == 80 && (!visible || !strings.Contains(view, "Connect")) {
				t.Error("card hidden", field)
			}
		}
	}
}

/* TestQueuedBeforeSwitch verifies that operation completion releases the queue before a later model change. */
func TestQueuedBeforeSwitch(t *testing.T) {
	for _, terminal := range []string{"compact", "compact failure", "cancelled", "prepare failure", "empty", "fork", "empty fork", "invalid effort", "restricted", "session failure"} {
		t.Run(terminal, func(t *testing.T) {
			r := newFakeRunner()
			r.model = "old"
			m := NewModel(t.Context(), r, Config{Model: "old", Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
				t.Fatal("switch overtook the queued prompt")
				return ConnectionResult{}, nil
			}})
			var done tea.Msg
			m.running = true
			switch terminal {
			case "compact", "compact failure", "cancelled":
				m.running = false
				if terminal == "compact failure" {
					r.compactErr = errors.New("compact failed")
				}
				if terminal == "cancelled" {
					r.compactErr = context.Canceled
				}
				m.input = []rune("/compact")
				var cmd tea.Cmd
				m, cmd = update(t, m, keyEnter())
				if !m.running || cmd == nil {
					t.Fatal("compact was not started")
				}
				done = cmd()
			case "session failure":
				done = newSessionFinishedMsg{err: errors.New("new session failed")}
			default:
				ready := promptCommandReadyMsg{}
				switch terminal {
				case "prepare failure":
					ready.err = errors.New("failed")
				case "fork":
					ready.result = slash.ExecutionResult{Fork: true, Content: "report"}
				case "empty fork":
					ready.result.Fork = true
				case "invalid effort":
					ready.result = slash.ExecutionResult{Content: "invalid", Effort: "invalid"}
				case "restricted":
					r.supportRestrictions = false
					ready.result = slash.ExecutionResult{Content: "restricted", AllowedTools: []string{"read_file"}}
				}
				done = ready
			}
			m.input = []rune("for old")
			m, queued := update(t, m, keyEnter())
			if queued != nil || len(m.queuedPrompts) != 1 {
				t.Fatal("prompt was not queued")
			}
			m, run := update(t, m, done)
			if !m.running || run == nil || len(m.queuedPrompts) != 0 {
				t.Fatal("earlier prompt was left behind")
			}
			m.input = []rune("/model")
			m, switchCmd := update(t, m, keyEnter())
			if switchCmd != nil || m.planCancel != nil || r.model != "old" {
				t.Fatal("picker overtook pending work")
			}
			m, _ = update(t, m, run())
			if strings.Join(r.runs, ",") != "for old" || m.running {
				t.Fatal("wrong queued delivery", r.runs)
			}
		})
	}
}

/* TestQueuedConnectionOrder uses the production callback to publish a queued switch before a later prompt. */
func TestQueuedConnectionOrder(t *testing.T) {
	r := newFakeRunner()
	r.model = "old"
	m := NewModel(t.Context(), r, Config{Model: "old", Connections: func(_ context.Context, req ConnectionRequest, _ func(string)) (ConnectionResult, error) {
		if req.Action != "direct" || req.Model != "new" {
			t.Fatal("unexpected request", req.Action)
		}
		r.model = req.Model
		return ConnectionResult{Changed: true, Provider: "b", Model: req.Model, OfferDefault: true}, nil
	}})
	m.width, m.height = 100, 28
	m.input = []rune("/compact")
	m, compact := update(t, m, keyEnter())
	for _, line := range []string{"/model new", "for new"} {
		m.input = []rune(line)
		m, _ = update(t, m, keyEnter())
	}
	m, change := update(t, m, compact())
	if change == nil || m.running || m.planCancel == nil || len(m.queuedPrompts) != 1 {
		t.Fatal("queued model change did not start first")
	}
	m, cmd := update(t, m, change())
	if cmd != nil || m.connectionDialog == nil || m.modelName != "new" {
		t.Fatal("prompt skipped confirmation")
	}
	m, cmd = update(t, m, keyEnter())
	if cmd == nil || !m.running || r.model != "new" {
		t.Fatal("prompt did not follow the model change")
	}
	m, _ = update(t, m, cmd())
	if strings.Join(r.runs, ",") != "for new" || len(m.queuedPrompts) > 0 {
		t.Fatal("wrong delivery", r.runs)
	}
}

/* TestDeferredPromptBlocksPicker protects the interval before cancelled input restoration. */
func TestDeferredPromptBlocksPicker(t *testing.T) {
	for _, line := range []string{"/login", "/logout", "/model", "/model other"} {
		m := NewModel(t.Context(), newFakeRunner(), Config{Model: "old", Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
			t.Fatal("unexpected change")
			return ConnectionResult{}, nil
		}})
		m.queuePrompt("first")
		m.input = []rune(line)
		m, cmd := update(t, m, keyEnter())
		if cmd != nil || m.planCancel != nil || m.connectionDialog != nil || len(m.queuedPrompts) == 0 || m.queuedPrompts[0].text != "first" {
			t.Error("overtook queue", line)
		}
	}
}

/* TestQueueAfterForm checks that a form defers dispatch only while it owns input. */
func TestQueueAfterForm(t *testing.T) {
	for _, form := range []string{"permissions", "effort", "rewind"} {
		for _, result := range []string{"cancel", "save", "error"} {
			if form == "rewind" && result == "save" {
				continue
			}
			t.Run(form+"/"+result, func(t *testing.T) {
				r := newFakeRunner()
				r.model = "old"
				m := NewModel(t.Context(), r, Config{Model: "old", ProviderProtocol: "openai", Connections: func(_ context.Context, req ConnectionRequest, _ func(string)) (ConnectionResult, error) {
					if req.Action != "direct" || req.Model != "new" {
						t.Fatal("unexpected action", req.Action)
					}
					r.model = req.Model
					return ConnectionResult{Changed: true, Model: req.Model, Provider: "second"}, nil
				}})
				m.running = true
				for _, line := range []string{"/model new", "later"} {
					m.input = []rune(line)
					m, _ = update(t, m, keyEnter())
				}
				m.homeDir = ""
				if result == "save" {
					m.homeDir = t.TempDir()
				}
				var done tea.Msg
				switch form {
				case "permissions":
					m.input = []rune("/permissions")
					m, _ = update(t, m, keyEnter())
					if m.permissionForm == nil {
						t.Fatal("no permission form")
					}
					if result != "cancel" {
						m.permissionForm.result = permissionFormAsk
					}
					done = permissionDoneMsg{}
				case "effort":
					m.input = []rune("/effort")
					m, _ = update(t, m, keyEnter())
					if m.effortForm == nil {
						t.Fatal("no effort form")
					}
					if result != "cancel" {
						m.effortForm.result = "high"
					}
					done = effortDoneMsg{}
				case "rewind":
					m.rewindSelector = &selector.Model{}
					done = selector.ResultMsg{Action: selector.ActionCancelled}
					if result == "error" {
						done = selector.ResultMsg{Action: selector.ActionRestoreConversation, MessageID: "invalid"}
					}
				}
				m, cmd := update(t, m, runFinishedMsg{})
				if cmd != nil || len(m.queuedPrompts) != 2 || !m.hasBlockingInteraction() {
					t.Fatal("dispatch before dismissal")
				}
				m, cmd = update(t, m, done)
				if cmd == nil || m.planCancel == nil || m.hasBlockingInteraction() || len(m.queuedPrompts) != 1 {
					t.Fatal("no switch after dismissal", m.status)
				}
				if result == "error" && !entriesContain(m.entries, "error", "") {
					t.Fatal("save or selector failure was hidden")
				}
				m, cmd = update(t, m, cmd())
				if cmd == nil || !m.running || r.model != "new" {
					t.Fatal("wrong dispatch", m.status)
				}
				m, _ = update(t, m, cmd())
				if strings.Join(r.runs, ",") != "later" || len(m.queuedPrompts) != 0 {
					t.Fatal("wrong run", r.runs)
				}
			})
		}
	}
}

/* TestDeferredPromptOrder protects pending work during the interval before dispatch. */
func TestDeferredPromptOrder(t *testing.T) {
	m := NewModel(t.Context(), newFakeRunner(), Config{Model: "old"})
	m.queuePrompt("/model next")
	m.input = []rune("later")
	m, cmd := update(t, m, keyEnter())
	if cmd != nil || m.running || len(m.queuedPrompts) != 2 || m.queuedPrompts[1].text != "later" {
		t.Fatal("prompt bypassed pending model switch")
	}
}

/* TestCancelWithWaitingInput checks history even if logout prevents the next run. */
func TestCancelWithWaitingInput(t *testing.T) {
	for _, kind := range []string{"removed", "unavailable", "direct", "draft"} {
		t.Run(kind, func(t *testing.T) {
			r := newFakeRunner()
			r.model = "old"
			m := NewModel(t.Context(), r, Config{Model: "old", Connections: func(_ context.Context, req ConnectionRequest, _ func(string)) (ConnectionResult, error) {
				if kind != "direct" || req.Action != "direct" {
					t.Fatal("unexpected connection change")
				}
				r.model = ""
				return ConnectionResult{Changed: true}, nil
			}})
			r.history = []session.MessageRecord{historyRecord(0, "cancelled", schema.Message{Role: schema.RoleUser, Content: "early"})}
			m.running = true
			m.cancelRun = func() {}
			if kind == "draft" {
				m.input = []rune("editing")
			} else {
				lines := []string{"first", "second"}
				if kind == "direct" {
					lines = append([]string{"/model next"}, lines...)
				}
				for _, line := range lines {
					m.input = []rune(line)
					m, _ = update(t, m, keyEnter())
				}
			}
			m.checkLogin = func(context.Context) (bool, error) {
				if kind == "unavailable" {
					return false, errors.New("temporarily unavailable")
				}
				r.model = ""
				return true, nil
			}
			m, _ = update(t, m, keyCtrlC())
			m, cmd := update(t, m, runFinishedMsg{err: context.Canceled})
			if kind != "draft" {
				if cmd == nil || m.planCancel != nil || m.running {
					t.Fatal("expected deferred dispatch after cancellation")
				}
				m, cmd = update(t, m, cmd())
			}
			if r.truncatedSeq != -1 {
				t.Fatal("rewound over waiting input")
			}
			if cmd != nil {
				if kind != "direct" || m.planCancel == nil {
					t.Fatal("unexpected command")
				}
				m, cmd = update(t, m, cmd())
			}
			if cmd != nil || m.running || len(m.queuedPrompts) > 0 || len(r.runs) > 0 {
				t.Fatal("retained or replayed blocked input")
			}
			if kind == "draft" {
				if string(m.input) != "editing" {
					t.Fatal("lost new draft")
				}
				return
			}
			for _, want := range []string{"second", "first"} {
				m, _ = update(t, m, keyUp())
				if string(m.input) != want {
					t.Fatal("missing history", want)
				}
			}
			m.applySelection(ConnectionResult{Model: "other"})
			if _, retry := m.startQueuedPromptIfReady(); retry != nil {
				t.Fatal("replayed after login")
			}
		})
	}
}

/* TestLateRestoreAfterSubmission exercises input received between rewind and UI delivery. */
func TestLateRestoreAfterSubmission(t *testing.T) {
	for _, kind := range []string{"draft", "removed", "transient", "new run"} {
		t.Run(kind, func(t *testing.T) {
			r := newFakeRunner()
			r.model = "old"
			m := NewModel(t.Context(), r, Config{Model: "old", Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
				t.Fatal("unexpected selection")
				return ConnectionResult{}, nil
			}})
			done := cancelRestoreFinishedMsg{outcome: app.RestoreInputOutcome{Restored: true, Input: "earlier"}}
			m.input = []rune("newer")
			if kind != "draft" {
				m.checkLogin = func(context.Context) (bool, error) {
					switch kind {
					case "removed":
						r.model = ""
						return true, nil
					case "transient":
						return false, errors.New("busy")
					}
					return false, nil
				}
				var cmd tea.Cmd
				m, cmd = update(t, m, keyEnter())
				if kind == "new run" {
					if cmd == nil {
						t.Fatal("no run")
					}
					m, _ = update(t, m, cmd())
				} else if cmd != nil {
					t.Fatal("unexpected run")
				}
			}
			m, _ = update(t, m, done)
			if kind != "draft" {
				m, _ = update(t, m, keyUp())
			}
			if string(m.input) != "newer" {
				t.Fatal("late rewind discarded input", kind)
			}
		})
	}
}

/* TestDeferredCommandAdmission runs input between cancelled completion and queued dispatch. */
func TestDeferredCommandAdmission(t *testing.T) {
	for _, line := range []string{"/inspect file", "/fork file", "/compact", "/autodev WORK.md", "/scenario fixture:workflow {}", "arguments", "/effort", "/rewind", "!echo hi", "/new", "/clear"} {
		t.Run(line, func(t *testing.T) {
			r := newScenarioTestRunner()
			r.model = "old"
			r.history = []session.MessageRecord{historyRecord(0, "prior", schema.Message{Role: schema.RoleUser, Content: "earlier"})}
			m := NewModel(t.Context(), r, Config{Model: "old", ProviderProtocol: "openai", Autodev: func(context.Context, string, autodev.Reporter) error { t.Fatal("unexpected Autodev"); return nil }, Connections: func(_ context.Context, req ConnectionRequest, _ func(string)) (ConnectionResult, error) {
				if req.Action != "direct" || req.Model != "next" {
					t.Fatal("unexpected selection")
				}
				r.model = "next"
				return ConnectionResult{Changed: true, Model: "next", Provider: "second"}, nil
			}})
			if strings.HasPrefix(line, "/inspect") || strings.HasPrefix(line, "/fork") {
				kind := "inline"
				if strings.HasPrefix(line, "/fork") {
					kind = "fork"
				}
				m = m.WithRegistry(newRegistryWithPromptCommandFrontmatter(t, strings.Fields(line)[0][1:], "inspect", slash.Frontmatter{Context: kind}), slash.NewExecutor())
			}
			m.running, m.cancelRun = true, func() {}
			for _, queued := range []string{"/model next", "for next"} {
				m.input = []rune(queued)
				m, _ = update(t, m, keyEnter())
			}
			m, _ = update(t, m, keyCtrlC())
			m, resume := update(t, m, runFinishedMsg{err: context.Canceled})
			if resume == nil || m.running || len(m.queuedPrompts) != 2 {
				t.Fatal("missing deferred dispatch")
			}
			if line == "arguments" {
				m.pendingScenario = &r.catalog.Entries[1]
				m.input = []rune("{}")
			} else {
				m.input = []rune(line)
			}
			m, cmd := update(t, m, keyEnter())
			if line == "/new" || line == "/clear" {
				if cmd == nil || !m.running {
					t.Fatal("blocked deliberate reset")
				}
				m, _ = update(t, m, cmd())
				m, cmd = update(t, m, resume())
				if cmd != nil || len(m.queuedPrompts) != 0 || m.running || m.planCancel != nil {
					t.Fatal("replayed old work")
				}
				return
			}
			if m.running || cmd != nil || m.hasBlockingInteraction() || len(m.queuedPrompts) != 2 {
				t.Fatal("intervening command started", m.status)
			}
			m, cmd = update(t, m, resume())
			if cmd == nil || m.planCancel == nil {
				t.Fatal("missing switch", m.status)
			}
			m, cmd = update(t, m, cmd())
			if cmd == nil || !m.running || r.model != "next" {
				t.Fatal("wrong model")
			}
			m, _ = update(t, m, cmd())
			if strings.Join(r.runs, ",") != "for next" || len(r.commands) > 0 {
				t.Fatal("unexpected execution")
			}
			if line == "arguments" {
				m.recallPreviousInput()
				if m.pendingScenario == nil || m.pendingScenario.ID != "fixture:workflow" || string(m.input) != "{}" {
					t.Fatal("lost pending scenario")
				}
			}
		})
	}
}

/* TestAutomaticRestoreKeepsLocalHistory contrasts cancellation with deliberate rewind. */
func TestAutomaticRestoreKeepsLocalHistory(t *testing.T) {
	r := newScenarioTestRunner()
	r.model = ""
	m := NewModel(t.Context(), r, Config{Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
		t.Fatal("unexpected selection")
		return ConnectionResult{}, nil
	}}).WithRegistry(newRegistryWithPromptCommand(t, "inspect", "inspect"), slash.NewExecutor())
	m.input = []rune("blocked before login")
	m, _ = update(t, m, keyEnter())
	m.pendingScenario = &r.catalog.Entries[1]
	m.input = []rune("{}")
	m, _ = update(t, m, keyEnter())
	r.model = "current"
	m.applySelection(ConnectionResult{Model: "current"})
	m.input = []rune("later")
	m, _ = update(t, m, keyEnter())
	if !m.running {
		t.Fatal("missing run")
	}
	r.history = []session.MessageRecord{historyRecord(0, "earlier", schema.Message{Role: schema.RoleUser, Content: "prior"}), historyRecord(1, "current", schema.Message{Role: schema.RoleUser, Content: "later"})}
	m.input = []rune("/inspect file")
	m, _ = update(t, m, keyEnter())
	m, _ = update(t, m, keyCtrlC())
	m, cmd := update(t, m, runFinishedMsg{err: context.Canceled, operationID: m.activeOperationID})
	if cmd == nil {
		t.Fatal("missing input restoration")
	}
	m, cmd = update(t, m, cmd())
	if cmd != nil || m.running || len(m.queuedPrompts) != 0 || r.truncatedSeq != 1 || string(m.input) != "later" {
		t.Fatal("wrong automatic restoration")
	}
	for _, want := range []string{"/inspect file", "later", "{}", "blocked before login"} {
		m.recallPreviousInput()
		if string(m.input) != want || (m.pendingScenario != nil) != (want == "{}") {
			t.Fatalf("want %q, got %q", want, string(m.input))
		}
	}
	m, _ = update(t, m, selector.ResultMsg{Action: selector.ActionRestoreConversation, MessageID: "0"})
	if len(m.inputHistory) != 0 || m.pendingScenario != nil || len(m.scenarioHistory) != 0 || string(m.input) != "prior" {
		t.Fatal("explicit rewind retained obsolete history")
	}
}

/* TestSessionRefreshKeepsNewInput preserves work submitted after reset begins. */
func TestSessionRefreshKeepsNewInput(t *testing.T) {
	for _, line := range []string{"/new", "/clear"} {
		t.Run(line, func(t *testing.T) {
			r := &projectHistoryRunner{fakeRunner: newFakeRunner(), projectHistory: []string{"older"}}
			r.model = ""
			m := NewModel(t.Context(), r, Config{Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
				t.Fatal("unexpected connection")
				return ConnectionResult{}, nil
			}})
			m.addInputHistory("obsolete")
			m.scenarioHistory = map[int]*app.ScenarioEntry{0: {ID: "obsolete"}}
			m.input = []rune(line)
			m, start := update(t, m, keyEnter())
			if !m.running || start == nil {
				t.Fatal("no reset")
			}
			for _, text := range []string{"first draft", "{}", "second draft"} {
				if text == "{}" {
					m.pendingScenario = &app.ScenarioEntry{ID: "fixture:workflow"}
				}
				m.input = []rune(text)
				var cmd tea.Cmd
				m, cmd = update(t, m, keyEnter())
				if cmd != nil || len(m.queuedPrompts) > 0 || !strings.Contains(m.status, "/login") {
					t.Fatal("unexpected admission", m.status)
				}
			}
			r.projectHistory = []string{"newer project entry", "project latest"}
			m, cmd := update(t, m, start())
			if cmd != nil || m.running || len(r.runs) > 0 || len(m.queuedPrompts) != 0 {
				t.Fatal("replayed unsent input")
			}
			if len(m.inputHistory) != 5 {
				t.Fatal("wrong merged history", m.inputHistory)
			}
			for _, want := range []string{"second draft", "{}", "first draft", "project latest", "newer project entry"} {
				m.recallPreviousInput()
				if string(m.input) != want || (m.pendingScenario != nil) != (want == "{}") || (m.pendingScenario != nil && m.pendingScenario.ID != "fixture:workflow") {
					t.Fatal("wrong recall", want, string(m.input))
				}
			}
		})
	}
}

/* TestQuitDuringLogout checks exit feedback while either kind of login is being removed. */
func TestQuitDuringLogout(t *testing.T) {
	for _, request := range []ConnectionRequest{{Action: "forget", KeyRef: "key"}, {Action: "forget", Account: "account"}} {
		m := NewModel(t.Context(), newFakeRunner(), Config{Connections: func(ctx context.Context, r ConnectionRequest, _ func(string)) (ConnectionResult, error) {
			if r != request || ctx.Err() != nil {
				t.Fatal("exit changed or cancelled the selected logout")
			}
			return ConnectionResult{Message: "Signed out."}, nil
		}})
		m.width, m.height = 100, 24
		next, finish := m.requestConnection(request)
		m = next.(Model)
		for _, key := range []string{"ctrl+c", "/exit", "/quit"} {
			var cmd tea.Cmd
			if key == "ctrl+c" {
				m, cmd = update(t, m, keyCtrlC())
			} else {
				m.input = []rune(key)
				m, cmd = update(t, m, keyEnter())
			}
			if cmd != nil || !m.planLoggingOut || strings.Contains(m.status, "ChatGPT") || !strings.Contains(m.View(), "Quit again") {
				t.Errorf("unexpected %s while removing login: %q", key, m.status)
			}
		}
		m, _ = update(t, m, keyEsc())
		m, _ = update(t, m, finish())
		if m.planLoggingOut || !entriesContain(m.entries, "command", "Signed out.") {
			t.Fatal("missing logout result")
		}
		m.input = []rune("/quit")
		_, cmd := update(t, m, keyEnter())
		if cmd == nil {
			t.Fatal("quit blocked after logout")
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatal("expected quit")
		}
	}
}
