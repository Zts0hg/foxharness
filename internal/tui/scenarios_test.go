package tui

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/internal/app"
	"github.com/Zts0hg/foxharness/internal/slash"
	tea "github.com/charmbracelet/bubbletea"
)

/* scenarioTestRunner records the optional application port independently of ordinary runs. */
type scenarioTestRunner struct {
	*fakeRunner
	catalog  app.ScenarioCatalog
	commands []app.ScenarioCommand
	invoke   func(context.Context, app.ScenarioCommand, app.ScenarioSink) (app.ScenarioOutcome, error)
}

/* TestScenarioBusyCommandsCannotReplaceCancelOrOperation leaves one cancellation owner. */
func TestScenarioBusyCommandsCannotReplaceCancelOrOperation(t *testing.T) {
	r := newScenarioTestRunner()
	r.invoke = func(ctx context.Context, command app.ScenarioCommand, _ app.ScenarioSink) (app.ScenarioOutcome, error) {
		if ctx.Err() != context.Canceled {
			t.Fatal("active cancellation owner was replaced")
		}
		return app.ScenarioOutcome{EntryID: command.EntryID, Status: "cancelled"}, ctx.Err()
	}
	m := NewModel(context.Background(), r, Config{}).WithRegistry(newRegistryWithPromptCommand(t, "legacy", "legacy"), slash.NewExecutor())
	next, run := m.handleSlashCommand("/scenario fixture:skill []")
	m = next.(Model)
	id := m.activeOperationID
	for _, text := range []string{"/scenario fixture:skill []", "/new", "/clear", "/compact", "/rewind", "/checkpoint", "/autodev", "/legacy"} {
		next, cmd := m.handleSlashCommand(text)
		m = next.(Model)
		if cmd != nil || !m.running || m.activeOperationID != id || m.activeScenario != "fixture:skill" {
			t.Fatalf("%s replaced active scenario", text)
		}
	}
	next, _ = m.handleSlashCommand("/cancel")
	msg := run()
	next, _ = next.(Model).Update(msg)
	if next.(Model).running || next.(Model).cancelRun != nil {
		t.Fatal("cancellation did not finish")
	}
}

/* TestScenarioCompletionDrainsSharedEventsInOrder delivers login and permission notices before the terminal. */
func TestScenarioCompletionDrainsSharedEventsInOrder(t *testing.T) {
	m := NewModel(t.Context(), newScenarioTestRunner(), Config{MCP: &fakeMCP{}})
	next, run := m.handleSlashCommand("/scenario fixture:workflow {}")
	m = next.(Model)
	next, login := m.handleSlashCommand("/mcp login browser")
	m = next.(Model)
	if run == nil || login == nil {
		t.Fatal("expected concurrent scenario and login")
	}
	start := len(m.entries)
	id := m.activeOperationID
	m.events <- runEventMsg{operationID: id, role: "system", body: "before"}
	loginResult := login()
	m.events <- runEventMsg{operationID: id + 1, role: "system", body: "stale"}
	m.events <- permissionAutoApprovedMsg{action: "read file"}
	m.events <- runEventMsg{operationID: id, role: "system", body: "after"}
	next, _ = m.Update(run())
	m = next.(Model)
	var got []string
	for _, entry := range m.entries[start:] {
		if entry.title == "scenario result" {
			break
		}
		got = append(got, entry.role+" "+entry.body)
	}
	want := []string{"system before", "command Open this URL to authorize: http://localhost/authorize", "review read file", "system after"}
	if !reflect.DeepEqual(got, want) || len(m.events) != 0 {
		t.Fatalf("events before terminal = %q, remaining = %d", got, len(m.events))
	}
	next, _ = m.Update(loginResult)
	if !entriesContain(next.(Model).entries, "command", "management complete") {
		t.Fatal("missing login result")
	}
}

/* TestScenarioStageCompletionKeepsQueueUntilOneOuterTerminal preserves all stage evidence. */
func TestScenarioStageCompletionKeepsQueueUntilOneOuterTerminal(t *testing.T) {
	for _, cancelled := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "cancelled"}[cancelled], func(t *testing.T) {
			r := newScenarioTestRunner()
			started, release := make(chan struct{}), make(chan struct{})
			var terminal app.ScenarioOutcome
			r.invoke = func(ctx context.Context, c app.ScenarioCommand, sink app.ScenarioSink) (app.ScenarioOutcome, error) {
				if sink == nil {
					close(started)
					return app.ScenarioOutcome{}, errors.New("missing scenario progress sink")
				}
				for i, fact := range []app.Notification{
					{Kind: app.NotificationRunStarted, RunID: "first"},
					{Kind: app.NotificationMessage, RunID: "first", Content: "first answer"},
					{Kind: app.NotificationRunCompleted, RunID: "first"},
					{Kind: "stage_completed", RunID: "first"},
				} {
					sink.NotifyScenario(ctx, app.ScenarioNotification{InvocationID: "inv", EntryID: c.EntryID, Sequence: uint64(i + 1), Fact: fact})
				}
				close(started)
				<-release
				terminal = app.ScenarioOutcome{InvocationID: "inv", EntryID: c.EntryID, Status: "succeeded", Runs: []app.ScenarioRunResult{
					{Status: "succeeded", Run: app.RunOutcome{SessionID: "session", RunID: "first", FinalMessage: "first answer"}},
					{Status: "succeeded", Run: app.RunOutcome{SessionID: "session", RunID: "second", FinalMessage: "second answer", Usage: app.Usage{InputTokens: 12}}},
				}}
				if cancelled {
					terminal.Status = "cancelled"
					terminal.Runs[1].Status = "cancelled"
					terminal.Runs[1].Run.Partial = true
					return terminal, ctx.Err()
				}
				return terminal, nil
			}
			m := NewModel(context.Background(), r, Config{})
			next, cmd := m.handleSlashCommand("/scenario fixture:skill []")
			m = next.(Model)
			finished := make(chan tea.Msg, 1)
			go func() { finished <- cmd() }()
			select {
			case <-started:
			case <-time.After(3 * time.Second):
				t.Fatal("scenario did not start")
			}
			if len(m.events) == 0 {
				close(release)
				<-finished
				t.Fatal("stage progress missing")
			}
			m.input = []rune("queued ordinary prompt")
			next, _ = m.submitInput()
			m = next.(Model)
			for len(m.events) > 0 {
				next, _ = m.Update(<-m.events)
				m = next.(Model)
			}
			if !m.running || len(m.queuedPrompts) != 1 || len(r.runs) != 0 {
				t.Fatal("stage finished outer operation or drained queue")
			}
			if cancelled {
				next, _ = m.handleKey(tea.KeyMsg{Type: tea.KeyCtrlC})
				m = next.(Model)
			}
			close(release)
			msg := <-finished
			next, queued := m.Update(msg)
			m = next.(Model)
			if !reflect.DeepEqual(m.lastScenarioOutcome, &terminal) {
				t.Fatal("lost full terminal evidence")
			}
			if queued == nil || !m.running || m.activeScenario != "" || len(m.queuedPrompts) != 0 {
				t.Fatal("outer terminal did not release queued prompt")
			}
			var first, second int
			for _, entry := range m.entries {
				if entry.body == "first answer" {
					first++
				}
				if entry.body == "second answer" {
					second++
				}
			}
			if first != 1 || second != 1 {
				t.Fatalf("duplicated/lost stage output: first=%d second=%d", first, second)
			}
			count := len(m.entries)
			next, duplicate := m.Update(msg)
			m = next.(Model)
			if duplicate != nil || len(m.entries) != count {
				t.Fatal("outer terminal presented twice")
			}
			queued()
			if len(r.commands) != 1 || len(r.runs) != 1 {
				t.Fatal("duplicate scenario/model execution")
			}
		})
	}
}

/* ScenarioCatalog supplies explicit startup identities. */
func (r *scenarioTestRunner) ScenarioCatalog() app.ScenarioCatalog { return r.catalog }

/* InvokeScenario records the unmodified structured command. */
func (r *scenarioTestRunner) InvokeScenario(ctx context.Context, c app.ScenarioCommand, sink app.ScenarioSink) (app.ScenarioOutcome, error) {
	r.commands = append(r.commands, c)
	if r.invoke != nil {
		return r.invoke(ctx, c, sink)
	}
	return app.ScenarioOutcome{InvocationID: "invocation", EntryID: c.EntryID, Status: "succeeded"}, nil
}

/* newScenarioTestRunner provides both skill and programmatic argument contracts. */
func newScenarioTestRunner() *scenarioTestRunner {
	return &scenarioTestRunner{fakeRunner: newFakeRunner(), catalog: app.ScenarioCatalog{Entries: []app.ScenarioEntry{
		{ID: "fixture:skill", Package: "fixture", Name: "skill", Kind: "skill"},
		{ID: "fixture:workflow", Package: "fixture", Name: "workflow", Kind: "worker"},
	}}}
}

/* selectScenarioMenu follows the real completion selection rather than a textual alias. */
func selectScenarioMenu(t *testing.T, m Model, id string) Model {
	t.Helper()
	m.input = []rune("/")
	m.inputCursor = 1
	for i, c := range m.matchingSlashCommands() {
		if c.Scenario != nil && c.Scenario.ID == id {
			m.slashSelection = i
			m.completeSlashCommand()
			return m
		}
	}
	t.Fatalf("missing explicit menu action %s", id)
	return m
}

/* TestScenarioMenuRetainsIdentityAndStructuredArguments exercises the same command contract as programs. */
func TestScenarioMenuRetainsIdentityAndStructuredArguments(t *testing.T) {
	for _, test := range []struct{ id, arguments string }{
		{"fixture:skill", `["", "two words", "a\\b\"c", "  "]`},
		{"fixture:workflow", `{"text":"two words", "empty":"", "quote":"a\"b"}`},
	} {
		t.Run(test.id, func(t *testing.T) {
			r := newScenarioTestRunner()
			m := selectScenarioMenu(t, NewModel(context.Background(), r, Config{}), test.id)
			if m.pendingScenario == nil || m.pendingScenario.ID != test.id {
				t.Fatal("selection lost identity")
			}
			m.input = []rune(test.arguments)
			next, cmd := m.submitInput()
			if cmd == nil || !next.(Model).running {
				t.Fatal("scenario not admitted")
			}
			msg := cmd()
			if _, ok := msg.(scenarioFinishedMsg); !ok {
				t.Fatalf("ordinary terminal owner: %T", msg)
			}
			if len(r.runs) != 0 || len(r.commands) != 1 || r.commands[0].EntryID != test.id {
				t.Fatal("wrong dispatch")
			}
			var want, got any
			_ = json.Unmarshal([]byte(test.arguments), &want)
			_ = json.Unmarshal(r.commands[0].Arguments, &got)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("arguments changed: %#v", got)
			}
		})
	}
}

/* TestScenarioLauncherDoesNotShadowLegacyNameOrAlias keeps explicit actions available under conflicts. */
func TestScenarioLauncherDoesNotShadowLegacyNameOrAlias(t *testing.T) {
	for _, conflict := range []string{"none", "name", "alias", "core"} {
		t.Run(conflict, func(t *testing.T) {
			r := newScenarioTestRunner()
			m := NewModel(context.Background(), r, Config{})
			if conflict == "name" {
				m = m.WithRegistry(newRegistryWithPromptCommand(t, "scenario", "legacy"), slash.NewExecutor())
			}
			if conflict == "alias" {
				registry := newRegistryWithPromptCommandFrontmatter(t, "legacy", "legacy", slash.Frontmatter{Aliases: []string{"scenario"}})
				m = m.WithRegistry(registry, slash.NewExecutor())
			}
			if conflict == "core" {
				original := slashCommands
				slashCommands = append(append([]slashCommand(nil), original...), slashCommand{Name: "/scenario"})
				defer func() { slashCommands = original }()
			}
			if m.scenarioLauncherAvailable() != (conflict == "none") {
				t.Fatal("launcher conflict not respected")
			}
			m = selectScenarioMenu(t, m, "fixture:skill")
			m.input = []rune(`[]`)
			_, cmd := m.submitInput()
			cmd()
			if len(r.commands) != 1 || len(r.runs) != 0 {
				t.Fatal("explicit action routed into legacy dispatch")
			}
		})
	}
}

/* TestScenarioLauncherRespectsMixedCaseCommands keeps the original command spelling available. */
func TestScenarioLauncherRespectsMixedCaseCommands(t *testing.T) {
	for _, name := range []string{"Scenario", "legacy"} {
		t.Run(name, func(t *testing.T) {
			r := newScenarioTestRunner()
			fm := slash.Frontmatter{}
			if name == "legacy" {
				fm.Aliases = []string{"Scenario"}
			}
			registry := newRegistryWithPromptCommandFrontmatter(t, name, "Legacy: $ARGUMENTS", fm)
			m := NewModel(context.Background(), r, Config{}).WithRegistry(registry, slash.NewExecutor())
			m, _ = update(t, m, keyRunes("/Scenario arg"))
			drivePromptCommand(t, m)
			if len(r.runs) != 1 || r.runs[0] != "Legacy: arg" || len(r.commands) != 0 {
				t.Fatalf("legacy runs=%v scenario commands=%v", r.runs, r.commands)
			}
		})
	}
}

/* TestScenarioStartupReportsRejectedPackages includes packages with no selectable entries. */
func TestScenarioStartupReportsRejectedPackages(t *testing.T) {
	r := newScenarioTestRunner()
	r.catalog = app.ScenarioCatalog{Packages: []app.PackageState{
		{Name: "conflicting", Status: "rejected", Reason: "entry conflicts with a legacy alias"},
		{Name: "tools-only", Status: "rejected", Reason: "worker registration mismatch"},
		{Name: "healthy", Status: "enabled"},
	}}
	registry := newRegistryWithPromptCommand(t, "scenario", "Legacy")
	m := NewModel(context.Background(), r, Config{}).WithRegistry(registry, slash.NewExecutor())
	if m.scenarioLauncherAvailable() {
		t.Fatal("launcher took over the legacy command")
	}
	for _, item := range r.catalog.Packages[:2] {
		if !entriesContain(m.entries, "error", item.Name) || !entriesContain(m.entries, "error", item.Reason) {
			t.Errorf("missing startup rejection for %s: %+v", item.Name, m.entries)
		}
	}
	if entriesContain(m.entries, "error", "healthy") || len(m.inputHistory) != 0 {
		t.Fatal("unexpected startup error or user history")
	}
}

/* TestScenarioInvalidOrUnavailableSelectionNeverFallsThrough rejects malformed input with attribution. */
func TestScenarioInvalidOrUnavailableSelectionNeverFallsThrough(t *testing.T) {
	for _, test := range []struct{ id, arguments string }{
		{"fixture:skill", `{}`}, {"fixture:skill", `[1]`}, {"fixture:skill", `[null]`},
		{"fixture:workflow", `[]`}, {"fixture:workflow", `null`}, {"fixture:skill", `["unterminated]`},
		{"missing:entry", `[]`},
	} {
		t.Run(test.id+test.arguments, func(t *testing.T) {
			r := newScenarioTestRunner()
			m := NewModel(context.Background(), r, Config{})
			next, cmd := m.handleSlashCommand("/scenario " + test.id + " " + test.arguments)
			if cmd != nil {
				cmd()
			}
			if len(r.commands) != 0 || len(r.runs) != 0 || next.(Model).running {
				t.Fatal("invalid request executed")
			}
			if !entriesContain(next.(Model).entries, "error", test.id) {
				t.Fatal("failure missing selected identity")
			}
		})
	}
	r := newScenarioTestRunner()
	m := selectScenarioMenu(t, NewModel(context.Background(), r, Config{}), "fixture:skill")
	r.catalog = app.ScenarioCatalog{Packages: []app.PackageState{{Name: "fixture", Status: "unavailable", Reason: "worker exited"}}}
	m.input = []rune(`[]`)
	next, cmd := m.submitInput()
	if cmd != nil || !entriesContain(next.(Model).entries, "error", "worker exited") {
		t.Fatal("stale selection lost availability reason")
	}
	m = selectScenarioMenu(t, NewModel(context.Background(), newScenarioTestRunner(), Config{}), "fixture:skill")
	m.input = []rune(strings.Repeat("x", (1<<20)+1))
	if _, cmd := m.submitInput(); cmd != nil {
		t.Fatal("oversized arguments admitted")
	}
}
