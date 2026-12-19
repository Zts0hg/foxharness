package tui

import (
	"context"
	"errors"
	"github.com/Zts0hg/vulpine/internal/effort"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"unicode"
)

/* connectionDialog owns input until the user accepts or dismisses a choice. */
type connectionDialog struct {
	title, field  string
	options       []ConnectionOption
	request       ConnectionRequest
	input         []rune
	index, offset int
	notice        string
}

/* connectionDone correlates the result with the operation that started it. */
type connectionDone struct {
	seq    uint64
	action string
	result ConnectionResult
	err    error
}

/* connectionPending preserves recall without admitting work under an undecided account. */
func (m Model) connectionPending() (tea.Model, tea.Cmd) {
	m.status = "Connection pending · press ↑ to recall and resubmit"
	return m, nil
}

/* connectionCommand routes login, model and logout through one interaction. */
func (m Model) connectionCommand(fields []string) (tea.Model, tea.Cmd) {
	action := strings.ToLower(fields[0])
	if action == "/login" && len(fields) == 2 && fields[1] == "cancel" {
		if m.planCancel != nil && !m.planLoggingOut {
			m.connectionDismissed = true
			m.planCancel()
			m.status = "Cancelling login"
		}
		return m, nil
	}
	// Only a /model ID already at the head of the queue may precede
	// waiting prompts. A new picker must wait through input restoration.
	queuedSwitch := action == "/model" && len(fields) == 2
	if m.running || m.planCancel != nil || m.activeScenario != "" || (len(m.queuedPrompts) > 0 && !queuedSwitch) {
		m.status = "Wait for the current operation"
		return m, nil
	}
	r := ConnectionRequest{Action: strings.TrimPrefix(action, "/")}
	if action == "/model" {
		r.Action = "models"
		if len(fields) == 2 {
			r.Action = "direct"
			r.Model = fields[1]
		}
	}
	if len(fields) > 1 && r.Action != "direct" {
		m.status = "Use /login, /logout or /model [model ID]"
		return m, nil
	}
	return m.requestConnection(r)
}

/* requestConnection never returns secrets in terminal messages or command history. */
func (m Model) requestConnection(r ConnectionRequest) (tea.Model, tea.Cmd) {
	ctx, cancel := context.WithCancel(m.ctx)
	m.connectionDialog = nil
	m.planSeq++
	if m.connectionIntent != nil {
		public := r
		public.Secret, public.KeyRef = "", ""
		*m.connectionIntent = public
	}
	m.connectionDismissed = false
	m.planCancel = cancel
	m.planSigningIn = r.Action == "chatgpt" || r.Action == "renew"
	m.planLoggingOut = r.Action == "forget"
	seq, perform, events, receipt := m.planSeq, m.connections, m.events, m.accountOutcome
	track := m.planSigningIn || m.planLoggingOut || r.Action == "api" || r.Action == "default" || r.CreatesAccountProfile()
	if track && receipt != nil {
		receipt.Store(&planResult{message: "Connection change interrupted. Check /model or vulpine config list."})
	}
	m.status = "Loading · Esc to cancel"
	if m.planLoggingOut {
		m.status = "Signing out"
	}
	return m, m.sessionCommand(func() tea.Msg {
		defer cancel()
		res, err := perform(ctx, r, func(link string) {
			select {
			case events <- planLink{seq, link}:
			case <-ctx.Done():
			}
		})
		if ctx.Err() != nil && !res.Changed && len(res.Options) > 0 {
			res.Options = nil
			if r.Action != "chatgpt" && r.Action != "renew" {
				res = ConnectionResult{}
				err = ctx.Err()
			}
		}
		if track && receipt != nil {
			receipt.Store(&planResult{message: res.Message, err: err})
		}
		return connectionDone{seq, r.Action, res, err}
	})
}

/* finishConnection publishes only completed selections and leaves failed logins retryable. */
func (m Model) finishConnection(done connectionDone) (tea.Model, tea.Cmd) {
	if done.seq != m.planSeq || m.planCancel == nil {
		return m, nil
	}
	if m.connectionDismissed {
		if len(done.result.Options) > 0 && !done.result.Changed && done.action != "chatgpt" && done.action != "renew" {
			done.err = context.Canceled
		}
		done.result.Options = nil
		done.result.OfferDefault = false
	}
	m.connectionDismissed = false
	m.planCancel = nil
	m.planSigningIn = false
	m.planLoggingOut = false
	if m.accountOutcome != nil {
		m.accountOutcome.Store(nil)
	}
	if done.err != nil {
		m.status = "Connection cancelled"
		if !errors.Is(done.err, context.Canceled) {
			m.status = "Connection failed · retry with /login or /model"
			m.appendEntry("error", "Connection", done.err.Error(), true)
		}
		return m.startQueuedPromptIfReady()
	}
	r := done.result
	m.status = "Ready"
	if r.Changed {
		m.applySelection(r)
	}
	if r.Message != "" {
		m.appendCommandEntry("Connection", r.Message)
	}
	if len(r.Options) > 0 {
		title := map[string]string{"login": "Connect a provider", "accounts": "Choose a ChatGPT account", "chatgpt": "Choose a ChatGPT model · plan credits may apply", "renew": "Choose a ChatGPT model · plan credits may apply", "models": "Choose a model", "logout": "Remove a saved login"}[done.action]
		d := &connectionDialog{title: title, options: r.Options, notice: r.Message}
		if done.action == "models" && m.modelName != "" {
			current := -1
			for i, o := range d.options {
				if o.Current {
					current = i
					break
				}
			}
			if current >= 0 {
				d.index = current
				d.options[current].Label = "current · " + d.options[current].Label
			} else {
				d.notice = strings.TrimSpace("current (not listed) · " + m.modelName + "\n" + d.notice)
			}
		}
		m.connectionDialog = d
	} else if r.OfferDefault {
		m.connectionDialog = &connectionDialog{title: "Set " + r.Provider + " / " + r.Model + " as global default?", field: "default", options: []ConnectionOption{
			{Label: "Keep current global default", Request: ConnectionRequest{Action: "dismiss"}},
			{Label: "Set as global default", Request: ConnectionRequest{Action: "default", Snapshot: r.DefaultSnapshot}},
		}}
	}
	return m.startQueuedPromptIfReady()
}

/* applySelection updates the display only after the runtime publishes a connection. */
func (m *Model) applySelection(r ConnectionResult) {
	m.refreshRuntimeInfo()
	m.providerID = r.Provider
	m.providerProfileID = r.Profile
	m.providerProtocol = r.Protocol
	m.modelName = r.Model
	m.plan.Account = r.Account
	m.effortValue = r.Effort
	if m.effortValue == "" {
		m.effortValue = effort.Auto
	}
	if m.modelName == "" {
		m.status = "No model · /login"
		m.queuedPrompts = nil
	}
}

/* matches filters public labels while preserving catalog order. */
func (d *connectionDialog) matches() []ConnectionOption {
	term := strings.ToLower(string(d.input))
	if term == "" {
		return d.options
	}
	var choices []ConnectionOption
	for _, v := range d.options {
		if strings.Contains(strings.ToLower(v.Label), term) {
			choices = append(choices, v)
		}
	}
	return choices
}

/* connectionKey keeps credentials out of the general purpose editor and its paste cache. */
func (m Model) connectionKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	d := m.connectionDialog
	if k.Type == tea.KeyEnter {
		if _, visible := m.connectionCard(); !visible {
			return m, nil
		}
	}
	switch k.Type {
	case tea.KeyLeft, tea.KeyPgUp, tea.KeyRight, tea.KeyPgDown:
		limit := max(0, len(d.details(max(12, m.innerWidth()-6)))-detailRows(m.connectionHeight()))
		if k.Type == tea.KeyLeft || k.Type == tea.KeyPgUp {
			d.offset = max(0, min(limit, d.offset)-1)
		} else {
			d.offset = min(limit, d.offset+1)
		}
		return m, nil
	}
	d.offset = 0
	switch k.Type {
	case tea.KeyEsc, tea.KeyCtrlC:
		clear(d.input)
		m.connectionDialog = nil
		m.status = "Cancelled"
		return m.startQueuedPromptIfReady()
	case tea.KeyUp, tea.KeyDown:
		n := len(d.matches())
		if n > 0 {
			step := 1
			if k.Type == tea.KeyUp {
				step = -1
			}
			d.index = (d.index + step + n) % n
		}
	case tea.KeyBackspace, tea.KeyCtrlH:
		if n := len(d.input); n > 0 {
			d.input[n-1] = 0
			d.input = d.input[:n-1]
			d.index = 0
		}
	case tea.KeyCtrlU:
		clear(d.input)
		d.input = nil
		d.index = 0
	case tea.KeyRunes, tea.KeySpace:
		if d.field == "default" {
			return m, nil
		}
		if k.Type == tea.KeySpace {
			d.input = append(d.input, ' ')
		} else {
			for _, v := range k.Runes {
				if unicode.IsPrint(v) {
					d.input = append(d.input, v)
				}
			}
		}
		d.index = 0
	case tea.KeyEnter:
		if len(d.options) > 0 {
			matches := d.matches()
			if d.index >= len(matches) {
				return m, nil
			}
			return m.pickConnection(matches[d.index].Request)
		}
		value := strings.TrimSpace(string(d.input))
		if value == "" && d.field != "optional" {
			return m, nil
		}
		clear(d.input)
		d.input = nil
		switch d.field {
		case "endpoint":
			d.request.Endpoint = value
			d.title = "Model ID"
			d.field = "model"
		case "model":
			d.request.Model = value
			d.title = "API key · leave blank for no authentication"
			d.field = "optional"
		case "key", "optional":
			r := d.request
			r.Secret = value
			r.Action = "api"
			return m.requestConnection(r)
		}
	}
	return m, nil
}

/* pickConnection advances local forms without starting network operations. */
func (m Model) pickConnection(r ConnectionRequest) (tea.Model, tea.Cmd) {
	switch r.Action {
	case "dismiss":
		m.connectionDialog = nil
		return m.startQueuedPromptIfReady()
	case "custom":
		m.connectionDialog = &connectionDialog{title: "Choose a protocol", options: []ConnectionOption{
			{Label: "OpenAI compatible", Request: ConnectionRequest{Action: "endpoint", Protocol: "openai"}},
			{Label: "Anthropic Messages", Request: ConnectionRequest{Action: "endpoint", Protocol: "claude"}},
		}}
	case "endpoint":
		m.connectionDialog = &connectionDialog{title: "API base URL", field: "endpoint", request: r}
	case "key":
		m.connectionDialog = &connectionDialog{title: "API key for " + r.Preset, field: "key", request: r}
	default:
		return m.requestConnection(r)
	}
	return m, nil
}

/* detailRows reserves room for selection and keyboard hints on short displays. */
func detailRows(height int) int { return max(1, (height-8)/2) }

/* details makes full account, model and usage information inspectable at any width. */
func (d *connectionDialog) details(cells int) []string {
	opts := d.matches()
	if d.index >= len(opts) {
		return nil
	}
	label := opts[d.index].Label
	if d.field == "default" && ansi.StringWidth(d.title) > cells {
		label = d.title + "\n" + label
	}
	if d.notice == "" && ansi.StringWidth(label)+2 <= cells {
		return nil
	}
	if d.notice != "" {
		label = d.notice + "\n" + label
	}
	return strings.Split(ansi.Hardwrap(label, cells, true), "\n")
}

/* view shows a bounded, searchable list or a single input owned by this dialog. */
func (d *connectionDialog) view(width, height int) string {
	cells := max(12, width-6)
	lines := []string{headerStyle.Render(d.title)}
	if len(d.options) == 0 {
		var field string
		if d.field == "key" || d.field == "optional" {
			field = strings.Repeat("•", min(len(d.input), cells-4))
			lines = append(lines, "Stored privately for this user.")
		} else {
			field = string(d.input)
		}
		lines = append(lines, "❯ "+field+"▏", "", "Enter continue · Esc cancel")
	} else {
		if d.field == "default" {
			lines = append(lines, "Remote and automated tasks may incur charges.")
		} else {
			lines = append(lines, "Search › "+string(d.input)+"▏")
		}
		opts := d.matches()
		detail := d.details(cells)
		count := min(len(detail), detailRows(height))
		n := min(len(opts), max(1, height-8-count))
		start := min(max(0, d.index-n/2), len(opts)-n)
		if len(opts) == 0 {
			lines = append(lines, "No matches")
		}
		for i := start; i < start+n; i++ {
			label := opts[i].Label
			if i == d.index {
				lines = append(lines, askFocusedStyle.Render("❯ "+label))
			} else {
				lines = append(lines, "  "+label)
			}
		}
		hint := "↑/↓ choose · Enter select · Esc cancel"
		if count > 0 {
			start := min(d.offset, len(detail)-count)
			lines = append(lines, detail[start:start+count]...)
			if len(detail) > count {
				hint = "←/→ details · ↑/↓ choose · Enter · Esc"
			}
		}
		lines = append(lines, "", hint)
	}
	for i := range lines {
		lines[i] = fitLine(lines[i], cells)
	}
	return strings.Join(lines, "\n")
}
