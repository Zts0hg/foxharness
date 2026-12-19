# Design for the Vulpine TUI development preview

## Context

[Requirements](requirements.md) and [specification](spec.md) require one real terminal, a repeatable set of representative interactions, and automatic updates. The current HTML renderer calls `Model.View` once, forces true color and remaps ANSI colors. Its deliberate export behavior remains unchanged. The developer preview needs the production terminal path in [internal/tui](../../../internal/tui/model.go).

## Architecture and components

### A. Developer command and process ownership

Covers: REQ-001, REQ-006, NFR-002, NFR-003

`cmd/tui-preview` delegates startup to `internal/tuipreview`. Run from the repository root with a Go toolchain. Check platform, terminal and checkout before watching. Keep ordinary entry points independent. The developer process owns a fresh private temporary directory and runs one interactive child attached directly to the original terminal. The supervisor builds the first snapshot before launch. The executable produced by go run is a fallback with an unknown revision if that first build fails. Replacements use only successful builds from this instance. The owner waits for terminal release before starting the next child. No other terminal is discovered, targeted or signalled. The child and owner exchange a small resumption record using private process resources. Discard generated artifacts at exit.

### B. Scene data and replay in the TUI package

Covers: REQ-002, REQ-003, REQ-004, REQ-005, REQ-007, NFR-001, NFR-002

Keep the replay interface narrow. The existing snapshot runner, form types, model and private input/event messages in `internal/tui` allow fixture construction there without exposing mutable model internals. Each scene provides a unique ID, searchable labels, a starting condition and ordered checkpoints with stable step IDs. The catalog and the menu draw from the same definitions. Distinguish an initial example from replayed transitions. Use inert application data and deterministic external events. Set the clock, animation phase and input data where required. No production UI references a developer command.

A requested frame starts from the same initial condition at the current physical dimensions. Feed events through `Model.Update` in order and use `Model.View`. For asynchronous work, supply synthetic completion messages at the same boundary as a real reply. Never run arbitrary commands returned by the model. Purely local form responses may be delivered under explicit control. Check semantic predicates at every checkpoint, including intermediate input, active dialog, selection, result or dismissal. If a predicate fails, keep the last actual result and identify the failing target. Do not substitute an expected frame.

| Coverage family | Representative examples |
| --- | --- |
| Startup and account lifecycle | No model, provider and model choices, search, no result, waiting, cancellation, sign-out, errors |
| Conversation and output | Markdown including Chinese and wrapping, streaming, tool start, success, expansion and failure |
| Editing and navigation | Multiline input, completion, selected text, sidebar visibility and focus, bottom status |
| Decisions and overlays | Permission, command approval, planning, question, effort and rewind with meaningful selection and exit transitions |

### C. Terminal controls

Covers: REQ-004, REQ-005, REQ-007, NFR-001

A Bubble Tea program uses the same terminal capabilities as ordinary Vulpine. Input to the controller navigates fixtures. Synthetic input goes to the production model. The controller displays the unmodified TUI view when inspecting a valid frame. A shortcut opens a temporary searchable list with dimensions, selected scene, steps, theme and status line examples. Selection or dismissal removes the menu. Playback ticks carry an identity so late ticks cannot advance a paused or changed sequence. Keep focus and real window events distinct from simulated business events. Forward resize changes and redraw the current checkpoint. Errors are visible without permanently reserving space in healthy frames. Bound and sanitize diagnostic text.

### D. Source observation and background builds

Covers: REQ-006, REQ-007, NFR-002

Observe the current source tree and build inputs, including added, renamed and removed relevant files. Exclude VCS metadata, generated products, editor scratch files and unrelated worktrees. Use a quiet interval, at most one build at a time, stable source identity checks across builds and before adoption, and a pending latest generation. Use the Go build cache. Build the developer command to an instance-private destination with controlled diagnostic output, timeout and cancellation of the build tree. A failed build cannot evict a usable process. A corrected save clears stale diagnostics when ready.

For every owned build, capture the selected sources, module metadata and declared embed trees into a fresh private directory. Account for package declarations in test files during compilation. Compute the captured identity from the same bytes and entries supplied to the compiler. Preserve local file links through private copies of their targets, invalid inputs and module boundaries relevant to package loading. Do not follow a link back to the changing checkout. Keep compiler scratch space and output outside the copied tree. Dispose of the copy after the compiler stops on every exit path.

Compare the captured inputs with the working checkout before publishing either a binary or a diagnostic. Retry obsolete work. Preserve the ordinary revision check across child replacement and the separate retry on a test-only correction. The compilation boundary is this repository's single module and its normal Go dependencies. The snapshot is independent of application configuration.

## Interface contracts and data flow

Covers: REQ-001, REQ-004, REQ-006, REQ-007, NFR-002

1. Start `go run ./cmd/tui-preview`. A cold source compilation error is reported by Go before any preview exists. Running previews handle failures in place.
2. Select a scene and step. Internally retain their stable IDs and appearance choices. Reconstruct up to that checkpoint without user input. Stop at the last step during playback.
3. On a successful current build, capture current choices, release the old terminal program, then open the replacement paused. Check for edits across the handoff. Transmit only selection, appearance and build bookkeeping, never application sessions, operations or credentials.
4. On a missing ID or failed assertion, expose the problem, retain actual output where available and keep controls usable. A corrected revision can retry the requested choice. A fresh selection supersedes it.
5. Quit cancels watchers and any compilation, restores terminal state and cleans up the current instance only.

## Key design decisions

### D1. Separate developer entry

Covers: REQ-001, NFR-003

The shipped binary and the installed development binary share a main package. A separate command avoids a new user flag or a parallel build-tag mode. It adds one composition root. Keep orchestration in its internal package and document/test allowed dependency direction. Keep unsupported hosts buildable.

### D2. Replay through real application messages

Covers: REQ-002, REQ-003, REQ-004, NFR-001

Directly setting each visual end state would hide regressions in keyboard and mouse behavior. Replay bounded event prefixes from deterministic seeds instead. Stepping backward costs recomputation but avoids copying models containing closures and channels. Fixtures supply input, never a hand-drawn TUI. A blocked path is observable.

### D3. Physical terminal fidelity

Covers: REQ-005, NFR-001, NFR-003

Use the native terminal driver with production color detection, focus and mouse settings. Fixed HTML palettes and virtual dimensions distort comparison. Use a transient menu to keep the entire pane available. The actual host controls glyphs and terminal capabilities. tmux is an acceptance environment only.

### D4. Rebuild in the background and replace one process

Covers: REQ-006, REQ-007

Replacing the executable allows arbitrary Go edits while preserving the existing display on build errors. A changed binary must use the latest saved inputs. Reconstructing a paused checkpoint is more reliable than migrating live Go state between builds. Compilation and replay introduce latency. Measure warm updates and verify coalescing with successive saves.

DEC-002 was extended after observing that files can appear and disappear during the same compilation. Endpoint comparisons alone cannot identify what Go read. Checking directory timestamps also invalidates valid work under continuous unrelated output. Build in a private source snapshot and compare only the selected inputs. This adds temporary disk use and copy time per build. Keep idle scans read-only.

### D5. Trust boundary

Covers: NFR-002, REQ-002

As with `go run`, the checkout and compiler must be trusted. The tool does not sandbox malicious code. Use synthetic work and session metadata, empty application home/configuration inputs and inert callbacks. Do not delegate preview keystrokes to application execution. Avoid launching providers, performing authentication, writing preferences or invoking clipboard tools through replay. Only the preview's own build and terminal processes may run. Use separate, bounded cleanup on cancellation.

## Risks and trade-offs

Covers: REQ-006, REQ-007, NFR-001, NFR-002

A source scan can miss a save during replacement if the new child silently adopts a new baseline. Compare the observed revision with the built revision. Global theme state requires serial presentation per process. Case-specific replay should fail visibly when a UI transition changes. Test both native terminal operation and isolated tmux resize without trying to match fonts across different environments.

## Requirements coverage

| Specification | Coverage |
| --- | --- |
| REQ-001 | A, C, D1 |
| REQ-002 | B, D2 |
| REQ-003 | B, D2 |
| REQ-004 | B, C, D2 |
| REQ-005 | B, C, D3 |
| REQ-006 | A, D, D4 |
| REQ-007 | B, C, D, D4 |
| NFR-001 | B, C, D3 |
| NFR-002 | A, B, D, D5 |
| NFR-003 | A, D1, D3 |
