package tui

import tea "github.com/charmbracelet/bubbletea"

/*
interactionLifetime is the Done channel of a distinct child context per request.
It identifies both the form and its queued decisions, even if multiple requests
share a stage. The bridge cancels the child on return so the watcher also exits
after a normal answer.
*/
type interactionLifetime <-chan struct{}

/* ended reports whether the caller has stopped waiting for this interaction. */
func (lifetime interactionLifetime) ended() bool {
	select {
	case <-lifetime:
		return true
	default:
		return false
	}
}

/*
watchInteraction observes cancellation independently of scenario progress.
The same completion handler checks the request identity for both a keypress
and a cancellation. A request can already be over when it reaches Update.
*/
func (m Model) watchInteraction(lifetime interactionLifetime, completion tea.Msg) (tea.Model, tea.Cmd) {
	if lifetime == nil {
		return m, nil
	}
	if lifetime.ended() {
		return m.endInteraction(lifetime)
	}
	ctx := m.ctx
	return m, func() tea.Msg {
		select {
		case <-lifetime:
			return completion
		case <-ctx.Done():
			return nil
		}
	}
}

/* endInteraction retires only the matching request and respects the outer operation's queue. */
func (m Model) endInteraction(lifetime interactionLifetime) (tea.Model, tea.Cmd) {
	rearm := m.cancelInteractions(lifetime)
	next, queued := m.startQueuedPromptIfReady()
	return next, tea.Batch(queued, rearm)
}
