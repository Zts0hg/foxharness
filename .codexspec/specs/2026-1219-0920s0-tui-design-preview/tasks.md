# Tasks for the Vulpine TUI development preview

Use the [requirements](requirements.md), [specification](spec.md), [design](design.md) and [plan](plan.md). Write focused tests and observe the expected failure before implementing each unit. Verify all outcomes with named tests or explicit terminal procedures. Run affected package tests after each unit and the full P4 gates at completion.

## P1 — Real interactions

- [x] T001 Drive real TUI checkpoints from deterministic seeds
  - Covers: REQ-002, REQ-003, REQ-004, REQ-005, REQ-007, NFR-001, NFR-002; Plan: P1.
  - Paths: `internal/tui`.
  - Depends on: none. Verify SC-02, SC-03, SC-05.
  - **Test Scenarios**
    - S1.1 — Catalog — unique, searchable scene and step identities, direct and sequential playback across all inventory families.
    - S1.2 — Connections — no model, real picker input, selection, empty result, cancel and simulated outcomes without user state.
    - S1.3 — Transcript — Markdown and CJK wrapping, live output, pending, successful, expanded and failed tools.
    - S1.4 — Editing — real completion, cursor, mouse selection, sidebar and status behavior.
    - S1.5 — Forms — permissions, approval, plan, question, effort and rewind interaction checkpoints.
    - S1.6 — Divergence — unknown or changed states show the actual stopping point, including constrained geometry.

## P2 — Controls

- [x] T002 Control a full-size terminal frame without persistent chrome
  - Covers: REQ-004, REQ-005, REQ-007, NFR-001; Plan: P2.
  - Paths: `internal/tuipreview`.
  - Depends on: T001. Verify SC-02, SC-03, SC-04.
  - **Test Scenarios**
    - S2.1 — Menu — search, no matches, choose and dismiss with full frame restored.
    - S2.2 — Playback — direct jump, forward, backward, automatic play, pause, stale ticks, end and restart.
    - S2.3 — Appearance — default and temporary themes and status examples, focus and resize in and outside menus.
    - S2.4 — Feedback — display replay or build failure, hold previous output and allow recovery and exit.

## P3 — Automatic updates

- [x] T003 Observe source changes and build the latest generation
  - Covers: REQ-006, REQ-007, NFR-002; Plan: P3.
  - Paths: `internal/tuipreview`.
  - Depends on: T002. Verify SC-01, SC-05.
  - **Test Scenarios**
    - S3.1 — Inputs — detect edits, additions, renames, removals and exclude unrelated outputs.
    - S3.2 — Generations — combine rapid saves and reject outdated builds and edits during handoff.
    - S3.3 — Failure — bounded diagnostic and recovery on correction.
    - S3.4 — Cancellation — stop a running build and clean up its process tree on exit.

- [x] T004 Run the independent developer command and replace its child safely
  - Covers: REQ-001, REQ-006, REQ-007, NFR-002, NFR-003; Plan: P3.
  - Paths: `cmd/tui-preview`, `internal/tuipreview`, `internal/architecturetest`, `docs/package-dependencies.md`.
  - Depends on: T003. Verify SC-01, SC-05.
  - **Test Scenarios**
    - S4.1 — Entry — launch from source, reject unavailable prerequisites, leave other commands untouched.
    - S4.2 — Handoff — pass only selection and build data to a paused replacement with stable step IDs.
    - S4.3 — Ownership — private resources per instance, shutdown, child failure and cleanup.
    - S4.4 — Dependencies — enforce new preview package direction and preserve ordinary build paths.

## P4 — End-to-end verification

- [x] T005 Document and exercise the complete preview
  - Covers: REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-006, REQ-007, NFR-001, NFR-002, NFR-003; Plan: P4.
  - Paths: `README.md`, `README.zh-CN.md`, `docs`, `cmd/tui-preview`, `internal/tuipreview`, `internal/tui`.
  - Depends on: T004. Verify SC-01 through SC-05.
  - **Test Scenarios**
    - S5.1 — Terminal parity — compare ordinary and preview startup, editor, picker, tool and approval examples, record the catalog and shortcuts.
    - S5.2 — Geometry — macOS terminal and isolated tmux split, zoom, restore and 109/110 columns.
    - S5.3 — Live saves — use a disposable copy to check rapid saves, deliberate breakage, corrected build and unreachable step while another instance remains independent.
    - S5.4 — Regression — verify cleanup, unaffected CLI and HTML, non-macOS compilation and P4 quality gates.

## P3 and P4 — Source snapshot revision

- [x] T006 Compile a private snapshot and verify the result against the saved checkout
  - Covers: REQ-001, REQ-006, REQ-007, NFR-002; Plan: P3, P4.
  - Paths: `internal/tuipreview`, `docs/tui-preview.md`.
  - Depends on: T003, T004, T005. Verify SC-01 and SC-05. Repeat the P4 checks.
  - **Test Scenarios**
    - S6.1 — Capture — preserve module inputs, local links, Go files, test package declarations, embedded assets and relevant invalid entries. Exclude unrelated state.
    - S6.2 — Consistency — introduce a workspace descriptor or the first file of a package only while the compiler runs. Validate startup and refresh outcomes, including diagnostic recovery.
    - S6.3 — Progress — permit linked input refresh and correction during unrelated writes. Reject obsolete results across capture, compilation and adoption.
    - S6.4 — Lifecycle — remove private copies after success, failure, interruption and worker loss. Recheck real terminal refresh latency, unaffected instances and the P4 baseline.

## Coverage

| Task / plan phase | Requirements and scenarios |
| --- | --- |
| T001 / P1 | REQ-002, REQ-003, REQ-004, REQ-005, REQ-007, NFR-001, NFR-002 • S1.1–S1.6 |
| T002 / P2 | REQ-004, REQ-005, REQ-007, NFR-001 • S2.1–S2.4 |
| T003 / P3 | REQ-006, REQ-007, NFR-002 • S3.1–S3.4 |
| T004 / P3 | REQ-001, REQ-006, REQ-007, NFR-002, NFR-003 • S4.1–S4.4 |
| T005 / P4 | REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-006, REQ-007, NFR-001, NFR-002, NFR-003 • S5.1–S5.4 |
| T006 / P3, P4 | REQ-001, REQ-006, REQ-007, NFR-002 • S6.1–S6.4 |

All tasks map to plan phases. No unmapped tasks or unresolved dependencies.
