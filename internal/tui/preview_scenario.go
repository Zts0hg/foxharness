package tui

import (
	"context"

	"github.com/Zts0hg/vulpine/internal/app"
	tea "github.com/charmbracelet/bubbletea"
)

type previewScenarioRunner struct{ previewRunner }

/* ScenarioCatalog supplies two installed entries without opening a package store. */
func (previewScenarioRunner) ScenarioCatalog() app.ScenarioCatalog {
	return app.ScenarioCatalog{
		Packages: []app.PackageState{{Name: "demo", Status: "enabled"}},
		Entries: []app.ScenarioEntry{
			{ID: "demo:review", Package: "demo", Name: "review", Kind: "skill", Description: "Review a change"},
			{ID: "demo:layout", Package: "demo", Name: "layout", Kind: "worker", Description: "Check a layout"},
		},
	}
}

/* InvokeScenario disables dispatch even if a fixture accidentally submits its draft. */
func (previewScenarioRunner) InvokeScenario(context.Context, app.ScenarioCommand, app.ScenarioSink) (app.ScenarioOutcome, error) {
	return app.ScenarioOutcome{}, context.Canceled
}

func scenarioPreview() PreviewScene {
	selected := func(m *Model, id string) bool {
		cmd, ok := m.selectedSlashCommand()
		return ok && cmd.Scenario != nil && cmd.Scenario.ID == id
	}
	return PreviewScene{ID: "scenario", Title: "Scenario · argument editor", Steps: []PreviewStep{
		{"menu", "Installed entries", func(m *Model) bool {
			previewSubmit(m, "/scenario")
			_, picking := m.scenarioPickerQuery()
			return picking && selected(m, "demo:review")
		}},
		keysStep("highlight", "Select layout check", func(m *Model) bool { return selected(m, "demo:layout") }, previewKey(tea.KeyDown)),
		keysStep("arguments", "JSON object guide", func(m *Model) bool {
			return m.pendingScenario != nil && m.pendingScenario.ID == "demo:layout" && string(m.input) == "{}"
		}, previewKey(tea.KeyEnter)),
		keysStep("draft", "Edit arguments", func(m *Model) bool {
			return m.pendingScenario != nil && string(m.input) == `{"pane":"sidebar"}` && m.inputCursor == len(m.input)-1 && !m.running
		}, previewKey(tea.KeyLeft), previewText(`"pane":"sidebar"`)),
		{"cancel", "Dismiss without running", func(m *Model) bool {
			previewSend(m, previewKey(tea.KeyEsc))
			if m.pendingEsc.IsZero() {
				return false
			}
			previewSend(m, pendingEscTimeoutMsg{id: m.pendingEscID})
			return m.pendingScenario == nil && len(m.input) == 0 && !m.running
		}},
	}}
}
