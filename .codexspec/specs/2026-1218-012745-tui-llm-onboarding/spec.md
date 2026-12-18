# Feature Specification — Start Vulpine and configure a model in the TUI

**Feature** `2026-1218-012745-tui-llm-onboarding` · 2026-12-18 · [Confirmed decisions](requirements.md)

## Context and goals

Interactive users need the editor and local commands before a model is available. A usable connection means Vulpine can resolve its protocol, endpoint where applicable, model and local authentication requirements. A remote provider may still reject the next request. Unattended work needs an unambiguous selection or a clear failure.

## User Scenarios & Testing

### User Story 1 — Open and work locally (P1)

On a clean installation, open the usual interface with an editable prompt and a short `/login` hint. Resume a known session without a key, read its history and change theme. Submitting text explains how to configure a model. The text remains retrievable and requires deliberate resubmission.

### User Story 2 — Connect and send (P1)

Choose a preset with a key, enter a custom gateway, or sign in with ChatGPT. Select a model when needed. Send a message in the same conversation. Abort a setup attempt or simulate an unavailable catalog and retry without restarting or reauthorizing an already saved usable account.

### User Story 3 — Manage ongoing access (P1)

Add another account without displacing the current model, select it for future tasks and optionally make it the shared default. Remove a stored login. A removed active credential requires another explicit choice before the next request.

### User Story 4 — Run unattended (P1)

A script missing required configuration receives an actionable diagnostic and failure status. The same profile works after explicit selection or designation as the global default. After a saved login is removed, previously started Feishu and AgentOps services refuse new tasks using that login, even if another default now works.

## Requirements

### Functional requirements

- **REQ-001** Open the TUI without a forced dialog on empty settings, absent or stale default, incomplete saved connection or missing local credentials. If discovery finds nothing usable, show the cause and `/login`, leaving input, local commands, history, theme, help and exit available. Retain initial prompt prefill and session selection including resume errors. Sources: NEED-001, DEC-004, CON-001.
- **REQ-002** Honor command-line overrides before explicit environment overrides and saved settings. Accept complete inline connections. Fail clearly on invalid explicit input, malformed or unreadable settings and unrelated launch errors. Do not write through the error. Sources: CON-001.
- **REQ-003** Without a conflicting explicit selection, try the valid default, other usable saved profiles, then built-in presets with their documented environment keys. Display the selected provider and model even if this changes the billing source. Skip never-configured keyless presets. Leave shared settings untouched by discovery. Sources: DEC-001, DEC-003, CON-001.
- **REQ-004** When a model is absent, reject model-dependent submissions before running, queuing or invoking tools. Explain the next action and retain user text in input history. Do not replay after setup. Sources: DEC-004, NEED-001.
- **REQ-005** Provide `/login` with ChatGPT, quick built-in API setup and a final custom path. Support compatible protocol, endpoint, model ID and masked key or explicit unauthenticated mode. Reuse or renew a ChatGPT account or open browser authorization at the user's request. Keep usage notices and the complete current account catalog. Sources: NEED-002, DEC-002.
- **REQ-006** Use the provider default after first login when known. Otherwise guide selection through `/model`. A saved login alone must not imply model readiness. Keep an existing working model on additional login. Preserve the current conversation and permit retry on cancellation, save failure or catalog error. Sources: NEED-003, NEED-004.
- **REQ-007** Make `/model` searchable across configured providers. Retain direct model ID entry and account-specific live choices. Apply a successful selection immediately to subsequent work in the same interface. Keep prior working state on failed selection. Sources: NEED-003, NEED-004, CON-003.
- **REQ-008** Persist new connections for reuse. Offer an explicit global default action with remote and automated cost disclosure. A session change alone must not change the shared selection, including the model of a current global default. Sources: DEC-003, NEED-003.
- **REQ-009** Remove the selected stored login via `/logout`. Preserve other logins, legacy keys and external variables. Removing the active login in any terminal invalidates that selection before the next task. Confirmed local authorization loss has the same effect. A catalog outage alone does not remove a login. Sources: NEED-004, DEC-002.
- **REQ-010** Keep `exec`, `-p`, `-print`, command-line `autodev` and unattended consumers on ordinary configured resolution. If configuration is required and missing, emit actionable diagnostics and return failure (nonzero at the command boundary). Never open a login UI or perform interactive fallback. Before each new Feishu or AgentOps task, verify the local credential of its original connection. If removed, report task failure without provider substitution or disruption to work in progress. Leave independent logins unaffected. Retain standalone setup, help and other model-independent commands. Sources: CON-002, CON-003, OUT-001.

### Non-functional requirements

- **NFR-001** Mask key input and store newly submitted keys in an owner-only credential file with references in settings. Keep legacy and environment sources usable. Protect secrets from history, transcripts, logs and diagnostics. Sources: DEC-002, CON-001.
- **NFR-002** Preserve session identity, restored state and in-flight configuration. Model-dependent controls and capabilities must reflect the provider used for subsequent tasks. Startup discovery is local with zero paid probes. Do not switch or repeat a failed request through a different route. Sources: CON-003, DEC-001, NEED-003.

## Success criteria and error cases

| ID | Reproducible acceptance check | Coverage |
|---|---|---|
| SC-001 | Clean and incomplete fixtures reach an editable interface. Resume shows existing history exactly once. A blocked prompt is recallable and produces zero queued or sent requests, including after login. | REQ-001, REQ-004 |
| SC-002 | Each selection tier wins over lower tiers. No implicit keyless choice. Invalid explicit input or an unreadable or malformed file returns a specific error with original bytes intact. | REQ-002, REQ-003 |
| SC-003 | Preset, custom key, custom no-auth and ChatGPT fixtures each complete setup and accept an explicit next message without restart. Cancel, failed save and empty or failed catalog permit retry. | REQ-005, REQ-006 |
| SC-004 | Add, search, switch, directly select, logout and reconnect in one conversation. Only explicit default changes affect unattended selection. Concurrent work retains its original binding. Failed remote requests do not switch credentials. Deletion in a second terminal blocks subsequent work on that login. | REQ-007, REQ-008, REQ-009, NFR-002 |
| SC-005 | Each unattended entry fails without a usable selection even with only a preset variable. A configured run succeeds. Help and local configuration remain available. After local logout, each running service rejects new tasks on that login, retains existing tasks and leaves unrelated logins usable. | REQ-010 |
| SC-006 | A distinctive test key is absent from rendered text, history, logs and settings. Reopening resolves the protected reference. Removing it leaves unrelated and legacy sources intact. | NFR-001, REQ-009 |

## Out of scope

OUT-001 excludes additional authentication vendors, general online API model discovery and unrelated Pi features. Keep `vulpine config`.

## Dependencies and open questions

The existing protocol adapters, profile settings, protected account storage and live ChatGPT catalog supply the connection data. Tests substitute local providers. No open decision or additional product assumption remains.

## Requirements traceability

| Confirmed requirement | Spec coverage |
|---|---|
| NEED-001 | REQ-001, REQ-004 |
| NEED-002 | REQ-005 |
| NEED-003 | REQ-006, REQ-007, REQ-008, NFR-002 |
| NEED-004 | REQ-006, REQ-007, REQ-009 |
| CON-001 | REQ-001, REQ-002, REQ-003, NFR-001 |
| CON-002 | REQ-010 |
| CON-003 | REQ-007, NFR-002 |
| DEC-001 | REQ-003, NFR-002 |
| DEC-002 | REQ-005, REQ-009, NFR-001 |
| DEC-003 | REQ-003, REQ-008 |
| DEC-004 | REQ-001, REQ-004 |
| OUT-001 | REQ-010, Out of scope |
