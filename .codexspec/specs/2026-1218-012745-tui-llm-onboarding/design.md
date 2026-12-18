# Technical design — Interactive model setup

## Context

[Requirements](requirements.md) and [specification](spec.md) separate a usable terminal session from permission to submit model work. Today `cmd/vulpine/main.go` resolves credentials before choosing an execution path. The TUI composition builds an initial provider and caches providers by model ID. Neither assumption works when the user can log in later or switch between accounts with identical model IDs.

## Architecture & Components

### C1 — Launch policy in cmd/vulpine and internal/llmresolve

Covers: REQ-001, REQ-002, REQ-003, REQ-010, NFR-002.

Branch on the parsed launch mode before resolution. Preserve the ordinary resolver for unattended modes. A terminal launch uses strict settings reads distinguishing absence from bad files. Explicit CLI and Vulpine environment inputs use the existing precedence and validation without fallback on error. With no explicit override, try the saved default, remaining profiles ordered by name and preset environment sources in catalog order. Validate local credential references, including the selected ChatGPT registration. Preserve a useful reason if nothing resolves. Never perform model inference to discover availability. Keep the initial prompt, session flags, work directory, turns, thinking and effort. Keep non-terminal failure paths free of setup dialogs.

### C2 — Profile settings and private keys

Covers: REQ-005, REQ-008, REQ-009, REQ-010, NFR-001.

Extend `internal/llmconfig.Profile` with an optional opaque `api_key_ref` alongside the existing mutually exclusive key sources. The shared settings resolver looks up a referenced key only for the chosen profile and respects higher-priority key sources. Preserve raw unknown fields in `internal/settings`. Save keys separately under `~/.vulpine/credentials/` with the existing owner, permission, link, OS protection and atomic replacement patterns. Bind each random reference to its intended connection so editing an endpoint cannot forward a saved secret to another host. Expand `internal/privatefile` path, identity and complete file content protections. Keep ChatGPT authorization in the existing account store. Compare stored keys using the same normalized protocol and trimmed address as the provider.

### C3 — Terminal controls in internal/tui

Covers: REQ-001, REQ-004, REQ-005, REQ-006, REQ-007, REQ-009, NFR-001.

Use a dedicated login and selection dialog with exclusive keyboard ownership, search, navigation, enter and cancellation. The editor never receives secret input. Render only a mask, discard the field on close and suppress command history and paste previews for it. Use the existing cancellable session command and outcome conventions for slow work. Correlate completions to their initiating action. Keep ordinary local commands, help, prefill, input recall, restored history and exit independent of readiness. Before new model work, check the current local reference. A confirmed removal invalidates the displayed and effective selection. Temporary inability to check credentials blocks the operation with retry guidance. Gate model requests before prompt preparation, hooks, scenarios, queues, compaction or Autodev. Show the actual connection or a short recovery message outside customizable status fields.

### C4 — Application and composition lifecycle

Covers: REQ-001, REQ-004, REQ-006, REQ-007, NFR-002.

Keep one `AgentSession`, the current permission bridges, history and new-session behavior. Allow an explicitly unconfigured interactive application with no initial provider. Reject model work defensively at application admission. At an idle transition, validate and construct the candidate, serialize with runs and scenarios, publish protocol, model, effort, provider and cache together, then refresh TUI metadata. Clear these on active logout. Future calls, including child, permission, compaction, scenario and TUI-launched Autodev work, must use the updated connection. Preserve captured run dependencies. Do not mutate past runs or restart the terminal.

### C5 — Connection commands in the composition root

Covers: REQ-005, REQ-006, REQ-007, REQ-008, REQ-009.

Inject narrow TUI callbacks for listing, registering, selecting and forgetting connections. Pass public choices and sanitized results to the view. Keep provider construction and key resolution outside it. Reuse `internal/configcmd` presets, existing ChatGPT client, browser callback, account status and live catalog. Reuse or renew an account. A saved grant survives catalog failure and can retry without authorization. A missing recommendation requires user selection. Keep per-account IDs distinct. Offer custom protocol, endpoint, key or explicit no-auth, and model. Avoid accidental replacement of existing profiles. Offer a separate explicit default action with a billing warning. Leave unrelated sources unchanged on logout.

### C6 — Local login checks for running services

Covers: REQ-009, REQ-010, NFR-002.

The Feishu and AgentOps composition roots bind the startup provider to its original local login. Both task factories check that login before preparing new work, including reused sessions. A missing or unverifiable login follows the existing task failure path. Preserve task correlation and delivery. Keep the prepared provider for an admitted task. Neither a new default nor another saved login authorizes substitution. Environment, inline and no-auth connections have no stored login to inspect.

## Key Design Decisions

### ADR-1 — Limit discovery to interactive launch

Covers: REQ-002, REQ-003, REQ-010, NFR-002.

Putting fallback inside the shared resolver would redirect automated tasks. Keep that resolver strict and call it for individual candidates. Use a stable iteration order so identical inputs produce the same visible selection. The first network request may still fail. Surface that failure without changing routes.

### ADR-2 — Replace the active connection between runs

Covers: REQ-006, REQ-007, NFR-002.

Reopening the session risks duplicate history, lost state and stale asynchronous work. Retain the live session and replace the provider cache on connection changes, including same-model switches. The application serializes publication against run admission. A failed preparation leaves the current selection intact. Queued work follows existing ordering. Busy operations cannot replace credentials mid-run.

### ADR-3 — Separate storage and activation

Covers: REQ-008, REQ-009, NFR-001.

Persist new keys with independent references, never through the legacy inline field. Validate the connection before saving. Use locked updates and reject stale snapshots, including changes to the target or shared selection during a global default offer. If settings persistence fails, remove a newly created unused reference without affecting the prior selection. Report partial outcomes accurately, including a completed authorization followed by failed catalog retrieval. Support a session-only model override without overwriting the shared profile. An explicit global save can record the selected model and default together. This avoids granting automatic jobs new billing authority on login.

## Sequence and data flow

Covers: REQ-001, REQ-004, REQ-005, REQ-006, REQ-007, REQ-009.

1. Launch builds the local session with either a selected provider or an actionable reason for absence.
2. Login collects a preset, a custom connection or account consent. A usable current model remains selected. With no active model, a clear default is activated immediately. Otherwise selection completes through the model picker.
3. A successful switch updates displayed and effective configuration before accepting another request. Only new submissions run.
4. Removing a credential invalidates any active selection that depended on it. Return to the same editor. Failure or cancellation never claims a successful transition.

## Security and verification

Covers: REQ-002, REQ-010, NFR-001, NFR-002.

Use isolated homes, fake accounts and fake transports. Exercise permission and alias failures, raw settings preservation, cancellation, credential removal and concurrent switching. Check both app snapshots and actual provider calls. No live tokens, browser or paid probe are required. Security changes receive additional review under the [constitution](../../memory/constitution.md).

## Requirements Coverage

| Requirement | Components and decisions |
|---|---|
| REQ-001 | C1, C3, C4 |
| REQ-002 | C1, ADR-1 |
| REQ-003 | C1, ADR-1 |
| REQ-004 | C3, C4 |
| REQ-005 | C2, C3, C5 |
| REQ-006 | C3, C4, C5 |
| REQ-007 | C3, C4, C5, ADR-2 |
| REQ-008 | C2, C5, ADR-3 |
| REQ-009 | C2, C3, C5, C6 |
| REQ-010 | C1, C2, C6 |
| NFR-001 | C2, C3, ADR-3 |
| NFR-002 | C1, C4, C6, ADR-2 |

No open product decisions. Candidate ordering inside each discovery tier and private file layout are implementation choices.
