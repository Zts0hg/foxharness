package tui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Zts0hg/vulpine/internal/app"
	tea "github.com/charmbracelet/bubbletea"
)

/* PreparePreviewTerminal performs normal theme discovery before Bubble Tea takes over input. */
func PreparePreviewTerminal() { applyTheme(defaultThemeName) }

/* PreviewOptions describes the live terminal and temporary choices of one preview. */
type PreviewOptions struct {
	Width, Height int
	Blurred       bool
	Theme, Status string
}

/* PreviewScene is a replayable sequence with stable identifiers across builds. */
type PreviewScene struct {
	ID, Title    string
	Steps        []PreviewStep
	disconnected bool
}

/* PreviewStep names a checkpoint and checks the actual outcome of its inputs. */
type PreviewStep struct {
	ID, Title string
	reach     func(*Model) bool
}

/* PreviewThemes returns the product default followed by the other built-in themes. */
func PreviewThemes() []string {
	return append([]string{defaultThemeName}, slices.DeleteFunc(builtInThemeNames(), func(s string) bool { return s == defaultThemeName })...)
}

var previewStatusExamples = []struct {
	id    string
	items []string
}{
	{"default", nil},
	{"compact", []string{"model", "context-used"}},
	{"activity", []string{"run-state", "queued", "permissions", "theme", "sidebar"}},
	{"all", allStatuslineItems},
}

/* PreviewStatuslines lists examples in menu order, with product defaults first. */
func PreviewStatuslines() []string {
	ids := make([]string, len(previewStatusExamples))
	for i, ex := range previewStatusExamples {
		ids[i] = ex.id
	}
	return ids
}

/* PreviewScenes supplies the same ordered inventory to the menu and the replay engine. */
func PreviewScenes() []PreviewScene {
	scenes := connectionPreviews()
	scenes = append(scenes, outputPreviews()...)
	scenes = append(scenes, editorPreviews()...)
	return append(scenes, formPreviews()...)
}

/*
Render rebuilds a prefix instead of copying live state containing channels and closures.
It returns the real view even when a handler has stopped reaching a checkpoint.
*/
func (s PreviewScene) Render(step string, opts PreviewOptions) (string, error) {
	m := s.start(opts)
	defer stopPreview(&m)
	if !isBuiltInTheme(m.themeName) || opts.Theme != "" && opts.Theme != m.themeName {
		return m.View(), fmt.Errorf("unknown theme %q", opts.Theme)
	}
	if opts.Status != "" && !slices.Contains(PreviewStatuslines(), opts.Status) {
		return m.View(), fmt.Errorf("unknown status line %q", opts.Status)
	}
	if !slices.ContainsFunc(s.Steps, func(p PreviewStep) bool { return p.ID == step }) {
		return m.View(), fmt.Errorf("missing checkpoint %s/%s", s.ID, step)
	}
	for _, p := range s.Steps {
		reached := p.reach(&m)
		if m.connectionDialog != nil {
			if frame, visible := m.connectionCard(); !visible {
				return frame, fmt.Errorf("stopped at %s/%s · enlarge terminal (%d×%d)", s.ID, p.ID, opts.Width, opts.Height)
			}
		}
		if !reached {
			reason := previewPosition(&m)
			return m.View(), fmt.Errorf("stopped at %s/%s · expected %s · got %s (%d×%d)", s.ID, p.ID, p.Title, reason, opts.Width, opts.Height)
		}
		if p.ID == step {
			return m.View(), nil
		}
	}
	return m.View(), fmt.Errorf("empty sequence %s", s.ID)
}

func previewPosition(m *Model) string {
	switch {
	case m.planCancel != nil && m.connectionIntent != nil:
		r := m.connectionIntent
		return strings.TrimSpace("pending " + r.Action + " " + r.Account + " " + r.Model)
	case m.connectionDialog != nil:
		d := m.connectionDialog
		return fmt.Sprintf("%s · row %d of %d", d.title, d.index+1, len(d.matches()))
	case m.approvalForm != nil:
		i := m.approvalForm.action
		if options := approvalOptions(); i >= 0 && i < len(options) {
			return "approval · " + options[i].label
		}
	case m.permissionForm != nil:
		return fmt.Sprintf("permission row %d", m.permissionForm.cursor+1)
	case m.planForm != nil:
		return fmt.Sprintf("plan action %d", m.planForm.action+1)
	case m.askForm != nil:
		return fmt.Sprintf("question row %d", m.askForm.cursor+1)
	case m.rewindSelector != nil:
		seq, action := m.rewindSelector.Position()
		return fmt.Sprintf("checkpoint %d · action %d", seq, action)
	case m.effortForm != nil:
		return fmt.Sprintf("effort row %d", m.effortForm.cursor+1)
	}
	return m.status
}

type previewRunner struct {
	snapshotRunner
	disconnected bool
	fullAccess   bool
	sink         *channelNotificationSink
}

/* PermissionState seeds the warning without activating or saving permissions. */
func (r previewRunner) PermissionState() app.PermissionState {
	if r.fullAccess {
		return app.PermissionState{SelectedMode: app.PermissionModeFullAccess, EffectiveMode: app.PermissionModeFullAccess}
	}
	return r.snapshotRunner.PermissionState()
}

/* State supplies the empty-account startup without consulting any configuration. */
func (r previewRunner) State() app.InteractiveSessionState {
	state := r.snapshotRunner.State()
	if r.disconnected {
		state.Model = ""
	}
	return state
}

func (s PreviewScene) start(opts PreviewOptions) Model {
	cfg := Config{Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
		return ConnectionResult{}, context.Canceled
	}}
	if s.disconnected {
		cfg.ConnectionHint = "No models available."
	} else {
		cfg.ProviderID = "demo"
		cfg.ProviderProtocol = "claude"
	}
	if s.ID == "logout" {
		cfg.Plan.Account = "demo"
		cfg.ProviderProtocol = "responses"
	}
	fixture := previewRunner{disconnected: s.disconnected, fullAccess: s.ID == "fullaccess"}
	var runner Runner = &fixture
	if s.ID == "scenario" {
		runner = previewScenarioRunner{fixture}
	}
	m := newModelWithMentions(context.Background(), runner, cfg, func(string) []fileMention {
		return []fileMention{{"internal/tui/model.go"}, {"internal/tui/view.go"}}
	})
	m.connectionIntent = &ConnectionRequest{}
	m.now = func() time.Time { return fixedSnapshotTime }
	m.spinnerFrame = fixedSnapshotSpinnerFrame
	m.copySelection = func(string) error { return nil }
	if isBuiltInTheme(opts.Theme) && opts.Theme != m.themeName {
		m.themeName = applyTheme(opts.Theme)
	}
	for _, ex := range previewStatusExamples {
		if ex.id == opts.Status && ex.items != nil {
			m.statuslineItems = slices.Clone(ex.items)
			break
		}
	}
	previewSend(&m, tea.WindowSizeMsg{Width: opts.Width, Height: opts.Height})
	if opts.Blurred {
		previewSend(&m, tea.BlurMsg{})
	}
	return m
}

func stopPreview(m *Model) {
	if m.cancelRun != nil {
		m.cancelRun()
	}
	if m.planCancel != nil {
		m.planCancel()
	}
}

/* previewSend deliberately drops all commands. Only explicit fixture events can finish work. */
func previewSend(m *Model, msg tea.Msg) {
	seq := m.planSeq
	next, cmd := m.Update(msg)
	*m = next.(Model)
	if m.planSeq != seq && cmd == nil && m.connectionIntent != nil {
		*m.connectionIntent = ConnectionRequest{}
	}
	for i := range m.entries {
		m.entries[i].time = fixedSnapshotTime
	}
}

func previewKey(k tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: k} }
func previewText(text string) tea.KeyMsg  { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)} }

func keysStep(id, title string, check func(*Model) bool, keys ...tea.KeyMsg) PreviewStep {
	return PreviewStep{id, title, func(m *Model) bool {
		for _, k := range keys {
			previewSend(m, k)
		}
		return check(m)
	}}
}

func previewSubmit(m *Model, text string) {
	previewSend(m, previewText(text))
	previewSend(m, previewKey(tea.KeyEnter))
}

func outputPreviews() []PreviewScene {
	start := PreviewStep{"prompt", "Submitted prompt", func(m *Model) bool {
		previewSubmit(m, "Review sidebar wrapping in narrow terminals.")
		return m.running && lastPreviewEntry(m).role == "user"
	}}
	const delta = "### Layout review\n\n中文与 English text "
	const answer = delta + "can share a row. **Long lines** should wrap without splitting wide glyphs or losing the cursor.\n\n- Keep the editor visible\n- Check `internal/tui/view.go`\n\n```go\nwidth := max(1, columns - padding)\n```"
	call := func(id, command string) PreviewStep {
		return PreviewStep{id, "Pending · " + command, func(m *Model) bool {
			previewNotify(m, app.Notification{Kind: app.NotificationToolCall, Name: "bash", Content: fmt.Sprintf(`{"command":%q}`, command)})
			last := lastPreviewEntry(m)
			return last.role == "tool" && !last.err && strings.Contains(last.body, command)
		}}
	}
	return []PreviewScene{
		{ID: "conversation", Title: "Conversation · Markdown and streaming", Steps: []PreviewStep{
			start,
			{"stream", "Streaming partial response", func(m *Model) bool {
				previewNotify(m, app.Notification{Kind: app.NotificationMessageDelta, Content: delta})
				return m.running && lastPreviewEntry(m).role == "assistant" && lastPreviewEntry(m).body == delta
			}},
			{"markdown", "Markdown · 中文 · code · wrapping", func(m *Model) bool {
				previewNotify(m, app.Notification{Kind: app.NotificationMessage, Content: answer})
				previewSend(m, runFinishedMsg{operationID: m.activeOperationID})
				return !m.running && lastPreviewEntry(m).body == answer
			}},
		}},
		{ID: "queue", Title: "Running · queued prompts", Steps: []PreviewStep{
			start,
			{"first", "Queue a follow-up", func(m *Model) bool {
				previewSubmit(m, "Check the keyboard shortcuts.")
				return m.running && len(m.queuedPrompts) == 1 && m.queuedPrompts[0].text == "Check the keyboard shortcuts."
			}},
			{"overflow", "Overflow the visible queue", func(m *Model) bool {
				for i := 1; i <= maxQueuedNoticeItems; i++ {
					previewSubmit(m, fmt.Sprintf("Review layout variant %d in a narrow pane.", i))
					if !m.running || len(m.queuedPrompts) != i+1 {
						return false
					}
				}
				return true
			}},
		}},
		{ID: "tools", Title: "Tools · command output", Steps: []PreviewStep{
			start, call("pending", "go test ./internal/tui"),
			{"success", "Successful tool result", func(m *Model) bool {
				previewNotify(m, app.Notification{Kind: app.NotificationToolResult, Name: "bash", Content: strings.Repeat("PASS  TestLayoutWrapping\n", 10) + "ok  internal/tui"})
				last := lastPreviewEntry(m)
				return last.role == "tool" && !last.err && strings.Contains(last.body, "PASS")
			}},
			keysStep("expanded", "Expanded output", func(m *Model) bool { return m.toolOutputExpanded }, previewKey(tea.KeyCtrlO)),
			call("retry", "go test ./internal/unknown"),
			{"failure", "Failed tool result", func(m *Model) bool {
				previewNotify(m, app.Notification{Kind: app.NotificationToolResult, Name: "bash", Content: "stat internal/unknown: directory not found", IsError: true})
				return lastPreviewEntry(m).err && lastPreviewEntry(m).role == "tool"
			}},
		}},
	}
}

func lastPreviewEntry(m *Model) entry {
	if len(m.entries) == 0 {
		return entry{}
	}
	return m.entries[len(m.entries)-1]
}

/* previewNotify uses the production event translation, including final stream replacement. */
func previewNotify(m *Model, n app.Notification) {
	r, ok := m.runner.(*previewRunner)
	if !ok || !m.running {
		return
	}
	if r.sink == nil || r.sink.operationID != m.activeOperationID {
		r.sink = &channelNotificationSink{events: m.events, operationID: m.activeOperationID, uiDone: m.ctx.Done()}
	}
	r.sink.Notify(m.ctx, n)
	select {
	case msg := <-m.events:
		previewSend(m, msg)
	default:
	}
}

func editorPreviews() []PreviewScene {
	down, tab := previewKey(tea.KeyDown), previewKey(tea.KeyTab)
	return []PreviewScene{
		{ID: "editor", Title: "Editor · input and selection", Steps: []PreviewStep{
			keysStep("draft", "Draft", func(m *Model) bool { return string(m.input) == "Check sidebar layout" }, previewText("Check sidebar layout")),
			{"selection", "Mouse selection", func(m *Model) bool {
				x := viewPaddingLeft + inputStyle.GetHorizontalFrameSize()/2 + len("> Check ")
				y := m.inputContentY()
				previewSend(m, tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
				previewSend(m, tea.MouseMsg{X: x + len("sidebar"), Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionMotion})
				previewSend(m, tea.MouseMsg{X: x + len("sidebar"), Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionRelease})
				return m.selectedText() == "sidebar"
			}},
			{"cursor", "Multiline cursor · 中文", func(m *Model) bool {
				/* A click clears the preceding drag so the focused editor paints its cursor. */
				x := viewPaddingLeft + inputStyle.GetHorizontalFrameSize()/2 + len("> Check ")
				y := m.inputContentY()
				previewSend(m, tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
				previewSend(m, tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionRelease})
				previewSend(m, previewKey(tea.KeyCtrlJ))
				previewSend(m, previewText("中文输入"))
				previewSend(m, previewKey(tea.KeyLeft))
				return !m.selection.active && strings.HasSuffix(string(m.input), "\n中文输入") && m.inputCursor == len(m.input)-1
			}},
		}},
		{ID: "paste", Title: "Editor · bracketed paste", Steps: []PreviewStep{
			{"summary", "Multiline paste summary", func(m *Model) bool {
				const text = "Review the layout:\n- Short pane\n- Wide sidebar"
				key := previewText(text)
				key.Paste = true
				previewSend(m, key)
				return string(m.input) == text && m.inputPastePreview != nil && m.inputPastePreview.lineCount == 3
			}},
			keysStep("clear", "Clear paste", func(m *Model) bool { return m.inputPastePreview == nil && len(m.input) == 0 }, previewKey(tea.KeyCtrlU)),
		}},
		{ID: "shell", Title: "Editor · local command input", Steps: []PreviewStep{
			keysStep("mode", "Command prefix", func(m *Model) bool { return m.hasBangPrefix() && !m.running }, previewText("!")),
			keysStep("draft", "Unsubmitted command", func(m *Model) bool { return string(m.input) == "!go test ./..." && !m.running }, previewText("go test ./...")),
			keysStep("clear", "Clear command", func(m *Model) bool { return len(m.input) == 0 && !m.running }, previewKey(tea.KeyCtrlU)),
		}},
		{ID: "commands", Title: "Slash command completion", Steps: []PreviewStep{
			keysStep("menu", "Command menu", func(m *Model) bool { return m.hasSlashMenu() }, previewText("/lo")),
			keysStep("highlight", "Select logout", func(m *Model) bool { c, ok := m.selectedSlashCommand(); return ok && c.Name == "/logout" }, down),
			keysStep("complete", "Completed command", func(m *Model) bool { return string(m.input) == "/logout" }, tab),
		}},
		scenarioPreview(),
		{ID: "files", Title: "File mention completion", Steps: []PreviewStep{
			keysStep("menu", "File matches", func(m *Model) bool { return m.hasFileMentionMenu() }, previewText("@internal/tui/")),
			keysStep("highlight", "Select view.go", func(m *Model) bool {
				f, ok := m.selectedFileMention()
				return ok && strings.HasSuffix(f.Path, "view.go")
			}, down),
			keysStep("complete", "Completed file", func(m *Model) bool { return string(m.input) == "@internal/tui/view.go " }, tab),
		}},
		{ID: "sidebar", Title: "Sidebar and status line", Steps: []PreviewStep{
			keysStep("ready", "Default layout", func(m *Model) bool { return m.sidebarVisible && !m.sidebarFocused }),
			keysStep("focus", "Sidebar focus · needs 110 columns", func(m *Model) bool { return m.sidebarFocused }, previewKey(tea.KeyCtrlF)),
			{"next", "Next document", func(m *Model) bool {
				before := m.sidebarFocusIndex
				previewSend(m, tab)
				return m.sidebarFocused && m.sidebarFocusIndex != before
			}},
			keysStep("exit", "Return to editor", func(m *Model) bool { return !m.sidebarFocused }, previewKey(tea.KeyCtrlF)),
		}},
	}
}
