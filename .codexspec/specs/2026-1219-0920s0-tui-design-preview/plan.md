# Implementation plan for the Vulpine TUI development preview

## Context and goals

Implement [design A–D](design.md) for the five [acceptance checks](spec.md). Deliver a macOS developer command that follows source edits and uses the production TUI to inspect scripted states. Preserve the scope in [OUT-001](requirements.md). No product redesign, general-purpose live session, synthetic terminal size or additional release mode.

## Constraints and tools

Use the repository's Go module, Bubble Tea, existing presentation types, terminal tests, and process control helpers where applicable. Keep orchestration out of command entry points. Update dependency documentation and architecture checks together. Use separate temporary homes, clear inherited application inputs, and keep generated binaries outside tracked files. Follow constitution TDD on every code unit, including an expected failing test, minimal passing behavior, regression coverage and formatting.

## Plan-level decisions

- Establish replay first. The catalog is independently testable through the existing TUI model, so a build watcher need not be running to investigate a missed transition. Check dynamic state and events, avoiding brittle full-screen pixel equality.
- Test terminal controls and refresh ordering independently before connecting them. Use scripted build outcomes to test races and real recompilation in a disposable source copy to catch integration mistakes.
- Keep live terminal checks outside default headless Go tests. Use macOS pseudo-terminals and a private tmux server in the feature workspace. Neither ordinary operation nor CI should depend on an installed tmux.

## Implementation phases

### P1. Validate and populate replay checkpoints

Covers: REQ-002, REQ-003, REQ-004, REQ-005, REQ-007, NFR-001, NFR-002; Design: B, D2, D5

Test a minimal deterministic catalog and real command selection, then extend the same cases to the coverage families in design B. Exercise every checkpoint from its seed and through sequential arrival, including narrow dimensions, multiline and wide content, real event handling and a forced unmet condition. Confirm no real runner activity or setting writes. Run focused TUI tests.

### P2. Expose the terminal controls

Covers: REQ-004, REQ-005, REQ-007, NFR-001; Design: C, D3

After P1, test search, one-step and automatic playback, boundaries, temporary appearance, current dimensions, focus, dismissal, quit and stale events. Use the production frame unchanged outside temporary controls and explicit errors. Verify rendered parity and deterministic controller tests.

### P3. Integrate source updates and command lifecycle

Covers: REQ-001, REQ-006, REQ-007, NFR-002, NFR-003; Design: A, D, D1, D4, D5

After P2, test source detection, serialization and obsolete results, diagnostic recovery, process cancellation, private ownership and restoration. Implement the independent entry, document and enforce import boundaries and preserve unsupported-platform builds. Verify replacement during an in-progress edit and two simultaneous instances. Use closed-loop temporary test fixtures for external events.

For the DEC-002 extension, resume after the initial P4 run. Reproduce the temporary workspace file, newly imported package and linked input under unrelated writes. Replace directory timestamps with private per-build input capture in internal/tuipreview. Verify that both successful and failed builds use the captured inputs at startup and reload. Test changes during capture and compilation, source links, module markers, embed contents, exclusion of unrelated data, failure, recovery and temporary directory cleanup.

### P4. Verify developer use and existing behavior

Covers: REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-006, REQ-007, NFR-001, NFR-002, NFR-003; Design: A, B, C, D, D1–D5

Document one launch, controls, isolation, current inventory and failure behavior. Execute SC-01 through SC-05 in a disposable copy. Check real resize with and without tmux, wide and narrow panes, normal Vulpine comparison, build failure and correction, cleanup and independent activity. Run `gofmt` on changed Go files, `go test ./...`, `go vet ./...`, `go test -race ./...`, package test coverage, formatting and diff checks. Check a non-macOS build. Record exact results, limitations and review evidence. Repeat P4 after the snapshot change, including warm refresh measurements, live concurrent writes and the temporary input cases. Preserve the earlier evidence for independent re-review.

## Risks and trade-offs

A process in another terminal can have different fonts and colors. Compare like environments. File events during a build may obsolete its result. Include a save during compilation and during handoff. Automated replay can hide state errors if tests accept any output. Use state-specific assertions and deliberate negative checks. Test storage and working directories must not expose real credentials or register as input changes.

## Requirements coverage

| Requirement | Plan / Design |
| --- | --- |
| REQ-001 | P3, P4 / A, C, D1 |
| REQ-002 | P1, P4 / B, D2 |
| REQ-003 | P1, P4 / B, D2 |
| REQ-004 | P1, P2 / B, C, D2 |
| REQ-005 | P1, P2, P4 / B, C, D3 |
| REQ-006 | P3, P4 / A, D, D4 |
| REQ-007 | P1, P2, P3, P4 / B, C, D, D4 |
| NFR-001 | P1, P2, P4 / B, C, D3 |
| NFR-002 | P1, P3, P4 / A, B, D, D5 |
| NFR-003 | P3, P4 / A, D1, D3 |
