# Implementation plan — Interactive model setup

## Context

[Requirements](requirements.md), [spec](spec.md) and [design](design.md) define model-independent terminal entry, reusable credentials and immediate selection. All twelve specification items have design coverage.

## Goals and non-goals

Complete onboarding and ongoing selection in the same session. Preserve non-interactive resolution and the external wizard. Exclude new vendors and general network discovery.

## Tech stack and constraints

Use Go 1.25, existing Bubble Tea controls, profile settings and OS file protection. Keep composition in the command package and presentation in the TUI. Preserve the dependency checks and public Go API. Use injected fixtures, block comments and the [constitution's test-first cycle](../../memory/constitution.md). Do not edit vendor files.

## Plan-Level Decisions

1. Start with storage and resolution. The shared resolver also serves unattended callers, so regression tests must demonstrate ordinary behavior before enabling discovery. Starting with the view would leave its security boundary untested.
2. Verify connection replacement through application and provider observations before wiring the terminal. This takes additional fixtures but detects stale model caches invisible to rendering tests.
3. Use temporary homes, synthetic credentials, fake browser callbacks and local transports. Avoid live credentials and charges. Recheck the combined paths with race detection and the full suite.

## Implementation Phases

### P1 — Resolve credentials and startup selections

Covers: REQ-002, REQ-003, REQ-010, NFR-001; Design: C1, C2, ADR-1, ADR-3.

- P1.1 Covers: REQ-010, NFR-001; Design: C2, ADR-3. Verify private storage boundaries, opaque profile references and legacy resolution before implementing persistence and the content guard. Exercise stale writes, permissions, aliases, overrides and cleanup.
- P1.2 Covers: REQ-002, REQ-003, REQ-010; Design: C1, ADR-1. Add fixture tables for damaged, empty, explicit, default, alternate and preset inputs. Implement the interactive resolver and preserve configured resolution. Verify discovery never sends traffic or saves a default.

Exit when focused settings, private file, resolver and command tests distinguish all SC-002 tiers and preserve SC-005.

### P2 — Activate and manage connections

Covers: REQ-005, REQ-006, REQ-007, REQ-008, REQ-009, REQ-010, NFR-002; Design: C2, C4, C5, C6, ADR-2, ADR-3.

- P2.1 Covers: REQ-006, REQ-007, NFR-002; Design: C4, ADR-2. Establish empty-provider session support and serialized publication in the application and runtime composition. Prove the same session survives failed activation, identical model names, protocol changes and logout.
- P2.2 Covers: REQ-005, REQ-006, REQ-007, REQ-008, REQ-009; Design: C2, C5, ADR-3. Test the command callbacks with fake accounts and isolated storage before implementing preset, custom, catalog, switch, explicit default and selective logout flows. Cover partial success without implicit activation.
- P2.3 Covers: REQ-008, REQ-009, REQ-010, NFR-002; Design: C4, C5, C6, ADR-2. Exercise future work and persistence paths. Remove stale startup selection dependencies and verify no shared default mutation from ordinary switching. Simulate two consumers of a local login. Remove it before the next request, including the next Feishu and AgentOps task. Verify that no other account is substituted, that already prepared work retains its provider, and that independent logins still work. Check both local rejection and a temporary inability to verify status.

Exit when SC-003, SC-004 and SC-005 hold at the application boundary with distinct fake providers.

### P3 — Wire and validate the terminal

Covers: REQ-001, REQ-004, REQ-005, REQ-006, REQ-007, REQ-009, REQ-010, NFR-001, NFR-002; Design: C1, C3, C4, C5, ADR-1, ADR-2.

- P3.1 Covers: REQ-001, REQ-010, NFR-002; Design: C1, C4, ADR-1. Verify mode dispatch, session flags, startup diagnostics and unchanged unattended errors, then connect the terminal-only selection path.
- P3.2 Covers: REQ-001, REQ-004, NFR-001; Design: C3, C4. Exercise local actions, prompt recall, queue admission and model-dependent commands. Implement guidance and editor isolation.
- P3.3 Covers: REQ-005, REQ-006, REQ-007, REQ-009, NFR-001; Design: C3, C5. Drive the dialogs through keyboard and result messages. Verify cancellation, retry, redaction, search, activation and logout in a continuous session.

## Verification strategy and risks

For each unit, write a focused failing test, verify the intended failure, implement the minimum correction, format touched Go files, rerun and refactor on green. Check SC-001 through SC-006 together. Inspect credential storage and cross-profile switching separately for leakage and stale credentials. Run `go test -race` on affected packages and `go test ./...` including architecture checks. Review terminal guidance and update affected usage examples. A failed remote check can follow valid local selection. Test this with an injected rejection and assert no provider change. No unresolved product decisions.

## Requirements Coverage

| Requirement | Plan | Design |
|---|---|---|
| REQ-001 | P3 | C1, C3, C4 |
| REQ-002 | P1 | C1, ADR-1 |
| REQ-003 | P1 | C1, ADR-1 |
| REQ-004 | P3 | C3, C4 |
| REQ-005 | P2, P3 | C2, C3, C5 |
| REQ-006 | P2, P3 | C3, C4, C5 |
| REQ-007 | P2, P3 | C3, C4, C5, ADR-2 |
| REQ-008 | P2 | C2, C5, ADR-3 |
| REQ-009 | P2, P3 | C2, C3, C5, C6 |
| REQ-010 | P1, P2, P3 | C1, C2, C6 |
| NFR-001 | P1, P3 | C2, C3, ADR-3 |
| NFR-002 | P2, P3 | C1, C4, C6, ADR-2 |
