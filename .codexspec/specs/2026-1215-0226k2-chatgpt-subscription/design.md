# ChatGPT subscription design

## Context

[Fox's requirements](requirements.md) and [the specification](spec.md) add a plan-backed model choice to a shared Go runtime. Existing Chat Completions and Messages users keep their adapters. Fox continues to assemble history, execute tools and own sessions. A ChatGPT registration belongs to a local user and an OpenAI workspace. A model profile refers to a registration by an opaque, non-secret identifier.

## Architecture & Components

### Connection and accounts
Covers: REQ-001, REQ-002, REQ-004, REQ-007, NFR-001

A new leaf package `internal/chatgpt` owns sign-in, protected persistence, model discovery and authenticated requests. Its client receives a user-home root and supports controlled HTTP transport, clock and browser-link presentation for tests. Production URLs are fixed. Callers request operations by registration ID and receive safe summaries, model choices or the Responses stream. No provider or UI needs access to raw refresh tokens.

Follow [OpenAI registration](https://developers.openai.com/siwc/token-sharing-open-source/sign-in). Persist a random host UUID URI before first sign-in. Listen on an ephemeral IPv4 loopback port at `/auth/callback`. Bind one bounded attempt to a cryptographic state, nonce, S256 PKCE verifier and exact redirect URI. New registrations use dynamic registration with the Fox Harness name. Returning authorizations use the issued client ID. Publish a sign-in link locally, open the system browser where available and keep any token hints out of displayed links, process arguments and logs. Check state on all callbacks, reject errors, missing or mismatched client IDs and expired attempts. Exchange the code with the issued ID and verify the ID-token signature using OpenAI signing keys, issuer, audience, expiry, nonce and subject. Require the granted direct usage scope, including after renewal. A returning registration must match the original subject and client. Commit only validated grants. Close the listener on every exit.

### Profile resolution
Covers: REQ-003, REQ-006, NFR-001, NFR-002

Extend `internal/llmconfig` with a distinct Responses protocol and explicit ChatGPT auth plus an opaque registration reference. Reject mixed API-key fields, no-auth overrides, conflicting protocol or custom base URL for that route before a request. Keep API key defaults and existing protocols unchanged. `internal/llmresolve` binds the user home, preserving CLI over environment over settings. Resolve the profile once. The provider carries the selected registration and model across dependent calls. A model override changes only the model.

Both factories in `internal/provider` build the new adapter from the resolved value. The wizard binds the same home to probes. Existing command consumers include CLI, TUI, scenario dispatch, Autodev, Feishu, AgentOps and benchmark composition. `agent.ModelDefinition` gains an explicit registration reference and supported protocol/auth constants. `internal/agenthost` uses the host's configured user home, validates the same combination and never infers credentials from an ambient provider. Keep public types standard-library-only and extension wire payloads free of account data. Extend `internal/effort` with the OpenAI reasoning vocabulary for the new protocol. Preserve auxiliary calls' existing lack of user effort.

### Terminal controls
Covers: REQ-001, REQ-002, REQ-003, REQ-004, REQ-007

`internal/configcmd` adds ChatGPT setup, saved registration selection, login, status and logout. Keep ordinary provider templates unchanged. Explain costs at first grant, before a live probe and before setting a subscription default via either wizard or default command. Bind the selected model and registration to a named profile only after validation and confirmation. Loading a catalog does not make inference requests.

`cmd/fox` injects narrow account and catalog callbacks into `internal/tui`. Interactive `/login` connects or reauthorizes a registration. Logout and status identify the target without exposing tokens. Account changes are explicit through profiles. Explain how to activate a new profile when the terminal is already running with another provider. Only a selected subscription profile changes `/model` behavior. Run network work outside the update loop, cancel on shutdown and ignore stale completions. Show current choice, ordered names and IDs. Apply validated choices through the existing model command and saved-profile callback.

### Responses adapter
Covers: REQ-005, REQ-006, REQ-007, NFR-002

Implement `LLMProvider`, `OptionsGenerator`, `StreamGenerator`, model and protocol metadata and image policy in `internal/provider`. Convert ordered Fox history into a complete input array on every request. Map system instructions to developer content, preserve assistant text and typed image inputs, correlate function calls and outputs by call ID, and keep tool execution in Fox. Advertise Fox functions in a supported namespace and preserve namespace on replay. Validate arguments before handing calls to the runtime. Encode chosen effort and schema in Responses fields. Use [the supported HTTP subset](https://developers.openai.com/siwc/token-sharing-open-source/preview-limitations) with streaming enabled and storage disabled. Omit unsupported fields and server conversation references.

## Key Design Decisions

### Explicit authorization
Covers: REQ-001, REQ-003, NFR-001, NFR-002

The existing API-key adapter accepts configurable endpoints. A separate authentication/protocol pair keeps renewable credentials out of that adapter and prevents accidental API billing. Use registered OAuth access only at fixed HTTPS origins, reject redirects and never trust a user-configured token destination. Keep account operations outside the engine and MCP credential manager. Document the new leaf dependency and enforce its import boundary.

### Live discovery
Covers: REQ-004, REQ-007

Request the selected account's `GET /v1/models` at setup, account change and picker display. Keep entries marked `visibility=list` in upstream order, show `display_name` and use `slug` for inference. Never intersect with a bundled model allowlist. Use the same result to validate picker choices. Validate a typed switch before committing it. Explicit per-run IDs remain subject to service admission. A network round trip is accepted to avoid a stale local catalog. A failed fetch leaves the prior selection untouched.

### Stream completion
Covers: REQ-005, REQ-006, NFR-002

Use one HTTP event decoder for streaming and aggregate callers. Emit text deltas, consume completed output and usage once, and require a successful terminal event. Reject malformed, failed, incomplete, cancelled or prematurely closed streams. Bound event size and respect caller cancellation. No fallback to Chat Completions or automatic replay after delivery. Return safe, specific errors without triggering existing generic streaming retries.

## Data and lifecycle

### Credential lifecycle
Covers: REQ-002, REQ-003, NFR-001

Use a private directory under the selected user's `.foxharness` for an atomic owner-only credential file and a dedicated interprocess lock. Persist the host ID and records keyed by issued registration reference, each with verified subject, issued ID, scopes, expiry, tokens and a local label. Never key by email. Check links and permissions. Write under a rooted directory using a fresh private file, sync and replace. Use OS locks like the package store. Re-read inside the lock before renew, reauthorization commit and logout. Bind delayed login results to the observed record generation. Serialize refresh with sign-out and replace rotating tokens as one unit. On invalid grant retire the unusable session. On transient failure preserve retryable state. On sign-out attempt revocation with bounded retry, remove tokens, retain mapping and warn if revocation was unconfirmed. See [session rules](https://developers.openai.com/siwc/token-sharing-open-source/profiles-and-sessions).

### Log and output protection
Covers: NFR-001, NFR-002

Protect the private directory and check file identity for links. Reject Fox's complete account store in built-in file reads, checkpoints, command output and log search. The compact JSON document starts with a Fox format identifier, followed by a host UUID and an accounts map. This distinguishes a direct file copy from a service report with similar field names. On Windows a fixed file signature identifies the DPAPI-encrypted envelope without exposing or decrypting account data. Apply the check where Fox reads the file or captures command output. Keep task and interactive input, the general tool registry, and scenario messages on their existing paths. A trusted extension owns the contents of its results, progress and diagnostics. A direct dump carries its identifying header before any credentials, including when Fox applies a byte cap. Ordinary account-like fields and externally rewritten text need no special parser.

Check the opened log file identity, keep the original line scanner and inspect only already selected text for whole-file output. No credential-specific lookahead or cross-line reconstruction is needed. Preserve cancellation, line and match limits.

### Failure handling
Covers: REQ-002, REQ-004, REQ-006, REQ-007, NFR-001, NFR-002

Expose bounded, classified failures to existing callers. Separate authorization, model or capability rejection, plan or workspace allowance, transient throttling, transport failure and stream termination. Retain safe status information and action guidance without dumping server text, callback URLs or credentials. Link users to [usage settings](https://chatgpt.com/settings/usage). Do not automatically change account or payment route. No interactive recovery in unattended contexts.

## Risks and assumptions

Covers: REQ-001, REQ-004, REQ-005, NFR-001

Assume the documented open-source route remains available to the selected account. Identity and model fixtures test behavior independent of that assumption. Live service availability and plan eligibility require separate validation. Private files protect against unrelated users. Arbitrary programs running with the same OS identity remain within that user's trust boundary.

## Requirements Coverage

| Requirement | Design coverage |
|---|---|
| REQ-001 | Connection and accounts, Terminal controls |
| REQ-002 | Connection and accounts, Credential lifecycle |
| REQ-003 | Profile resolution, Explicit authorization |
| REQ-004 | Terminal controls, Live discovery |
| REQ-005 | Responses adapter, Stream completion |
| REQ-006 | Responses adapter, Profile resolution |
| REQ-007 | Terminal controls, Failure handling |
| NFR-001 | Connection and accounts, Credential lifecycle, Explicit authorization |
| NFR-002 | Profile resolution, Failure handling, Stream completion |
