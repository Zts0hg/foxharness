# Tasks — Interactive model setup

Use [plan](plan.md), [design](design.md), [spec](spec.md) and [confirmed requirements](requirements.md). Paths are relative to the feature worktree. Add focused tests beside affected code. Each testable task starts with failing Go tests for its listed cases. Verify the failure, implement, run `gofmt -w` on touched Go files and rerun focused tests before marking complete. Use isolated fixtures. Trace each case to a named test or subtest.

## P1 — Storage and resolution

- [x] T001 Protect and resolve API key references
  - Covers: REQ-010, NFR-001; Plan: P1.1.
  - Paths: `internal/settings/settings.go`, `internal/llmconfig/config.go`, `internal/llmresolve/resolve.go`, `internal/privatefile`.
  - Depends on: none. Verify SC-006, SC-005.
  - **Test Scenarios**
    - S1.1 — Round-trip an owner-only reference with no inline key and preserve unrelated settings.
    - S1.2 — Reject unsafe permissions, aliases and a mismatched endpoint without leaking the key.
    - S1.3 — Mask complete credential files and preserve legacy and explicit key precedence.
    - S1.4 — Delete one key and reject stale or damaged storage safely.

- [x] T002 Distinguish interactive discovery from explicit resolution
  - Covers: REQ-002, REQ-003, REQ-010; Plan: P1.2.
  - Paths: `internal/settings/settings.go`, `cmd/vulpine/main.go`, `internal/llmresolve/resolve.go`.
  - Depends on: T001. Verify SC-002, SC-005.
  - **Test Scenarios**
    - S2.1 — Honor CLI and environment precedence and fail on invalid explicit inputs.
    - S2.2 — Distinguish absent, incomplete and malformed or unreadable settings.
    - S2.3 — Prefer valid default then usable alternate then preset variable with no implicit local endpoint.
    - S2.4 — Do not discover in ordinary resolution or send a probe or write a default.

## P2 — Connection lifecycle

- [x] T003 Keep one session across connection transitions
  - Covers: REQ-006, REQ-007, NFR-002; Plan: P2.1.
  - Paths: `internal/app/interactive_runtime_application.go`, `cmd/vulpine/tui_runtime.go`.
  - Depends on: none. Verify SC-001, SC-004.
  - **Test Scenarios**
    - S3.1 — Open without a provider and reject model work while preserving local session state.
    - S3.2 — Switch providers sharing a model ID and verify effective protocol, effort and provider.
    - S3.3 — Failed or busy activation preserves the prior connection and session.
    - S3.4 — Deactivation blocks later work without discarding history.

- [x] T004 Support login, selection, global defaults and credential removal
  - Covers: REQ-005, REQ-006, REQ-007, REQ-008, REQ-009; Plan: P2.2.
  - Paths: `cmd/vulpine/chatgpt.go`, `cmd/vulpine/tui_runtime.go`, `internal/tui`, `internal/configcmd/catalog.go`.
  - Depends on: T001, T002, T003. Verify SC-003, SC-004, SC-006.
  - **Test Scenarios**
    - S4.1 — Save a preset key, activate it and leave the global default intact.
    - S4.2 — Support custom authenticated and explicitly keyless endpoints and reject invalid input.
    - S4.3 — Reuse a ChatGPT account or authorize, retry catalog failure and select an unambiguous model.
    - S4.4 — Additional login preserves the current selection and only explicit promotion alters the shared default.
    - S4.5 — Logout invalidates an active login only and preserves unrelated and external sources.
    - S4.6 — Handle cancellation and save failure without losing prior working state or exposing credentials.

- [x] T005 Propagate the selected route to future work
  - Covers: REQ-008, REQ-009, REQ-010, NFR-002; Plan: P2.3.
  - Paths: `cmd/vulpine/tui_runtime.go`, `cmd/vulpine/scenarios.go`, `cmd/vulpine/autodev_runtime.go`, `cmd/vulpine/main.go`, `internal/llmresolve`, `internal/provider`, `internal/tui`, `cmd/feishu`, `cmd/agentops`.
  - Depends on: T003, T004. Verify SC-004, SC-005.
  - **Test Scenarios**
    - S5.1 — A future run and dependent operations observe the new provider while prior work keeps its original configuration.
    - S5.2 — An ordinary model change leaves the shared profile intact and remote rejection never selects another account.
    - S5.3 — Removal of the active login by a second terminal prevents later use without disrupting a previously admitted run.
    - S5.4 — Feishu checks the original login before subsequent work, rejects removal and preserves unrelated and already prepared work.
    - S5.5 — AgentOps applies the same checks without loading a replacement provider.

## P3 — Terminal integration

- [x] T006 Dispatch interactive startup independently of unattended commands
  - Covers: REQ-001, REQ-010, NFR-002; Plan: P3.1.
  - Paths: `cmd/vulpine/main.go`, `cmd/vulpine/tui_runtime.go`.
  - Depends on: T002, T003, T004, T005. Verify SC-001, SC-005.
  - **Test Scenarios**
    - S6.1 — Empty interactive launch and resumed session preserve selection flags and initial text.
    - S6.2 — Missing configuration in exec, print and command-line Autodev fails before prompting.
    - S6.3 — Configured and model-independent launch paths still work and unrelated launch errors propagate.

- [x] T007 Keep the editor useful and block premature submissions
  - Covers: REQ-001, REQ-004, NFR-001; Plan: P3.2.
  - Paths: `internal/tui/model.go`, `internal/tui/chatgpt.go`.
  - Depends on: T003, T006. Verify SC-001, SC-006.
  - **Test Scenarios**
    - S7.1 — Show recovery and local commands with an editable prefilled prompt and restored history.
    - S7.2 — Recall rejected input without enqueueing, side effects or replay after login.
    - S7.3 — Block model-dependent commands while local commands and exit remain available.

- [x] T008 Complete login and switching through keyboard actions
  - Covers: REQ-005, REQ-006, REQ-007, REQ-009, NFR-001; Plan: P3.3.
  - Paths: `internal/tui/model.go`, `internal/tui/chatgpt.go`, `cmd/vulpine`.
  - Depends on: T004, T007. Verify SC-003, SC-004, SC-006.
  - **Test Scenarios**
    - S8.1 — Navigate presets and custom fields and mask input including pasted keys.
    - S8.2 — Use ChatGPT, handle cancel, failure or stale completion, then retry without restarting.
    - S8.3 — Search and select across providers or type a model ID and display active billing source.
    - S8.4 — Confirm a global default with cost disclosure and remove a selected login.
    - S8.5 — Complete setup and deliberately send a fresh message in the same terminal session.

- [x] T009 Check shipped guidance and integrated regression results
  - Covers: REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-006, REQ-007, REQ-008, REQ-009, REQ-010, NFR-001, NFR-002; Plan: P3 verification.
  - Paths: `README.md`, `README.zh-CN.md`, `README.zh-TW.md`, `README.ja.md`, `docs/package-dependencies.md`, `internal/architecturetest`.
  - Depends on: T001 through T008. Verify SC-001 through SC-006.
  - Update outdated onboarding instructions, check dependency contracts, review credential handling and run focused race tests, `go test ./...` and `git diff --check`. Record actual results and limitations.

## Coverage and checkpoints

| Requirement | Plan | Primary tasks |
|---|---|---|
| REQ-001 | P3 | T006, T007 |
| REQ-002 | P1 | T002 |
| REQ-003 | P1 | T002 |
| REQ-004 | P3 | T007 |
| REQ-005 | P2, P3 | T004, T008 |
| REQ-006 | P2, P3 | T003, T004, T008 |
| REQ-007 | P2, P3 | T003, T004, T008 |
| REQ-008 | P2 | T004, T005 |
| REQ-009 | P2, P3 | T004, T005, T008 |
| REQ-010 | P1, P2, P3 | T001, T002, T005, T006 |
| NFR-001 | P1, P3 | T001, T007, T008 |
| NFR-002 | P2, P3 | T003, T006, T005 |

| Plan unit | Task | Test scenarios | Acceptance |
|---|---|---|---|
| P1.1 | T001 | S1.1, S1.2, S1.3, S1.4 | SC-006, SC-005 |
| P1.2 | T002 | S2.1, S2.2, S2.3, S2.4 | SC-002, SC-005 |
| P2.1 | T003 | S3.1, S3.2, S3.3, S3.4 | SC-001, SC-004 |
| P2.2 | T004 | S4.1, S4.2, S4.3, S4.4, S4.5, S4.6 | SC-003, SC-004, SC-006 |
| P2.3 | T005 | S5.1, S5.2, S5.3, S5.4, S5.5 | SC-004, SC-005 |
| P3.1 | T006 | S6.1, S6.2, S6.3 | SC-001, SC-005 |
| P3.2 | T007 | S7.1, S7.2, S7.3 | SC-001, SC-006 |
| P3.3 | T008 | S8.1, S8.2, S8.3, S8.4, S8.5 | SC-003, SC-004, SC-006 |
| P3 verification | T009 | Deterministic review | SC-001 through SC-006 |

Check P1 after T002, P2 after T005 and P3 after T009. Every task has upstream coverage. No unresolved dependency.
