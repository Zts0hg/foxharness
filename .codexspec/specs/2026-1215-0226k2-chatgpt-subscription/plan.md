# Implementation plan for ChatGPT plan usage

Based on [confirmed scope](requirements.md), [acceptance criteria](spec.md) and [component design](design.md).

## Context and goals

Deliver the plan-backed choice to every existing consumer in the Go 1.25 module. Avoid migration of existing settings, command defaults or the agent runtime. Exclude private endpoints, borrowed credentials, hosted services and guarantees about external availability.

## Plan-level decisions

- Use the project TDD cycle for each phase. Characterize the existing behavior before changing a shared resolver, factory or command. Prove the new condition fails for the intended reason, implement the smallest change, then rerun focused tests before refactoring. Keep package comments and dependency checks aligned. Covers: REQ-003, NFR-002. Design: Profile resolution.
- Exercise the subscription flow with generated signing keys, temporary user homes and deterministic HTTP transports. Live usage could spend credits and depends on external entitlement. Keep it out of the mandatory suite. Covers: REQ-001, REQ-005, NFR-001. Design: Connection and accounts, Responses adapter.
- Complete renewal and model transport before exposing credential-bearing workflows. This delays interactive testing until the underlying failure behavior is testable. Covers: REQ-002, REQ-007. Design: Credential lifecycle, Terminal controls.

## Phases

### P1 — Establish authenticated access
Covers: REQ-001, REQ-002, REQ-004, REQ-007, NFR-001. Design: Connection and accounts, Credential lifecycle, Live discovery, Failure handling.

Build and test the private store and interprocess lock in `internal/chatgpt`. Exercise new and returning browser callbacks, signed claims, local cancellation, rotation, logout and revocation failure. Verify the fixed transport and ordered catalog with controlled responses, including unavailable access and a never-before-seen slug. Require isolation between registrations and safe errors before exposing the client.

### P2 — Resolve explicit selection
Covers: REQ-003, REQ-006, NFR-001, NFR-002. Design: Profile resolution, Explicit authorization.

Cover old modes and priority in `internal/llmconfig`, `internal/llmresolve`, `internal/settings` and `internal/effort`. Add the profile combination, reject conflicting destinations and keys, and carry user-home and registration information to consumers. Exercise explicit public `agent` definitions in `internal/agenthost`. Use P1's registration contract. Verify temporary model overrides and preservation of old configuration.

### P3 — Implement model turns
Covers: REQ-005, REQ-006, REQ-007, NFR-001, NFR-002. Design: Responses adapter, Stream completion, Failure handling.

After P1 and P2, exercise the two provider factories and streaming and aggregate calls in `internal/provider`. Verify history, image input, effort, schema constraints, tool calls, results, usage, cancellation and failures before connecting the UI. Prove incomplete events cannot produce executable calls or trigger a second billed request. Run model-invocation regressions.

### P4 — Expose configuration and selection
Covers: REQ-001, REQ-002, REQ-003, REQ-004, REQ-007, NFR-002. Design: Terminal controls, Live discovery, Failure handling.

After P3, add wizard and direct actions to `internal/configcmd`, callbacks in `cmd/fox` and terminal controls in `internal/tui`. Exercise costs, login and sign-out, profile reuse, probing, default changes, catalog failure, stale completions and saved versus temporary model choices. Verify existing provider flows remain usable.

### P5 — Verify delivery across surfaces
Covers: REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-006, REQ-007, NFR-001, NFR-002. Design: Profile resolution, Responses adapter, Terminal controls, Credential lifecycle.

Trace the TUI, CLI, scenarios, Autodev, benchmarks, Feishu, AgentOps and embedded Go paths through shared selection and provider construction. Exercise auxiliary model calls and failures, verify no credentials or browser prompts reach non-interactive consumers, and update user and dependency documentation. Check the private directory, file aliases and complete credential file output by Fox's built-in readers and commands. Preserve user input, extension results and connection lifetime. Verify ordinary permission fields, partial diagnostics and the original log search stopping rules. Check executable package boundaries alongside new imports. Run the repository suite, targeted race tests, vet and diff checks. Resolve verified findings and preserve review evidence.

## Verification risks

A process-local test alone cannot validate interprocess token rotation. Include concurrent independent clients and an OS lock check. Platform-specific locking differs, so cross-compile platform implementations where execution is unavailable. Capture skipped live checks explicitly. No product decision is outstanding.

## Requirements coverage

| Requirement | Phases | Design |
|---|---|---|
| REQ-001 | P1, P4 | Connection and accounts, Terminal controls |
| REQ-002 | P1, P4 | Connection and accounts, Credential lifecycle |
| REQ-003 | P2, P4, P5 | Profile resolution, Explicit authorization |
| REQ-004 | P1, P4 | Terminal controls, Live discovery |
| REQ-005 | P3, P5 | Responses adapter, Stream completion |
| REQ-006 | P2, P3, P5 | Responses adapter, Profile resolution |
| REQ-007 | P1, P3, P4 | Terminal controls, Failure handling |
| NFR-001 | P1, P2, P3, P5 | Connection and accounts, Credential lifecycle, Explicit authorization |
| NFR-002 | P2, P3, P4, P5 | Profile resolution, Failure handling, Stream completion |
