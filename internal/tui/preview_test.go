package tui

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Zts0hg/vulpine/internal/app"
	"github.com/Zts0hg/vulpine/internal/tui/selector"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func previewSceneFor(t *testing.T, id string) PreviewScene {
	t.Helper()
	for _, s := range PreviewScenes() {
		if s.ID == id {
			return s
		}
	}
	t.Fatalf("missing scene %q", id)
	return PreviewScene{}
}

func TestPreviewCatalog(t *testing.T) {
	opts := PreviewOptions{Width: 120, Height: 36}
	seen := map[string]bool{}
	for _, s := range PreviewScenes() {
		t.Run("S1.1/"+s.ID, func(t *testing.T) {
			if s.ID == "" || s.Title == "" || seen[s.ID] || len(s.Steps) == 0 {
				t.Fatal("missing or duplicate scene")
			}
			seen[s.ID] = true
			steps := map[string]bool{}
			m := s.start(opts)
			defer stopPreview(&m)
			if m.homeDir != "" || m.runner.State().WorkDir != "" || !slices.Equal(m.fileMentions, []fileMention{{"internal/tui/model.go"}, {"internal/tui/view.go"}}) {
				t.Fatal("unexpected data source")
			}
			for _, step := range s.Steps {
				if step.ID == "" || step.Title == "" || steps[step.ID] {
					t.Fatal("missing or duplicate step")
				}
				steps[step.ID] = true
				if !step.reach(&m) {
					t.Fatalf("unreachable %s (%s)", step.ID, m.status)
				}
				want := m.View()
				got, err := s.Render(step.ID, opts)
				if err != nil || got == "" || got != want {
					t.Fatalf("direct jump differs at %s: %v", step.ID, err)
				}
			}
		})
	}
}

func TestPreviewFullAccess(t *testing.T) {
	const warning = "[ full access ]"
	active := previewSceneFor(t, "fullaccess")
	regular := previewSceneFor(t, "login")
	for _, status := range PreviewStatuslines() {
		opts := PreviewOptions{Width: 100, Height: 32, Status: status}
		for _, step := range []string{"active", "menu", "cancel"} {
			view, err := active.Render(step, opts)
			if err != nil || strings.Count(ansi.Strip(view), warning) != 1 {
				t.Fatalf("%s/%s: expected one persistent warning, got %q (%v)", status, step, ansi.Strip(view), err)
			}
			if step == "menu" && !strings.Contains(view, "Connect a provider") {
				t.Fatal("missing provider picker")
			}
		}
		view, err := regular.Render("menu", opts)
		if err != nil || strings.Contains(ansi.Strip(view), warning) {
			t.Fatalf("permission state leaked to ordinary picker: %v", err)
		}
	}
	opts := PreviewOptions{Width: 80, Height: 1}
	view, err := active.Render("menu", opts)
	if err == nil || !strings.Contains(err.Error(), "enlarge terminal") || strings.TrimSpace(ansi.Strip(view)) != warning {
		t.Fatalf("expected only the warning and a blocked picker, got %q (%v)", view, err)
	}
}

func TestPreviewStreamReplacement(t *testing.T) {
	s := previewSceneFor(t, "conversation")
	m := s.start(PreviewOptions{Width: 100, Height: 32})
	defer stopPreview(&m)
	var partial int
	for _, step := range s.Steps {
		if !step.reach(&m) {
			t.Fatalf("unreachable %s", step.ID)
		}
		switch step.ID {
		case "stream":
			partial = len(m.entries)
		case "markdown":
			if partial == 0 || len(m.entries) != partial || lastPreviewEntry(&m).title != "vulpine" {
				t.Fatal("final response did not replace the streaming entry")
			}
		}
	}
}

func TestPreviewSurfaces(t *testing.T) {
	for _, tc := range []struct {
		group, id, step string
		check           func(Model) bool
	}{
		{"S1.2", "startup", "empty", func(m Model) bool { return m.modelName == "" && strings.Contains(m.View(), "/login") }},
		{"S1.2", "custom", "endpoint", func(m Model) bool {
			return m.connectionDialog.field == "endpoint" && strings.Contains(ansi.Strip(m.View()), "example.invalid")
		}},
		{"S1.2", "custom", "model", func(m Model) bool {
			return m.connectionDialog.field == "model" && strings.Contains(ansi.Strip(m.View()), "sample-large")
		}},
		{"S1.3", "queue", "overflow", func(m Model) bool {
			return m.running && len(m.queuedPrompts) > maxQueuedNoticeItems && strings.Contains(ansi.Strip(m.View()), "1 more")
		}},
		{"S1.4", "paste", "summary", func(m Model) bool {
			return m.inputPastePreviewLabel() != "" && strings.Contains(ansi.Strip(m.View()), m.inputPastePreviewLabel()) && strings.Contains(string(m.input), "\n")
		}},
		{"S1.4", "scenario", "arguments", func(m Model) bool {
			return m.pendingScenario != nil && m.pendingScenario.ID == "demo:layout" && string(m.input) == "{}" && strings.Contains(ansi.Strip(m.View()), "JSON object")
		}},
		{"S1.4", "scenario", "draft", func(m Model) bool {
			return m.pendingScenario != nil && m.inputCursor == len(m.input)-1 && !m.running && strings.Contains(string(m.input), "sidebar")
		}},
		{"S1.4", "scenario", "cancel", func(m Model) bool { return !m.running && m.pendingScenario == nil && len(m.input) == 0 }},
		{"S1.4", "shell", "draft", func(m Model) bool {
			return m.hasBangPrefix() && !m.running && strings.Contains(ansi.Strip(m.View()), "go test")
		}},
		{"S1.2", "login", "highlight", func(m Model) bool { return m.connectionDialog.index == 1 }},
		{"S1.2", "login", "empty", func(m Model) bool { return len(m.connectionDialog.matches()) == 0 }},
		{"S1.2", "login", "cancel", func(m Model) bool { return m.connectionDialog == nil }},
		{"S1.2", "signin", "accounts", func(m Model) bool {
			d := m.connectionDialog
			return d != nil && len(d.options) == 3 && d.options[0].Request.Account != "" && d.options[2].Request.Account == "" && d.options[2].Request.Action == "chatgpt" && !m.planSigningIn
		}},
		{"S1.2", "account", "authorized", func(m Model) bool {
			d := m.connectionDialog
			return d != nil && len(d.options) > 1 && d.options[0].Request.Action == "register" && strings.Contains(d.notice, "credits") && !m.planSigningIn && strings.Contains(ansi.Strip(m.View()), "sample-large")
		}},
		{"S1.2", "signin", "waiting", func(m Model) bool { return m.planSigningIn && m.planCancel != nil }},
		{"S1.2", "signin", "failure", func(m Model) bool { return strings.Contains(m.View(), "expired") }},
		{"S1.2", "model", "connected", func(m Model) bool { return m.modelName == "sample-large" }},
		{"S1.2", "logout", "removed", func(m Model) bool { return m.modelName == "" }},
		{"S1.3", "conversation", "markdown", func(m Model) bool { return strings.Contains(ansi.Strip(m.View()), "中文") }},
		{"S1.3", "conversation", "stream", func(m Model) bool { return m.running && m.entries[len(m.entries)-1].title == "stream" }},
		{"S1.3", "tools", "pending", func(m Model) bool { return strings.Contains(m.status, "Calling tool") }},
		{"S1.3", "tools", "success", func(m Model) bool { return strings.Contains(m.status, "Tool complete") }},
		{"S1.3", "tools", "expanded", func(m Model) bool { return m.toolOutputExpanded }},
		{"S1.3", "tools", "failure", func(m Model) bool { return m.entries[len(m.entries)-1].err }},
		{"S1.4", "editor", "cursor", func(m Model) bool { return m.inputCursor == len(m.input)-1 && strings.Contains(string(m.input), "\n") }},
		{"S1.4", "editor", "selection", func(m Model) bool { return m.selectedText() == "sidebar" }},
		{"S1.4", "commands", "highlight", func(m Model) bool { return m.slashSelection == 1 }},
		{"S1.4", "files", "complete", func(m Model) bool { return strings.Contains(string(m.input), "view.go") }},
		{"S1.4", "sidebar", "focus", func(m Model) bool { return m.sidebarFocused }},
		{"S1.5", "permissions", "warning", func(m Model) bool { return m.permissionForm.stage == permissionFormStageFullAccessWarning }},
		{"S1.5", "approval", "highlight", func(m Model) bool { return m.approvalForm.action == 1 }},
		{"S1.5", "approval", "cancel", func(m Model) bool { return m.approvalForm == nil && lastPreviewEntry(&m).body == "bash go test ./..." }},
		{"S1.5", "plan", "revise", func(m Model) bool { return m.planForm.action == 1 }},
		{"S1.5", "question", "highlight", func(m Model) bool { return m.askForm.cursor == 1 }},
		{"S1.5", "questions", "checked", func(m Model) bool {
			f := m.askForm
			return f != nil && f.multiTab() && f.current().MultiSelect && f.selected[0][0] && f.selected[0][1]
		}},
		{"S1.5", "questions", "review", func(m Model) bool {
			f := m.askForm
			return f != nil && f.onSubmit() && f.answered(0) && f.answered(1) && !f.done && strings.Contains(ansi.Strip(m.View()), "Wrap")
		}},
		{"S1.5", "effort", "highlight", func(m Model) bool { return m.effortForm.cursor == 1 }},
		{"S1.5", "rewind", "preview", func(m Model) bool { return strings.Contains(m.View(), "Checkpoint preview") }},
	} {
		t.Run(tc.group+"/"+tc.id+"/"+tc.step, func(t *testing.T) {
			s := previewSceneFor(t, tc.id)
			m := s.start(PreviewOptions{Width: 110, Height: 32})
			defer stopPreview(&m)
			for _, step := range s.Steps {
				if !step.reach(&m) {
					t.Fatalf("stopped at %s, status %q", step.ID, m.status)
				}
				if step.ID == tc.step {
					if !tc.check(m) {
						t.Fatalf("unexpected state %q\n%s", m.status, m.View())
					}
					return
				}
			}
			t.Fatal("missing step")
		})
	}
}

func TestPreviewParityAndDivergence(t *testing.T) {
	opts := PreviewOptions{Width: 109, Height: 26}
	s := previewSceneFor(t, "sidebar")
	frame, err := s.Render("focus", opts)
	if err == nil || !strings.Contains(err.Error(), "sidebar/focus") || frame == "" {
		t.Fatalf("S1.6: %q %v", frame, err)
	}
	if _, err = s.Render("deleted", opts); err == nil || !strings.Contains(err.Error(), "deleted") {
		t.Fatal("missing step accepted")
	}
	opts.Width = 110
	if frame, err = s.Render("focus", opts); err != nil || !strings.Contains(frame, "MEMORY") {
		t.Fatalf("S1.4: %v", err)
	}
	m := NewModel(context.Background(), snapshotRunner{}, Config{ProviderID: "demo", ProviderProtocol: "claude", Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
		t.Fatal("unexpected connection")
		return ConnectionResult{}, nil
	}})
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 110, Height: 26})
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyCtrlF})
	if frame != m.View() {
		t.Fatal("sidebar differs from production")
	}
}

func TestPreviewBlockedPicker(t *testing.T) {
	frame, err := previewSceneFor(t, "login").Render("highlight", PreviewOptions{Width: 22, Height: 6})
	if err == nil || !strings.Contains(err.Error(), "login/menu") || !strings.Contains(frame, "Esc") {
		t.Fatalf("S1.6: hidden picker %q %v", frame, err)
	}
}

func TestPreviewPublishedInventory(t *testing.T) {
	doc, err := os.ReadFile("../../docs/tui-preview.md")
	if err != nil {
		t.Fatal(err)
	}
	_, inventory, ok := strings.Cut(string(doc), "## Replay inventory")
	if !ok {
		t.Fatal("missing inventory")
	}
	rows := strings.Split(strings.SplitN(inventory, "## Saving and recovery", 2)[0], "\n| ")
	if len(rows) != len(PreviewScenes())+3 {
		t.Fatal("published scene count differs from catalog")
	}
	for i, scene := range PreviewScenes() {
		var steps []string
		for _, p := range scene.Steps {
			steps = append(steps, p.ID)
		}
		if !strings.HasPrefix(rows[3+i], scene.ID+" | "+strings.Join(steps, ", ")+" |") {
			t.Errorf("S5.1: inaccurate %s inventory: %v", scene.ID, steps)
		}
	}
}

func TestPreviewApprovalDivergence(t *testing.T) {
	s := previewSceneFor(t, "approval")
	s.Steps[1].reach = func(m *Model) bool {
		previewSend(m, tea.KeyMsg{Type: tea.KeyDown})
		previewSend(m, tea.KeyMsg{Type: tea.KeyDown})
		return m.approvalForm.action == 1
	}
	view, err := s.Render("highlight", PreviewOptions{Width: 110, Height: 36})
	if err == nil || !strings.Contains(err.Error(), "No") || !strings.Contains(ansi.Strip(view), "❯ No ") {
		t.Fatalf("expected actual selection in diagnostic, got %v", err)
	}
}

func TestPreviewMatchesOrdinaryModel(t *testing.T) {
	for _, width := range []int{81, 110, 162} {
		opts := PreviewOptions{Width: width, Height: 36}
		ordinary := func(empty bool) Model {
			r := previewRunner{disconnected: empty}
			cfg := Config{Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
				t.Fatal("real connection attempted")
				return ConnectionResult{}, nil
			}}
			if empty {
				cfg.ConnectionHint = "No models available."
			} else {
				cfg.ProviderID = "demo"
				cfg.ProviderProtocol = "claude"
			}
			m := NewModel(context.Background(), r, cfg)
			m, _ = update(t, m, tea.WindowSizeMsg{Width: width, Height: 36})
			return m
		}
		compare := func(m Model, scene, step string) {
			t.Helper()
			want := m.View()
			got, err := previewSceneFor(t, scene).Render(step, opts)
			if err != nil || want != got {
				t.Fatalf("S5.1: %s/%s at %d cols differs (%v)", scene, step, width, err)
			}
		}
		m := ordinary(true)
		compare(m, "startup", "empty")
		m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/login")})
		m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyEnter})
		if m.planCancel == nil {
			t.Fatal("missing connection command")
		}
		m.planCancel()
		m, _ = update(t, m, connectionDone{seq: m.planSeq, action: "login", result: ConnectionResult{Options: []ConnectionOption{{Label: "ChatGPT · sign in or reuse an account"}, {Label: "Example API"}, {Label: "Custom provider"}}}})
		m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyDown})
		compare(m, "login", "highlight")
		m = ordinary(false)
		m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Check sidebar layout")})
		compare(m, "editor", "draft")
		m = ordinary(false)
		m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Run the tests.")})
		m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyEnter})
		approvalSink := channelNotificationSink{events: m.events, operationID: m.activeOperationID}
		approvalSink.OnToolCall(m.ctx, "bash", `{"command":"go test ./..."}`)
		m, _ = update(t, m, <-m.events)
		m, _ = update(t, m, permissionUserMsg{req: permissionRequest{approval: app.PermissionRequest{ToolName: "bash", Action: "bash go test ./...", Arguments: `{"command":"go test ./..."}`, CWD: "/repo", Risk: "medium"}}})
		m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyDown})
		compare(m, "approval", "highlight")
		m.cancelRun()
		m = ordinary(false)
		m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Review sidebar wrapping in narrow terminals.")})
		m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyEnter})
		sink := channelNotificationSink{events: m.events, operationID: m.activeOperationID}
		sink.OnToolCall(m.ctx, "bash", `{"command":"go test ./internal/tui"}`)
		m, _ = update(t, m, <-m.events)
		compare(m, "tools", "pending")
		m.cancelRun()
	}
}

func TestPreviewFormRun(t *testing.T) {
	for _, id := range []string{"approval", "plan", "question", "questions"} {
		t.Run(id, func(t *testing.T) {
			s := previewSceneFor(t, id)
			m := s.start(PreviewOptions{Width: 120, Height: 36, Status: "activity"})
			defer stopPreview(&m)
			for _, step := range s.Steps {
				if !step.reach(&m) || !m.running || m.activeOperationID == 0 || m.cancelRun == nil || m.collaborationMode.PlanEnabled() != (id == "plan") ||
					!slices.ContainsFunc(m.entries, func(e entry) bool { return e.role == "user" }) || !slices.ContainsFunc(m.entries, func(e entry) bool { return e.role == "tool" }) {
					t.Fatalf("invalid context at %s: running=%t mode=%v", step.ID, m.running, m.collaborationMode)
				}
			}
			if m.hasBlockingInteraction() {
				t.Fatal("cancel left form open")
			}
		})
	}
}

func TestPreviewRewindIdentity(t *testing.T) {
	s := previewSceneFor(t, "rewind")
	for _, tc := range []struct {
		seq   int64
		label string
		want  bool
	}{
		{2, "Renamed checkpoint", true}, {99, "Fix sidebar wrapping", false},
	} {
		m := s.start(PreviewOptions{Width: 120, Height: 36})
		sel := selector.New([]app.RewindTarget{{Sequence: tc.seq, Content: tc.label}})
		m.rewindSelector = &sel
		if got := s.Steps[1].reach(&m); got != tc.want {
			t.Errorf("sequence %d: got %v", tc.seq, got)
		}
	}
}

func TestPreviewStatusExamples(t *testing.T) {
	want := []string{"default", "compact", "activity", "all"}
	ids := PreviewStatuslines()
	if !slices.Equal(ids, want) {
		t.Fatal(ids)
	}
	ids[0] = "changed"
	s := previewSceneFor(t, "startup")
	for _, id := range want {
		opts := PreviewOptions{Status: id, Width: 120, Height: 36}
		first := s.start(opts)
		before := slices.Clone(first.statuslineItems)
		if len(before) > 0 {
			first.statuslineItems[0] = "changed"
		}
		second := s.start(opts)
		if !slices.Equal(before, second.statuslineItems) || !slices.Equal(PreviewStatuslines(), want) {
			t.Fatalf("%s: shared status items or identifiers", id)
		}
	}
}

func TestPreviewRequestIdentity(t *testing.T) {
	for _, tc := range []struct{ id, before string }{{"model", "highlight"}, {"signin", "new"}, {"account", "accounts"}, {"logout", "menu"}} {
		t.Run(tc.id, func(t *testing.T) {
			s := previewSceneFor(t, tc.id)
			m := s.start(PreviewOptions{Width: 120, Height: 36})
			defer stopPreview(&m)
			for i, step := range s.Steps {
				if !step.reach(&m) {
					t.Fatal(step.ID)
				}
				if step.ID != tc.before {
					continue
				}
				d := m.connectionDialog
				d.options[d.index].Request.Account = "wrong"
				d.options[d.index].Request.Model = "wrong"
				if s.Steps[i+1].reach(&m) {
					t.Fatal("unexpected request advanced to waiting state")
				}
				return
			}
			t.Fatal("missing checkpoint")
		})
	}
}

func TestLocalCancellationIdentity(t *testing.T) {
	for _, id := range []string{"approval", "permissions", "question", "questions", "plan", "effort"} {
		t.Run(id, func(t *testing.T) {
			s := previewSceneFor(t, id)
			m := s.start(PreviewOptions{Width: 120, Height: 36})
			defer stopPreview(&m)
			if !s.Steps[0].reach(&m) {
				t.Fatal("missing initial form")
			}
			next, cmd := m.Update(previewKey(tea.KeyEsc))
			m = next.(Model)
			wrong := func() tea.Msg { return askDoneMsg{} }
			if m.askForm != nil {
				wrong = func() tea.Msg { return approvalDoneMsg{} }
			}
			if completePreviewCancel(&m, wrong) || !m.hasBlockingInteraction() {
				t.Fatal("wrong completion closed form")
			}
			if !completePreviewCancel(&m, cmd) {
				t.Fatal("correct cancellation not dispatched")
			}
		})
	}
}

func TestCorrelatedFormCompletion(t *testing.T) {
	for _, id := range []string{"approval", "question", "questions", "plan"} {
		t.Run(id, func(t *testing.T) {
			s := previewSceneFor(t, id)
			for _, invalid := range []interactionLifetime{nil, make(chan struct{})} {
				m := s.start(PreviewOptions{Width: 120, Height: 36})
				defer stopPreview(&m)
				if !s.Steps[0].reach(&m) {
					t.Fatal("missing form")
				}
				next, cmd := m.Update(previewKey(tea.KeyEsc))
				m = next.(Model)
				wrong := func() tea.Msg {
					switch id {
					case "approval":
						return approvalDoneMsg{lifetime: invalid}
					case "plan":
						return planReviewDoneMsg{lifetime: invalid}
					default:
						return askDoneMsg{lifetime: invalid}
					}
				}
				if completePreviewCancel(&m, wrong) || !m.hasBlockingInteraction() {
					t.Fatal("accepted completion with no matching request identity")
				}
				if !completePreviewCancel(&m, cmd) {
					t.Fatal("lost valid Escape")
				}
			}
		})
	}
}

func TestPreviewLogoutAccount(t *testing.T) {
	s := previewSceneFor(t, "logout")
	for _, identity := range []string{"", "other"} {
		m := s.start(PreviewOptions{Width: 120, Height: 36})
		defer stopPreview(&m)
		if !s.Steps[0].reach(&m) {
			t.Fatal("missing login")
		}
		m.connectionDialog.options[0].Request.Account = identity
		if s.Steps[1].reach(&m) {
			t.Errorf("accepted invalid account %q", identity)
		}
	}
}

func TestPreviewSavedProfile(t *testing.T) {
	s := previewSceneFor(t, "model")
	m := s.start(PreviewOptions{Width: 120, Height: 36})
	defer stopPreview(&m)
	if !s.Steps[0].reach(&m) || !s.Steps[1].reach(&m) {
		t.Fatal("missing selected profile")
	}
	d := m.connectionDialog
	r := &d.options[d.index].Request
	r.Provider = ""
	r.Snapshot = [32]byte{}
	if s.Steps[2].reach(&m) {
		t.Error("accepted an uncorrelated saved model")
	}
}

func TestPreviewCursorPaint(t *testing.T) {
	previous := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(previous)
	lipgloss.SetColorProfile(termenv.TrueColor)
	scene := previewSceneFor(t, "editor")
	for _, blur := range []bool{false, true} {
		opts := PreviewOptions{Width: 120, Height: 36, Blurred: blur}
		m := scene.start(opts)
		defer stopPreview(&m)
		if !scene.Steps[0].reach(&m) || !scene.Steps[1].reach(&m) || m.selectedText() != "sidebar" {
			t.Fatal("lost the preceding selection")
		}
		if !scene.Steps[2].reach(&m) {
			t.Fatal("cursor step failed")
		}
		ordinary := NewModel(context.Background(), snapshotRunner{}, Config{})
		ordinary, _ = update(t, ordinary, tea.WindowSizeMsg{Width: 120, Height: 36})
		if blur {
			ordinary, _ = update(t, ordinary, tea.BlurMsg{})
		}
		for _, msg := range []tea.KeyMsg{previewText("Check sidebar layout"), previewKey(tea.KeyCtrlJ), previewText("中文输入"), previewKey(tea.KeyLeft)} {
			ordinary, _ = update(t, ordinary, msg)
		}
		marker := renderCursorOverRune('入')
		got, err := scene.Render("cursor", opts)
		if err != nil || m.selection.active || ordinary.renderInput(ordinary.innerWidth()) != m.renderInput(m.innerWidth()) || strings.Contains(got, marker) == blur {
			t.Errorf("blur=%t selection=%t cursor=%t: %v", blur, m.selection.active, strings.Contains(got, marker), err)
		}
	}
}
