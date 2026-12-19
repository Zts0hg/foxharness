# Vulpine TUI preview

Open a macOS terminal at the root of a trusted Vulpine checkout with Go installed. Keep the editor in the same checkout. Start once.

```sh
go run ./cmd/tui-preview
```

The first screen is the product's unconfigured startup. Press **/** and type **approval highlight**, then press **Enter**. The second choice has focus. Try `questions review` for a multi-question form or `account authorized` for a signed-in model picker. Edit a style in `internal/tui` and save it. The preview keeps working during compilation. The replacement opens at the chosen step, paused, with the same temporary appearance and last reported terminal focus. Compilation and terminal startup take time. No installation is needed.

## Controls

| Key | Effect |
| --- | --- |
| `/`, `?` or `m` | Open the temporary menu and pause. Its header shows the real columns and rows, target and appearance. |
| Type in the menu | Filter by any combination of scene, step and label. Try `tools failure`, `editor selection`, `theme amber` or `status activity`. |
| ↑ / ↓ · Enter · Esc | Move, choose and close, or dismiss. Ctrl+U clears the query. |
| PgDn / PgUp in the menu | Page through diagnostic details. Return to search by typing, or close with Esc. |
| ← / → | Pause and step backward or forward within the current sequence. |
| Space · r | Play or pause at one step per second. Playback stops at the end. Use r to restart from the first step. |
| q · Ctrl+C | Quit outside the menu. Ctrl+C also works inside it. |

Use the terminal's own resize controls. tmux split, zoom and restore work without special configuration. The sidebar needs at least 110 columns. Choose `sidebar ready` to inspect both sides of the threshold. Choose `sidebar focus` to test the unavailable transition in a narrow pane. The menu takes no space when closed.

The default is the product's initial theme and status line. Search `theme` for the current built-ins or `status line` for default, compact, activity and all. These selections affect just this process.

## Replay inventory

Every row below supports direct jumps, stepping and playback. The menu shows **Play** and the step number. Each jump starts with synthetic data, then sends the same keys, mouse events and application messages used by the interactive UI up to that checkpoint.

| Scene | Step IDs in playback order | What to inspect |
| --- | --- | --- |
| startup | empty, draft, loading | No model and provider loading |
| login | menu, highlight, filter, empty, cancel | Provider search and dismissal |
| fullaccess | active, menu, cancel | Persistent Full Access warning in the footer and provider picker, using synthetic permissions only |
| key | menu, highlight, field, masked, cancel | Masked API input |
| custom | menu, provider, protocol, endpoint, model, optional, cancel | Protocol, plain URL and model fields, optional credential |
| signin | menu, accounts, new, waiting, link, failure, retry, choose, again, pending, cancel | Account choices, browser handoff, expiration, retry and cancellation |
| account | menu, accounts, waiting, authorized, highlight, cancel | Reuse a synthetic account and inspect the model catalog and plan usage notice |
| model | menu, highlight, loading, connected, keep | Current model, switch and default offer |
| logout | menu, waiting, removed | Simulated sign-out |
| conversation | prompt, stream, markdown | Partial output, code, Chinese and wrapping |
| queue | prompt, first, overflow | Running notice and queued follow-ups |
| tools | prompt, pending, success, expanded, retry, failure | Tool output and errors |
| editor | draft, selection, cursor | Mouse selection and multiline editing |
| paste | summary, clear | Multiline paste summary and reset |
| shell | mode, draft, clear | Local command editor without submitting the command |
| commands | menu, highlight, complete | Slash command completion |
| scenario | menu, highlight, arguments, draft, cancel | Installed entry picker and JSON arguments without invocation |
| files | menu, highlight, complete | File mentions |
| sidebar | ready, focus, next, exit | Pane visibility, keyboard focus and status |
| permissions | menu, highlight, warning, cancel | Mode choices and confirmation before enabling Full Access |
| approval | request, highlight, deny, feedback, cancel | Tool approval and feedback |
| plan | request, revise, feedback, cancel | Plan review |
| question | request, highlight, other, cancel | Answer choices and free text |
| questions | request, checked, next, review, cancel | Checkboxes, tabs and answer review |
| effort | menu, highlight, cancel | Reasoning effort |
| rewind | menu, highlight, preview, conversation, back | Checkpoint and restore choices |

## Saving and recovery

- Startup checks the source revision before and after a local build so an edit during launch is picked up too. The supervisor watches source and module inputs, including assets declared with `go:embed`. Linked source files are tracked when their regular file targets are inside the checkout. Directory links and changes to external targets are outside the watch scope. Unrelated test data, Git metadata and build products do not trigger a rebuild. Consecutive matching scans start a single background Go build.
- Each build after `go run` compiles in a fresh private copy of the repository's Go module. It includes local source and linked input contents, test files for package checks, module metadata and declared embedded assets. The copy uses the checkout's own `go.work` when present and enabled. Use this repository's standalone module layout. Sibling checkouts and parent Go workspaces are outside the snapshot. The copy takes temporary space and is removed after each build. Go can reuse its normal compiler cache.
- The initial `go run` uses your Go environment. For consistent results, start from the standard checkout without file overrides. Background builds use the copy’s `go.mod`, `go.sum` and saved sources. They clear inherited `-modfile` and `-overlay` flags for that build only. Other flags such as `-tags` still apply.
- Before displaying a new frame or a build error, the supervisor checks the saved inputs against the snapshot. Writes to unrelated files beside a linked input cannot invalidate a build. The supervisor owns that build and stops it if the terminal worker exits unexpectedly. Later saves invalidate an obsolete result.
- **STALE** indicates the previous executable is still running. Open the menu for more diagnostic text. Fix the source and save again. If the initial command fails before a worker exists, fix the Go error and rerun the command.
- **Replay** identifies the first unmet checkpoint. The underlying view comes from the actual state reached. Correct the handler, enlarge the terminal or choose another step. A missing scene or renamed ID needs a new selection or a source correction.
- Each instance owns its own temporary build directory and terminal. Quitting cancels the active build and removes the directory. The user controls the terminal layout.

## Scope and checks

The developer controller feeds controlled events to `tui.Model.Update` and displays `Model.View` with the terminal's own capabilities. Only preview controls receive your input. Business commands are discarded. A cancellation dispatches only the local completion from its matching form. Samples use a synthetic session, an in-memory file list and inert external results. They do not read personal Vulpine settings or logins, perform real tool work, contact model providers, copy selected text to the system clipboard or change saved preferences. As with any Go development command, use trusted source and a trusted compiler.

The shipped `vulpine`, local `vulpinedev` install and static HTML `vulpine render` continue to work independently. Run `go test ./internal/tui ./internal/tuipreview ./cmd/tui-preview` for catalog, parity, navigation and lifecycle tests.

## Terminal acceptance procedure

Use a disposable checkout outside other source trees. Never make the deliberate errors below in a working copy with personal edits. Keep an untouched copy of `internal/tui/approval_form.go` outside the checkout.

1. Start the preview without tmux. Open the menu at 120×34 and resize to 92×28. Verify that the dimensions in the header change and that closing the menu leaves no reserved rows. Choose `approval highlight`. Change the label for the second choice, save, and verify that the updated text is still selected. Quit and check that the shell returns to its original screen.
2. Start a private tmux session with two previews in separate panes. Leave `editor cursor` with default settings on the right. Choose `login highlight` on the left. Zoom and restore the left pane. The same provider should stay selected. Choose `sidebar ready`, then resize the left pane to 109 and 110 columns. Check that MEMORY is hidden and then visible.
3. On the left, choose `theme amber`, `status compact` and `approval highlight`. Make three successive changes to the second choice label, including a save during compilation. Check the last label, wait longer than one playback tick and inspect the menu. Expect the same step and appearance on the left and the unchanged editor selection and appearance on the right.
4. Introduce a Go syntax error in the disposable file. Verify a STALE diagnostic and that the old frame still responds to stepping. Return to the highlighted step. Restore valid syntax with a new label. The stale notice should clear automatically.
5. Temporarily change the Down handler in the approval form to advance two choices. The preview should report the unmet checkpoint and show the third choice. Restore the original file and verify recovery. Quit one instance, test the other's menu, then quit it during a build. Verify that neither instance left a preview directory or created Vulpine application state.
6. In a disposable checkout, link a Go source to a regular local file in the project root. Create and remove an unrelated scratch file there throughout a label edit, a compiler error and a correction. Check that all three results appear while the writer is active. Record the warm save-to-display time. Run `go test ./internal/tuipreview -run 'TestSnapshot|TestTransientInputs|TestBuildDirectoryActivity'` to exercise temporary sources, workspace files and cleanup.
