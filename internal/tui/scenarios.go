package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/Zts0hg/vulpine/internal/app"
	tea "github.com/charmbracelet/bubbletea"
)

/* BuiltinCommandNames exposes the existing core namespace for startup package conflict checks. */
func BuiltinCommandNames() []string {
	names := make([]string, 0, len(slashCommands)+1)
	for _, command := range slashCommands {
		names = append(names, strings.TrimPrefix(command.Name, "/"))
		names = append(names, command.Aliases...)
	}
	return names
}

/* scenarioEntryActions keeps the entry identity independent of its label in both menus. */
func (m Model) scenarioEntryActions(prefix string) []slashCommand {
	host, ok := m.runner.(app.ScenarioApplication)
	if !ok {
		return nil
	}
	var actions []slashCommand
	for _, entry := range host.ScenarioCatalog().Entries {
		if !strings.HasPrefix(entry.ID, prefix) {
			continue
		}
		copy := entry
		action := slashCommand{Name: "Scenario: " + entry.ID, Description: entry.Description, Scenario: &copy}
		if entry.ID == prefix {
			return []slashCommand{action}
		}
		actions = append(actions, action)
	}
	return actions
}

/* scenarioMenuActions adds the optional launcher to the ordinary slash menu only. */
func (m Model) scenarioMenuActions() []slashCommand {
	actions := m.scenarioEntryActions("")
	if m.scenarioLauncherAvailable() {
		actions = append(actions, slashCommand{Name: "/scenario", Description: "choose a scenario or enter a package:entry and JSON arguments"})
	}
	return actions
}

/* scenarioPickerQuery stops completion at the argument boundary so selection cannot replace JSON. */
func (m Model) scenarioPickerQuery() (string, bool) {
	if m.running || m.pendingScenario != nil || len(m.input) < len("/scenario ") || m.input[0] != '/' {
		return "", false
	}
	name, prefix, found := strings.Cut(string(m.input), " ")
	if !found || !strings.EqualFold(name, "/scenario") || strings.ContainsAny(prefix, " \t\r\n") || !m.scenarioLauncherAvailable() {
		return "", false
	}
	return prefix, true
}

/* scenarioSelectionBlocked explains why a menu action cannot interrupt the current operation. */
func (m *Model) scenarioSelectionBlocked() bool {
	if m.needsModel() {
		m.status = "No model · /login"
		return true
	}
	if !m.hasPendingWork() && m.planPicker == nil {
		return false
	}
	m.appendEntry("error", "scenario", "Another operation is active. Try again when it finishes.", true)
	return true
}

/* openScenarioPicker starts a fresh menu without submitting a prompt or selecting an entry. */
func (m *Model) openScenarioPicker() {
	if m.scenarioSelectionBlocked() {
		return
	}
	m.clearInputPastePreview()
	m.resetHistoryNavigation()
	m.resetCompletions()
	m.input = []rune("/scenario ")
	m.inputCursor = len(m.input)
	m.updateSlashSelection()
	if m.slashSelection < 0 {
		m.input = nil
		m.inputCursor = 0
		m.appendCommandEntry("Scenarios", "No scenario entries available. Run vulpine package list in your terminal and restart Vulpine after installing a package.")
	}
}

/* scenarioLauncherAvailable preserves every existing core or file-based command and alias. */
func (m Model) scenarioLauncherAvailable() bool {
	if _, ok := m.runner.(app.ScenarioApplication); !ok {
		return false
	}
	for _, command := range slashCommands {
		if strings.EqualFold(command.Name, "/scenario") {
			return false
		}
	}
	if m.slashRegistry != nil {
		// The launcher handles every case variant, while legacy lookup is exact.
		for _, command := range m.slashRegistry.All() {
			if strings.EqualFold(command.Name, "scenario") {
				return false
			}
			for _, aliases := range [][]string{command.Aliases, command.Frontmatter.Aliases} {
				for _, alias := range aliases {
					if strings.EqualFold(alias, "scenario") {
						return false
					}
				}
			}
		}
	}
	return true
}

/* selectScenarioArguments retains typed identity while the input edits only JSON values. */
func (m *Model) selectScenarioArguments(entry app.ScenarioEntry) {
	if m.scenarioSelectionBlocked() {
		return
	}
	copy := entry
	m.pendingScenario = &copy
	m.clearInputPastePreview()
	m.resetHistoryNavigation()
	m.input = []rune("{}")
	if entry.Kind == "skill" {
		m.input = []rune("[]")
	}
	m.inputCursor = len(m.input)
	m.resetCompletions()
	m.status = "Scenario " + entry.ID + ": edit JSON arguments, Enter to run, Esc to cancel"
}

/* scenarioSelection resolves only the selected identity and preserves unavailable package reasons. */
func (m Model) scenarioSelection(id string) (app.ScenarioEntry, error) {
	host, ok := m.runner.(app.ScenarioApplication)
	if !ok {
		return app.ScenarioEntry{}, fmt.Errorf("scenario %s: application does not support scenarios", id)
	}
	catalog := host.ScenarioCatalog()
	name, _, _ := strings.Cut(id, ":")
	for _, item := range catalog.Packages {
		if item.Name == name && item.Status != "enabled" {
			return app.ScenarioEntry{}, fmt.Errorf("scenario %s: %s (%s)", id, item.Reason, item.Status)
		}
	}
	for _, entry := range catalog.Entries {
		if entry.ID == id {
			return entry, nil
		}
	}
	return app.ScenarioEntry{}, fmt.Errorf("scenario %s: entry is unknown", id)
}

/* validateScenarioInput checks transport shape; the shared dispatcher owns schema validation. */
func validateScenarioInput(entry app.ScenarioEntry, raw string) error {
	if len(raw) > 1<<20 {
		return fmt.Errorf("scenario %s: JSON arguments exceed 1 MiB", entry.ID)
	}
	raw = strings.TrimSpace(raw)
	valid := json.Valid([]byte(raw))
	if entry.Kind == "skill" {
		var values []json.RawMessage
		valid = valid && strings.HasPrefix(raw, "[") && json.Unmarshal([]byte(raw), &values) == nil
		for _, value := range values {
			var text string
			if len(value) == 0 || value[0] != '"' || json.Unmarshal(value, &text) != nil {
				valid = false
			}
		}
		if !valid {
			return fmt.Errorf("scenario %s: arguments must be a JSON array of strings", entry.ID)
		}
	} else if !valid || !strings.HasPrefix(raw, "{") {
		return fmt.Errorf("scenario %s: arguments must be a JSON object", entry.ID)
	}
	return nil
}

/* scenarioInputFailure reports a selected entry error without ordinary prompt fallback. */
func (m Model) scenarioInputFailure(err error) (tea.Model, tea.Cmd) {
	m.status = "Scenario unavailable"
	m.appendEntry("error", "scenario", err.Error(), true)
	return m, nil
}

/*
	ScenarioDisplayPrompt keeps the live invocation and saved conversation in sync.

Later stages belong to the same invocation and do not repeat its arguments.
*/
func ScenarioDisplayPrompt(command app.ScenarioCommand, stage int) string {
	if stage > 1 {
		return fmt.Sprintf("Scenario: %s  (stage %d)", command.EntryID, stage)
	}
	return "Scenario: " + command.EntryID + "  " + strings.TrimSpace(string(command.Arguments))
}

/*
	retainScenarioDraft keeps a rejected menu entry separate from ordinary commands.

A file command can own the /scenario alias, so never reconstruct it as slash text.
*/
func (m *Model) retainScenarioDraft(raw string) {
	if m.pendingScenario == nil {
		return // A typed invocation already went through normal input history.
	}
	if m.scenarioHistory == nil {
		m.scenarioHistory = make(map[int]*app.ScenarioEntry)
	}
	last := len(m.inputHistory) - 1
	if previous := m.scenarioHistory[last]; previous == nil || previous.ID != m.pendingScenario.ID || m.inputHistory[last] != raw {
		m.scenarioHistory[len(m.inputHistory)] = m.pendingScenario
		m.inputHistory = append(m.inputHistory, raw)
	}
	m.clearScenarioInput()
}

/* clearScenarioInput releases the editor without changing the selected connection. */
func (m *Model) clearScenarioInput() {
	m.pendingScenario = nil
	m.input = nil
	m.inputCursor = 0
	m.clearInputPastePreview()
	m.resetHistoryNavigation()
	m.resetCompletions()
}

/* submitScenario validates the explicit action before taking one outer UI operation. */
func (m Model) submitScenario(id, raw string) (tea.Model, tea.Cmd) {
	if !m.running && len(m.queuedPrompts) > 0 {
		m.retainScenarioDraft(raw)
		return m.waitForDispatch()
	}
	if m.loginBlocked() {
		m.retainScenarioDraft(raw)
		return m, nil
	}
	if m.needsModel() {
		m.retainScenarioDraft(raw)
		return m.modelRequired()
	}
	if m.planCancel != nil || m.planPicker != nil {
		m.status = "Wait for the ChatGPT operation before starting a scenario"
		return m, nil
	}
	if m.running {
		return m.scenarioInputFailure(fmt.Errorf("scenario %s: another operation is active", id))
	}
	entry, err := m.scenarioSelection(id)
	if err != nil {
		return m.scenarioInputFailure(err)
	}
	if err := validateScenarioInput(entry, raw); err != nil {
		return m.scenarioInputFailure(err)
	}
	m.clearScenarioInput()
	m.scrollOffset = 0
	m.running = true
	m.activeScenario = id
	m.scenarioLastMessages = map[string]string{}
	m.scenarioStreamingRun = ""
	m.pendingCancelRestore = false
	idOperation := m.beginOperation()
	m.runStartedAt = m.nowTime()
	m.spinnerFrame = 0
	m.status = "Running scenario: " + id
	command := app.ScenarioCommand{EntryID: id, Arguments: json.RawMessage(raw)}
	m.appendEntry("user", "you", ScenarioDisplayPrompt(command, 1), false)
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancelRun = cancel
	return m, m.sessionCommand(runScenarioCmd(ctx, m.runner.(app.ScenarioApplication), command, idOperation, m.events, m.ctx.Done()))
}

/* launchScenario separates only the identity token; JSON whitespace and quoted values stay intact. */
func (m Model) launchScenario(text string) (tea.Model, tea.Cmd) {
	raw := strings.TrimSpace(text[len("/scenario"):])
	if raw == "" {
		m.openScenarioPicker()
		return m, nil
	}
	index := strings.IndexFunc(raw, unicode.IsSpace)
	if index < 0 {
		entry, err := m.scenarioSelection(raw)
		if err != nil {
			return m.scenarioInputFailure(err)
		}
		m.selectScenarioArguments(entry)
		return m, nil
	}
	return m.submitScenario(raw[:index], strings.TrimSpace(raw[index:]))
}

/* scenarioFinishedMsg retains complete evidence under one terminal operation identity. */
type scenarioFinishedMsg struct {
	operationID uint64
	result      app.ScenarioOutcome
	err         error
}

/* runScenarioCmd delegates all stage execution and hooks to the application port. */
func runScenarioCmd(ctx context.Context, host app.ScenarioApplication, command app.ScenarioCommand, operationID uint64, events chan<- tea.Msg, uiDone <-chan struct{}) tea.Cmd {
	return func() tea.Msg {
		sink := &scenarioNotificationPresenter{facts: &channelNotificationSink{events: events, operationID: operationID, retainRunID: true, uiDone: uiDone}}
		result, err := host.InvokeScenario(ctx, command, sink)
		return scenarioFinishedMsg{operationID: operationID, result: result, err: err}
	}
}

/* scenarioConcurrentCommand allows presentation, cancellation and future-default selections. */
func scenarioConcurrentCommand(command string) bool {
	switch command {
	case "/help", "/status", "/session", "/model", "/plan", "/theme", "/statusline", "/permissions", "/effort", "/cancel", "/sidebar", "/exit", "/quit", "/mcp":
		return true
	}
	return false
}

/* scenarioNotificationPresenter presents progress without claiming the outer terminal outcome. */
type scenarioNotificationPresenter struct{ facts *channelNotificationSink }

/* NotifyScenario keeps stage completion separate from operation completion and final errors. */
func (s *scenarioNotificationPresenter) NotifyScenario(ctx context.Context, notification app.ScenarioNotification) {
	switch notification.Fact.Kind {
	case app.NotificationRunCompleted, "stage_completed":
		s.facts.mu.Lock()
		s.facts.streaming = false
		s.facts.mu.Unlock()
		s.facts.send(ctx, runEventMsg{runID: notification.Fact.RunID, stageEnd: true, status: "Scenario stage complete: " + notification.Fact.RunID})
	case app.NotificationRunError, "invocation_completed":
		return
	case "invocation_started":
		s.facts.send(ctx, runEventMsg{status: "Running scenario: " + notification.EntryID})
	case "stage_started":
		s.facts.send(ctx, runEventMsg{status: "Starting scenario stage"})
	case "scenario_progress":
		body := notification.Fact.Content
		if len(notification.Data) > 0 {
			body += "\n" + string(notification.Data)
		}
		s.facts.send(ctx, runEventMsg{role: "system", title: "scenario progress", body: strings.TrimSpace(body), status: "Running scenario: " + notification.EntryID})
	default:
		s.facts.Notify(ctx, notification.Fact)
	}
}

/* appendScenarioDelta follows the active message across progress and other transcript insertions. */
func (m *Model) appendScenarioDelta(runID, delta string) {
	if delta == "" {
		return
	}
	for i := len(m.entries) - 1; i >= 0; i-- {
		e := &m.entries[i]
		if e.scenarioRunID == runID && e.scenarioPartial && e.title == "stream" {
			e.body += delta
			m.cachedLayout = nil
			return
		}
	}
	m.entries = append(m.entries, entry{
		role: "assistant", title: "stream", body: delta, time: time.Now(),
		scenarioRunID: runID, scenarioPartial: true,
	})
	m.cachedLayout = nil
}

/* sealScenarioStream retains unfinished text under its run identity without completing the outer operation. */
func (m *Model) sealScenarioStream(runID string) {
	if runID == "" {
		return
	}
	for i := len(m.entries) - 1; i >= 0; i-- {
		e := &m.entries[i]
		if e.scenarioRunID == runID && e.scenarioPartial {
			e.title = "scenario stage " + runID + " (partial)"
			m.cachedLayout = nil
			break
		}
	}
	if m.scenarioStreamingRun == runID {
		m.scenarioStreamingRun = ""
	}
}

/* replaceScenarioStream reconciles canonical text with its own pending entry, even after later stages or tool-result insertion. */
func (m *Model) replaceScenarioStream(runID, title, body string, isError bool) {
	body = strings.TrimSpace(body)
	if body == "" {
		return
	}
	for i := len(m.entries) - 1; i >= 0; i-- {
		e := &m.entries[i]
		if e.scenarioRunID == runID && e.scenarioPartial {
			e.title, e.body, e.err, e.scenarioPartial = title, body, isError, false
			m.cachedLayout = nil
			return
		}
	}
	m.appendEntry("assistant", title, body, isError)
}

/* finishScenario releases the one UI operation after retaining every canonical stage result. */
func (m Model) finishScenario(msg scenarioFinishedMsg) (tea.Model, tea.Cmd) {
	if m.activeScenario == "" || !m.acceptsOperation(msg.operationID) {
		return m, nil
	}
	m.drainRunEvents()
	m.sealScenarioStream(m.scenarioStreamingRun)
	duration := m.runningElapsed()
	m.lastScenarioOutcome = &msg.result
	for _, stage := range msg.result.Runs {
		text := stage.Run.FinalMessage
		if text == "" {
			text = stage.Run.CommittedMessage
		}
		if text != "" && strings.TrimSpace(text) != m.scenarioLastMessages[stage.Run.RunID] {
			m.replaceScenarioStream(stage.Run.RunID, "scenario stage "+stage.Run.RunID+" ("+stage.Status+")", text, stage.Status != "succeeded")
		}
		for _, warning := range stage.Run.Warnings {
			m.appendEntry("system", "scenario warning", warning.Error, false)
		}
	}
	for _, warning := range msg.result.Warnings {
		m.appendEntry("system", "scenario warning", warning.Error, false)
	}
	if len(msg.result.Output) > 0 {
		m.appendEntry("system", "scenario output", string(msg.result.Output), false)
	}
	if m.cancelRun != nil {
		m.cancelRun()
	}
	m.cancelRun = nil
	m.running = false
	m.activeOperationID = 0
	m.activeScenario = ""
	m.runStartedAt = time.Time{}
	m.pendingCancelRestore = false
	m.refreshRuntimeInfo()
	rearm := m.cancelRunInteractions()
	status := msg.result.Status
	if msg.err != nil && status == "succeeded" {
		status = "failed"
	}
	m.status = "Scenario " + status + ": " + msg.result.EntryID
	summary := fmt.Sprintf("Entry: %s\nInvocation: %s\nStatus: %s", msg.result.EntryID, msg.result.InvocationID, status)
	for _, stage := range msg.result.Runs {
		summary += fmt.Sprintf("\nRun: %s (%s)", stage.Run.RunID, stage.Status)
	}
	if msg.err != nil {
		summary += "\n" + msg.err.Error()
	} else if msg.result.Failure != nil {
		summary += "\n" + msg.result.Failure.Message
	}
	m.appendEntry("system", "scenario result", summary, status != "succeeded")
	m.appendWorkedForSeparator(duration)
	next, queued := m.startQueuedPromptIfReady()
	return next, tea.Batch(queued, rearm)
}
