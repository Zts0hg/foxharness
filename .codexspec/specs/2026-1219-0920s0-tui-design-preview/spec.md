# Feature specification for TUI development preview

[Confirmed requirements](requirements.md) · 2026-12-19

## Context and goals

A developer needs to judge edits on the same terminal surface that end users see, including states that are tedious to reproduce. Existing HTML snapshots intentionally fix fonts and colors and cannot show an evolving terminal interaction. A developer should be able to keep one preview open through an edit session.

## User scenarios and testing

1. **Inspect an edit.** Start from a source worktree. Select a tool failure. Save a visual change. Inspect the same failure with the new styling without switching to a different terminal, installing a binary or calling a model.
2. **Inspect a transition.** Find the approval dialog, jump to its second choice and step backward. Play the selection and cancellation sequence, then pause or restart it. Distinguish prepared starting data from events actually handled by the TUI.
3. **Check available space.** Close the controls, resize the terminal or split a tmux pane, and compare the result with ordinary Vulpine in that same geometry. Switch appearance without touching saved user settings.

## Requirements

### REQ-001 — Developer entry

Sources: NEED-001, DEC-001, CON-002

From the selected Vulpine source checkout, `go run ./cmd/tui-preview` starts an independent developer preview. One launch must be sufficient to observe subsequent source edits. Exit releases the terminal and stops preview-owned activity. Ordinary CLI use, installed binaries and HTML exports retain their existing behavior.

### REQ-002 — Production interaction path

Sources: NEED-002, CON-001

Show the production TUI in the actual terminal. Drive its input, rendering, focus and state transitions with controlled inputs and simulated external outcomes. Fixtures may supply initial conditions. An interaction step must reach its claimed state through the actual handler. Do not paint a substitute for the expected result.

### REQ-003 — Scene inventory

Sources: NEED-003, NEED-004

List the covered surfaces, named states and which sequences can be played. Include the startup and connection lifecycle, conversation and Markdown, streaming, successful and failed tool results, editor and completion, visible selection, sidebar and status, permissions and approval, plans, questions, reasoning effort and rewind. Include visually distinct wait, success, highlight, cancellation and error states where relevant. Treat different parameters sharing one presentation as one representative case.

### REQ-004 — Navigation and playback

Sources: NEED-002, NEED-004

Support direct selection of any listed checkpoint without prior manual navigation. Enable stepping in both directions, automatic playback, pause and restart for sequences. Preserve inspectable endpoints without advancing into a different scenario. Pausing holds the selected step. User interaction is with preview controls and scripted application events.

### REQ-005 — Actual dimensions and appearance

Sources: NEED-005, CON-001, CON-002

A keyboard shortcut opens a searchable temporary menu with current columns and rows, scene and step selection, built-in themes and status line examples. Choosing a result or dismissing the menu restores all available space to the TUI. Start from product defaults. React to resizing with the current dimensions even after a theme change or reload. Resizing and temporary preferences must not affect another instance.

### REQ-006 — Refresh

Sources: NEED-001, DEC-002

Automatically incorporate saved source changes from this checkout. Each preview-owned background build must use a private source snapshot with the checkout's module files and embedded resources. Match the result to the current inputs before adopting it or reporting its failure. Unrelated writes beside a linked source must allow refresh to finish. Keep the newest save authoritative during rapid editing, including changes during compilation. Restore the chosen scene, step and appearance at the current size and pause. Do not require reinstalling or performing the interaction again.

### REQ-007 — Recovery

Sources: DEC-002, NEED-002

Keep the last usable view on a failed build and identify that it is stale with an actionable diagnostic. Watch for corrections and recover automatically. A first build without a usable view must identify the problem. If a changed flow prevents restoration, show the actual state reached and explain the failing step or missing target. A subsequent valid selection or correction must permit inspection again.

### NFR-001 — Parity

Sources: NEED-002, NEED-005

For equivalent inputs, dimensions, theme, state, terminal and appearance settings, preserve the normal layout, wrapping, terminal color behavior, focus and interaction effects. Use actual available space without a persistent border or control row. Compare equivalent frames and transitions, accounting for variable time and animation.

### NFR-002 — Isolation

Sources: CON-001, NEED-002

No preview action may use personal Vulpine configuration, accounts, credentials, real sessions or business tools, initiate actual login or billable requests, change tmux layout, or take control of other terminals or instances. Isolate synthetic actions and temporary state. Normal development compilation of the chosen trusted checkout is distinct from simulated business actions.

### NFR-003 — Compatibility and scope

Sources: CON-002, DEC-001, OUT-001

Support the preview on macOS without requiring tmux. Retain normal Vulpine builds and usage on existing platforms and the existing development and render commands. The preview entry belongs exclusively to the developer tool.

## Success criteria

| ID | Acceptance check |
| --- | --- |
| SC-01 | One running preview shows the latest of multiple saves at the chosen checkpoint and appearance, paused. A syntax error preserves a usable previous view. Correction recovers. Disrupting a sequence exposes its actual stopping point. A temporary package or workspace file during compilation cannot change the outcome for the saved source. Check refresh while unrelated files change and measure warm latency. |
| SC-02 | Compare equivalent terminal output and transitions to normal TUI behavior for editor, connection menu, tool and approval examples. A real style edit changes the preview through the shared code. |
| SC-03 | Check every catalog entry, jump directly to each named step and compare it with sequential arrival. Exercise backward, restart, automatic play, pause and boundaries. |
| SC-04 | Inspect a macOS terminal and an isolated tmux pane through split, resize, zoom and restore, including the current 109/110-column sidebar transition. Verify a hidden menu leaves full space and temporary preferences do not persist. |
| SC-05 | Run independent previews beside ordinary activity, verify no real operations or personal state use, verify cleanup and check ordinary CLI and render behavior. |

## Out of scope

OUT-001 excludes the visual redesign itself, unrestricted live control of application flows, fake window sizes, exhaustive parameter products, replacement of real work sessions, and preview support outside macOS. Existing HTML snapshot generation remains independent.

## Open questions

None. No additional product assumptions.

## Requirements traceability

| Confirmed entry | Coverage |
| --- | --- |
| NEED-001 | REQ-001, REQ-006, SC-01 |
| NEED-002 | REQ-002, NFR-001, SC-02 |
| NEED-003 | REQ-003, SC-03 |
| NEED-004 | REQ-004, SC-03 |
| NEED-005 | REQ-005, SC-04 |
| CON-001 | NFR-002, SC-05 |
| CON-002 | NFR-003, SC-04 |
| DEC-001 | REQ-001, NFR-003, SC-05 |
| DEC-002 | REQ-006, REQ-007, SC-01 |
| OUT-001 | Out of scope |
