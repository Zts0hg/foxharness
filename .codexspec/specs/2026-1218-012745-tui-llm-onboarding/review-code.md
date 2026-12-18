# Code review record — Interactive model setup

## Current review status

- **Latest review**: [Round 48](#round-48) — PASS
- **Latest scope and code state**: complete `sha256:27932117691b10e659ac959ed9ecc650eafbbadaf8a815bb877809c55fe9155e`
- **Final complete review**: [Round 48](#round-48) — PASS
- **Implementation delivery**: [Implementation](implementation.md)
- **Archive validation**: [Delivery checks](implementation.md#delivery-checks)

## Review rounds

<a id="round-1"></a>

## Round 1

[Implementation response](implementation.md#response-1)

### Verdict
**FAIL** — The green baseline misses credential, publication, selection and input failures.

### Scope
- Default selector, complete review, reviewer decision mode. Branch `2026-1218-012745-tui-llm-onboarding` in `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1218-012745-tui-llm-onboarding`, HEAD and origin/main merge base `a637277002537089fbdf484e4eb98ed70dfd254c`. No commit selector or added focus.
- Explicit feature `.codexspec/specs/2026-1218-012745-tui-llm-onboarding`. The complete inventory has 42 entries (19 modified, 23 untracked, zero committed or staged). Reviewed 40. Withheld only `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md` and `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md` for separate archive validation.
- `codexspec-process-records-v1` projection `sha256:66ae3006d07cd3d35f68d8199211c06b3077c946ca55a3617d9d954f27de1e9f`. Evidence at `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-66ae3006d07cd3d35f68d8199211c06b3077c946ca55a3617d9d954f27de1e9f`.
- Isolated primary onboarding_primary and independent authorization and trust specialist onboarding_security completed two partitions covering launch, activation, input, credentials and documentation. Traced flags, settings and environment resolution through interactive, exec, print, autodev, Feishu, bench and agentops paths. Inspected provider publication, scenario locking, run snapshots, tool state, compaction and session preservation. Inspected the dialog, queue, editor, cancellation, catalog, command admission and visible status. Checked the feature artifacts, four README editions, dependency documentation and task assertions. Reviewed credential parsing, identity, OS access, private output guards, authorization, trust boundaries, login and removal, including endpoint and account substitution.
- LOG and BUS cover precedence, billing and explicit default selection. SEC covers login grants, secret handling, file aliases and command output. CON and Go cover publication, cancellation and run snapshots. ROB covers malformed inputs and storage failure. PER covers bounded local work and catalog access. MAI covers current package responsibilities. All applicable checks completed. No new dependency or build contract, web framework or other language runtime was introduced.

### Findings
- [F-001][P1] cmd/vulpine/discovery.go:28 — Discovery trusts a relative settings path. The home lookup fails or returns a relative path. Checkout settings can direct a named environment credential to another endpoint. RC1. An absolute home selects user storage. Missing home falls through to the working directory.
- [F-002][P1] cmd/vulpine/connections.go:121 — Menu rows identify mutable profiles by name. The wizard replaces a listed profile before confirmation. A different endpoint can become active or a different key can be removed. RC2. API and ChatGPT rows reload by name while default promotion checks resolved identity.
- [F-003][P1] cmd/vulpine/connections.go:182 — Credential deletion precedes fallible retirement. Input restoration holds the scenario gate during logout. A running client can keep a deleted credential. RC3. RestoreLatestInput can outlive the visible run. Both logout paths delete before acquiring the gate.
- [F-004][P1] cmd/vulpine/connections.go:185 — Active credential comparison uses the profile name. Two profiles share a valid endpoint-bound reference. Removing an alias leaves its key active in memory. RC4. Independent references and inline overrides differ from shared saved references.
- [F-005][P1] internal/provider/openai.go:338 — Provider errors can echo a submitted key. A custom endpoint returns a key in an error body. The secret may reach the terminal and logs. RC5. Both streaming and ordinary error paths propagate body text. Existing OpenAI tests preserve error context.
- [F-006][P2] internal/tui/model.go:3252 — Preference saves tolerate damaged settings. Settings are corrupted after startup and the user saves a preference. The damaged document is overwritten. RC6. Permissions, theme, status line and effort use tolerant loads.
- [F-007][P2] internal/settings/keys.go:97 — Existing vaults inherit fresh-store defaults. The keys property is absent or misspelled. The next save discards existing content. RC7. Syntax errors and explicit null fail while an omitted map passes.
- [F-008][P2] cmd/vulpine/connections.go:241 — Rollback depends on rereading a failed settings path. Settings become unreadable between key and profile persistence. An uncommitted key may survive without a usable reference. RC8. Checked pre-rename failures and post-rename mode adjustment.
- [F-009][P2] cmd/vulpine/connections.go:207 — Default-name reservation differs from resolution. A padded stale default matches a newly generated name. Unattended work may start charging without promotion. RC9. Built-in, numbered and custom names share the same comparison.
- [F-010][P2] cmd/vulpine/connections.go:340 — Logout depends on readiness of an associated model. A stored key loses a model, matching endpoint or profile. It disappears from the removal menu. RC10. Incomplete and overwritten profiles differ from environment and legacy inline sources.
- [F-011][P2] internal/tui/model.go:2260 — Connection transitions admit queued work. A user submits during logout or issues a direct model command. Input can run later under a different account. RC11. One queue drain rejects the first item and can leave another for future login.
- [F-012][P2] cmd/vulpine/connections.go:383 — Cancellation is treated as partial catalog success. Esc interrupts a query with existing API choices. A late result reopens a cancelled dialog. RC12. Sequence guards cover earlier requests but the cancelled request remains current.
- [F-013][P2] cmd/vulpine/connections.go:310 — Authorization and catalog errors are conflated. Refresh denial removes the grant or a catalog fails after login. Saved status, recovery and usage information can be misleading. RC13. Direct listing retains safe causes. Reuse and multi-account listing discard them.
- [F-014][P2] cmd/vulpine/connections.go:331 — Account deduplication precedes profile validation. An incomplete ChatGPT profile sorts ahead of a valid alias. A live model cannot be selected. RC14. Re-login creates a usable second profile but lookup still resolves the first.
- [F-015][P2] internal/tui/connection_dialog.go:287 — The unified picker clips identity and selection state. Long names share a visible prefix in a narrow terminal. Users cannot distinguish models or login targets. RC15. The old picker has detail and unlisted indicators. Production uses the new dialog.
- [F-016][P2] internal/llmconfig/config.go:162 — Subscription checks omit the stored key field. A ChatGPT profile includes an API reference. Ambiguous authentication is silently accepted. RC16. Inline and environment keys are already rejected before plan resolution.
- [F-017][P3] internal/tui/connection_dialog.go:40 — Connection status is absent from the rendered view. A slow query, invalid command or blocked action sets status. No progress or corrective hint is visible. RC17. The active view omits the old footer.
- [F-018][P2] cmd/vulpine/tui_runtime_test.go:95 — Lifecycle evidence misses critical transitions. Assertions only simulate factory failure or argument parsing. Busy, remote refusal and actual launch behavior lack regression coverage. RC18. Several named checks also rely on previous subtests to set up state.

#### Maintenance Suggestions
- [M-001] internal/privatefile/content.go:18 — The output guard and key readers duplicate format signatures and lengths. Share the format markers and derive detection lengths in the existing dependency direction. Guard and writer can evolve together. The Windows header and JSON marker appear in the store and content detector. Keep file formats and platform-specific protections unchanged.

### Requirements Coverage
Complete. All 12 confirmed entries are assessed across REQ-001 through REQ-010 and NFR-001 through NFR-002. Findings identify unmet preservation, privacy, usability and verification obligations. No product decision is required.

### Verification Summary
- git diff --check passed in the feature workspace. go test ./..., go vet ./... and go test -race ./... passed in both the workspace and isolated mirror. Mirror tracked and untracked source digests matched before and after checks.
- An isolated local PTY exercised the no-model launch, custom key login and explicit submission. Empty exec, print and autodev exited 1. No live account or remote provider was used.

### Coverage Gaps
None.

<a id="round-2"></a>

## Round 2

[Implementation response](implementation.md#response-2)

### Verdict
**FAIL** — Effective identity, cancellation timing, preservation and credential handling still have uncovered variants.

### Scope
- Default selector, incremental since sha256:66ae3006d07cd3d35f68d8199211c06b3077c946ca55a3617d9d954f27de1e9f review, reviewer decision mode. Branch `2026-1218-012745-tui-llm-onboarding` in `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1218-012745-tui-llm-onboarding`, HEAD and origin/main merge base `a637277002537089fbdf484e4eb98ed70dfd254c`. No commit selector or added focus.
- Explicit feature `.codexspec/specs/2026-1218-012745-tui-llm-onboarding`. The complete inventory has 50 entries (22 modified, 28 untracked, zero committed or staged). Reviewed 48. Withheld only `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md` and `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md` for separate archive validation.
- `codexspec-process-records-v1` projection `sha256:54a4075dc0ff30dd795dc588ab1d59453fdb129609e23990fa79e484007a9196`. Evidence at `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-54a4075dc0ff30dd795dc588ab1d59453fdb129609e23990fa79e484007a9196`.
- Isolated primary onboarding_p2 and independent authorization and trust specialist onboarding_s2 completed two partitions covering launch, activation, input, credentials and documentation. Validated the 24 changed entries and the entire affected scope of 48 retained entries. Followed an overridden launch and saved settings into model selection. Checked admission, account save boundaries, release, snapshot checks and usage selection against the application and provider paths. Compared editor dispatch with asynchronous result delivery, focused details and cancellation. Checked all confirmed scopes, dependency boundaries, user instructions and scenario assertions. The specialist inspected both OS locks, endpoint and profile identities, grant recovery, file publication and the shared format markers. The coordinator traced redirect handling through the installed SDK and Go HTTP client.
- LOG and BUS cover precedence, billing and explicit default selection. SEC covers login grants, secret handling, file aliases and command output. CON and Go cover publication, cancellation and run snapshots. ROB covers malformed inputs and storage failure. PER covers bounded local work and catalog access. MAI covers current package responsibilities. All applicable checks completed. No new dependency or build contract, web framework or other language runtime was introduced.

### Findings
- [F-019][P2] internal/tui/connection_dialog.go:151 — The current marker uses names instead of effective connection identity. An override, an edited profile or an inline route shares a model and name with a saved or environment route. Confirming the apparent current choice can change billing or destination. RC1. Compared inline, overridden and unchanged API connections and subscription choices.
- [F-020][P2] internal/tui/connection_dialog.go:104 — The receiver has no cancellation state. An options result completes before Esc but arrives after it. The cancelled selector opens again. RC2. Both Esc and the cancel command can precede delivery of a finished read.
- [F-021][P2] cmd/vulpine/connections.go:343 — Catalog cancellation obscures a committed grant. Sign-in has completed before the account catalog is cancelled. Users lack notice of the saved authorization, usage and retry path. RC3. New and renewed grants both commit before retrieval. The exit receipt also consumes the result.
- [F-022][P2] internal/settings/settings.go:85 — The strict reader still tolerates malformed TUI structures. A non-object tui branch is loaded before saving a preference. A save replaces damaged data. RC4. Theme, status and permission writes all merge this branch. Legacy Load has separate tolerance requirements.
- [F-023][P3] internal/settings/settings.go:202 — Snapshot comparison conflates absent and empty files. An editor creates an empty file after a missing-file read. A stale login or preference save can overwrite malformed input. RC5. Both credential and preference publication use bytes.Equal on absent and zero-length data.
- [F-024][P2] internal/settings/keys.go:93 — Read-only credential resolution takes a nonblocking exclusive write lock. Two starts read the same saved login concurrently. One can fall through to a different billing source or reject a configured command. RC6. ReadKey and StoredKeyIDs both contend with independent readers on Unix and Windows.
- [F-025][P1] internal/provider/claude.go:49 — Endpoint binding does not cover HTTP redirects of a newly saved key. The configured gateway returns an off-origin redirect. A second destination can receive an endpoint-bound credential. RC7. SDK requests use the default HTTP client. Go omits X-Api-Key from protected redirect headers and allows Authorization on same-host port changes.
- [F-026][P2] internal/provider/retry.go:74 — Redaction discards typed HTTP status. A request fails with a reflected credential and a retryable status before the first stream delta. The shared recovery policy can skip a same-provider retry. RC8. Ordinary requests classify before redaction. Both streaming paths pass only the new error to the retry classifier.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries are assessed across REQ-001 through REQ-010 and NFR-001 through NFR-002. All 18 originating obligations were independently assessed. R1-O2, R1-O6, R1-O8, R1-O12, R1-O13 and R1-O15 continue. The other twelve and M-001 were verified.

### Verification Summary
- git diff --check, go test ./..., go vet ./... and go test -race ./... passed in the feature workspace and the isolated mirror. Mirror Git and file digests were stable.
- Selected S3.3, S4.2 and S8.2 passed separately. The loopback PTY logged in, sent a deliberate message, signed out and resumed with the earlier input and response and an editable prefill. No authorization service or live model was contacted.

### Coverage Gaps
None.

<a id="round-3"></a>

## Round 3

[Implementation response](implementation.md#response-3)

### Verdict
**FAIL** — Rotation timing, loss of recovery semantics and preference and authorization edge cases remain.

### Scope
- Default selector, incremental since sha256:54a4075dc0ff30dd795dc588ab1d59453fdb129609e23990fa79e484007a9196 review, reviewer decision mode. Branch `2026-1218-012745-tui-llm-onboarding` in `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1218-012745-tui-llm-onboarding`, HEAD and origin/main merge base `a637277002537089fbdf484e4eb98ed70dfd254c`. No commit selector or added focus.
- Explicit feature `.codexspec/specs/2026-1218-012745-tui-llm-onboarding`. The complete inventory has 50 entries (22 modified, 28 untracked, zero committed or staged). Reviewed 48. Withheld only `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md` and `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md` for separate archive validation.
- `codexspec-process-records-v1` projection `sha256:c38ce5114cfdfd54435a36e36b5b84af034378f5db7e014b832351a82d1d67ef`. Evidence at `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-c38ce5114cfdfd54435a36e36b5b84af034378f5db7e014b832351a82d1d67ef`.
- Isolated primary onboarding_p3 and independent authorization and trust specialist onboarding_s3 completed two partitions covering launch, activation, input, credentials and documentation. Revalidated 13 deltas and all 48 retained entries across both affected partitions. Compared discovery order with active billing identity. Traced current effort, saved account state, run admission and exposure to overlapping file replacement. Checked input-owned dismissal at both sides of worker completion, account receipts and command routing. Rechecked the artifacts, operating instructions, tests and documentation against all confirmed contracts. The specialist inspected read/write interleavings, private file checks, stored-key redirects, provider error handling, account status, disclosure and selector variants.
- LOG and BUS cover precedence, billing and explicit default selection. SEC covers login grants, secret handling, file aliases and command output. CON and Go cover publication, cancellation and run snapshots. ROB covers malformed inputs and storage failure. PER covers bounded local work and catalog access. MAI covers current package responsibilities. All applicable checks completed. No new dependency or build contract, web framework or other language runtime was introduced.

### Findings
- [F-027][P2] internal/settings/keys.go:79 — Metadata and the opened credential handle can span different vault generations. An unrelated key is added or removed between stat and open or before the handle is checked. A valid default may be skipped for another billing source. RC1. Checked read, listing, publication and deletion paths. Unix can also report zero links on the old handle.
- [F-028][P2] internal/provider/retry.go:93 — Status-only sanitization drops failure classifications. A reflected credential accompanies an unsupported streaming option or a prompt length rejection. Same-provider protocol and compaction recovery can stop working. RC2. Both protocols use text classifiers in addition to retryable status. Structured permissions also depend on these classifiers.
- [F-029][P2] cmd/vulpine/connections.go:296 — Publication reuses the launch effort after a later user selection. A session started with high effort switches to low or auto before choosing another model. The next call restores the stale higher effort. RC3. Direct, picker and registration routes share publication. Existing update commands retain the new choice.
- [F-030][P2] internal/settings/settings.go:61 — A dangling settings link is treated as an absent file. The link exists at startup or appears before a save. The file association can be replaced by new settings. RC4. The optional reader returns ENOENT for dangling links. Default, login and preference writes share the conflict check.
- [F-031][P2] cmd/vulpine/connections.go:348 — Grant status can change or become unverifiable while handling a catalog failure. Cancellation overlaps refresh denial or the follow-up account check fails. The view can report a lost grant as active or discard a completed authorization receipt. RC5. Checked renewal, reuse, new authorization, cancellation during refresh, interrupted status checks and shutdown.
- [F-032][P3] internal/tui/connection_dialog.go:112 — Dismissal suppresses options but leaves a default offer pending. Esc arrives after connection publication and before delivery. The global default dialog still takes over the keyboard. RC6. Direct, picker, API and registration actions can publish with a default offer and no option rows.
- [F-033][P3] internal/settings/settings.go:180 — Typed JSON decoding accepts null list elements. A status line contains null among strings. Saving an unrelated selection rewrites the element as an empty string. RC7. Checked array and legacy string forms and object rejection. Go treats null as an unchanged scalar.

#### Maintenance Suggestions
- [M-002] cmd/vulpine/main.go:151 — The launch path injects a second set of account callbacks that the production dispatcher bypasses. Pass account metadata alone and exercise login recovery through the unified service. Production tests no longer require obsolete restart guidance. The old command factory binds callbacks at launch and its message helper is still used by a legacy test. Retain the existing PlanControls API and offline rendering behavior.

### Requirements Coverage
Complete. All 12 confirmed entries are assessed across REQ-001 through REQ-010 and NFR-001 through NFR-002. All fourteen incoming obligations were reassessed. Five were verified. The union retains R1-O6, O8, O12, O13 and R2-O2, O3, O4, O6, O8 for the additional variants below.

### Verification Summary
- git diff --check, go test ./..., go vet ./... and go test -race ./... exited 0 in both the feature workspace and the isolated mirror. Before and after Git and file digests matched.
- The compiled loopback PTY test passed including logout, restored history and no replay. Both API clients rejected the local redirect test. No live provider or browser authentication was used.

### Coverage Gaps
None.

<a id="round-4"></a>

## Round 4

[Implementation response](implementation.md#response-4)

### Verdict
**FAIL** — Malformed text, legacy nested nulls, image rejection and a statusless transport error require additional coverage.

### Scope
- Default selector, incremental since sha256:c38ce5114cfdfd54435a36e36b5b84af034378f5db7e014b832351a82d1d67ef review, reviewer decision mode. Branch `2026-1218-012745-tui-llm-onboarding` in `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1218-012745-tui-llm-onboarding`, HEAD and origin/main merge base `a637277002537089fbdf484e4eb98ed70dfd254c`. No commit selector or added focus.
- Explicit feature `.codexspec/specs/2026-1218-012745-tui-llm-onboarding`. The complete inventory has 52 entries (24 modified, 28 untracked, zero committed or staged). Reviewed 50. Withheld only `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md` and `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md` for separate archive validation.
- `codexspec-process-records-v1` projection `sha256:d29da5f7bf644937f63835d23c83426f484d9fc668ee4cfc87c29548a5a5305c`. Evidence at `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-d29da5f7bf644937f63835d23c83426f484d9fc668ee4cfc87c29548a5a5305c`.
- Isolated primary onboarding_p4 and independent authorization and trust specialist onboarding_s4 completed two partitions covering launch, activation, input, credentials and documentation. Reviewed all 50 retained entries in the affected partitions including 15 deltas. Traced discovery, overrides, strict reading and account choice. Inspected per-protocol effort, admission, interrupted publication and same-model recovery. Checked committed receipts, pending inputs, default offers and fallback controls. Rechecked requirements, all four instructions, dependency documentation and test coverage. The specialist verified file generation changes, linked path defense, status recovery, authentication boundaries, private error handling and the metadata-only production controls.
- LOG and BUS cover precedence, billing and explicit default selection. SEC covers login grants, secret handling, file aliases and command output. CON and Go cover publication, cancellation and run snapshots. ROB covers malformed inputs and storage failure. PER covers bounded local work and catalog access. MAI covers current package responsibilities. All applicable checks completed. No new dependency or build contract, web framework or other language runtime was introduced.

### Findings
- [F-034][P2] internal/settings/settings.go:81 — Invalid text bytes are normalized during decoding. A damaged setting or plaintext vault contains invalid UTF-8 inside a JSON string. A later save can replace the original bytes silently. RC1. Go JSON replaces malformed string bytes. Checked profiles, theme, effort and existing protected keys.
- [F-035][P2] internal/settings/settings.go:113 — Nested preferences still accept explicit null scalars. A legacy permission or per-protocol effort is explicitly null. A later save can normalize an invalid preference and discard its original representation. RC2. Checked typed scalar, map, list and legacy object paths. Missing fields and incomplete model selections remain valid inputs.
- [F-036][P2] internal/provider/retry.go:87 — Redacted errors omit verified image capability rejection. A 400 image capability rejection also reflects an API key. The same-model text recovery and capability notice are lost. RC3. Both API adapters sanitize errors before image recovery. Only an explicit rejection in auto mode before output should qualify.
- [F-037][P3] internal/provider/retry.go:115 — A redacted network failure has no transient classification. A local placeholder key occurs in a failing localhost URL without an HTTP response. Same-provider recovery can be skipped after a refused connection. RC4. Both clients share the classifier. Cancellations and prior output must retain their non-replay behavior.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries are assessed across REQ-001 through REQ-010 and NFR-001 through NFR-002. Eleven incoming obligations and M-002 were verified. R3-O2, R3-O7, R2-O4, R2-O8 and R1-O6 remain open for distinct variants.

### Verification Summary
- git diff --check, go test ./..., go vet ./... and go test -race ./... exited 0 in the workspace and the isolated mirror. Source digests were unchanged across the mirror checks.
- The local binary exercise passed on the same code including explicit resubmission, logout and history restoration. No live account or remote API call was used.

### Coverage Gaps
None.

<a id="round-5"></a>

## Round 5

[Implementation response](implementation.md#response-5)

### Verdict
**FAIL** — The review identified two separate gaps at startup and in same-registration model selection.

### Scope
- Default selector, incremental since sha256:d29da5f7bf644937f63835d23c83426f484d9fc668ee4cfc87c29548a5a5305c review, reviewer decision mode. Branch `2026-1218-012745-tui-llm-onboarding` in `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1218-012745-tui-llm-onboarding`, HEAD and origin/main merge base `a637277002537089fbdf484e4eb98ed70dfd254c`. No commit selector or added focus.
- Explicit feature `.codexspec/specs/2026-1218-012745-tui-llm-onboarding`. The complete inventory has 53 entries (24 modified, 29 untracked, zero committed or staged). Reviewed 51. Withheld only `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md` and `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md` for separate archive validation.
- `codexspec-process-records-v1` projection `sha256:af9794f87fc49b756ff77a75a14cbb002bdeec4a3692fc9d8fb1d275b282af4a`. Evidence at `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-af9794f87fc49b756ff77a75a14cbb002bdeec4a3692fc9d8fb1d275b282af4a`.
- Isolated primary onboarding_p5 and independent authorization and trust specialist onboarding_s5 completed two partitions covering launch, activation, input, credentials and documentation. Reviewed six changed entries plus the full affected scope of 51 retained entries. Traced unconfigured launches through effort validation. Checked registration reuse, catalog coverage, direct selection and promotion. Checked command dispatch, blocked history, active state, cancellation and release. Checked all contracts, test assertions, instructions and artifact consistency. The specialist inspected protected credentials, authorization, redirects, recovery, alias identities, settings shapes and the billing implications of saved selection.
- LOG and BUS cover precedence, billing and explicit default selection. SEC covers login grants, secret handling, file aliases and command output. CON and Go cover publication, cancellation and run snapshots. ROB covers malformed inputs and storage failure. PER covers bounded local work and catalog access. MAI covers current package responsibilities. All applicable checks completed. No new dependency or build contract, web framework or other language runtime was introduced.

### Findings
- [F-038][P2] cmd/vulpine/main.go:118 — Effort validation assumes a selected protocol at launch. A clean interactive launch supplies a valid effort such as high or auto. The editor exits with an unsupported empty protocol error. RC1. Reviewed no-model discovery, configured validation, future selection and unattended failures.
- [F-039][P2] cmd/vulpine/connections.go:451 — Grouping by registration hides valid named model profiles. Two profiles for one account differ in image capability or name. The picker cannot select or promote the second saved connection. RC2. Distinct accounts and ordinary providers retain separate rows. Incomplete aliases are excluded.

#### Maintenance Suggestions
- [M-003] internal/settings/keys_test.go:117 — Literal vault prefixes cause source files to match whole-store protection. Construct the fixtures with the shared header. Tests stay inspectable by the built-in tools. Lines 117 and 189 include the raw marker recognized by ContainsStore. Retain exact fixture bytes and all production protections.

### Requirements Coverage
Complete. All 12 confirmed entries are assessed across REQ-001 through REQ-010 and NFR-001 through NFR-002. All nine incoming obligations were independently verified. Fresh scenarios expose the missing protocol and profile grouping issues.

### Verification Summary
- git diff --check, go test ./..., go vet ./... and go test -race ./... exited 0 in both the workspace and isolated mirror. Mirror digests remained stable.
- The terminal flow passed under an empty home with the local server. The standard launch did not supply an effort flag.

### Coverage Gaps
None.

<a id="round-6"></a>

## Round 6

[Implementation response](implementation.md#response-6)

### Verdict
**FAIL** — A short terminal can hide information needed to approve a connection action.

### Scope
- Default selector, incremental since sha256:af9794f87fc49b756ff77a75a14cbb002bdeec4a3692fc9d8fb1d275b282af4a review, reviewer decision mode. Branch `2026-1218-012745-tui-llm-onboarding` in `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1218-012745-tui-llm-onboarding`, HEAD and origin/main merge base `a637277002537089fbdf484e4eb98ed70dfd254c`. No commit selector or added focus.
- Explicit feature `.codexspec/specs/2026-1218-012745-tui-llm-onboarding`. The complete inventory has 53 entries (24 modified, 29 untracked, zero committed or staged). Reviewed 51. Withheld only `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md` and `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md` for separate archive validation.
- `codexspec-process-records-v1` projection `sha256:2650867693338b94c967b0e49df3300d4dd675c3ef2e8e438e9ff1df24855830`. Evidence at `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-2650867693338b94c967b0e49df3300d4dd675c3ef2e8e438e9ff1df24855830`.
- Isolated primary onboarding_p6 and independent authorization and trust specialist onboarding_s6 completed two partitions covering launch, activation, input, credentials and documentation. Traced four deltas and the full affected scope of 51 entries. Reviewed effort validation, interaction detection, discovery order, override handling and all unattended consumers. Checked account aliases, selected route, promotion, run snapshots, provider identity and downstream capability use. Checked keyboard routing, history and result delivery at ordinary dimensions. Checked the twelve specification items, six acceptance criteria, nine tasks, all localized README editions and package contracts. The specialist verified account catalogs, charging, vault permissions, redirects, error recovery, authorization status and constrained terminal dimensions. The primary reported no defects. The combined result admits the specialist's short-window case.
- LOG and BUS cover precedence, billing and explicit default selection. SEC covers login grants, secret handling, file aliases and command output. CON and Go cover publication, cancellation and run snapshots. ROB covers malformed inputs and storage failure. PER covers bounded local work and catalog access. MAI covers current package responsibilities. All applicable checks completed. No new dependency or build contract, web framework or other language runtime was introduced.

### Findings
- [F-040][P2] internal/tui/connection_dialog.go:337 — Height clipping hides the selected action and billing warning. A terminal is shortened to seven rows while the default offer or logout selector is active. Enter can approve an invisible billable choice or delete an unseen login. RC1. Compared default, model, login, removal and resizing with the fourteen-row scrolling fixture. The generic overlay preserves its ends and loses the middle.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries are assessed across REQ-001 through REQ-010 and NFR-001 through NFR-002. Both incoming obligations and M-003 were verified. The additional issue affects visible approval of global defaults and login removal.

### Verification Summary
- git diff --check, go test ./..., go vet ./... and go test -race ./... exited 0 in the feature workspace and isolated mirror. Mirror source and status digests matched.
- The real terminal exercise passed through high-effort entry and auto-effort resume. The fixture used 125 columns and 36 rows.

### Coverage Gaps
None.

<a id="round-7"></a>

## Round 7

[Implementation response](implementation.md#response-7)

### Verdict
**FAIL** — A supplied empty route flag can admit unintended discovery.

### Scope
- Default selector, incremental since sha256:2650867693338b94c967b0e49df3300d4dd675c3ef2e8e438e9ff1df24855830 review, reviewer decision mode. Branch `2026-1218-012745-tui-llm-onboarding` in `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1218-012745-tui-llm-onboarding`, HEAD and origin/main merge base `a637277002537089fbdf484e4eb98ed70dfd254c`. No commit selector or added focus.
- Explicit feature `.codexspec/specs/2026-1218-012745-tui-llm-onboarding`. The complete inventory has 53 entries (24 modified, 29 untracked, zero committed or staged). Reviewed 51. Withheld only `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md` and `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md` for separate archive validation.
- `codexspec-process-records-v1` projection `sha256:3405131335048b437195d2901d6fdd7d6cb186a91676835630662f0e279b8a35`. Evidence at `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-3405131335048b437195d2901d6fdd7d6cb186a91676835630662f0e279b8a35`.
- Isolated primary onboarding_p7 and independent authorization and trust specialist onboarding_s7 completed two partitions covering launch, activation, input, credentials and documentation. Checked four changes, 51 retained entries and explicit flag handling in discovery and unattended modes. Traced selection, activation, defaults and run lifetime. Verified small-window and resized cards share geometry with Enter and allow cancellation. Reviewed all confirmed contracts and test and documentation evidence. The specialist verified the charge disclosure at minimum width, removal and login confirmation boundaries, credential identity, redaction, persistence and concurrency. No further specialist findings.
- LOG and BUS cover precedence, billing and explicit default selection. SEC covers login grants, secret handling, file aliases and command output. CON and Go cover publication, cancellation and run snapshots. ROB covers malformed inputs and storage failure. PER covers bounded local work and catalog access. MAI covers current package responsibilities. All applicable checks completed. No new dependency or build contract, web framework or other language runtime was introduced.

### Findings
- [F-041][P2] cmd/vulpine/discovery.go:33 — An explicitly empty connection flag is indistinguishable from no override. The command supplies -protocol= or expands an empty profile variable while a preset key exists. An unintended provider can be chosen for a later billable prompt. RC1. Traced seven string flags, environment lookup and the interactive and unattended paths. Automatic discovery occurs only in the interactive branch.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries are assessed across REQ-001 through REQ-010 and NFR-001 through NFR-002. R6-O1 independently verified by both reviewers. Additional override case affects CON-001 and REQ-002.

### Verification Summary
- git diff --check, go test ./..., go vet ./... and go test -race ./... exited 0 in the workspace and isolated mirror. Source digests matched.
- The local compiled PTY flow passed including high effort, authentication and auto-effort resume. No live account or provider was used.

### Coverage Gaps
None.

<a id="round-8"></a>

## Round 8

[Implementation response](implementation.md#response-8)

### Verdict
**FAIL** — The terminal can accept cancellation while a connection change still proceeds.

### Scope
- Default selector, incremental since sha256:3405131335048b437195d2901d6fdd7d6cb186a91676835630662f0e279b8a35 review, reviewer decision mode. Branch `2026-1218-012745-tui-llm-onboarding` in `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1218-012745-tui-llm-onboarding`, HEAD and origin/main merge base `a637277002537089fbdf484e4eb98ed70dfd254c`. No commit selector or added focus.
- Explicit feature `.codexspec/specs/2026-1218-012745-tui-llm-onboarding`. The complete inventory has 53 entries (24 modified, 29 untracked, zero committed or staged). Reviewed 51. Withheld only `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md` and `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md` for separate archive validation.
- `codexspec-process-records-v1` projection `sha256:761be207fa69e9805e77025abe742d480fab3fd4ff133b02785a5fbd0c051f44`. Evidence at `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-761be207fa69e9805e77025abe742d480fab3fd4ff133b02785a5fbd0c051f44`.
- Isolated primary onboarding_p8 and independent authorization and trust specialist onboarding_s8 completed two partitions covering launch, activation, input, credentials and documentation. Validated two changes and all 51 retained entries, their SHA-256 digests and file modes. Checked seven explicit connection arguments across launch modes. Traced switching, credential removal, same-name models and isolation of active runs. Inspected local input, history and protection against automatic replay. Checked the confirmed requirements, command examples, test coverage and four README editions. The specialist verified empty arguments, credential masking, storage, endpoint binding, redirects, redaction, account identity and revocation. The primary found no defects. The specialist identified a pre-commit cancellation case affecting the default and active choice.
- LOG and BUS cover precedence, billing and explicit default selection. SEC covers login grants, secret handling, file aliases and command output. CON and Go cover publication, cancellation and run snapshots. ROB covers malformed inputs and storage failure. PER covers bounded local work and catalog access. MAI covers current package responsibilities. All applicable checks completed. No new dependency or build contract, web framework or other language runtime was introduced.

### Findings
- [F-042][P2] cmd/vulpine/connections.go:179 — Cancellation can be lost during preparation for publication. Esc arrives while resolving a saved credential for a global default or reading effort for a model change. The next automated job or session prompt can use a different billing source despite cancellation. RC1. Default resolution and direct or picked selection do work after their last context check. Profile creation checks before saving. Confirmed logout is non-cancellable and committed outcomes must remain visible.

#### Maintenance Suggestions
- [M-004] cmd/vulpine/main.go:590 — The old saveSelectedModel helper is only used by TestPlanGuardProfileRebind. Exercise the actual default action for successful and rejected account rebinding and remove the unused production helper. The regression would protect the actual persistence path. cmd/vulpine/chatgpt_test.go:68 and :76 are the only callers. The default command in cmd/vulpine/connections.go:164 implements the production check. Retain session-only selection and the registration identity requirement for deliberate default changes.

### Requirements Coverage
Complete. All 12 confirmed entries are assessed across REQ-001 through REQ-010 and NFR-001 through NFR-002. R7-O1 was independently verified by both reviewers. A distinct cancellation window remains before publication.

### Verification Summary
- git diff --check, go test ./..., go vet ./... and go test -race ./... exited 0 in both the feature workspace and the isolated mirror. The mirror digests matched.
- An uncached run passed all 31 named scenarios. The compiled terminal passed 14 invalid-flag probes and the custom login, explicit send, logout and resume exercise. No external account was used.

### Coverage Gaps
None.

<a id="round-9"></a>

## Round 9

[Implementation response](implementation.md#response-9)

### Verdict
**PASS** — The incremental assessment verified cancellation before publication and preserved committed outcomes.

### Scope
- Default selector, incremental since sha256:761be207fa69e9805e77025abe742d480fab3fd4ff133b02785a5fbd0c051f44 review, reviewer decision mode. Branch `2026-1218-012745-tui-llm-onboarding` in `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1218-012745-tui-llm-onboarding`, HEAD and origin/main merge base `a637277002537089fbdf484e4eb98ed70dfd254c`. No commit selector or added focus.
- Explicit feature `.codexspec/specs/2026-1218-012745-tui-llm-onboarding`. The complete inventory has 53 entries (24 modified, 29 untracked, zero committed or staged). Reviewed 51. Withheld only `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md` and `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md` for separate archive validation.
- `codexspec-process-records-v1` projection `sha256:fce6090a605af3c971da796fd79568598c8126e5f972554734a4c3eca2c3a926`. Evidence at `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-fce6090a605af3c971da796fd79568598c8126e5f972554734a4c3eca2c3a926`.
- Isolated primary onboarding_p9 and independent authorization and trust specialist onboarding_s9 completed two partitions covering launch, activation, input, credentials and documentation. Verified six changed entries and all 51 retained digests and modes. Traced interactive and unattended resolution. Checked publication under the run lock, account identity on promotion and the saved login outcome when activation is cancelled. Checked pending cancellation, shutdown, receipt delivery, prompt retention and the distinction between a dismissed action and a completed change. Verified the twelve requirements, seven review dimensions, Go semantics, documentation and regression evidence. The specialist reviewed explicit inputs, unattended routing, account and billing identity, run admission, blocked prompts, masked keys, endpoint binding, aliases and revocation. Both reviewers verified the last pre-commit checks and preservation of completed saves.
- LOG and BUS cover precedence, billing and explicit default selection. SEC covers login grants, secret handling, file aliases and command output. CON and Go cover publication, cancellation and run snapshots. ROB covers malformed inputs and storage failure. PER covers bounded local work and catalog access. MAI covers current package responsibilities. All applicable checks completed. No new dependency or build contract, web framework or other language runtime was introduced.

### Findings
None.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries are assessed across REQ-001 through REQ-010 and NFR-001 through NFR-002. R8-O1 and M-004 verified. The registration test uses production promotion. Ordinary selection stays session-only. No follow-up remains.

### Verification Summary
- The feature workspace passed git diff --check, go test ./..., go vet ./... and go test -race ./..., including a separate uncached run of all 31 named scenarios.
- The initial isolated race suite hit the 500 ms limit in TestModelEscCancelsRunningBangCommand. Without any changes, 15 focused race runs passed and the full tests, vet and race suite exited 0. The mirror source digests matched across attempts.
- Compiled loopback exercises covered login, prompt recovery, explicit send, logout, resume and the effect of deliberate default promotion on a separate print process. No live accounts were used.

### Coverage Gaps
None.

<a id="round-10"></a>

## Round 10

[Implementation response](implementation.md#response-10)

### Verdict
**FAIL** — The complete review found remaining credential lifetime and configuration conflicts.

### Scope
- Default selector, complete review, reviewer decision mode. Branch `2026-1218-012745-tui-llm-onboarding` in `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1218-012745-tui-llm-onboarding`, HEAD and origin/main merge base `a637277002537089fbdf484e4eb98ed70dfd254c`. No commit selector or added focus.
- Explicit feature `.codexspec/specs/2026-1218-012745-tui-llm-onboarding`. The complete inventory has 53 entries (24 modified, 29 untracked, zero committed or staged). Reviewed 51. Withheld only `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md` and `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md` for separate archive validation.
- `codexspec-process-records-v1` projection `sha256:fce6090a605af3c971da796fd79568598c8126e5f972554734a4c3eca2c3a926`. Evidence at `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-fce6090a605af3c971da796fd79568598c8126e5f972554734a4c3eca2c3a926`.
- Isolated primary onboarding_p10 and independent authorization and trust specialist onboarding_s10 completed two partitions covering launch, activation, input, credentials and documentation. Reviewed the complete inventory and verified all 51 retained digests. Traced startup including CLI and environment interactions and unattended consumers. Traced selection, publication, account renewal, concurrent default changes, session retention and request admission. Checked input, history, login, logout, provider switching and behavior on authorization rejection. Checked REQ-001 through REQ-010, NFR-001 and NFR-002, T001 through T009, tests and four instruction languages. The specialist traced stored key identity, normalization and revocation across processes, catalog authorization failure, concurrent and unattended tasks, cancellation, errors and privacy. Both reviewers identified the active grant loss.
- LOG and BUS cover precedence, billing and explicit default selection. SEC covers login grants, secret handling, file aliases and command output. CON and Go cover publication, cancellation and run snapshots. ROB covers malformed inputs and storage failure. PER covers bounded local work and catalog access. MAI covers current package responsibilities. All applicable checks completed. No new dependency or build contract, web framework or other language runtime was introduced.

### Findings
- [F-043][P1] cmd/vulpine/tui_runtime.go:477 — An idle terminal keeps a cached stored API key after removal in another process. Two terminals use the same key reference and one signs out. Future submissions in the other terminal may still incur charges using the removed login. RC1. Fresh resolution checks the key. Cached clients can outlive it. Traced prompts, direct selection, scenarios, fork, compaction, Autodev and long-lived unattended consumers.
- [F-044][P2] cmd/vulpine/connections.go:503 — A terminal grant rejection does not invalidate the active model. The live catalog refresh removes the active ChatGPT authorization and a status check confirms the loss. Further prompts can run hooks with an unusable connection and a first usable API login may be treated as an additional one. RC2. Both reviewers traced direct and picker requests, reused and renewed logins, cancellation, unrelated grants, transient catalog errors and removal.
- [F-045][P2] cmd/vulpine/connections.go:169 — The global default confirmation loses its original settings snapshot. A second terminal changes the shared model while the first terminal is showing the default offer. A stale confirmation can silently overwrite the newer shared model. RC3. The selection and logout menus bind requests to displayed snapshots. Default resolution replaces the saved model before comparing and Save only detects changes after a second load.
- [F-046][P2] cmd/vulpine/discovery.go:32 — Whitespace in an explicit environment override is erased before discovery. A nonempty whitespace-only VULPINE_LLM_PROVIDER is supplied alongside an available preset key. Interactive discovery may choose an unintended billing source. RC4. Compared seven explicit environment values with higher priority flags, preset variables and noninteractive resolution. The case concerns observable whitespace.
- [F-047][P2] internal/llmconfig/config.go:180 — Stored key checks compare raw protocol and endpoint text. A saved login uses a mixed-case protocol override or surrounding whitespace in an otherwise identical URL. A valid connection is rejected and discovery may choose another account. RC5. Compared CLI, environment and settings inputs for both API adapters. Resolved routes normalize the protocol and trim the URL. Protected key lookup uses the raw profile.

#### Maintenance Suggestions
- [M-005] internal/settings/strict.go:66 — Strict validation and the profile writer list the same provider fields independently. Use one list of known provider names for alias removal and validation. Future fields can be kept consistent in both operations. internal/settings/strict.go:66 and internal/settings/settings.go:560 list the same nine names. Preserve case-insensitive aliases and unknown extensions.

### Requirements Coverage
Complete. All 12 confirmed entries are assessed across REQ-001 through REQ-010 and NFR-001 through NFR-002. Outstanding cases affect selection after credential removal, protection against conflicting saves, and explicit inputs. The review distinguishes terminal authorization loss from a temporary transport failure.

### Verification Summary
- The workspace and independently built mirror passed git diff --check, go test ./..., go vet ./... and go test -race ./... on the same source projection. Mirror digests matched before and after checks.
- Uncached named scenarios and loopback terminal checks passed. The newly identified cases include independent long-lived processes and concurrent settings changes outside the original smoke test. No real account was used.

### Coverage Gaps
None.

<a id="round-11"></a>

## Round 11

[Implementation response](implementation.md#response-11)

### Verdict
**FAIL** — A busy command path and an exported empty override can bypass the new checks. Subscription continuity requires verification.

### Scope
- Default selector, incremental since sha256:fce6090a605af3c971da796fd79568598c8126e5f972554734a4c3eca2c3a926 review, reviewer decision mode. Branch `2026-1218-012745-tui-llm-onboarding` in `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1218-012745-tui-llm-onboarding`, HEAD and origin/main merge base `a637277002537089fbdf484e4eb98ed70dfd254c`. No commit selector or added focus.
- Explicit feature `.codexspec/specs/2026-1218-012745-tui-llm-onboarding`. The complete inventory has 62 entries (30 modified, 32 untracked, zero committed or staged). Reviewed 60. Withheld only `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md` and `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md` for separate archive validation.
- `codexspec-process-records-v1` projection `sha256:eeb36dca08fadcdf4da939aa23449cbefa1aca6e88deb6f7fa7c453d4c7104e4`. Evidence at `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-eeb36dca08fadcdf4da939aa23449cbefa1aca6e88deb6f7fa7c453d4c7104e4`.
- Isolated primary onboarding_p11 and independent authorization and trust specialist onboarding_s11 completed two partitions covering launch, activation, input, credentials and documentation. Reviewed 43 changes and the entire retained scope of 60 entries, including command and service task admission. Traced login removal, account-specific retirement, ongoing tasks and global offer binding. Checked ordinary and file-based commands, queue, fork, cancellation and local Shell execution. Checked the updated scope including the service task clarification, all specifications, task coverage, guidance and tests. The specialist reviewed account identity, protected stores, aliases, local revocation, provider selection, cancellation, billing and concurrent work. Both reviewers identified the busy command path. The specialist also found the exported empty variable case.
- LOG and BUS cover precedence, billing and explicit default selection. SEC covers login grants, secret handling, file aliases and command output. CON and Go cover publication, cancellation and run snapshots. ROB covers malformed inputs and storage failure. PER covers bounded local work and catalog access. MAI covers current package responsibilities. All applicable checks completed. No new dependency or build contract, web framework or other language runtime was introduced.

### Findings
- [F-048][P1] internal/tui/model.go:2835 — A file-based prompt command can start while a local command bypasses the login check. Another terminal removes the current key during a local shell command and the user submits an installed prompt command. Inline work or a fork may run hooks and call a provider using the deleted login. RC1. Both reviewers traced command preparation during shell execution. Ordinary queued prompts recheck at dispatch. Scenarios, compaction and Autodev have busy guards.
- [F-049][P2] cmd/feishu/runtime_execution.go:65 — An admitted subscription task may lose access on its next model turn. A second terminal signs out of ChatGPT while a tool is running between two responses. A later model turn in the same task may fail because the registration is no longer signed in. RC2. The primary traced both service factories and the per-request token lookup, local clearing even when remote revocation fails, and differences between captured API keys and renewable grants. The specialist verified no replacement of prepared clients.
- [F-050][P2] internal/llmconfig/config.go:111 — An exported zero-length override can be mistaken for an absent variable. VULPINE_LLM_PROVIDER is explicitly exported as an empty string while a preset key is present. An interactive terminal can select an unexpected provider. RC3. The specialist traced all seven settings through os.Getenv, compared unset variables and observable whitespace, and checked the higher-priority command line.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries are assessed across REQ-001 through REQ-010 and NFR-001 through NFR-002. R10-O2 through R10-O5 and M-005 were verified. R10-O1 remains open for the additional task cases.

### Verification Summary
- git diff --check, go test ./..., go vet ./... and go test -race ./... passed in the workspace and the isolated mirror. Mirror source digests matched.
- All 34 named scenarios passed without the test cache. Two terminal processes verified stale default rejection and credential removal in another window. The terminal was idle at the next submission. No live account or external endpoint was used.

### Coverage Gaps
None.

<a id="round-12"></a>

## Round 12

[Implementation response](implementation.md#response-12)

### Verdict
**FAIL** — A rejected menu action loses its arguments. The unattended resolver still discards a configured empty override.

### Scope
- Default selector, incremental since sha256:eeb36dca08fadcdf4da939aa23449cbefa1aca6e88deb6f7fa7c453d4c7104e4 review, reviewer decision mode. Branch `2026-1218-012745-tui-llm-onboarding` in `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1218-012745-tui-llm-onboarding`, HEAD and origin/main merge base `a637277002537089fbdf484e4eb98ed70dfd254c`. No commit selector or added focus.
- Explicit feature `.codexspec/specs/2026-1218-012745-tui-llm-onboarding`. The complete inventory has 62 entries (30 modified, 32 untracked, zero committed or staged). Reviewed 60. Withheld only `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md` and `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md` for separate archive validation.
- `codexspec-process-records-v1` projection `sha256:a059e3f0d3352739f001d76ac186a5399273ba3eb54d8d8e2539d90060cad77f`. Evidence at `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-a059e3f0d3352739f001d76ac186a5399273ba3eb54d8d8e2539d90060cad77f`.
- Isolated primary onboarding_p12 and independent authorization and trust specialist onboarding_s12 completed two partitions covering launch, activation, input, credentials and documentation. Reviewed seven changed entries and the 60 retained entries, including process variable presence, CLI priority, service checks and task admission. Traced selection, logout, activation, subscription revocation and per-request authentication. Traced inline and fork work, shell commands, input recall, typed and selected scenario submission. Checked confirmed scope, prior authorization decisions, task evidence and operator instructions. The specialist covered login identity, private storage and aliases, endpoint binding, diagnostics, billing, cancellation, concurrent changes and service consumers. Both reviewers identified the selected scenario path.
- LOG and BUS cover precedence, billing and explicit default selection. SEC covers login grants, secret handling, file aliases and command output. CON and Go cover publication, cancellation and run snapshots. ROB covers malformed inputs and storage failure. PER covers bounded local work and catalog access. MAI covers current package responsibilities. All applicable checks completed. No new dependency or build contract, web framework or other language runtime was introduced.

### Findings
- [F-051][P2] internal/tui/scenarios.go:211 — A rejected scenario submission traps the argument editor and loses the draft on escape. A user selects a scenario and edits JSON before another terminal removes that login. The login action is inaccessible until cancellation discards the arguments. History recall cannot recover them. RC1. Both reviewers compared menu-selected skills and workflows with typed scenario commands, regular messages, inline and fork prompts. Only the selected editor bypasses normal input history.
- [F-052][P2] cmd/vulpine/discovery.go:22 — An explicitly empty unattended override can still select a saved credential. A default was saved with an API key reference and VULPINE_LLM_API_KEY is exported as an empty value before exec. A script can use the saved key and incur charges despite invalid explicit input. RC2. The primary traced all seven overrides through exec, print, Autodev, Feishu, AgentOps and bench. The specialist identified the previous empty-string convention. The configured reference path is new. The existing first-run test covers only the no-configuration diagnostic.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries are assessed across REQ-001 through REQ-010 and NFR-001 through NFR-002. R10-O1, R11-O1 and R11-O2 were verified. The interactive portion of R11-O3 was verified. The newly supported saved key path leaves the unattended case unresolved.

### Verification Summary
- git diff --check, go test ./..., go vet ./... and go test -race ./... passed in the workspace and the isolated mirror. The mirror source digests matched.
- All 34 named cases passed uncached. Terminal probes exercised seven exported empty interactive overrides, setup, explicit submission, resume, concurrent default changes and logout. A simulated ChatGPT stream remained readable after unconfirmed revocation while a new request failed locally. No live provider was used.

### Coverage Gaps
None.

<a id="round-13"></a>

## Round 13

[Implementation response](implementation.md#response-13)

### Verdict
**FAIL** — A saved connection without a default lacks actionable guidance and malformed settings can still reach a stored key during unattended launch.

### Scope
- Default selector, incremental since sha256:a059e3f0d3352739f001d76ac186a5399273ba3eb54d8d8e2539d90060cad77f review, reviewer decision mode. Branch `2026-1218-012745-tui-llm-onboarding` in `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1218-012745-tui-llm-onboarding`, HEAD and origin/main merge base `a637277002537089fbdf484e4eb98ed70dfd254c`. No commit selector or added focus.
- Explicit feature `.codexspec/specs/2026-1218-012745-tui-llm-onboarding`. The complete inventory has 70 entries (38 modified, 32 untracked, zero committed or staged). Reviewed 68. Withheld only `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md` and `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md` for separate archive validation.
- `codexspec-process-records-v1` projection `sha256:176d09f290a40b8115a8f84de17bb7f197ec66b81873dcc9ee23d6607931595e`. Evidence at `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-176d09f290a40b8115a8f84de17bb7f197ec66b81873dcc9ee23d6607931595e`.
- Isolated primary onboarding_p13 and independent authorization and trust specialist onboarding_s13 completed two partitions covering launch, activation, input, credentials and documentation. Reviewed 24 changed entries and 68 retained entries. Traced explicit variables, saved defaults, launch modes, service admission and command-line errors. Checked activation, model changes, credential removal and account-specific requests during existing runs. Verified argument recovery in scenario menus, ordinary history, aliases, cancellation and prompt commands. Checked confirmed requirements, task evidence, operator guidance and the four README editions. The specialist covered saved profiles, endpoint identity, redirect handling, file permissions, credential masking, cancellation, default confirmation, admission, removal and run isolation.
- LOG and BUS cover precedence, billing and explicit default selection. SEC covers login grants, secret handling, file aliases and command output. CON and Go cover publication, cancellation and run snapshots. ROB covers malformed inputs and storage failure. PER covers bounded local work and catalog access. MAI covers current package responsibilities. All applicable checks completed. No new dependency or build contract, web framework or other language runtime was introduced.

### Findings
- [F-053][P3] internal/llmresolve/resolve.go:34 — An unattended launch with saved connections and no default reports a missing protocol. Login creates a complete connection but the user keeps the current empty global default and then invokes exec without a provider. The message suggests a field is missing and gives no way to select the existing connection. RC1. The primary traced saved connections with no default separately from incomplete profiles and truly empty settings through exec, print, Autodev, the benchmark and both services.
- [F-054][P2] internal/llmresolve/resolve.go:14 — Unattended resolution can spend a stored key from malformed settings. A saved default with an API key reference contains a JSON null authentication field or invalid UTF-8 in the model. The tolerant reader converts the damaged field to an accepted value and a paid request can proceed. RC2. The specialist traced all unattended and service consumers through shared settings resolution. The interactive path rejects both corrupt inputs and the external wizard has separate recovery behavior.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries are assessed across REQ-001 through REQ-010 and NFR-001 through NFR-002. R12-O1, R12-O2 and R11-O3 were independently verified.

### Verification Summary
- git diff --check, go test ./..., go vet ./... and go test -race ./... passed in the workspace and isolated mirror. The mirror digests matched.
- All 34 named cases passed uncached. A compiled program with saved credentials rejected 28 explicit empty override cases before HTTP. An ordinary print control succeeded. Setup, history, cross-window logout and concurrent promotion checks passed.

### Coverage Gaps
None.

<a id="round-14"></a>

## Round 14

[Implementation response](implementation.md#response-14)

### Verdict
**FAIL** — A repeated JSON member allows the precheck and the typed reader to disagree about which settings are present.

### Scope
- Default selector, incremental since sha256:176d09f290a40b8115a8f84de17bb7f197ec66b81873dcc9ee23d6607931595e review, reviewer decision mode. Branch `2026-1218-012745-tui-llm-onboarding` in `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1218-012745-tui-llm-onboarding`, HEAD and origin/main merge base `a637277002537089fbdf484e4eb98ed70dfd254c`. No commit selector or added focus.
- Explicit feature `.codexspec/specs/2026-1218-012745-tui-llm-onboarding`. The complete inventory has 70 entries (38 modified, 32 untracked, zero committed or staged). Reviewed 68. Withheld only `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md` and `.codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md` for separate archive validation.
- `codexspec-process-records-v1` projection `sha256:583bcb4d383dd77416de3b64246d350f80ca0e47f25ac3d364e2127d07f0e51a`. Evidence at `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-583bcb4d383dd77416de3b64246d350f80ca0e47f25ac3d364e2127d07f0e51a`.
- Isolated primary onboarding_p14 and independent authorization and trust specialist onboarding_s14 completed two partitions covering launch, activation, input, credentials and documentation. Verified 68 retained entries, including the two changed files, missing default guidance, inline profiles and all process entry points. Reviewed login changes, model switching, task preparation, continued work and ChatGPT authorization. Reviewed command admission, rejected input and editor history. Checked documentation, requirements and test evidence. The specialist covered credential stores and aliases, endpoint binding, redirects, output protection, billing, cancellation and task isolation. Both reviewers traced how a merged settings document can hide an invalid field.
- LOG and BUS cover precedence, billing and explicit default selection. SEC covers login grants, secret handling, file aliases and command output. CON and Go cover publication, cancellation and run snapshots. ROB covers malformed inputs and storage failure. PER covers bounded local work and catalog access. MAI covers current package responsibilities. All applicable checks completed. No new dependency or build contract, web framework or other language runtime was introduced.

### Findings
- [F-055][P2] internal/settings/strict.go:119 — A repeated object in settings can hide a malformed authentication field. A settings merge leaves a saved profile with null authentication under the first llm member and the default selection in another llm member. Validation sees only the last object. Typed decoding merges both, allowing launch to use the saved key despite the invalid field. RC1. Both reviewers confirmed this for repeated llm and providers objects and traced interactive and unattended resolution, service launch and strict reads before writes. Existing case aliases require separate compatibility checks.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries are assessed across REQ-001 through REQ-010 and NFR-001 through NFR-002. R13-O1 was verified. Ordinary damaged settings and read failures were covered. R13-O2 remains open for repeated JSON members.

### Verification Summary
- git diff --check, go test ./..., go vet ./... and go test -race ./... passed in the workspace and isolated mirror. The mirror digests matched.
- All 34 named cases passed uncached. The wizard package passed. Compiled probes verified selection guidance, 28 empty overrides, a single null field on four commands, explicit submission, session restore and conflicting confirmation in a second process.

### Coverage Gaps
None.

<a id="round-15"></a>

## Round 15

[Implementation response](implementation.md#response-15)

### Verdict
**FAIL** — Login can alter effective permissions and connection dialogs omit the active permission warning.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:583bcb4d383dd77416de3b64246d350f80ca0e47f25ac3d364e2127d07f0e51a, reviewer decision mode.
- Full feature inventory of 70 entries, 38 modified and 32 new. No staged or committed changes. Reviewed all 68 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:de4996dbc6f10a869584fd63a10099b6d348629e79bff871cd4d923326862a1c. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-de4996dbc6f10a869584fd63a10099b6d348629e79bff871cd4d923326862a1c.
- Isolated primary onboarding_p15 and independent authorization/trust specialist onboarding_s15 completed five stages over the application and credential partitions. Both reviewers checked the 68 retained entries, including five changed paths and the strict reader on interactive and unattended entry points. The primary traced model changes, task admission and previously admitted work. The specialist compared connection cards with existing permission and session overlays. Both traced raw preferences through login, typed settings and subsequent startup. The primary assessed documentation, tests and the wizard boundary. The specialist checked endpoint binding, removal, masking, cost confirmation and cancellation.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-056][P1] internal/settings/strict.go:92 — Case variants of the TUI object can change permissions after login. The typed reader retains the last TUI object. Saving a login sorts the keys and can change which object wins. Restart can activate remembered Full Access without a permission action or accept a hidden malformed preference. RC1. Both reviewers traced the deferred TUI parse through login and restart. Exact repeats are rejected. Historical LLM branches use a different merge rule.
- [F-057][P3] internal/tui/view.go:179 — Connection dialogs hide the persistent Full Access warning. Opening a connection dialog returns early from View. The effective permission warning disappears even when the terminal has space. RC2. The specialist traced login, selection, logout and cost confirmation through the common renderer and compared existing overlays against permission DEC-022.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R14-O1 unresolved. Repeated exact names now fail. Alternate spellings of the TUI object remain ambiguous. R13-O2 unresolved. A damaged earlier TUI object can be ignored during launch.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed. Mirror digests matched.
- All 34 named tests passed uncached, as did the standalone wizard. Compiled terminal and loopback checks covered startup, recovery, resubmission, overrides, invalid repeated fields, concurrent selection and logout.

### Coverage Gaps
None.

<a id="round-16"></a>

## Round 16

[Implementation response](implementation.md#response-16)

### Verdict
**FAIL** — A successful preference or login save can make later launches fail.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:de4996dbc6f10a869584fd63a10099b6d348629e79bff871cd4d923326862a1c, reviewer decision mode.
- Full feature inventory of 71 entries, 38 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 69 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:81ec9c1c1c8641db60e3a874f8aabf45b47d078b9c258376b83108a8ce5f143c. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-81ec9c1c1c8641db60e3a874f8aabf45b47d078b9c258376b83108a8ce5f143c.
- Isolated primary primary16 and independent authorization/trust specialist specialist16 completed five stages over the application and credential partitions. The primary checked 69 retained entries including nine changed or new paths, strict startup and the standalone wizard. The reviewers traced future task selection and logout in the terminal and both services. The primary verified explicit resubmission, dialog bounds, permission warnings and keyboard admission. Both reviewers compared TUI field identity in the validator, deferred reader and writer. The primary checked the four README editions, task traceability and existing examples. The specialist assessed permission handling, login and preference persistence, credentials and service admission.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-058][P2] internal/settings/strict.go:90 — An unrelated save can produce unreadable TUI preferences. The validator folds the case of direct TUI fields, but the reader and writer use exact map keys. Saving a theme beside Theme or promoting a legacy permission beside Permission_Mode adds a second spelling. Save succeeds and later interactive and unattended launches reject the resulting file. RC1. Both reviewers checked theme, status line, permission mode and acknowledgment. The outer TUI object and nested legacy permissions are decoded differently.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R15-O1 unresolved. Top-level TUI aliases are covered. Saving direct preference fields can still make the next strict load fail. R15-O2 verified. The warning reserves a row and Enter shares the rendering size check. TestConnectionWarning and TestSmallConnectionViewport cover resizing. R14-O1 verified. Token validation rejects repeated names and hidden nulls before typed decoding. The credential, legacy LLM and extension controls passed. R13-O2 verified. All unattended consumers use the strict reader before credential resolution. Invalid files, omitted authentication and the separate wizard are covered.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- The wizard and 34 named cases passed uncached. Loopback and terminal probes exercised case variants, empty overrides, manual resubmission, resume, selection conflicts and logout. One initial benchmark deadline expired. Ten focused race repetitions and the full rerun passed unchanged.

### Coverage Gaps
None.

<a id="round-17"></a>

## Round 17

[Implementation response](implementation.md#response-17)

### Verdict
**FAIL** — An appearance change can overwrite a newer permission choice and conflicting credential references can silently select another login.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:81ec9c1c1c8641db60e3a874f8aabf45b47d078b9c258376b83108a8ce5f143c, reviewer decision mode.
- Full feature inventory of 71 entries, 38 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 69 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:c4bd81180b2dd411df690997da53ed3c8954ac276eb32e67a75bcbba48e925e7. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-c4bd81180b2dd411df690997da53ed3c8954ac276eb32e67a75bcbba48e925e7.
- Isolated primary primary17 and independent authorization/trust specialist specialist17 completed five stages over the application and credential partitions. The primary checked 69 retained entries and followed the new launch path to local commands. The specialist assessed login checks, publication and service task preparation. Both reviewers traced permission snapshots and appearance changes through the real TUI command handlers. The specialist checked credential binding, provider identity, aliases and storage. The primary assessed the five contracts against feature artifacts, command guidance and tests. The specialist also verified masking, cancellation, warning visibility and blocked submissions.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-059][P1] internal/tui/model.go:3349 — Appearance changes can restore stale Full Access permissions. In two newly supported terminals without a model, one changes to Ask while the other retains remembered Full Access. Changing the theme in the latter overwrites the newer permission choice. A restart can enable Full Access without confirmation. The write compares against the newly loaded file after replacing values from memory. RC1. Both reviewers found this in theme and both status line commands. The assignment already existed for configured users. Login, effort and default writes do not copy the cached TUI snapshot.
- [F-060][P2] internal/settings/strict.go:139 — LLM aliases can select competing credential references. A profile contains two case spellings of the new credential reference with different logins on the same protocol and endpoint. The strict reader accepts both. The last reference wins and saving can discard the earlier choice. RC2. The specialist checked default selection, provider scalars, IDs, credentials, TUI and legacy permissions. The recursive LLM alias exception extends to scalar fields.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R16-O1 verified. All five direct TUI extension cases reload after editing and login. The validator uses exact keys for the raw map. R15-O1 unresolved. The reader and writer now agree about TUI aliases, but the terminal saves stale permission values from memory.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- The wizard, 34 named scenarios and compiled local exercises passed, including mixed-case data through login and promotion, cross-window selection and logout. Both mirror test suites used -count=1.

### Coverage Gaps
None.

<a id="round-18"></a>

## Round 18

[Implementation response](implementation.md#response-18)

### Verdict
**FAIL** — Validation misses competing credential sources in repeated profile definitions.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:c4bd81180b2dd411df690997da53ed3c8954ac276eb32e67a75bcbba48e925e7, reviewer decision mode.
- Full feature inventory of 71 entries, 38 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 69 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:8e08c54147a044f02cf3c6834a7a2e802c312405300ea42936d3df82a6bb49a7. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-8e08c54147a044f02cf3c6834a7a2e802c312405300ea42936d3df82a6bb49a7.
- Isolated primary primary18 and independent authorization/trust specialist specialist18 completed five stages over the application and credential partitions. The primary checked 69 retained entries including four changed paths, launch priority, unattended modes and both services. The primary checked snapshot identity, idle changes, shared defaults and session continuity. Both traced permission state, appearance preferences and input handling through commands, cancellation and queues. Both compared credential sources and account selection with the typed settings decoder. The primary checked the four README editions, external wizard and requirements traceability. The specialist verified login cancellation, additional accounts, independent warnings, secret handling and service lifetime.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-061][P2] internal/settings/strict.go:158 — Two profile definitions can select mutually exclusive credential sources. A repeated provider ID in two LLM or providers branches has a saved key reference in one branch and an environment variable in the other. Checking only matching scalar names misses this conflict. The map decoder replaces the entire profile, so object order can choose the billing account and the next save can discard the other choice. RC1. Both reviewers traced typed map replacement, inline and environment keys, implicit authentication and unauthenticated access. Distinct provider IDs and consistent historical aliases must remain usable.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R17-O1 verified. The terminal patches the current preference only. TestIndependentPreferences and TestPermissionModePreservesPeerAcknowledgment verify two windows and both acknowledgment states. R17-O2 unresolved. Same-field contradictions are rejected, but different credential sources in repeated profiles can still compete. R15-O1 verified. The strict reader preserves direct map keys, validates legacy permission fields and rejects ambiguous root TUI objects. Tests cover unrelated login and preference saves.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- The wizard, 34 named cases and compiled local exercises passed, including three terminals checking permission persistence, conflicting scalar references, selection conflicts and logout. Both mirror test suites used -count=1.

### Coverage Gaps
None.

<a id="round-19"></a>

## Round 19

[Implementation response](implementation.md#response-19)

### Verdict
**FAIL** — Standalone configuration can rewrite an ambiguous profile even though strict launch rejects it.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:8e08c54147a044f02cf3c6834a7a2e802c312405300ea42936d3df82a6bb49a7, reviewer decision mode.
- Full feature inventory of 71 entries, 38 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 69 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:96953e28d20bc21d420452b1612b83e1fa6fba80c6e9b7f6668bf27e25000c3e. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-96953e28d20bc21d420452b1612b83e1fa6fba80c6e9b7f6668bf27e25000c3e.
- Isolated primary primary19 and independent authorization/trust specialist specialist19 completed five stages over the application and credential partitions. The primary checked 69 entries, strict launch and the standalone wizard. Both traced session replacement, idle admission and shared defaults. The primary checked editor history, command admission and cancellation. The specialist verified field identity, whole profiles, login binding, storage and service admission. The primary assessed public guidance, the test matrix and the historical recovery obligation. The specialist confirmed that strict consumers reject conflicts. The primary additionally traced tolerant reads into configuration writes.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-062][P2] internal/settings/settings.go:560 — Standalone configuration can discard a competing credential choice. A user runs config default with two competing references in a readable profile. The wizard uses tolerant loading, then the writer replaces every spelling with the last decoded value. An unrelated configuration save can change which account pays on subsequent launches. This differs from recovery of broken syntax or a null file. RC1. The primary traced default selection, add and login through the common writer. Listing does not save. Terminal commands already read strictly. The specialist verified strict launch behavior and existing wizard recovery separately.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R18-O1 unresolved. TestCompetingProfiles covers order-independent launch denial. The wizard can still write the last profile. R17-O2 unresolved. Scalar conflict checks and compatibility controls passed at launch. The standalone writer can discard one alias.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- The wizard and all 34 named scenarios passed. Compiled local checks exercised four unattended forms with competing sources, three terminal preference processes, explicit submission, resume, concurrent defaults and logout. The mirror ran both suites with -count=1.

### Coverage Gaps
None.

<a id="round-20"></a>

## Round 20

[Implementation response](implementation.md#response-20)

### Verdict
**FAIL** — A type error in the new credential reference can bypass the safeguard against losing configuration on standalone updates.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:96953e28d20bc21d420452b1612b83e1fa6fba80c6e9b7f6668bf27e25000c3e, reviewer decision mode.
- Full feature inventory of 72 entries, 39 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 70 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:5b7cd734cebdfd55098c36d3c18516e1bee3440d498e9faa70a6605ecf2f0b32. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-5b7cd734cebdfd55098c36d3c18516e1bee3440d498e9faa70a6605ecf2f0b32.
- Isolated primary primary20 and independent authorization/trust specialist specialist20 completed five stages over the application and credential partitions. The primary checked 70 retained entries, launch precedence and wizard recovery. Both traced ReplaceConnection, cached defaults and active task admission. The primary checked cancellation, queue admission and history. The specialist traced profile and credential identity, redirects, recovery and storage. The primary checked all four README editions and the requirements and test matrix. Both checked settings aliases and identity binding. The specialist followed typed decode errors back to the common standalone writer.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-063][P2] internal/settings/settings.go:82 — A mistyped credential reference can erase unrelated settings during wizard recovery. Use valid JSON with a healthy default and TUI preferences plus a profile containing a numeric api_key_ref and a string API_KEY_REF. Add an unrelated profile through config and decline changing the default. Typed decoding fails before the writer checks conflicting choices. The wizard can rebuild from an empty snapshot and drop the previous default, profiles and unrelated preferences. RC1. The specialist traced the newly typed field through tolerant loading, finishProfile and mergeRaw. Default-only updates cannot find a profile in the empty snapshot. The primary verified string conflicts and the existing recovery fixtures. Strict consumers reject the malformed input.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R19-O1 unresolved. TestWizardPreservesConflicts verifies competing strings. A type error before conflict validation can still discard unrelated settings. R18-O1 verified. TestCompetingProfiles and TestPlanMixedSettings verify whole-profile replacement order and legacy compatibility. R17-O2 verified. Known scalar aliases, exact map IDs and extension handling were checked across strict consumers.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- The standalone wizard and all 34 named cases passed. Local compiled checks covered unattended overrides, interactive submission, restore, preference changes, concurrent defaults and logout. The mirror ran both suites with -count=1.

### Coverage Gaps
None.

<a id="round-21"></a>

## Round 21

[Implementation response](implementation.md#response-21)

### Verdict
**PASS** — Both outstanding standalone update obligations were verified. No additional issue was found in the affected contracts.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:5b7cd734cebdfd55098c36d3c18516e1bee3440d498e9faa70a6605ecf2f0b32, reviewer decision mode.
- Full feature inventory of 72 entries, 39 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 70 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:9a88aadccb9f0de78eb0cb361f9420fdfaff46faf90d1140379454c5ef91b685. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-9a88aadccb9f0de78eb0cb361f9420fdfaff46faf90d1140379454c5ef91b685.
- Isolated primary primary21 and independent authorization/trust specialist specialist21 completed five stages over the application and credential partitions. The primary verified all 70 retained entries and traced interactive, unattended and remote task launch. Both traced connection replacement, provider caches, task admission and default choices. The primary checked input rejection, manual resubmission and history. The specialist verified settings recovery, permissions, credential binding, removal and service login checks. The primary checked four README editions and the mapping from requirements to scenarios. Both checked both standalone writer paths, the common publication guard and legacy recovery.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
None.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R20-O1 verified. The six typed failure fixtures protect existing bytes. Recovery and overwrite controls passed. The compiled wizard rejected three unsafe updates and completed two supported saves. R19-O1 verified. The writer checks conflicts before publishing. TestWizardPreservesConflicts, TestPlanMixedSettings and TestDuplicateSettings exercise both paths and compatible aliases.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- The 34 named scenarios passed uncached. Local binaries exercised the interactive wizard, loopback selection, explicit submission, restore, conflicting defaults, peer logout and permission changes. The isolated run passed all 82 packages twice using -count=1.

### Coverage Gaps
None.

<a id="round-22"></a>

## Round 22

[Implementation response](implementation.md#response-22)

### Verdict
**FAIL** — Interactive startup can automatically use a different connection after detecting conflicting authentication sources.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Complete review, reviewer decision mode.
- Full feature inventory of 72 entries, 39 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 70 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:9a88aadccb9f0de78eb0cb361f9420fdfaff46faf90d1140379454c5ef91b685. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-9a88aadccb9f0de78eb0cb361f9420fdfaff46faf90d1140379454c5ef91b685.
- Isolated primary primary22 and independent authorization/trust specialist specialist22 completed five stages over the application and credential partitions. The primary verified launch modes, automatic selection and admission in both task services. Both traced selection, global defaults, runtime publication and cancellation. The primary checked history, input ownership, queueing and narrow terminals. The specialist checked vault identity, binding, redirects, file protections, service tasks and subscription logout. The primary checked four README editions, dependency documentation and the complete requirements and task mapping. Both checked revocation against prior subscription requirements. Each new request still needs authorization. The new admission check does not cancel existing work.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-064][P2] cmd/vulpine/discovery.go:54 — Automatic selection hides a conflicting credential source. The default profile declares both an API key reference and either a direct key or a key variable. The resolver rejects the combination. Interactive discovery silently proceeds to the next available profile or environment preset. A request can use a different endpoint or billing source even though the original credential choice is contradictory. CON-001 limits automatic selection under DEC-001. RC1. The primary traced direct keys, key variables and subscription profiles with incompatible keys or endpoints. Explicit selection and unattended modes return errors. Manual selection needs user action. The discovery loop conflates incompatible choices with missing credentials.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- The 34 scenarios, compiled wizard, terminal and loopback tests passed. Both isolated suites passed all 82 packages uncached. An additional temporary Go test reproduced both source conflicts and observed the alternate provider on interactive launch. The subscription revocation overlay and controls passed.

### Coverage Gaps
None.

<a id="round-23"></a>

## Round 23

[Implementation response](implementation.md#response-23)

### Verdict
**FAIL** — Subscription discovery can mistake an omitted authentication field for an explicit conflict.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:9a88aadccb9f0de78eb0cb361f9420fdfaff46faf90d1140379454c5ef91b685, reviewer decision mode.
- Full feature inventory of 72 entries, 39 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 70 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:513756bbd3f758dab27a600574ef43d9d803a18f50aa553ee4b6c76141319c73. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-513756bbd3f758dab27a600574ef43d9d803a18f50aa553ee4b6c76141319c73.
- Isolated primary primary23 and independent authorization/trust specialist specialist23 completed five stages over the application and credential partitions. Both traced configuration priority, implicit values, discovery, unattended modes and service admission. The primary checked snapshots, additional login and replacement under run and scenario locks. The primary checked prompt history, dialog ownership, late responses, logout and queue clearing. The specialist checked authentication sources, permissions, key identity, removal and service scope. The primary checked the design and task mapping, wizard and package documentation and four README editions. Both reviewers traced the same missing field through plan validation. Explicit conflicts, higher-priority keys and ordinary missing API credentials were distinguished.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-065][P2] internal/llmconfig/config.go:180 — A partial subscription profile can block the editor. With no explicit override, select a default containing only the openai-responses protocol. The resolver fills in api-key for the absent authentication mode. The plan check reports a conflict with this inferred mode and discovery propagates it. The terminal exits before login, even if another provider is locally usable. NEED-001 and DEC-001 permit interactive recovery when information is missing. RC1. Both partitions traced subscription profiles with only an account or protocol, explicit conflicting modes, missing grants, ordinary API defaults and unattended resolution. The specialist checked the same defaulting rule in whole-profile alias validation.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R22-O1 unresolved. All ten explicit conflict cases and the API key fallback and override controls passed. An omitted subscription authentication field still blocks discovery.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- The 34 cases, wizard, 30 conflict launches and local terminal probes passed. Isolated race runs encountered worker startup deadlines in packageloader, cmd/vulpine and agenthost. Focused retries and a full race run passed with unchanged code. A separate overlay reproduced both partial profile failures.

### Coverage Gaps
None.

<a id="round-24"></a>

## Round 24

[Implementation response](implementation.md#response-24)

### Verdict
**FAIL** — The discovery path can discard a known binding mismatch when the same profile lacks a required field.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:513756bbd3f758dab27a600574ef43d9d803a18f50aa553ee4b6c76141319c73, reviewer decision mode.
- Full feature inventory of 72 entries, 39 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 70 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:ae9b4ed1bb2d26b9a816abd9eefd32c0c1abdb205f3774aa4eae402310e8c893. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-ae9b4ed1bb2d26b9a816abd9eefd32c0c1abdb205f3774aa4eae402310e8c893.
- Isolated primary primary24 and independent authorization/trust specialist specialist24 completed five stages over the application and credential partitions. Both traced omission and conflict classification, candidate priority and unattended resolution. Both checked publication, provider replacement and service snapshots. Both checked blocked input, queued work, late completions and history. The specialist checked credential ownership, key references, destination changes, registration and removal. The primary checked all four README editions and the task and design mapping. The specialist verified missing authentication and existing key protections. The primary also examined the ordering of model validation and credential binding.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-066][P2] internal/llmconfig/config.go:206 — A missing model can conceal an incompatible credential binding. A saved API reference belongs to endpoint A. Change the endpoint to B, leave the model empty and start an interactive terminal with another provider available. Required-field validation stops before the binding comparison. The fallback path can select another billing source without reporting the contradiction. No credential was sent to B. RC1. The primary traced protocol changes, invalid image input and the same error ordering. Plan and multiple-key checks already surface positive conflicts. Explicit and unattended resolution fail. The specialist verified the incomplete profile cannot supply a key and considered the fallback consistent with ordinary missing-model behavior.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R23-O1 verified. TestIncompleteSubscription and the compiled editor verify missing subscription auth, alternate discovery, explicit failures and duplicate profile order. R22-O1 unresolved. Explicit conflict tests and missing key cases passed. The primary retained the endpoint obligation when the same profile also lacks a model.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- The 34 named cases, 30 conflicting launches, three incomplete-plan terminals and other local probes passed. Isolated worker starts timed out in two packages under race instrumentation. Both packages passed serially and the complete race run reused those two results. No deadlines changed.

### Coverage Gaps
None.

<a id="round-25"></a>

## Round 25

[Implementation response](implementation.md#response-25)

### Verdict
**FAIL** — The two credential checks share an authentication predicate that can suppress conflicts.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:ae9b4ed1bb2d26b9a816abd9eefd32c0c1abdb205f3774aa4eae402310e8c893, reviewer decision mode.
- Full feature inventory of 72 entries, 39 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 70 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:4202e6aed953ad15dc6d081b8b311b1b0da0b9a7e50837b93ca24c242f15972f. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-4202e6aed953ad15dc6d081b8b311b1b0da0b9a7e50837b93ca24c242f15972f.
- Isolated primary primary25 and independent authorization/trust specialist specialist25 completed five stages over the application and credential partitions. Both reviewers traced credential priority and selected profiles through CLI, interactive and unattended resolution. The primary checked the publication gate, provider cache and active and shared model choices. Both checked admission, cancellation, retained history and queue state. The specialist checked credential validation, file identity, redirects, permissions and task admission. The primary checked the four README editions, tasks, wizard and discovery scope. The reviewers independently identified the same predicate affecting both credential source and endpoint checks.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-067][P2] internal/llmconfig/config.go:209 — An unsupported authentication value prevents both credential conflict checks. With a stored API key reference, change its endpoint or protocol, set auth to bearer and start the terminal with a different provider available. The checks require the effective mode to be api-key. The ordinary unsupported authentication error allows discovery to move on. The terminal can choose a different billing source without displaying the conflict. There is no evidence that the original key was sent to the edited endpoint. RC1. Both partitions checked the same authentication predicate for an additional direct key or key variable. Plan conflicts have a separate check. Explicit and unattended launches already fail. Intentional no-auth connections and valid overrides have independent compatibility requirements.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R24-O1 unresolved. Missing required fields and image errors no longer hide supplied binding conflicts. Unsupported authentication still prevents the comparison. R22-O1 unresolved. Explicit conflict tests passed for supported authentication modes. An unsupported mode can suppress both conflict checks.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 scenarios, wizard, loopback and terminal checks passed. Both uncached isolated suites passed 82 packages. No further extension startup deadline occurred. Mirror source digests matched.

### Coverage Gaps
None.

<a id="round-26"></a>

## Round 26

[Implementation response](implementation.md#response-26)

### Verdict
**PASS** — Effective authentication, key binding and provider selection meet the three incoming obligations. No additional issue was identified.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:4202e6aed953ad15dc6d081b8b311b1b0da0b9a7e50837b93ca24c242f15972f, reviewer decision mode.
- Full feature inventory of 72 entries, 39 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 70 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:f82135a4400efd40f959c2e6f499b5f2679f5c542d11c2e242186d525f9e2284. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-f82135a4400efd40f959c2e6f499b5f2679f5c542d11c2e242186d525f9e2284.
- Isolated primary primary26 and independent authorization/trust specialist specialist26 completed five stages over the application and credential partitions. The primary verified all 70 retained files, selection priority and both task service admissions. Both checked provider replacement, cached state and global default confirmation. The primary checked history, model-dependent admission, cancellation and queue handling. The specialist checked authentication precedence, destination identity, permissions, overrides and private key safeguards. The primary checked confirmed requirements, design, plans, tasks, all four README editions and dependency notes. Both reviewers independently verified each incoming obligation. Subscription requests continue to observe the existing revocation contract.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
None.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R25-O1 verified. TestDiscoveryCredentialConflicts covers incompatible authentication alongside partial inputs, stored or explicit credentials and no-auth overrides. The resolver validates the effective mode before key lookup. R24-O1 verified. TestIncompleteBinding verifies missing, invalid and changed destination fields. Each supplied binding is compared and an incomplete destination never receives a stored key. R22-O1 verified. The discovery loop stops at a confirmed conflict and permits ordinary local fallback. TestDiscovery, TestCompetingProfiles, TestIncompleteSubscription and TestUnattendedSelection cover both sides.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 named scenarios, 50 conflict launches, partial subscription terminals, wizard, loopback and restoration probes passed. Worker initialization timeouts affected ordinary isolated runs. All affected packages were rechecked serially. Both 82-package suites passed with standard Go cache reuse. No timeouts or assertions were changed.

### Coverage Gaps
None.

<a id="round-27"></a>

## Round 27

[Implementation response](implementation.md#response-27)

### Verdict
**FAIL** — Queued work can cross a connection boundary. The account selector also omits the registration status.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Complete review, reviewer decision mode.
- Full feature inventory of 72 entries, 39 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 70 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:f82135a4400efd40f959c2e6f499b5f2679f5c542d11c2e242186d525f9e2284. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-f82135a4400efd40f959c2e6f499b5f2679f5c542d11c2e242186d525f9e2284.
- Isolated primary primary27 and independent authorization/trust specialist specialist27 completed five stages over the application and credential partitions. The primary checked all 70 retained entries, defaults, overrides, service admissions and unattended resolution. The primary traced model changes after compaction and command preparation, including cached runtime identity and pending work. The primary checked FIFO ordering, editor ownership, manual submission and command dispatch. The specialist traced login status and renewal, account removal, permission and file guards, provider binding and remote service admission. The primary compared four README editions, dependency guidance and the feature artifacts. The specialist verified that existing ChatGPT requests keep the established per-request revocation rule. The account picker lacks visible status.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-068][P2] internal/tui/connection_dialog.go:48 — A later connection change can overtake a queued prompt. Submit a prompt while compacting with provider A. When compaction returns the queue is still pending. Select B and dismiss the global default prompt. Closing the dialog starts the earlier prompt with B. Content submitted before the switch can be sent to a different provider without resubmission. This violates FIFO ordering in the design and historical PF-TUI-005. RC1. The primary compared success and failure of compact, prompt command preparation, fork reports and empty output with ordinary run and shell completion. Connection completion resumes the pending queue. Existing login checks then see B.
- [F-069][P3] cmd/vulpine/connections.go:574 — Account choices obscure whether activation reuses a login or starts sign-in. Open the local account list with a signed-out registration and a reusable registration. Both main entries show only their identity even though the next action depends on the login state. A user cannot tell which option will open browser authorization. Subscription REQ-002 requires a visible sign-in state. RC2. The specialist compared the account status list, authorization path, explicit renewal and the signed-in filtering for logout and model lists.

#### Maintenance Suggestions
- [M-006] internal/tui/model.go:2903 — Legacy plan callback tests cover a separate selector whose pending-input behavior differs from the production path. Move applicable ordering, cancellation and receipt coverage to the production callbacks and remove redundant behavior where compatible. Tests can detect regressions in the actual provider switch while retaining the supported fallback. cmd/vulpine/main.go supplies Connections. internal/tui/chatgpt_test.go exercises the separate PlanControls hooks. Affected paths include internal/tui/model.go, internal/tui/chatgpt_test.go and internal/tui/connections_test.go. Retain account display, shutdown receipts, offline rendering and established compatibility behavior.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 named cases and the compiled probes passed. The serial isolated run executed 82 packages twice uncached, including worker startup scenarios, with matching source digests.

### Coverage Gaps
None.

<a id="round-28"></a>

## Round 28

[Implementation response](implementation.md#response-28)

### Verdict
**FAIL** — Closing a form can leave queued input behind. Cancellation followed by a login failure can erase unsent input from history. A stale menu can start unintended authorization.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:f82135a4400efd40f959c2e6f499b5f2679f5c542d11c2e242186d525f9e2284, reviewer decision mode.
- Full feature inventory of 73 entries, 40 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 71 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:d16803e721595ed332f5f6fbde84a9c1cac07350863bde695692666f9440c9dd. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-d16803e721595ed332f5f6fbde84a9c1cac07350863bde695692666f9440c9dd.
- Isolated primary primary28 and independent authorization/trust specialist specialist28 completed five stages over the application and credential partitions. The primary checked 71 retained items, including six changed files. Both reviewers traced discovery and configured execution, with login checks in Feishu and AgentOps. The primary checked active publication, command order, defaults and displayed account identity. Both reviewers traced all overlay exits, successful and failed commands, cancellation history, and shutdown receipts in both production and legacy callbacks. The specialist checked private storage, references, permission state, revocation, sign-in and service lifecycle. The primary compared all four README editions, config, dependency guidance and the feature documents. Reviewers agreed that the account list now identifies the choice. The selected action can still change when a registration changes state. A later ChatGPT HTTP request continues to observe the existing revocation rule.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-070][P2] internal/tui/model.go:720 — Closing a form can leave older submissions without a dispatcher. Queue a model command and input while running. Open the effort or permissions form and let the operation finish before closing it. The connection picker remains blocked. A new prompt can bypass the queued model change and use the earlier provider. RC1. The dispatcher pauses for an overlay but those completion handlers and the rewind selector do not recheck readiness. The reviewers compared ask, approval, plan review, model picker, scenario and connection completion, including errors and dismissal.
- [F-071][P2] internal/tui/model.go:2856 — Early cancellation can erase the history of prompts blocked by logout. Queue more input before the current task has meaningful output, sign out in another window and cancel the task. After admission fails the editor can promise recall even though the waiting messages have disappeared from history. RC2. Cancellation restoration rebuilds history from persisted turns before the login check discards waiting input. Local queued submissions have no persisted turns. The reviewers compared direct model retirement, temporary failure, selection changes and scenario history.
- [F-072][P3] cmd/vulpine/connections.go:578 — A stale registration choice can change reuse into browser authorization. Display a signed-in registration, sign it out in a second terminal and select Reuse in the original menu. Authorization can start without the selected action. The opposite transition can silently reuse a different state. RC3. The two choices carry an identical request. Execution derives the operation from a later status check. The reviewers compared explicit renewal, new accounts, model registration, direct selection and grant validation.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R27-O1 unresolved. TestQueuedBeforeSwitch and TestQueuedConnectionOrder cover operation completion. Dismissing a permission or effort form can still leave ordered work behind. Early cancellation can remove the local history that makes unsent work recoverable. R27-O2 verified. TestLoginAccountStatus covers two registration IDs sharing an email, distinct login states, and an explicit renewal choice. Revalidation of the selected action is a separate issue.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- The 34 named scenarios, 50 conflicting launches, three partial subscription terminals, wizard and loopback probes passed. The isolated ordinary and race runs executed all 82 packages uncached. Source digests matched.

### Coverage Gaps
None.

<a id="round-29"></a>

## Round 29

[Implementation response](implementation.md#response-29)

### Verdict
**FAIL** — A later operation can run before a queued switch. A successful automatic rewind can also remove earlier local input.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:d16803e721595ed332f5f6fbde84a9c1cac07350863bde695692666f9440c9dd, reviewer decision mode.
- Full feature inventory of 73 entries, 40 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 71 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:cd6e847e3dff72475d9a1b0eba9988e2b14ba55e64950c72e74d15e39b492df2. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-cd6e847e3dff72475d9a1b0eba9988e2b14ba55e64950c72e74d15e39b492df2.
- Isolated primary primary29 and independent authorization/trust specialist specialist29 completed five stages over the application and credential partitions. The primary checked strict settings and discovery, unattended selection and service checks over the retained inventory and the five changed files. The primary traced login choices, activation, model identity, caches and explicit defaults. Both reviewers traced queue and history through cancellation, overlays, commands, scenarios and reset. The specialist checked identity revalidation, private storage, permissions, endpoint guards, task preparation and subscription revocation. The primary compared the four README editions, dependency notes and feature documents. Registration actions match the displayed choice. Two dispatch and recall cases still affect the selected provider and recoverable input.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-073][P2] internal/tui/model.go:3056 — A model operation can bypass a pending model command after cancellation. Queue a switch and cancel the current run. Submit a file command after run completion and before the deferred dispatch event. The command can start under the earlier provider before the selected model takes effect. RC1. Those admission paths test whether a run is active without considering waiting work. Both reviewers compared inline and fork commands, scenario submission, compact and Autodev with ordinary input, the connection picker, ordered model changes and intentional session reset.
- [F-074][P2] internal/tui/model.go:3709 — Automatic rewind can erase earlier locally rejected input. Submit text with no login, log in and interrupt a subsequent run before meaningful output. A file command refused during that run is vulnerable too. The user can lose the only retrievable copy of input the terminal promised to retain. RC2. Automatic restoration uses the same history replacement as explicit rewind. Newer generation checks protect later submissions but do not retain earlier local entries. The reviewers compared scenario state, ordinary and file input, drafts, queued messages, explicit rewind and new sessions.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R28-O1 unresolved. All reviewed form completions resume work, but a later model operation can still precede delayed cancellation dispatch. R28-O2 unresolved. Draft and queued input are protected from automatic rewind. When both are empty, earlier locally rejected input can still disappear. R28-O3 verified. TestAccountChoiceAfterPeerChange and TestAccountRecovery exercise state changes and explicit renewal. The handler checks the registration ID and displayed state. R27-O1 verified. The connection picker cannot pass a queued prompt. Direct model commands and ordinary prompts wait their turn. Connection completion and cancellation recheck readiness. Removal prevents automatic replay.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- The 34 named scenarios, 50 conflicting launches, three partial subscription launches, wizard and loopback probes passed. Both isolated 82-package suites passed without cached test results. Source digests matched.

### Coverage Gaps
None.

<a id="round-30"></a>

## Round 30

[Implementation response](implementation.md#response-30)

### Verdict
**PASS** — Both reviewers verified all four queue and input obligations and found no new defect.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:cd6e847e3dff72475d9a1b0eba9988e2b14ba55e64950c72e74d15e39b492df2, reviewer decision mode.
- Full feature inventory of 73 entries, 40 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 71 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:7b3b2c24096bbe7b91be94da33fff629d342db17134822995c3daf6a6def16f7. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-7b3b2c24096bbe7b91be94da33fff629d342db17134822995c3daf6a6def16f7.
- Isolated primary primary30 and independent authorization/trust specialist specialist30 completed five stages over the application and credential partitions. The primary verified hashes for all 71 retained entries, terminal discovery and task preparation in both services. Both reviewers checked selection, publication, shared model IDs and explicit default promotion. Both checked deferred dispatch, form closure, cancellation, history and explicit reset. The specialist traced identity, permission updates, masked input, endpoint binding, private files and redirect handling. The primary checked requirements through tasks, all README editions and the standalone wizard. Both reviewers verified the four incoming obligations independently. A prepared provider retains its identity and later subscription calls continue to enforce sign-out.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
None.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R29-O1 verified. TestDeferredCommandAdmission and the model and scenario checks cover the cancelled completion interval, all model operations and both explicit resets. R29-O2 verified. TestAutomaticRestoreKeepsLocalHistory distinguishes automatic restoration, with scenario identity and rejected messages intact, from explicit rewind. R28-O1 verified. TestQueueAfterForm, TestQueuedConnectionOrder and TestDeferredPromptOrder confirm that closing overlays, including cancellation and failed saves, resumes ordered work. R28-O2 verified. TestCancelWithWaitingInput, TestLateRestoreAfterSubmission and TestScenarioLoginRecovery cover interrupted input, generation checks, temporary login errors and removed credentials without replay.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 named cases, 50 conflict launches, three partial subscription launches, wizard and loopback probes passed. The isolated suites executed 82 packages each without cached test results. The source digests matched.

### Coverage Gaps
None.

<a id="round-31"></a>

## Round 31

[Implementation response](implementation.md#response-31)

### Verdict
**FAIL** — Session refresh can erase recently entered text. The model picker can hide a locally usable profile.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Complete review, reviewer decision mode.
- Full feature inventory of 73 entries, 40 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 71 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:7b3b2c24096bbe7b91be94da33fff629d342db17134822995c3daf6a6def16f7. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-7b3b2c24096bbe7b91be94da33fff629d342db17134822995c3daf6a6def16f7.
- Isolated primary primary31 and independent authorization/trust specialist specialist31 completed five stages over the application and credential partitions. The primary and specialist reviewed 71 retained entries, including startup, overrides and service admissions. The primary traced publication, same-ID providers, compaction, Autodev, scenarios and shared defaults. The specialist examined account routing in the model picker. The primary compared cancellation, input history, queued work and asynchronous session reset. The specialist checked protected storage, redirects, aliases, renewal, cancellation, original service logins and permissions. The primary checked all four README editions, dependency notes, requirements and task mappings. The specialist found a mismatch in classification of a blank subscription field. No additional trust defect was identified.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-075][P3] internal/tui/model.go:803 — Session creation can replace recently refused input. Start /new or /clear without a model. Submit a message before the asynchronous session completion arrives. The terminal offers recall and then replaces the local history with persisted project turns. The unsubmitted message cannot be recalled. RC1. The refresh does not distinguish work before the reset from input received after it began. The primary compared the two aliases, scenario drafts, automatic restoration and explicit rewind.
- [F-076][P3] cmd/vulpine/connections.go:548 — A whitespace-only account field hides a usable API profile. Keep an ordinary default and add a valid API profile with only whitespace in chatgpt_account. Open /model. A connection accepted by explicit selection and startup discovery cannot be found or selected through the model list. RC2. The picker checks the raw account field and groups the profile under an empty account ID. The specialist compared all account emptiness checks, profile classification, strict settings, discovery and consumers of resolved login fields.

#### Maintenance Suggestions
- [M-007] README.md:599 — Four editions still say that the development binary requires ZHIPU_API_KEY. Explain /login and keep ZHIPU_API_KEY as an option for the Zhipu preset. Developers can start an unconfigured terminal without obtaining a specific vendor key. scripts/install-vulpinedev.sh builds the same cmd/vulpine entry point. Affected paths include README.md, README.zh-CN.md, README.zh-TW.md, README.ja.md. Preserve the existing preset example and installation commands.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- The 34 named cases, 50 conflict launches, three partial subscription launches, wizard, restoration and loopback probes passed. All 82 packages passed twice in the isolated mirror without cached test results. The source digest was unchanged.

### Coverage Gaps
None.

<a id="round-32"></a>

## Round 32

[Implementation response](implementation.md#response-32)

### Verdict
**PASS** — Session history and provider classification are consistent with the confirmed requirements. The two obligations are verified.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:7b3b2c24096bbe7b91be94da33fff629d342db17134822995c3daf6a6def16f7, reviewer decision mode.
- Full feature inventory of 73 entries, 40 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 71 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:2c6316a24a9a1372c9753da38b498ea48c19b0d1c3783e2c574ae0d4c3595e2d. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-2c6316a24a9a1372c9753da38b498ea48c19b0d1c3783e2c574ae0d4c3595e2d.
- Isolated primary primary32 and independent authorization/trust specialist specialist32 completed five stages over the application and credential partitions. The primary checked all 71 retained files, terminal-only discovery, explicit overrides, unattended execution and task preparation in both services. Both checked registration, model selection, publication and deliberate promotion to a shared default. Both traced editor history, scenarios, cancellation and asynchronous session creation. The specialist traced active login checks, protected credential storage, redirects, permissions, masking and stale results. The primary verified development and preset guidance in four README editions, the installer and catalog, and the task and requirements mappings. Both reviewers verified the received obligations independently. Later subscription requests remain subject to revocation.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
None.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R31-O1 verified. TestSessionRefreshKeepsNewInput covers both aliases, retained input, scenario index changes and no replay. TestDeferredCommandAdmission checks the deliberate reset of older queued work. R31-O2 verified. TestAccountFieldNormalization compares explicit resolution with picker selection for blank and whitespace-only accounts as well as a padded subscription ID. Both paths use UsesChatGPT.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 named scenarios, 50 conflicting launches, three partial subscription terminals, wizard and loopback checks passed. Both isolated 82-package suites passed without cached test results. Source digests matched.

### Coverage Gaps
None.

<a id="round-33"></a>

## Round 33

[Implementation response](implementation.md#response-33)

### Verdict
**PASS** — Complete review found no defects or evidence gaps. Repeated sign-in checks are covered separately by the maintenance assessment.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Complete review, reviewer decision mode.
- Full feature inventory of 73 entries, 40 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 71 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:2c6316a24a9a1372c9753da38b498ea48c19b0d1c3783e2c574ae0d4c3595e2d. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-2c6316a24a9a1372c9753da38b498ea48c19b0d1c3783e2c574ae0d4c3595e2d.
- Isolated primary primary33 and independent authorization/trust specialist specialist33 completed five stages over the application and credential partitions. The primary verified all 71 retained hashes and checked discovery, unattended entry points, provider construction, benchmark and service paths. Both traced stale choices, active publication, default confirmation, permissions and capabilities for future work. The primary checked blocked input, queued commands, model changes, scenario arguments, cancellation and restored histories. The specialist checked stored logins, settings preservation, permissions, redirect handling, errors and protected files for API and subscription flows. The primary mapped all 12 decisions and six acceptance criteria to the code, task and feature documents, profile note and four README editions. The specialist also traced the errors returned by each service to a task user. The reviewers identified one shared maintenance opportunity in the local registration check.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
None.

#### Maintenance Suggestions
- [M-008] cmd/vulpine/discovery.go:105 — Three paths load a public registration list and independently match the account ID and signed-in state. Share the local lookup using the existing account reader. Leave recovery and cancellation decisions with each caller. A review of login eligibility can follow the same predicate for discovery, manual selection and task admission. The three paths all query Accounts and match ID and SignedIn. The selection path checks cancellation again after finding the account. Affected paths include cmd/vulpine/discovery.go, cmd/vulpine/connections.go, internal/llmresolve/login.go. Preserve read errors, each recovery message, ErrLoginRemoved and the absence of token refresh.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 named cases and compiled probes passed, including 50 conflicting launches and three incomplete subscriptions. The mirror ran both 82-package suites uncached and its source digests matched.

### Coverage Gaps
None.

<a id="round-34"></a>

## Round 34

[Implementation response](implementation.md#response-34)

### Verdict
**FAIL** — Feishu admission can report a cancelled login check as a session failure using the cancelled task context.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:2c6316a24a9a1372c9753da38b498ea48c19b0d1c3783e2c574ae0d4c3595e2d, reviewer decision mode.
- Full feature inventory of 73 entries, 40 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 71 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:a6d43e950e9ec2f95c01d114ac443998d51d78fb0263324b2794f29270a622ff. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-a6d43e950e9ec2f95c01d114ac443998d51d78fb0263324b2794f29270a622ff.
- Isolated primary primary34 and independent authorization/trust specialist specialist34 completed five stages over the application and credential partitions. The primary checked 71 retained entries and traced terminal discovery and both task factories. The specialist checked cancellation propagation through each calling service. Both checked selection, cache replacement, default promotion, confirmation and idle publication. The primary checked prefill, blocked input, cancellation, history, scenarios and queued changes. The specialist checked private storage, aliases, permission prompts, redirects, account selection and revocation. Both reviewers verified the shared signed-in status lookup. The primary compared four README editions, package guidance and the retained feature documents. The specialist traced the cancellation of a local account read through the Feishu task runner. Later ChatGPT calls under revoked authorization remain subject to the historical sign-out policy.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-077][P3] cmd/feishu/runtime_execution.go:65 — Feishu can lose the cancellation notice during login verification. Start checking a subscription while another process holds the account lock. Cancel the service or let the task expire during the check. The factory wraps the context error and the runner uses an expired context for a generic session failure without a task ID. The task user can miss the cancellation result. RC1. The new admission check returns through a preparation error path that does not classify cancellation. The specialist compared lock wait, queued and executing Feishu tasks, bounded terminal delivery and AgentOps cancellation handling.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- The 34 named scenarios, 50 conflicting launches, three incomplete subscriptions, wizard and loopback probes passed. Both isolated 82-package suites passed uncached. Source digests matched.

### Coverage Gaps
None.

<a id="round-35"></a>

## Round 35

[Implementation response](implementation.md#response-35)

### Verdict
**FAIL** — AgentOps cancellation and deadline messages can incorrectly recommend repairing the saved login.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:a6d43e950e9ec2f95c01d114ac443998d51d78fb0263324b2794f29270a622ff, reviewer decision mode.
- Full feature inventory of 74 entries, 41 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 72 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:910175d919991b9308cc8b22648fd9f03a16bcbb0a21d1744ae8f54b86e2f6d7. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-910175d919991b9308cc8b22648fd9f03a16bcbb0a21d1744ae8f54b86e2f6d7.
- Isolated primary primary35 and independent authorization/trust specialist specialist35 completed five stages over the application and credential partitions. The primary verified all 72 retained digests, discovery, explicit selection, service preparation and terminal cancellation. Both reviewers checked provider publication, active retention, default confirmation and stale choices. The primary checked editor input, restoration, credential failure and queue order. The specialist traced credential and permission checks and compared service cancellation and failure handling. The primary checked multilingual guidance, dependency documentation and required artifacts and identified an older flag description. The Feishu delivery requirement is verified. AgentOps correctly classifies cancellation internally but its public error retains a login repair instruction.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-078][P3] cmd/agentops/runtime_execution.go:66 — AgentOps recommends login repair for cancelled task preparation. Cancel a task or let it expire while its subscription check is waiting for the local account file. The task user receives an instruction to check valid credentials even though cancellation ended the task. RC1. The task factory wraps every lookup failure with configuration guidance. AgentOps classifies the error but sends its text unchanged. The specialist compared both service factories, cancellation delivery and interactive login handling.

#### Maintenance Suggestions
- [M-009] cmd/vulpine/main.go:457 — Protocol and authentication flag descriptions still say the profile must come from the standalone login command. Mention interactive login and model selection alongside the standalone wizard and keep the package usage comment consistent. Users can identify a profile created in the terminal as a valid choice for a later explicit launch. The terminal registers the profile in cmd/vulpine/connections.go. TestPlanFlagGuidance checks the existing wizard reference. Affected paths include cmd/vulpine/main.go. Keep the existing flag semantics, standalone command and saved profile prerequisite.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R34-O1 verified. The Feishu scheduler cancels the task context only. The runner emits one correlated cancellation using a fresh ten-second context. TestTaskLoginDelivery also verifies deadline, missing credential and the absence of session creation.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- The 34 named scenarios, 50 conflicting launches, three incomplete subscription launches, wizard and loopback checks passed. The offline mirror ran both 82-package suites uncached and its source digest was unchanged.

### Coverage Gaps
None.

<a id="round-36"></a>

## Round 36

[Implementation response](implementation.md#response-36)

### Verdict
**PASS** — The shared login check and both service notification paths preserve cancellation and recovery guidance. No new findings.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:910175d919991b9308cc8b22648fd9f03a16bcbb0a21d1744ae8f54b86e2f6d7, reviewer decision mode.
- Full feature inventory of 74 entries, 41 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 72 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:a67eac006058214be338fec3d051691115195099cc747f342308ec09a613eb42. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-a67eac006058214be338fec3d051691115195099cc747f342308ec09a613eb42.
- Isolated primary primary36 and independent authorization/trust specialist specialist36 completed five stages over the application and credential partitions. Both reviewers traced strict settings, overrides, discovery and the captured service login through both task factories and terminal message delivery. The primary checked activation, provider replacement, explicit default promotion and stale selection handling. The primary checked blocked input, cancellation, history, queues and scenario drafts. The specialist traced credential identity, private storage, aliases, endpoint binding, redirects, permissions, redaction and sign-in lifecycle. The primary verified the two setup paths in help, the explicit selection options, four README editions and retained feature artifacts. Both reviewers verified the original cancellation messages and genuine login failures in Feishu and AgentOps. Neither service substitutes an unrelated login.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
None.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R35-O1 verified. CheckTaskLogin preserves cancellation and deadline causes before returning actionable login failures. The factories propagate the result before session access. TestTaskLoginOutcome and TestTaskLoginDelivery cover public transport messages, bounded delivery and removal.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 scenarios, the compiled help, wizard, 50 conflict launches, three incomplete subscription terminals and loopback probes passed. The isolated ordinary and race suites each passed 82 packages uncached with unchanged source digests.

### Coverage Gaps
None.

<a id="round-37"></a>

## Round 37

[Implementation response](implementation.md#response-37)

### Verdict
**PASS** — Full review found no defects or coverage gaps. Sign-out wording is recorded separately as a maintenance suggestion.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Complete review, reviewer decision mode.
- Full feature inventory of 74 entries, 41 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 72 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:a67eac006058214be338fec3d051691115195099cc747f342308ec09a613eb42. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-a67eac006058214be338fec3d051691115195099cc747f342308ec09a613eb42.
- Isolated primary primary37 and independent authorization/trust specialist specialist37 completed five stages over the application and credential partitions. Both reviewers examined all 72 retained items, launch priority, interactive discovery, service admission, removal and cancellation. The primary traced additional sign-ins, shared providers, live catalogs, stale confirmations, account removal and active runtime publication. The primary checked queue order, input and scenario recall, automatic restoration, late results and cancellation guards. The specialist checked masked input, permissions, aliases, private files, endpoint binding, redirects and diagnostics. The primary compared the four README editions, dependency guidance, feature artifacts and task coverage. The specialist confirmed that sign-out leaves the active request uncancelled and that a later request still needs authorization.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
None.

#### Maintenance Suggestions
- [M-010] internal/tui/model.go:1569 — Both exit gestures name ChatGPT while any saved login is being removed, including an API key. Share the waiting message and remove the provider name. A user waiting to remove an API login can tell that the selected action is still in progress. model.go handles Ctrl+C and /exit separately. connection_dialog.go sets planLoggingOut for each forget request. Affected paths include internal/tui/model.go, internal/tui/connections_test.go. Preserve waiting, operation completion, shutdown receipts and the next quit attempt.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 named cases, CLI help, wizard, 50 conflicting launches, three incomplete subscriptions, terminal and loopback checks passed. In the isolated mirror both 82-package suites passed uncached with identical source digests.

### Coverage Gaps
None.

<a id="round-38"></a>

## Round 38

[Implementation response](implementation.md#response-38)

### Verdict
**PASS** — The exit guidance identifies the pending action consistently for both login types. The reviewers found no new defect or maintenance need.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:a67eac006058214be338fec3d051691115195099cc747f342308ec09a613eb42, reviewer decision mode.
- Full feature inventory of 74 entries, 41 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 72 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:f1a9a27119a8335af499f9bdabe4935135e251d5bd506aa297c313b4810f3af8. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-f1a9a27119a8335af499f9bdabe4935135e251d5bd506aa297c313b4810f3af8.
- Isolated primary primary38 and independent authorization/trust specialist specialist38 completed five stages over the application and credential partitions. The primary checked all 72 retained entries, terminal discovery, configured selection and both service admissions. The reviewers checked active retention, model and cache publication, default confirmation and removal. Both checked the shared waiting message, cancellation, shutdown receipts, subsequent exit and local input recall. The specialist checked permission warnings, masked input, private storage, alias conflicts, endpoint binding, request redaction and revocation. The primary compared all four README editions, package guidance and feature artifacts. Both reviewers verified the two types of logout through Ctrl+C, /exit and /quit. Esc does not interrupt removal. TestQuitDuringLogout, TestPlanGuardLogout and TestPlanShutdownReceipt cover the waiting and completion behavior.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
None.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 named cases, the compiled help, wizard, 50 conflicting launches, three partial subscription launches and loopback probes passed. Both isolated 82-package suites passed without cached test results. Source digests matched.

### Coverage Gaps
None.

<a id="round-39"></a>

## Round 39

[Implementation response](implementation.md#response-39)

### Verdict
**FAIL** — Discovery accepts two competing legacy key sources. The unified picker omits the account catalog disclosure.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Complete review, reviewer decision mode.
- Full feature inventory of 74 entries, 41 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 72 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:f1a9a27119a8335af499f9bdabe4935135e251d5bd506aa297c313b4810f3af8. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-f1a9a27119a8335af499f9bdabe4935135e251d5bd506aa297c313b4810f3af8.
- Isolated primary primary39 and independent authorization/trust specialist specialist39 completed five stages over the application and credential partitions. Both reviewers examined all 72 retained entries, launch modes, discovery and service preparation. The primary found a same-layer conflict between two legacy key sources. The reviewers checked runtime publication, stale default choices and active model retention. The specialist traced ChatGPT guidance from the unified picker through selection by ID. The primary checked input recall, cancellation, operation identity and queue order. The specialist checked permission controls, login removal, credential binding, alias handling and redaction. The primary compared the four README editions, dependency guidance, feature artifacts and knowledge records. The combined review covered manual selection, failed direct selection and service login checks. The primary also revisited the separate test callbacks and production interaction contracts.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-079][P2] internal/llmconfig/config.go:211 — Interactive discovery can choose a profile with both a direct key and a named key variable. Launch without overrides with an unusable default and a candidate containing both api_key and api_key_env for different accounts. The next request can use the inline account without warning. RC1. The conflict test covers a stored reference only. The older resolver accepts a direct key before consulting the variable. The same ambiguity occurs for a default. Overrides replace lower sources but can also supply two inputs in one layer.
- [F-080][P3] cmd/vulpine/connections.go:173 — Unified model selection omits the explanation of upstream availability. Open a successful ChatGPT catalog on login or /model, or supply a model ID missing from a nonempty list. A user cannot tell that their account catalog can differ from Codex. RC2. The unified handler bypasses the earlier picker and rejection text. The specialist checked fresh login, reuse, renewal, multiple accounts, explicit IDs, the standalone wizard, empty catalogs and backend rejections.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 named cases, compiled CLI help, wizard, 50 conflict launches, three incomplete subscriptions and loopback tests passed. The mirror ran both 82-package suites uncached with identical source digests. The previous checks did not exercise the two reported cases.

### Coverage Gaps
None.

<a id="round-40"></a>

## Round 40

[Implementation response](implementation.md#response-40)

### Verdict
**PASS** — The effective key source is unambiguous and the account picker explains upstream availability. Both reviewers closed the incoming checks without new findings.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:f1a9a27119a8335af499f9bdabe4935135e251d5bd506aa297c313b4810f3af8, reviewer decision mode.
- Full feature inventory of 74 entries, 41 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 72 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:5ee445eaa90fbf64c39a62887b4bff7db29a4cdaa38d6efc317cb172eeddda43. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-5ee445eaa90fbf64c39a62887b4bff7db29a4cdaa38d6efc317cb172eeddda43.
- Isolated primary primary40 and independent authorization/trust specialist specialist40 completed five stages over the application and credential partitions. Both reviewers examined the 72 retained entries and the four changed files, interactive discovery, explicit selection and new task checks for Feishu and AgentOps. They traced runtime publication, shared default confirmation, login removal and catalog selection. The primary checked history, blocked input and the conditions for restoring drafts and continuing the queue. The specialist checked exclusive key sources, compatibility, endpoint binding, permission controls, logout and output protection. The primary checked the four README editions, dependency boundaries, feature documents and scenario assertions. Both reviews verified all incoming obligations. The independent check for a revoked login remains separate from a missing catalog entry.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
None.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R39-O1 verified. The winning override replaces the entire lower layer. The shared resolver rejects conflicting API key inputs before discovery can continue. TestEffectiveKeyConflict, the earlier precedence controls and the compiled probes cover alternate and default profiles, single keys, higher overrides and no-auth. R39-O2 verified. Successful ChatGPT catalogs carry the comparison with Codex through login, renewal, reuse and mixed selection. A rejected ID returns before activation. TestCatalogAvailability also checks the usage link, current model retention and the API-only control.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 named scenarios, 60 conflicting launches, three incomplete subscription launches, compiled help, wizard and loopback checks passed. Both isolated 82-package suites passed uncached with identical source digests.

### Coverage Gaps
None.

<a id="round-41"></a>

## Round 41

[Implementation response](implementation.md#response-41)

### Verdict
**FAIL** — An explicit blank environment override on a fresh installation can be hidden behind the setup hint. Subscription guidance is a separate maintenance item.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Complete review, reviewer decision mode.
- Full feature inventory of 74 entries, 41 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 72 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:5ee445eaa90fbf64c39a62887b4bff7db29a4cdaa38d6efc317cb172eeddda43. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-5ee445eaa90fbf64c39a62887b4bff7db29a4cdaa38d6efc317cb172eeddda43.
- Isolated primary primary41 and independent authorization/trust specialist specialist41 completed five stages over the application and credential partitions. The reviewers checked all 72 retained items, discovery, configuration priority and remote service checks. The primary identified a diagnostic loss on an otherwise empty installation. The reviewers confirmed the distinction between global and current selection, runtime publication, task binding and permission review. They checked history, exclusive keyboard input, narrow viewports, cancellation and queue boundaries. The specialist traced protected stores, permission checks, destination constraints, catalog failures, request diagnostics and subscription revocation. The primary checked all four README editions, setup guidance, dependencies and retained documents. The primary and specialist traced a prepared client through to authorization of each ChatGPT request. No new authorization defect was identified. The public guidance could distinguish these events more clearly.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-081][P3] internal/llmresolve/resolve.go:24 — First-run guidance hides a declared invalid environment override. Run exec with no settings or flags and a whitespace-only VULPINE_LLM_MODEL. The user receives only wizard guidance and the same invalid override prevents subsequent configured launches. RC1. The override reader reports the variable but also normalizes its value. The empty-settings guard then drops the diagnostic and the CLI reports onboarding. The primary checked seven variables, all unattended launch modes, bench, AgentOps, Feishu and the interactive branch.

#### Maintenance Suggestions
- [M-011] README.md:162 — The service guidance explains that work in progress keeps its connection but leaves the effect of logout on subsequent requests unclear. Clarify that a response in progress continues and a later ChatGPT request in the same task can require login again in all four editions. Operators can assess whether signing out during a multi-turn task will affect the next turn. The services retain the prepared client. internal/chatgpt/api.go:87 checks the current authorization for each new request. Affected paths include README.md, README.zh-CN.md, README.zh-TW.md, README.ja.md. Keep service admission, the prepared connection, local revocation and request behavior unchanged.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 named scenarios, 60 conflict launches, three incomplete subscription terminals, help, wizard and loopback probes passed. Both isolated 82-package suites passed uncached with identical source digests. The first-run test did not distinguish absent variables from empty exports.

### Coverage Gaps
None.

<a id="round-42"></a>

## Round 42

[Implementation response](implementation.md#response-42)

### Verdict
**FAIL** — First-run diagnostics and sign-out documentation are correct. The new presence checks expose two benchmark fixtures that still depend on caller settings.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD 4a602071c27b2d25bcf7b83483b40a71a4ce6a38 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:5ee445eaa90fbf64c39a62887b4bff7db29a4cdaa38d6efc317cb172eeddda43, reviewer decision mode.
- Full feature inventory of 74 entries, 41 modified and 32 new. One committed knowledge record and no staged changes. Reviewed all 72 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:38c097cc46cd9328b0f5b61701621526f2a7342fd29cd25533404059a3d01f7c. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-38c097cc46cd9328b0f5b61701621526f2a7342fd29cd25533404059a3d01f7c.
- Isolated primary primary42 and independent authorization/trust specialist specialist42 completed five stages over the application and credential partitions. Both reviewers checked 72 retained files including the eight changes, launch resolution, test isolation and service admission. The primary identified two benchmark tests that inherit process inputs. They checked explicit changes, cancellation, selective removal, cache publication and stale default confirmation. The primary reviewed model admission, scenario history, deferred requests and input restoration. The specialist checked endpoint binding, protected stores, permission warnings, revocation and catalog recovery. Both reviewers verified all four README editions against the distinction between an active request and subsequent ChatGPT authorization. The primary checked feature documents. The specialist found no authorization gap. Test isolation is addressed separately from the requirement to reject invalid production inputs.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-082][P3] cmd/bench/main.go:216 — Two benchmark tests inherit invalid inputs from the caller. Export VULPINE_LLM_PROVIDER as empty before running the two benchmark harness tests. Both tests fail before reaching the runtime fidelity assertions, despite requiring no configured provider. RC1. The new lookup checks presence. The fixtures specify four of seven inputs and the first also inherits the caller home. The primary checked direct harness calls, injected lookups, services and child processes. The coordinator reproduced both failures in the isolated mirror.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R41-O1 verified. The seven overrides keep their presence information. The resolver propagates unshadowed errors before empty-provider handling. Tests distinguish an empty installation with explicit inputs from a clean first-run process and preserve CLI precedence and strict file diagnostics.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- The baseline 34 named cases, 60 conflicting launches, 56 blank overrides, four first-run controls, compiled help, wizard, terminals and loopback tests passed. Both isolated 82-package suites passed uncached with identical source digests. An additional cmd/bench run with VULPINE_LLM_PROVIDER exported empty failed at main_test.go:94 and mcp_runtime_test.go:22. Only two of nine caller environments passed the separate test-binary matrix.

### Coverage Gaps
None.

<a id="round-43"></a>

## Round 43

[Implementation response](implementation.md#response-43)

### Verdict
**FAIL** — The benchmark tests are isolated. The new TUI integration test can still select the Windows user profile for session storage.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD c4cbc2586daf14807fdbb65f20de457056701948 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:38c097cc46cd9328b0f5b61701621526f2a7342fd29cd25533404059a3d01f7c, reviewer decision mode.
- Full feature inventory of 76 entries, 42 modified and 32 new. Two committed knowledge records and no staged changes. Reviewed all 74 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:55e582e2e952c46ef4ee85bc0f26b71d62ed5dfb39353f4f1ca34570af049ac5. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-55e582e2e952c46ef4ee85bc0f26b71d62ed5dfb39353f4f1ca34570af049ac5.
- Isolated primary primary43 and independent authorization/trust specialist specialist43 completed five stages over the application and credential partitions. Both reviewers checked 74 retained entries including benchmark fixtures, explicit environment overrides and the two service gates. The primary traced runtime and session creation, including user home selection. The specialist traced permission review, dependent calls and active selection. The reviewers checked delayed input, history recovery, cancellation and scenario submissions. The specialist checked login status, authorization, private storage, permission display and protected destinations. The primary checked README guidance, dependencies, the additional profile record and feature documents. The benchmark harness obligations are verified. A separate TUI fixture uses the platform home before passing a different directory to its connection service.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
- [F-083][P3] cmd/vulpine/tui_runtime_test.go:50 — The new session integration test can write into the real Windows profile. Run TestSessionConnection on Windows with a normal USERPROFILE. The test can load personal settings and leave session files and messages under the caller profile. RC1. The fixture sets only HOME. The standard library reads USERPROFILE on Windows. Session creation and startup load the platform home but the connection service receives HOME. The primary compared benchmark, CLI child, service and key tests. The coordinator also checked the implicit identity lookup in privatefile.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R42-O1 verified. Both benchmark tests use a temporary HOME and USERPROFILE. They register restoration before removing the three optional inputs. The runtime and MCP assertions remain intact. The real resolver still rejects explicit blanks. Both harness tests passed with an empty exported provider and in all nine caller environments.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- The 34 named cases, 60 conflicting launches, 56 invalid overrides, four onboarding controls, three incomplete subscription terminals, help, wizard, loopback and nine benchmark environments passed. Both isolated 82-package suites passed uncached with identical digests. The exported empty-provider repeat passed. A supplemental macOS overlay simulating Windows home selection exposed 36 filesystem entries in a synthetic caller profile.

### Coverage Gaps
None.

<a id="round-44"></a>

## Round 44

[Implementation response](implementation.md#response-44)

### Verdict
**PASS** — Both reviewers verified the home isolation checks. A separate maintenance suggestion covers repeated editor cleanup.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD c4cbc2586daf14807fdbb65f20de457056701948 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:55e582e2e952c46ef4ee85bc0f26b71d62ed5dfb39353f4f1ca34570af049ac5, reviewer decision mode.
- Full feature inventory of 76 entries, 42 modified and 32 new. Two committed knowledge records and no staged changes. Reviewed all 74 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:1efeeaae748fe799b204f98bcfa62caed54cec11246a56f99246cbd09bbb834d. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-1efeeaae748fe799b204f98bcfa62caed54cec11246a56f99246cbd09bbb834d.
- Isolated primary primary44 and independent authorization/trust specialist specialist44 completed five stages over the application and credential partitions. Both reviewers examined the 74 retained entries, strict explicit input, interactive discovery and admission to service tasks. They traced session identity, provider changes, rejected switches, stale defaults and the home selected by the integration test. The primary checked blocked, queued and immediate submissions, draft recovery and the duplicated editor cleanup. The specialist checked protected stores, destination binding, error filtering, platform home selection and sign-out. The primary compared all four README editions, service behavior, feature artifacts and package guidance. The specialist verified the platform home selection in both changed fixtures and the existing account and private file contracts.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
None.

#### Maintenance Suggestions
- [M-012] internal/tui/model.go:2301 — The blocked, queued and immediate prompt branches duplicate history capture and five editor resets. Move the identical sequence ahead of the ordinary prompt checks while preserving the existing early returns. A reader can verify that every ordinary prompt is recallable without comparing three separate copies of the sequence. submitInput repeats the operations before connectionPending or modelRequired, queuePrompt and startPrompt. The tests for pending connections, model-free entry and queued prompts cover these branches. Affected paths include internal/tui/model.go. Keep command, local and scenario admission, history navigation, paste state, queue order and explicit resubmission behavior unchanged.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002. R43-O1 verified. TestSessionConnection sets HOME and USERPROFILE before creating a session, checks the relative session directory and passes that same home to newConnections. Its provider, effort, refusal, sign-out and identity checks remain. TestProtectedKeys shares both test home assignments. The Windows lookup simulation left the caller directory empty.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 named scenarios, 60 conflicting launches, 56 invalid overrides, four onboarding controls, help, wizard, three partial subscription terminals, loopback sessions and nine benchmark environments passed. The macOS home simulation passed and three Windows test binaries cross-compiled without Windows execution. Both isolated 82-package suites passed uncached with identical digests.

### Coverage Gaps
None.

<a id="round-45"></a>

## Round 45

[Implementation response](implementation.md#response-45)

### Verdict
**PASS** — The single history update preserves the distinct input paths and the manual submission rule. No defects or new maintenance were identified.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD c4cbc2586daf14807fdbb65f20de457056701948 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:1efeeaae748fe799b204f98bcfa62caed54cec11246a56f99246cbd09bbb834d, reviewer decision mode.
- Full feature inventory of 76 entries, 42 modified and 32 new. Two committed knowledge records and no staged changes. Reviewed all 74 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:77594423145c202b64cbf291fd68b1cc0a1a24607f5900bd810bc23006097773. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-77594423145c202b64cbf291fd68b1cc0a1a24607f5900bd810bc23006097773.
- Isolated primary primary45 and independent authorization/trust specialist specialist45 completed five stages over the application and credential partitions. Both reviewers examined 74 retained entries, terminal versus explicit startup and service checks on the original login. They checked publication, guarded default selection and retention of the active session. Both verified the shared history update and editor resets before admission, with separate handling of slash, shell and scenario input. The specialist verified permission warnings, key binding, private files, alias validation, diagnostics, redirects and revocation. The reviewers checked the four README editions, package guidance and current artifacts, including the two profile records. TestNoModelEditor, TestScenarioLoginRecovery and TestQueuedConnectionOrder cover the admission and recall boundaries. The editor reset does not grant permission to dispatch a previously blocked submission.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
None.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 named scenarios, 60 conflicting launches, 56 blank overrides, four onboarding controls, three incomplete subscription terminals, help, wizard, loopback, nine benchmark cases and simulated Windows home checks passed. Three test binaries cross-compiled for Windows. Both isolated 82-package suites passed uncached with identical digests.

### Coverage Gaps
None.

<a id="round-46"></a>

## Round 46

[Implementation response](implementation.md#response-46)

### Verdict
**PASS** — No new functional defect or coverage gap was identified. The two maintenance suggestions address account registration and secret comparison.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD c4cbc2586daf14807fdbb65f20de457056701948 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Complete review, reviewer decision mode.
- Full feature inventory of 76 entries, 42 modified and 32 new. Two committed knowledge records and no staged changes. Reviewed all 74 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:77594423145c202b64cbf291fd68b1cc0a1a24607f5900bd810bc23006097773. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-77594423145c202b64cbf291fd68b1cc0a1a24607f5900bd810bc23006097773.
- Isolated primary primary46 and independent authorization/trust specialist specialist46 completed five stages over the application and credential partitions. Both reviewers checked 74 retained entries, explicit and interactive launch, service task admission and retention of the original login. The primary traced first selection, shared defaults, stale confirmation, catalog failure and provider publication. Both checked blocked, queued and immediate input, cancellation, history and account-operation receipts. The specialist checked masks, credential files, endpoint binding, comparisons, redaction, redirects and logout. The primary compared the four README editions, dependency guidance, profile records and retained feature artifacts. The specialist identified comparisons of local credential values, with no evidence of a remote timing channel. Active requests and subsequent ChatGPT authorization checks retain their established behavior.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
None.

#### Maintenance Suggestions
- [M-013] internal/tui/connection_dialog.go:81 — Receipt tracking and the handler that saves the profile independently infer a first selection from the action, account and empty provider. Give ConnectionRequest a shared predicate for creation of the account profile. The terminal can identify the same storage operation that the command performs. requestConnection tracks choose without a provider and register. cmd/vulpine/connections.go:189 handles the first profile for those two actions. Affected paths include internal/tui/connections.go, internal/tui/connection_dialog.go, cmd/vulpine/connections.go. Preserve explicit activation on choose and retention of a working model on additional login. Keep receipts available before delivery.
- [M-014] internal/llmresolve/login.go:60 — The local login check compares key strings directly. Default promotion and active markers compare structures containing keys. Use crypto/subtle for key comparisons and preserve equality of all other fields. Check the directly related settings comparisons as well. The local checks follow the project security principle and both consumers use the same definition of an active connection. The login check reads the saved key. cmd/vulpine/connections.go:231 and :522 compare complete resolved configurations. No external timing channel was identified. Affected paths include internal/llmresolve/login.go, internal/llmconfig/config.go, cmd/vulpine/connections.go, internal/settings/strict.go. Preserve byte equality, rotation detection, model identity, rejected stale defaults and redacted diagnostics.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 named scenarios, 60 conflicting launches, 56 invalid overrides, four onboarding controls, three incomplete subscription terminals, help, wizard, loopback, nine benchmark cases and the simulated home check passed. Three test binaries cross-compiled for Windows. The two isolated 82-package suites passed uncached with identical source digests.

### Coverage Gaps
None.

<a id="round-47"></a>

## Round 47

[Implementation response](implementation.md#response-47)

### Verdict
**PASS** — Both maintenance obligations were verified. No further issues or maintenance suggestions were identified.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD c4cbc2586daf14807fdbb65f20de457056701948 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Incremental review since sha256:77594423145c202b64cbf291fd68b1cc0a1a24607f5900bd810bc23006097773, reviewer decision mode.
- Full feature inventory of 76 entries, 42 modified and 32 new. Two committed knowledge records and no staged changes. Reviewed all 74 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:27932117691b10e659ac959ed9ecc650eafbbadaf8a815bb877809c55fe9155e. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-27932117691b10e659ac959ed9ecc650eafbbadaf8a815bb877809c55fe9155e.
- Isolated primary primary47 and independent authorization/trust specialist specialist47 completed five stages over the application and credential partitions. The two reviewers checked the 74 retained entries and seven changes, explicit launch behavior and the original login check in both services. They traced registration and first selection through activation, storage and independent default confirmation. They checked shutdown receipts, cancellation, session history, queue admission and explicit resubmission. They checked key comparisons, alias validation, file protection, endpoint binding, redirection, rotation and disclosure controls. The primary checked the four README editions, dependencies and feature documents. Both reviewers verified CreatesAccountProfile across the receipt and storage paths. They also checked equal-length constant-time key comparison and exact matching of all remaining fields against TestCurrentRouteMarker, TestVaultRotation and the selection controls.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
None.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 scenarios, help, wizard, 60 conflicting launches, 56 blank overrides, four onboarding controls, three partial subscription terminals, loopback, nine benchmark cases and home simulation passed. The comparison and receipt overlay passed. Three Windows test binaries cross-compiled. Following a workspace scenario worker timeout, three focused repetitions and an uncached full race run passed. Both isolated 82-package suites passed uncached with identical digests.

### Coverage Gaps
None.

<a id="round-48"></a>

## Round 48

[Implementation response](implementation.md#response-48)

### Verdict
**PASS** — The complete review covered all five contracts and both partitions. No P0–P3 findings, maintenance suggestions or coverage gaps remain.

### Scope
- Default selector on 2026-1218-012745-tui-llm-onboarding, HEAD c4cbc2586daf14807fdbb65f20de457056701948 and origin/main merge base a637277002537089fbdf484e4eb98ed70dfd254c. Explicit feature .codexspec/specs/2026-1218-012745-tui-llm-onboarding. Complete review, reviewer decision mode.
- Full feature inventory of 76 entries, 42 modified and 32 new. Two committed knowledge records and no staged changes. Reviewed all 74 retained entries. Only .codexspec/specs/2026-1218-012745-tui-llm-onboarding/implementation.md and .codexspec/specs/2026-1218-012745-tui-llm-onboarding/review-code.md were withheld for separate record validation.
- codexspec-process-records-v1 projection sha256:27932117691b10e659ac959ed9ecc650eafbbadaf8a815bb877809c55fe9155e. Evidence at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-27932117691b10e659ac959ed9ecc650eafbbadaf8a815bb877809c55fe9155e.
- Isolated primary primary48 and independent authorization/trust specialist specialist48 completed five stages over the application and credential partitions. Both reviewers examined all 74 retained entries. They verified interactive discovery, strict unattended resolution and checks of the original login in Feishu and AgentOps before task preparation. They traced account registration, model catalogs, provider and capability publication, session retention and explicit default confirmation, including stale choices and same-name models. The reviewers checked ordinary and scenario submissions, recall, cancellation, deferred dispatch, shutdown receipts, masked keys and confirmation in small terminals. The specialist checked alias handling, file identity, atomic saves, endpoint-bound keys, competing credentials, login removal, redirects and redacted errors. The primary checked all four README editions, package dependencies, the two project records and the retained requirements, design, planning, test and review artifacts. Both reviewers confirmed the distinction between an issued ChatGPT request and authorization of later requests. They found no remaining trust, selection or input obligations.
- LOG and BUS cover precedence, billing and defaults. SEC covers credentials and permissions. CON and Go cover publication and task snapshots. ROB covers damaged inputs. PER covers local selection and catalog work. MAI covers current responsibilities. All applicable checks completed. No other language runtime or web framework participates.

### Findings
None.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. All 12 confirmed entries were assessed against REQ-001 through REQ-010 and NFR-001 through NFR-002.

### Verification Summary
- The coordinator ran git diff --check, go test ./..., go vet ./... and go test -race ./... in the feature workspace and the isolated offline mirror. All passed on the verified run. Mirror digests matched.
- All 34 scenarios, compiled help, wizard, 60 conflicting launches, 56 blank overrides, four onboarding controls, three incomplete subscription terminals, loopback checks and nine benchmark environments passed. The simulated Windows home and comparison overlays passed. Three Windows test binaries cross-compiled without native execution. A workspace worker timeout was followed by three successful targeted repetitions and a successful full race run. Both isolated 82-package suites passed uncached with identical source digests.

### Coverage Gaps
None.
