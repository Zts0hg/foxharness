package tui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/internal/app"
	"github.com/Zts0hg/foxharness/internal/slash"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

/* TestScenarioLauncherPicker exercises the two confirmations before an invocation. */
func TestScenarioLauncherPicker(t *testing.T) {
	for _, open := range []tea.KeyMsg{keyEnter(), keyTab()} {
		t.Run(open.String(), func(t *testing.T) {
			r := newScenarioTestRunner()
			m := NewModel(context.Background(), r, Config{})
			m, _ = update(t, m, tea.WindowSizeMsg{Width: 80, Height: 14})
			m.inputHistory = []string{"earlier"}
			m, _ = update(t, m, keyRunes("/scenario"))
			m, cmd := update(t, m, open)
			view := stripANSI(m.View())
			if cmd != nil || m.running || strings.Contains(view, "ERROR") ||
				!strings.Contains(view, "❯ Scenario: fixture:skill") ||
				!strings.Contains(view, "Scenario: fixture:workflow") || strings.Contains(view, "❯ /scenario") {
				t.Fatalf("launcher should show only scenario choices:\n%s", view)
			}
			assertViewFitsTerminal(t, m)
			m, _ = update(t, m, keyDown())
			m, cmd = update(t, m, keyEnter())
			if cmd != nil || m.running || m.pendingScenario == nil || m.pendingScenario.ID != "fixture:workflow" ||
				!strings.Contains(stripANSI(m.View()), "JSON object") || len(m.inputHistory) != 1 {
				t.Fatalf("expected an editor before running:\n%s", stripANSI(m.View()))
			}
			m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyCtrlU})
			const raw = `{"topic": "two words"}`
			m, _ = update(t, m, keyPaste(raw))
			m, cmd = update(t, m, keyEnter())
			if cmd == nil || !m.running || m.activeScenario != "fixture:workflow" {
				t.Fatalf("confirmation failed:\n%s", stripANSI(m.View()))
			}
			cmd()
			if len(r.runs) != 0 || len(r.commands) != 1 || r.commands[0].EntryID != "fixture:workflow" || string(r.commands[0].Arguments) != raw {
				t.Fatalf("wrong dispatch: %#v", r.commands)
			}
		})
	}
}

/* TestScenarioLauncherEmptyAndCancelled keeps incomplete selections out of the conversation. */
func TestScenarioLauncherEmptyAndCancelled(t *testing.T) {
	r := newScenarioTestRunner()
	m := NewModel(context.Background(), r, Config{})
	m.inputHistory = []string{"earlier", "/scenario"}
	m, _ = update(t, m, keyUp())
	m, _ = update(t, m, keyEnter())
	m, _ = update(t, m, keyDown())
	if !strings.Contains(stripANSI(m.View()), "❯ Scenario: fixture:workflow") {
		t.Fatalf("recalled launcher did not navigate choices:\n%s", stripANSI(m.View()))
	}
	m, _ = update(t, m, keyEsc())
	m, _ = update(t, m, pendingEscTimeoutMsg{id: m.pendingEscID})
	if m.hasSlashMenu() || len(m.input) != 0 || len(m.inputHistory) != 2 || m.pendingScenario != nil {
		t.Fatal("Esc did not cancel the picker cleanly")
	}
	r.catalog = app.ScenarioCatalog{}
	m, _ = update(t, m, keyRunes("/scenario"))
	m, cmd := update(t, m, keyEnter())
	view := stripANSI(m.View())
	if cmd != nil || m.running || !strings.Contains(view, "No scenario entries") || !strings.Contains(view, "fox package list") || strings.Contains(view, "ERROR") {
		t.Fatalf("empty catalog did not explain the next step:\n%s", view)
	}
}

/* TestScenarioLauncherTypedArguments guards direct invocation and exact identity while typing. */
func TestScenarioLauncherTypedArguments(t *testing.T) {
	r := newScenarioTestRunner()
	m := NewModel(context.Background(), r, Config{})
	m, _ = update(t, m, keyRunes("/scenario fixture:skill"))
	m, cmd := update(t, m, keyEnter())
	if cmd != nil || m.pendingScenario == nil || m.pendingScenario.ID != "fixture:skill" || !strings.Contains(stripANSI(m.View()), "JSON string array") {
		t.Fatalf("missing argument editor:\n%s", stripANSI(m.View()))
	}
	m, _ = update(t, m, keyEsc())
	m, _ = update(t, m, pendingEscTimeoutMsg{id: m.pendingEscID})
	const raw = `["RPC", "two  words", ""]`
	m, _ = update(t, m, keyRunes("/scenario "))
	m, _ = update(t, m, keyDown())
	m, _ = update(t, m, keyPaste("fixture:skill "+raw))
	if m.hasSlashMenu() {
		t.Fatal("menu would override explicit JSON")
	}
	m, cmd = update(t, m, keyEnter())
	if cmd == nil || !m.running {
		t.Fatal("complete command did not start")
	}
	view := stripANSI(m.View())
	if strings.Count(view, "Scenario: fixture:skill  "+raw) != 1 {
		t.Fatalf("submitted arguments have no visible scenario identity:\n%s", view)
	}
	cmd()
	if len(r.commands) != 1 || r.commands[0].EntryID != "fixture:skill" || string(r.commands[0].Arguments) != raw || len(r.runs) != 0 {
		t.Fatalf("explicit JSON command changed: %#v", r.commands)
	}
}

/* TestScenarioLauncherBusy makes refusal visible even without a run-state field. */
func TestScenarioLauncherBusy(t *testing.T) {
	for _, text := range []string{"/scenario", "/scenario fixture:skill", "/fixture:skill"} {
		r := newScenarioTestRunner()
		m := NewModel(context.Background(), r, Config{})
		m.running = true
		m, _ = update(t, m, keyRunes(text))
		m, cmd := update(t, m, keyEnter())
		view := stripANSI(m.View())
		if cmd != nil || !m.running || m.pendingScenario != nil || !strings.Contains(view, "operation is active") {
			t.Errorf("busy selection %q did not explain refusal:\n%s", text, view)
		}
	}
}

/* TestScenarioLauncherBoundaries keeps argument completion inside the launcher's own namespace. */
func TestScenarioLauncherBoundaries(t *testing.T) {
	r := newScenarioTestRunner()
	r.catalog.Entries = append(r.catalog.Entries, app.ScenarioEntry{ID: "fixture:skill-extra", Kind: "skill"})
	m := NewModel(context.Background(), r, Config{})
	m, _ = update(t, m, keyRunes("/scenario fixture:sk"))
	if got := m.matchingSlashCommands(); len(got) != 2 || got[0].Scenario == nil || got[1].Scenario == nil {
		t.Fatalf("prefix did not narrow scenario choices: %#v", got)
	}
	m, _ = update(t, m, keyDown())
	m, _ = update(t, m, keyRunes("ill"))
	m, _ = update(t, m, keyEnter())
	if m.pendingScenario == nil || m.pendingScenario.ID != "fixture:skill" {
		t.Fatal("previous highlight overrode the exact ID")
	}
	for _, command := range []string{"/scenario missing:id", "/scenario missing:id []", "/scenario fixture:skill [1]"} {
		m := NewModel(context.Background(), r, Config{})
		m, _ = update(t, m, keyRunes(command))
		m, cmd := update(t, m, keyEnter())
		view := stripANSI(m.View())
		if cmd != nil || m.pendingScenario != nil || !strings.Contains(view, "ERROR") || !strings.Contains(view, strings.Fields(command)[1]) {
			t.Fatalf("invalid input %q was redirected or lost its error:\n%s", command, view)
		}
	}
	for _, legacy := range []string{"scenario", "other"} {
		registry := newRegistryWithPromptCommandFrontmatter(t, legacy, "legacy", slash.Frontmatter{Aliases: []string{"scenario"}})
		m := NewModel(context.Background(), r, Config{}).WithRegistry(registry, slash.NewExecutor())
		m, _ = update(t, m, keyRunes("/scenario "))
		if m.hasSlashMenu() || strings.Contains(stripANSI(m.View()), "Enter edit") {
			t.Fatal("launcher intercepted an existing command or alias")
		}
	}
}

/* TestSlashPaletteScrollsWithinTerminal keeps every command reachable without growing the viewport. */
func TestSlashPaletteScrollsWithinTerminal(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 64, Height: 12}, {Width: 96, Height: 28}, {Width: 180, Height: 60}} {
		t.Run(fmt.Sprintf("%dx%d", size.Width, size.Height), func(t *testing.T) {
			r := newScenarioTestRunner()
			for i := 0; i < 40; i++ {
				r.catalog.Entries = append(r.catalog.Entries, app.ScenarioEntry{ID: fmt.Sprintf("fixture:item%02d", i), Kind: "skill", Description: strings.Repeat("很长的说明 ", 12) + "\nsecond line"})
			}
			m := NewModel(context.Background(), r, Config{})
			m, _ = update(t, m, size)
			m, _ = update(t, m, keyRunes("/"))
			matches := m.matchingSlashCommands()
			for i, want := range matches {
				menu := stripANSI(m.renderSlashSuggestions(m.innerWidth()))
				if got := lipgloss.Height(menu); got > 9 {
					t.Fatalf("menu height = %d, want at most 8 commands and one navigation row", got)
				}
				if !strings.Contains(menu, "❯ "+want.Name) {
					t.Fatalf("selected command %d missing from viewport: %s", i, menu)
				}
				assertViewFitsTerminal(t, m)
				m, _ = update(t, m, keyDown())
			}
			if m.slashSelection != 0 {
				t.Fatal("down did not wrap to first command")
			}
			m, _ = update(t, m, keyUp())
			if !strings.Contains(stripANSI(m.renderSlashSuggestions(m.innerWidth())), "❯ "+matches[len(matches)-1].Name) {
				t.Fatal("up did not reveal the last command")
			}
			m, _ = update(t, m, tea.WindowSizeMsg{Width: 64, Height: 12})
			assertViewFitsTerminal(t, m)
			m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyCtrlU})
			m, _ = update(t, m, keyRunes("/fixture:item39"))
			if got := m.matchingSlashCommands(); len(got) != 1 || got[0].Scenario == nil || got[0].Scenario.ID != "fixture:item39" {
				t.Fatalf("filter after scrolling = %#v", got)
			}
			assertViewFitsTerminal(t, m)
		})
	}
}

/* TestScenarioSelectionExplainsArgumentEditing makes selection visible independently of optional status fields. */
func TestScenarioSelectionExplainsArgumentEditing(t *testing.T) {
	for _, test := range []struct{ id, value, hint string }{
		{"fixture:skill", "[]", "JSON string array"},
		{"fixture:workflow", "{}", "JSON object"},
	} {
		for _, selectKey := range []tea.KeyMsg{keyEnter(), keyTab()} {
			t.Run(test.id+selectKey.String(), func(t *testing.T) {
				r := newScenarioTestRunner()
				m := NewModel(context.Background(), r, Config{})
				m, _ = update(t, m, tea.WindowSizeMsg{Width: 80, Height: 14})
				m, _ = update(t, m, keyRunes("/"+test.id))
				m, _ = update(t, m, selectKey)
				view := stripANSI(m.View())
				for _, want := range []string{"Scenario: " + test.id, test.hint, "Enter run", "Esc cancel"} {
					if !strings.Contains(view, want) {
						t.Fatalf("selection is missing %q:\n%s", want, view)
					}
				}
				if string(m.input) != test.value || m.running || len(r.commands) != 0 || len(r.runs) != 0 {
					t.Fatal("selection ran a command or lost initial arguments")
				}
				assertViewFitsTerminal(t, m)
				lines := strings.Split(view, "\n")
				if !strings.Contains(lines[m.inputContentY()], test.value) {
					t.Fatal("input mouse coordinates do not match the visible argument row")
				}
				m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyEsc})
				m, _ = update(t, m, pendingEscTimeoutMsg{id: m.pendingEscID})
				if strings.Contains(stripANSI(m.View()), "Scenario: "+test.id) || m.pendingScenario != nil {
					t.Fatal("cancel left the argument editor visible")
				}
			})
		}
	}
}

/* TestSlashPaletteMatchesAliasesAndFiltersVisibility checks matching against the user-visible registry. */
func TestSlashPaletteMatchesAliasesAndFiltersVisibility(t *testing.T) {
	r := slash.NewRegistry(t.TempDir()).WithoutDiscovery()
	for _, c := range []*slash.Command{
		{Name: "inspect", Type: slash.CommandPrompt, Frontmatter: slash.Frontmatter{UserInvocable: true, Aliases: []string{"audit"}}},
		{Name: "description-only", Type: slash.CommandPrompt, Description: "audit files", Frontmatter: slash.Frontmatter{UserInvocable: true}},
		{Name: "private-helper", Type: slash.CommandPrompt, Frontmatter: slash.Frontmatter{UserInvocable: false}},
		{Name: "conditional-helper", Type: slash.CommandPrompt, Frontmatter: slash.Frontmatter{UserInvocable: true, Paths: []string{"*.go"}}},
	} {
		r.Register(c)
	}
	m := NewModel(context.Background(), newFakeRunner(), Config{}).WithRegistry(r, slash.NewExecutor())
	m.input = []rune("/")
	for _, c := range m.matchingSlashCommands() {
		if c.Name == "/private-helper" || c.Name == "/conditional-helper" {
			t.Fatalf("ineligible command displayed: %s", c.Name)
		}
	}
	m.input = []rune("/AuDiT")
	m.inputCursor = len(m.input)
	matches := m.matchingSlashCommands()
	if len(matches) != 2 || matches[0].Name != "/inspect" || matches[1].Name != "/description-only" {
		t.Fatalf("alias should rank above description: %#v", matches)
	}
	m.completeSlashCommand()
	if string(m.input) != "/inspect" {
		t.Fatalf("alias selection completed %q", string(m.input))
	}
}

/* TestSlashPaletteRanksScenarioIdentityAndKeepsEffectiveCommands prevents display labels and shadowed metadata from changing matches. */
func TestSlashPaletteRanksScenarioIdentityAndKeepsEffectiveCommands(t *testing.T) {
	runner := newScenarioTestRunner()
	runner.catalog.Entries = []app.ScenarioEntry{
		{ID: "fixture:skill-extra", Kind: "skill"},
		{ID: "fixture:skill", Kind: "skill"},
	}
	registry := slash.NewRegistry(t.TempDir()).WithoutDiscovery()
	registry.Register(&slash.Command{Name: "status", Type: slash.CommandPrompt, Description: "shadow-only-keyword", Frontmatter: slash.Frontmatter{UserInvocable: true}})
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(registry, slash.NewExecutor())
	m.input = []rune("/fixture:skill")
	if got := m.matchingSlashCommands(); len(got) != 2 || got[0].Scenario.ID != "fixture:skill" {
		t.Errorf("exact scenario identity must rank first: %#v", got)
	}
	m.input = []rune("/shadow-only-keyword")
	if got := m.matchingSlashCommands(); len(got) != 0 {
		t.Errorf("shadowed command metadata leaked into results: %#v", got)
	}
}
