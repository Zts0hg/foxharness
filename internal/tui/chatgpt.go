package tui

import (
	"context"
	"errors"
	"fmt"
	"github.com/Zts0hg/vulpine/internal/app"
	tea "github.com/charmbracelet/bubbletea"
	ansi "github.com/charmbracelet/x/ansi"
	"strings"
)

/* PlanControls provides local authentication and model choices without tokens. */
type PlanControls struct {
	Account, Usage string
	Authorize      func(context.Context, string, func(string)) (string, error)
	Models         func(context.Context) ([]PlanModel, error)
}

/* PlanModel binds a display label to the exact remote identifier. */
type PlanModel struct{ ID, Name string }

type planResult struct {
	seq                uint64
	models             []PlanModel
	selection, message string
	err                error
}
type planLink struct {
	seq  uint64
	link string
}
type planPicker struct {
	models       []PlanModel
	unlisted     string
	cursor       int
	detailOffset int
}

/* planCommand performs browser authorization or catalog work off the update loop. */
func (m Model) planCommand(fields []string) (tea.Model, tea.Cmd) {
	action := strings.ToLower(fields[0])
	if action == "/login" && len(fields) == 2 && fields[1] == "cancel" {
		if m.planLoggingOut {
			m.appendCommandEntry("ChatGPT", "Sign-out is in progress. Wait for the revocation result.")
			return m, nil
		}
		if m.planCancel != nil {
			m.planCancel()
			if m.planSigningIn {
				// A saved grant survives cancellation of post-login discovery. Do not
				// release queued work until the command reports the actual outcome.
				m.status = "Login cancellation requested"
				return m, nil
			}
			m.planCancel = nil
			m.planSeq++
		}
		m.appendCommandEntry("ChatGPT", "Operation cancelled.")
		m.status = "ChatGPT operation cancelled"
		return m.startQueuedPromptIfReady()
	}
	if action != "/model" && (len(fields) != 1 || m.plan.Authorize == nil) {
		m.appendEntry("error", "ChatGPT", "Use /login or /logout, or run vulpine config login.", true)
		return m, nil
	}
	if m.running || m.activeScenario != "" || m.planCancel != nil {
		m.appendEntry("error", "ChatGPT", "Wait for the current operation or use /login cancel.", true)
		return m, nil
	}
	ctx, cancel := context.WithCancel(m.ctx)
	m.planCancel = cancel
	m.planSeq++
	m.planLoggingOut = action == "/logout"
	m.planSigningIn = action == "/login"
	if action != "/model" && m.accountOutcome != nil {
		m.accountOutcome.Store(&planResult{err: fmt.Errorf("ChatGPT %s interrupted before confirmation, check vulpine config status", action)})
	}
	m.status = "ChatGPT · loading · /login cancel"
	if m.planLoggingOut {
		m.status = "ChatGPT · signing out"
	}
	return m, m.sessionCommand(func() tea.Msg {
		defer cancel()
		r := planResult{seq: m.planSeq}
		if action == "/model" {
			if len(fields) > 1 {
				r.selection = fields[1]
			}
			r.models, r.err = m.plan.Models(ctx)
			if r.err == nil && len(r.models) == 0 {
				r.err = errors.New("no visible ChatGPT models, check your account")
			}
		} else {
			r.message, r.err = m.plan.Authorize(ctx, action, func(link string) {
				select {
				case m.events <- planLink{m.planSeq, link}:
				case <-ctx.Done():
				}
			})
			if m.accountOutcome != nil {
				m.accountOutcome.Store(&r)
			}
		}
		return r
	})
}

/* finishPlan discards superseded completions and resumes queued model switches. */
func (m Model) finishPlan(r planResult) (tea.Model, tea.Cmd) {
	if r.seq != m.planSeq || m.planCancel == nil {
		return m, nil
	}
	m.planCancel = nil
	loginCancelled := m.planSigningIn && r.err == context.Canceled
	if (m.planSigningIn || m.planLoggingOut) && m.accountOutcome != nil {
		m.accountOutcome.Store(nil)
	}
	m.planLoggingOut = false
	m.planSigningIn = false
	if loginCancelled {
		m.status = "Login cancelled"
		return m.startQueuedPromptIfReady()
	}
	m.status = "ChatGPT"
	switch {
	case r.err != nil:
		m.appendEntry("error", "ChatGPT", r.err.Error(), true)
	case r.models == nil:
		m.appendCommandEntry("ChatGPT", r.message)
	case m.running || m.hasBlockingInteraction():
		m.appendEntry("error", "ChatGPT", "Session busy, reopen /model when idle.", true)
	case r.selection != "":
		found := false
		for _, model := range r.models {
			if model.ID == r.selection {
				found = true
				break
			}
		}
		if found {
			m.switchModel(r.selection)
		} else {
			m.appendEntry("error", "ChatGPT", "Model unavailable. Check /model. Availability may differ from Codex.", true)
		}
	default:
		picker := &planPicker{models: r.models, unlisted: m.modelName}
		for i, model := range r.models {
			if model.ID == m.modelName {
				picker.unlisted = ""
				picker.cursor = i
				break
			}
		}
		m.planPicker = picker
	}
	return m.startQueuedPromptIfReady()
}

/* switchModel preserves the existing application and persistence path. */
func (m *Model) switchModel(name string) {
	state, err := m.runner.UpdateModel(m.ctx, app.ModelCommand{Model: name})
	if err != nil {
		m.appendEntry("error", "model switch failed", err.Error(), true)
		m.status = "Model switch failed"
		return
	}
	m.applyRuntimeState(state)
	m.appendCommandEntry("Model", fmt.Sprintf("Switched model to %s", m.modelName))
	m.status = fmt.Sprintf("Model switched to %s", m.modelName)
}

/* pickerKey selects one live model without changing the selection on escape. */
func (m Model) pickerKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	p := m.planPicker
	n := len(p.models)
	switch msg.Type {
	case tea.KeyLeft, tea.KeyPgUp, tea.KeyRight, tea.KeyPgDown:
		count := len(p.details(max(m.innerWidth()-6, 12)))
		limit := max(0, count-max(1, (m.height-8)/2))
		p.detailOffset = min(p.detailOffset, limit)
		if msg.Type == tea.KeyLeft || msg.Type == tea.KeyPgUp {
			p.detailOffset = max(0, p.detailOffset-1)
		} else {
			p.detailOffset = min(limit, p.detailOffset+1)
		}
	case tea.KeyTab, tea.KeyDown:
		p.detailOffset = 0
		p.cursor = (p.cursor + 1) % n
	case tea.KeyShiftTab, tea.KeyUp:
		p.detailOffset = 0
		p.cursor = (p.cursor + n - 1) % n
	case tea.KeyEsc, tea.KeyCtrlC:
		m.planPicker = nil
	case tea.KeyEnter:
		m.planPicker = nil
		m.switchModel(p.models[p.cursor].ID)
	}
	return m.startQueuedPromptIfReady()
}

/* details wraps the exact slug separately from the display name. */
func (p *planPicker) details(cells int) []string {
	model := p.models[p.cursor]
	detail := ansi.Hardwrap(model.ID, cells, true) + "\n" + ansi.Hardwrap(model.Name, cells, true)
	if p.unlisted != "" {
		// Keep the active ID inspectable without making it a selectable row.
		detail = ansi.Hardwrap("current (not listed) · "+p.unlisted, cells, true) + "\n" + detail
	}
	return strings.Split(detail, "\n")
}

/* view keeps the marker visible and lets the user scroll complete model details. */
func (p *planPicker) view(width, height int, active string) string {
	cells := max(width-6, 12)
	detail := p.details(cells)
	rows := min(len(detail), max(1, (height-8)/2))
	offset := min(p.detailOffset, len(detail)-rows)
	n := min(len(p.models), max(1, height-8-rows))
	start := min(max(0, p.cursor-n/2), len(p.models)-n)
	lines := []string{headerStyle.Render("ChatGPT plan · models may differ from Codex")}
	for i := start; i < start+n; i++ {
		model := p.models[i]
		label := model.Name + " (" + model.ID + ")"
		if model.ID == active {
			label = "current · " + label
		}
		if i == p.cursor {
			label = askFocusedStyle.Render("❯ " + label)
		} else {
			label = "  " + label
		}
		lines = append(lines, label)
	}
	lines = append(lines, detail[offset:offset+rows]...)
	if rows < len(detail) {
		lines = append(lines, fmt.Sprintf("←/→ Details %d–%d/%d", offset+1, offset+rows, len(detail)))
	}
	lines = append(lines, fmt.Sprintf("%d/%d · ↑/↓ choose · Enter confirm · Esc cancel", p.cursor+1, len(p.models)))
	for i := range lines {
		lines[i] = fitLine(lines[i], cells)
	}
	return strings.Join(lines, "\n")
}
