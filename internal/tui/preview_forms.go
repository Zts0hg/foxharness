package tui

import (
	"context"
	"encoding/json"

	"github.com/Zts0hg/vulpine/internal/app"
	"github.com/Zts0hg/vulpine/internal/tui/selector"
	tea "github.com/charmbracelet/bubbletea"
)

/* RewindTargets supplies ephemeral checkpoints to the regular /rewind handler. */
func (previewRunner) RewindTargets(context.Context) ([]app.RewindTarget, error) {
	return []app.RewindTarget{
		{Sequence: 1, Content: "Add an editor", Timestamp: fixedSnapshotTime},
		{Sequence: 2, Content: "Fix sidebar wrapping", Timestamp: fixedSnapshotTime},
	}, nil
}

/*
cancelForm accepts only a local Escape completion for a finished, cancelled form.
Buffered fixture replies cannot block the UI or signal a real operation.
*/
func cancelForm(m *Model) bool {
	next, cmd := m.Update(previewKey(tea.KeyEsc))
	*m = next.(Model)
	return completePreviewCancel(m, cmd)
}

func completePreviewCancel(m *Model, cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	var expected tea.Msg
	switch {
	case m.approvalForm != nil && m.approvalForm.done && m.approvalForm.decision() == app.PermissionDeny:
		expected = approvalDoneMsg{lifetime: m.approvalForm.req.lifetime}
	case m.permissionForm != nil && m.permissionForm.done && m.permissionForm.result == permissionFormCancel:
		expected = permissionDoneMsg{}
	case m.askForm != nil && m.askForm.done && m.askForm.cancelled:
		expected = askDoneMsg{lifetime: m.askForm.req.lifetime}
	case m.planForm != nil && m.planForm.done && m.planForm.cancelled:
		expected = planReviewDoneMsg{lifetime: m.planForm.req.lifetime}
	case m.effortForm != nil && m.effortForm.done && m.effortForm.result == "":
		expected = effortDoneMsg{}
	default:
		return false
	}
	/* These five Escape handlers only return a local message. Discard all follow-up work. */
	msg := cmd()
	if msg != expected {
		return false
	}
	previewSend(m, msg)
	return !m.hasBlockingInteraction()
}

/* A tool-owned form is visible inside a submitted run, with its call in the transcript. */
func previewFormRun(m *Model, prompt, tool, arguments string) bool {
	if tool == "submit_plan" {
		previewSubmit(m, "/plan")
	}
	previewSubmit(m, prompt)
	if !m.running || m.collaborationMode.PlanEnabled() != (tool == "submit_plan") || lastPreviewEntry(m).role != "user" {
		return false
	}
	previewNotify(m, app.Notification{Kind: app.NotificationToolCall, Name: tool, Content: arguments})
	return lastPreviewEntry(m).role == "tool"
}

func previewQuestions(m *Model, questions ...app.Question) bool {
	req := app.QuestionRequest{Questions: questions}
	var args []map[string]any
	for _, q := range questions {
		var options []map[string]string
		for _, o := range q.Options {
			options = append(options, map[string]string{"label": o.Label, "description": o.Description})
		}
		args = append(args, map[string]any{"header": q.Header, "question": q.Prompt, "multiSelect": q.MultiSelect, "options": options})
	}
	body, err := json.Marshal(map[string]any{"questions": args})
	if err != nil || !previewFormRun(m, "Help me choose a sidebar layout.", "ask_user_question", string(body)) {
		return false
	}
	previewSend(m, askUserMsg{req: askRequest{lifetime: make(chan struct{}), request: req, reply: make(chan answerResult, 1)}})
	return m.askForm != nil && m.askForm.cursor == 0 && m.askForm.tab == 0
}

func formPreviews() []PreviewScene {
	down, tab, enter := previewKey(tea.KeyDown), previewKey(tea.KeyTab), previewKey(tea.KeyEnter)
	layout := app.Question{Header: "Layout", Prompt: "How should long titles fit?", Options: []app.QuestionOption{{Label: "Wrap", Description: "Keep every word visible"}, {Label: "Truncate", Description: "Keep a single line"}}}
	cancel := PreviewStep{"cancel", "Escape · cancel", cancelForm}
	return []PreviewScene{
		{ID: "permissions", Title: "Permissions · modes", Steps: []PreviewStep{
			{"menu", "Permission modes", func(m *Model) bool {
				previewSubmit(m, "/permissions")
				return m.permissionForm != nil && m.permissionForm.cursor == 0
			}},
			keysStep("highlight", "Approval mode", func(m *Model) bool { return m.permissionForm != nil && m.permissionForm.cursor == 1 }, down),
			keysStep("warning", "Full access warning", func(m *Model) bool {
				return m.permissionForm != nil && m.permissionForm.stage == permissionFormStageFullAccessWarning
			}, down, enter),
			cancel,
		}},
		{ID: "approval", Title: "Approval · shell command", Steps: []PreviewStep{
			{"request", "Request approval", func(m *Model) bool {
				const arguments = `{"command":"go test ./..."}`
				if !previewFormRun(m, "Run the tests.", "bash", arguments) {
					return false
				}
				previewSend(m, permissionUserMsg{req: permissionRequest{
					lifetime: make(chan struct{}), approval: app.PermissionRequest{ToolName: "bash", Action: "bash go test ./...", Arguments: arguments, CWD: "/repo", Risk: "medium"},
					reply: make(chan app.PermissionResponse, 1)}})
				return m.approvalForm != nil && m.approvalForm.action == 0
			}},
			keysStep("highlight", "Allow for session", func(m *Model) bool { return m.approvalForm != nil && m.approvalForm.action == 1 }, down),
			keysStep("deny", "Deny", func(m *Model) bool { return m.approvalForm != nil && m.approvalForm.action == 2 }, down),
			keysStep("feedback", "Deny with feedback", func(m *Model) bool {
				return m.approvalForm != nil && m.approvalForm.action == 3 && len(m.approvalForm.feedback) > 0
			}, down, previewText("Run only the UI tests.")),
			cancel,
		}},
		{ID: "plan", Title: "Plan · review", Steps: []PreviewStep{
			{"request", "Proposed plan", func(m *Model) bool {
				const plan = "# Improve sidebar layout\n\n1. Wrap titles\n2. Test short terminals\n3. Verify keyboard navigation"
				body, err := json.Marshal(map[string]string{"plan_markdown": plan})
				if err != nil || !previewFormRun(m, "Plan a sidebar layout change.", "submit_plan", string(body)) {
					return false
				}
				previewSend(m, planReviewMsg{req: planReviewRequest{lifetime: make(chan struct{}), request: app.PlanReviewRequest{PlanMarkdown: plan}, reply: make(chan planReviewResult, 1)}})
				return m.planForm != nil && m.planForm.action == 0
			}},
			keysStep("revise", "Request changes", func(m *Model) bool { return m.planForm != nil && m.planForm.action == 1 }, tab),
			keysStep("feedback", "Plan feedback", func(m *Model) bool { return m.planForm != nil && len(m.planForm.feedback) > 0 }, previewText("Add a narrow layout example.")),
			cancel,
		}},
		{ID: "question", Title: "Question · options", Steps: []PreviewStep{
			{"request", "Single choice", func(m *Model) bool {
				return previewQuestions(m, layout)
			}},
			keysStep("highlight", "Highlight option", func(m *Model) bool { return m.askForm != nil && m.askForm.cursor == 1 }, down),
			keysStep("other", "Free text", func(m *Model) bool { return m.askForm != nil && m.askForm.onOtherRow() && m.askForm.answered(0) }, down, previewText("Show a tooltip")),
			cancel,
		}},
		{ID: "questions", Title: "Questions · multiple choices and review", Steps: []PreviewStep{
			{"request", "Multi-select tabs", func(m *Model) bool {
				panes := app.Question{Header: "Panes", Prompt: "Where should the change apply?", MultiSelect: true, Options: []app.QuestionOption{{Label: "Tools"}, {Label: "Memory"}, {Label: "History"}}}
				return previewQuestions(m, panes, layout) && m.askForm.multiTab() && m.askForm.current().MultiSelect
			}},
			keysStep("checked", "Select two panes", func(m *Model) bool { return m.askForm != nil && m.askForm.selected[0][0] && m.askForm.selected[0][1] }, previewKey(tea.KeySpace), down, previewKey(tea.KeySpace)),
			keysStep("next", "Next question", func(m *Model) bool { return m.askForm != nil && m.askForm.tab == 1 && m.askForm.cursor == 0 }, enter),
			keysStep("review", "Review answers before submitting", func(m *Model) bool {
				return m.askForm != nil && m.askForm.onSubmit() && m.askForm.answered(0) && m.askForm.answered(1)
			}, enter),
			cancel,
		}},
		{ID: "effort", Title: "Reasoning effort", Steps: []PreviewStep{
			{"menu", "Effort choices", func(m *Model) bool {
				previewSubmit(m, "/effort")
				return m.effortForm != nil && m.effortForm.cursor == 0
			}},
			keysStep("highlight", "Low effort", func(m *Model) bool { return m.effortForm != nil && m.effortForm.cursor == 1 }, down),
			cancel,
		}},
		{ID: "rewind", Title: "Rewind · checkpoints", Steps: []PreviewStep{
			{"menu", "Checkpoint list", func(m *Model) bool { previewSubmit(m, "/rewind"); return m.rewindSelector != nil }},
			keysStep("highlight", "Previous checkpoint", rewindShows(selector.ActionNone), previewKey(tea.KeyUp)),
			keysStep("preview", "Checkpoint preview", rewindShows(selector.ActionRestoreBoth), enter),
			keysStep("conversation", "Conversation only", rewindShows(selector.ActionRestoreConversation), down),
			keysStep("back", "Back to list", rewindShows(selector.ActionNone), previewKey(tea.KeyEsc)),
		}},
	}
}

func rewindShows(want selector.RestoreAction) func(*Model) bool {
	return func(m *Model) bool {
		if m.rewindSelector == nil {
			return false
		}
		seq, action := m.rewindSelector.Position()
		return seq == 2 && action == want
	}
}
