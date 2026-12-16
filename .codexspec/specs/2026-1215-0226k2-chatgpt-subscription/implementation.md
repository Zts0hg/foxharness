# Implementation record for ChatGPT plan usage

## Current status

**Delivery complete.** [Round 27](review-code.md#round-27) passed the complete review. All eight [tasks](tasks.md) and 25 scenarios have verification evidence. See the [scenario map](#scenario-map) and [final checks](#final-checks).

- **Getting started.** Run `fox config login` in an interactive terminal, authorize plan use in the browser, choose a model and save a profile. With the suggested name, start `fox -llm-provider chatgpt`. Open `/model` to refresh the account's catalog.
- **Usage.** Fox uses its own OpenAI registration, agent and tools. The service determines model availability and plan limits. Fox never silently switches to another model or an API key. Setting the profile as the default can also charge background and remote tasks to the plan. See the [setup guide](../../../README.md).
- **Credential protection.** Fox protects its private directory, file aliases and direct output of its credential file by built-in tools. The [December 15](#repair-14) and [December 16](#repair-17) decisions removed external fragment detection, log lookahead and screening of user and extension messages. Keep credentials out of prompts and trust only the extensions and programs you run under your account.
- **Verification limits.** Tests used synthetic identities and local callbacks on macOS. Real plan access and billing remain unverified. Other platforms received build checks only. A forced CodexSpec reinstall may overwrite the local compatibility fixes to the resolver and both index helpers.

## Initial implementation

<a id="initial"></a>
### Authorization and model integration

[Tasks](tasks.md) use isolated account fixtures. A real sign-in is outside automated testing.

T001 added private, rooted storage and OS locks. The new client was absent in the first build. `go test ./internal/chatgpt` then passed for separate registrations, unsafe files, concurrent rotation and local logout after remote failure.

T002 implemented loopback OAuth, RS256 verification, plan-scope checks and live catalog discovery. `go test -race ./internal/chatgpt` passed after the missing Login and Models methods were implemented. The tests generate their own signing key and exercise a real local callback.

T003 added explicit profile and host selection with conflict validation and settings round-trip coverage. The new tests failed to build until the account fields were present. The configuration packages passed. One combined run reported an agenthost failure with truncated details. Both the explicit model test and the complete agenthost package passed in isolation without changes. The original failure remains unattributed.

T004 added a shared streaming and aggregate Responses adapter. `go test ./internal/provider ./internal/modelinvoke ./internal/architecturetest` passed after the missing adapter was implemented. The serialized request test covers history, tool results, images, schema and effort. The failure table verifies safe diagnostics and no partial calls.

T005 added ChatGPT onboarding, sign-in, status, logout, optional probing and default warnings. Wizard tests first detected absent account actions and then passed with the existing configuration suite. Repetition isolated a five-second candidate worker probe timeout in the existing cancelled-worker fixture before model construction. Three focused repetitions passed without changing that test or its timeout.

T006 wired local browser controls and the account-specific model picker. Focused UI tests passed after adding both new commands to the exact built-in catalog expectation. The legacy model behavior, cancellation and exit alias assertions remain in place.

T007 verified service selection via `go test ./cmd/... -run TestChatGPTSelection` and exercised a complete synthetic permission review with `go test ./internal/permission -run TestPlanAuxiliaryReview`. The selected registration, lack of user effort, endpoint, schema and single request are asserted. Architecture checks passed. The CLI integration suite also exposed fixture startup timeouts during concurrent test runs.

### Acceptance checks before review

The first `fox exec` smoke test with a temporary HOME failed before the provider ran. `validateCLILLM` required a base URL even for an authorized profile. The regression in `cmd/fox.TestChatGPTSelection` reproduced it. That route now reuses `ValidatePlan` and rejects custom destinations. A fresh binary ran `config status`, refused noninteractive `config login` and reached the expected authorization error for `exec -llm-provider chatgpt -model example hello` with an unregistered account.

Regression tests also reproduced a prompt running on the previous model during an asynchronous switch, an SSE failure described using unrelated output, an accepted credential hard link, an unreadable oversized replacement and an omitted probe warning. Input now queues during selection. Stream diagnostics use only error fields. Storage validates the handle and serialized size, with owner checks on Unix and user-bound encryption on Windows. The wizard describes the real request before offering it. The focused tests passed.

<a id="scenario-map"></a>
### Scenario coverage after review

| Scenarios in [tasks](tasks.md) | Assertion evidence |
|---|---|
| T001-1 through T001-4 | `TestPrivateRegistrations`, `TestUnsafeStore`, `TestPrivateStoreRejectsHardLinks`, `TestPrivateStorePreservesReadableGrant`, `TestConcurrentRenewal`, `TestPlanRejectedRefresh`, `TestPlanGuardRefresh`, `TestPlanRenewalDeadline`, `TestSignoutStopsStaleWrites` |
| T002-1 through T002-4 | `TestPlanDeadlines` and `TestCatalogBodyInterruption` verify recovery guidance. `TestLogin` checks new, returning, denied, invalid and cancelled attempts. `TestCatalog` checks order, visibility, distinct account credentials, redirects, empty and failed catalogs. |
| T003-1 through T003-3 | `TestPlanSelection`, `TestResolveProfileSelectionPriority` and `TestExplicitChatGPTModel` cover priority, overrides, explicit embedding and conflict rejection. |
| T004-1 through T004-4 | `TestChatGPTResponses` asserts request fields, both factories, output, usage and failed stream handling. `TestPlanFailedStreamUsesErrorOnly` and `TestPlanRecoveryMessages` check diagnostic boundaries. |
| T005-1 through T005-3 | `TestPlanNewAccount`, `TestPlanWizard`, `TestLegacyDefaultOverwrite`, `TestPlanDeclineDefault`, `TestPlanProbeDeadline` and `TestPlanControls` check fresh setup, probe and default prompts, cancellation, profile retention, status, renewal and sign-out actions. |
| T006-1 through T006-3 | `TestChatGPTControls`, `TestChatGPTModelCatalog` and `TestChatGPTModelBeforeQueuedPrompt` cover user commands, catalogue order and failure, switching and stale results. `TestTUIInteractiveTargetModelAndEffortChangesAffectOnlyFutureRuns` verifies the shared persistence callback. |
| T007-1 through T007-3 | `TestChatGPTSelection` in all four commands, `TestExplicitChatGPTModel` and `TestPlanAuxiliaryReview` check shared composition, background review, task identity and absent credentials. These are local integration tests with no external services. |
| T007-4 | `TestPlanWrittenStore`, `TestPlanAccountStatistics`, `TestClientProgressRejectionKeepsPeerOpen` and the [December 16 input verification](#repair-17) cover file format, ordinary reports and message delivery. `TestOptionalPromptLink`, `TestMissingLinkRead`, `TestPlanGuardFileTools`, `TestPlanHostAliases`, `TestPlanLogAlias`, `TestPlanStoreOutput`, `TestPlanLogStore` and `TestPlanCheckpointCopy` cover the private file, aliases and direct output. `TestPlanStoreBoundary`, `TestPlanPublicBackup`, `TestPlanOrdinaryLogLimit` and `TestStopsAfterLimitWithoutDrainingReader` check ordinary inputs, byte limits and immediate stopping. |

### Initial release checks

T008 updated both READMEs and the package boundary guide. `go test ./...` passed for all 81 packages with tests after the CLI admission fix. Earlier full runs included worker probe timeouts in extension fixtures. A serial rerun resolved the probe failures, but initially picked up an in-progress platform test helper and later the CLI regression before its fix. No timeouts or assertions were relaxed. `go test -race` passed for the changed behavior in chatgpt, llmconfig, llmresolve, provider, configcmd, tui and permission. `go vet ./...`, a follow-up `go vet ./cmd/fox`, `gofmt -l` and `git diff --check` passed. The account package cross-built for Linux and Windows amd64. Runtime tests used macOS. Live account eligibility, browser consent, model access and actual allowance consumption remain untested. See [review history](review-code.md).

## Repairs and significant events

Each section describes the tests and scope at the time. For current behavior see the [December 15](#repair-14) and [December 16](#repair-17) decisions. The corresponding [formal reports](review-code.md) retain their original findings and priorities.

<a id="repair-1"></a>
### Repair 1 — Account isolation, recovery and project utilities

[Round 1](review-code.md#round-1) identified twelve defects and one maintenance opportunity. The user confirmed private local files with built-in tool safeguards and the existing trust boundary for arbitrary programs running as the same OS user. The original tool update stayed in commit `66f6805`. The feature branch restored special filename handling.

- [F-001](review-code.md#round-1-f-001). Home-as-workspace tests returned the synthetic grant through direct paths, aliases, shell output and the Autodev persona. Added private path, file identity and account dump checks before the affected built-in tools, tool result copies, shell output and file prompts. Tests now reject the grant, including links. This does not sandbox external programs.
- [F-002](review-code.md#round-1-f-002), [F-008](review-code.md#round-1-f-008) and [F-012](review-code.md#round-1-f-012). The replacement test reloaded a mixed profile. The warning test confirmed that padded names and mixed-case auth bypassed the notice. The wizard clears conflicting fields during plan profile replacement and normalizes default lookups. The model save callback rechecks the profile registration. Tests cover both directions and a profile rebound while the picker was open.
- [F-003](review-code.md#round-1-f-003) and [F-011](review-code.md#round-1-f-011). Six permanent refresh responses retained unusable grants in tests. The client classifies OAuth strings and structured errors using [OpenAI recovery guidance](https://developers.openai.com/siwc/token-sharing-open-source/errors-and-recovery), advances the record generation on rejection and preserves grants on transient failures. A cancellation test lost the sign-out warning. The terminal now waits for the bounded revocation result.
- [F-004](review-code.md#round-1-f-004), [F-005](review-code.md#round-1-f-005), [F-006](review-code.md#round-1-f-006) and [F-007](review-code.md#round-1-f-007). The additive estimator counted cached input twice. The adapter subtracts the [cached subset](https://developers.openai.com/api/docs/guides/prompt-caching/) before exposing usage. Tests also reproduced lost overflow and image denial categories, and admitted unfinished calls. The adapter preserves safe HTTP 400 recovery signals before the stream and rejects a batch containing explicitly unfinished calls.
- [F-009](review-code.md#round-1-f-009) and [F-010](review-code.md#round-1-f-010). The special-name test first stopped on a missing fixture HEAD. Testing the actual classifier independently reproduced the incorrect binary result for a text file named `-`. Restored literal path handling. The lock simulation raised ENOTSUP before the critical section. Both helper copies now use exclusive creation when hard links are unavailable, including ownership checks and cleanup. The two offline cases in `scripts/test_codexspec_compat.py` passed. The install manifest retains upstream digests. A forced reinstall can overwrite these local compatibility fixes.
- [M-001](review-code.md#round-1-m-001). The four command tests repeated the same home and rejection checks. Consolidated those in `internal/testsupport/entryfixture`, retaining each real command entry. All four focused tests passed.

The updated code passed ordinary and race suites across 82 packages including default parallelism, vet, formatting, architecture and package-test checks. An offline CLI overlay with the real runtime executed read_file and sent the matching call ID and file bytes to the simulated service before a background request. All three requests used the selected account, with the fixture token confined to the authorization header. [Round 2](review-code.md#round-2) assessed this state.

<a id="repair-2"></a>
### Credential sources, schema, defaults and settings ([round 2](review-code.md#round-2))

- [F-P1](review-code.md#round-2-f-p1) and [F-A02](review-code.md#round-2-f-a02). The runtime tests exposed fixture data through linked instructions, skill and memory files. A real file checkpointer tracked the private path before tool rejection and a later rewind overwrote a linked store.
- [F-P7](review-code.md#round-2-f-p7). Three source files were incorrectly blocked by unrelated strings and example data.
- [F-P2](review-code.md#round-2-f-p2). The actual HTTP payload left rationale optional despite the [strict schema requirement](https://developers.openai.com/api/docs/guides/structured-outputs#all-fields-must-be-required).
- [F-P3](review-code.md#round-2-f-p3), [F-P5](review-code.md#round-2-f-p5) and [F-P6](review-code.md#round-2-f-p6). Red tests showed billing changed after declining the default in both directions, an obsolete snapshot restored A over B, and two mixed-case account keys survived replacement.
- [F-P4](review-code.md#round-2-f-p4). Both slash exits and double Ctrl+C quit before the sign-out result.
- [F-TOOL-1](review-code.md#round-2-f-tool-1). An injected transient ownership-read error left the native lock after publication.

The second repair set applied shared credential checks to prompt sources, memory, review and task files, and checkpoint middleware and filesystem access. The second version checked the JSON store structure. [Round 16](#repair-16) replaced that inference with a dedicated file signature. An early account matcher also caught example objects in ordinary source. The regression suite at the time exercised four real files, standalone database headers, clipped output and escaped output. The runtime may use the dependency-free file guard for these inputs. Its import test and dependency table document that edge.

The permission request requires all four declared fields. Sign-out blocks the two slash exits and double interrupt until the result is delivered. The first fix blocked all default profile replacements after a declined default prompt. [Round 23](#repair-23) limited that check to replacements involving a subscription. Case-insensitive cleanup covers the field names accepted by the decoder. Settings writers compare the loaded bytes under a cross-process lock before replacement. An initial check prevented recovery from malformed JSON and could retain credentials through a settings link. Separate tests exposed these cases. Conflict detection now keeps the observed bytes when parsing fails, handles null, and refuses private settings links.

The two helpers retry transient ownership verification once and report an error if ownership remains uncertain. Both compatibility tests and twelve additional offline lock simulations passed, including persistent read failure and competing ownership in both publication modes for each helper. The Windows build initially rejected a nil handle. Using the zero handle fixed it. The account and settings packages cross-built for Windows, Linux, FreeBSD and Plan 9 on amd64. These checks do not establish runtime authorization support on each system.

One suite had loaded its dependency graph before the new settings import, causing an intermediate package build failure. On the fixed tree all 82 tested packages passed both serial and default go test runs and the race suite with limited and default parallelism. Vet, format, whitespace and package-test checks passed. No timeouts or assertions were relaxed.

[Round 3](review-code.md#round-3) verified the primary file tools, prompt reads, declined defaults, snapshot comparison, schema request, source filtering and post-publication lock checks. It identified additional consumers and failure paths.

<a id="repair-3"></a>
### Cancellation, snapshots and child processes ([round 3](review-code.md#round-3))

- [F-PRI1](review-code.md#round-3-f-pri1). Normalizing a single alias had removed entire branches when an older installation had written both spellings. A preference update lost three extension values. The settings writer now patches each spelling separately and retains unrelated data even when keys conflict. The mixed-document test covers a preference save and both billing changes.
- [F-PRI2](review-code.md#round-3-f-pri2), [F-PRI3](review-code.md#round-3-f-pri3) and [F-PRI7](review-code.md#round-3-f-pri7). The red tests reproduced late session links, backup and restore of database copies, and command data entering embedded prompts, Autodev and benchmark diagnostics. The fix checked state history at use, inspected the source before creating the destination and filtered captured command output before expansion or report construction. Tests at this stage included a header split across read boundaries and all three command paths.
- [F-PRI4](review-code.md#round-3-f-pri4), [F-PRI6](review-code.md#round-3-f-pri6) and [F-A5](review-code.md#round-3-f-a5). Cancellation before obtaining the lock left an active grant, framework shutdown lost the final warning, and a cancelled catalog fetch concealed a committed login. The CLI catches logout signals and gives local cleanup a bounded independent lifetime. Terminal shutdown preserves the account outcome. The sign-in and cost notice survives catalog failure. A separate process sent itself SIGINT inside a synthetic revoke call and verified the actual command warning and lack of a usable local token.
- [F-PRI5](review-code.md#round-3-f-pri5). A shell command, new session and compaction each started while a catalog selection was pending. The terminal checks pending selection before dispatch and before consuming queued work. Tests assert the queued prompt starts on the newly selected model.
- [F-A7](review-code.md#round-3-f-a7). The HTTP fixture first approved an example object quoted inside a refusal. Typed refusals now end structured permission review. A second case embedded the same object in ordinary explanatory text and reproduced unsafe parsing. The adapter checks the whole strict answer against its schema before legacy recovery. Ordinary chat refusal text stays visible.
- [F-PRI8](review-code.md#round-3-f-pri8). The initial metadata failure left a lock before publication, a different phase from the post-publication read failure. The helpers now retain the exclusive descriptor through writer close and compare it with the path on initialization failure. Offline tests inject the initial metadata error and a close error, check index preservation and exercise reacquisition.

All focused packages and both Python compatibility tests passed. The ordinary suite passed. The two-worker race run hit startup deadlines for extension fixtures in cmd/fox and internal/agenthost with no race report. The serial race suite, default race suite and normal suite subsequently passed across all 82 tested packages. Vet, formatting, whitespace and package checks passed without relaxing test conditions.

[Round 4](review-code.md#round-4) verified the eighteen incoming checks, including the typed refusal. It also identified a separate mixed-response path and two integration edge cases.

<a id="repair-4"></a>
### Tool admission, model display and host paths ([round 4](review-code.md#round-4))

- [F-AUTH1](review-code.md#round-4-f-auth1). A completion containing an unsolicited call and an approval example bypassed the schema check. The adapter now checks each function against the exact tool list supplied for that request before allowing a tool turn. The first direct test lacked a resolved protocol. With a valid configuration it reproduced both unsolicited and undeclared calls. The permission transport exercises both valid and invalid text accompanied by an unsolicited call. The existing positive test still accepts declared tools.
- [F-4-PRI1](review-code.md#round-4-f-4-pri1). A 60-column reproduction hid the distinguishing ID suffix and the active marker. The picker puts the marker first, wraps the focused ID separately from its label and allows scrolling with the left and right keys. A regression covers a 512-character ID.
- [F-4-PRI2](review-code.md#round-4-f-4-pri2). The host-specific hard-link test initially lacked a way to identify an independent home. The host, child runner and automatic memory registry now bind file tools to that home. Tests cover reads and changes through a hard link in a sibling workspace.
- [M-PRI1](review-code.md#round-4-m-pri1). Confirmed both provider factories and the command help omitted the plan route. A single factory diagnostic and the two flag descriptions now identify the profile requirement. Tests check both factories and actual flag help. This changes neither accepted arguments nor machine output.

Focused regressions passed for the adapters, permission reviewer, file tools and TUI. Both serial and default invocations of `go test ./...` and `go test -race ./...` passed for all 82 tested packages. Vet, formatting, diff checks and the package-test check passed.

[Round 5](review-code.md#round-5) verified the three follow-ups and the help text from round 4. Two reviewers independently identified the same uncompleted message path. The combined report counts it once.

<a id="repair-5"></a>
### Response completion and settings recovery ([round 5](review-code.md#round-5))

- [F-AUTH5-1](review-code.md#round-5-f-auth5-1). The mock permission service returned an explicitly unfinished message containing a valid approval. The reviewer approved it. The earlier [function-call check](review-code.md#round-1-f-007) protected only that item type. All output items now share the status check. The adapter requires final output and rejects explicit error details, incomplete items and malformed message content before returning any call. Deltas only drive display. Both aggregate and streaming tests rejected all eight contradictory events after the change, and the synthetic permission review escalated.
- [F-5-PRI2](review-code.md#round-5-f-5-pri2). A numeric model field left old bytes available for merging after typed decoding failed. Saving a new profile under the old name revived a declined default. A different name left the new profile unreadable. A third case used a valid document with two spellings for an explicitly cleared default. The loader now retains rejected bytes for conflict detection alone and saves the effective default across existing aliases, including an empty value. All three wizard round trips passed.
- [F-AUTH5-2](review-code.md#round-5-f-auth5-2). An AgentOps log sharing the account file's identity was searchable even on a miss. The reader checked file identity before scanning and initially screened lines before matching. [Round 14](#repair-14) restored the original matching behavior. Both queries now fail identically. Root containment, bounded reads, cancellation and ordinary search tests passed.
- [F-AUTH5-3](review-code.md#round-5-f-auth5-3). Shell and file results reproduced disclosure of an exported registration outside the database wrapper. At this point the shared output check recognized one flat record, including quoted and formatted JSON. This behavior was later [withdrawn](#repair-14). Initially the new Go fixtures embedded complete JSON-shaped records directly in the source. With the matcher removed the source check passed and the disclosure still reproduced. Building the fixtures at runtime preserved the same record values and the existing assertion that ordinary source stays readable. The matcher then passed both the disclosure tests and the source regression.

Ten focused packages passed. All 82 tested packages passed both `go test ./...` and `go test -race ./...` at limited and default parallelism. Vet, formatting, whitespace and package coverage checks passed.

[Round 6](review-code.md#round-6) verified the response, profile and log alias checks. It retained the [single-registration obligation](review-code.md#round-5-f-auth5-3) for partial output. Both reviewers reproduced the log issue. The specialist also identified size limits at independent consumers.

## Historical work on external diagnostics

The user withdrew these rules in [round 14](#repair-14). The team removed the code and tests for recognizing external fragments and reading ahead in logs. Improvements to ordinary log behavior, the shared shell buffer and CLI documentation remain.

Each of the eight changes below passed `go test ./...` and `go test -race ./...` across 82 tested packages under both limited and default parallelism. Static checks passed. The independent reviews exposed additional cases in the provisional requirements, which explains why the scope was reconsidered.

<a id="repair-6"></a>
### Truncated output ([round 6](review-code.md#round-6))

- [F-AUTH6-1](review-code.md#round-6-f-auth6-1) and [F-AUTH6-2](review-code.md#round-6-f-auth6-2). An intact diagnostic was blocked, but line selection and prefix limits discarded the identifying fields before classification. All six focused packages first failed. A shared check recognized credential fields ending at a line or buffer boundary. Search stopped at its existing limit and read at most one bounded line at a time. The tests cover matching and missing queries, every position within either synthetic token, raw and quoted fragments, the file and command limits, benchmark overflow reporting and Autodev snapshots. They also check ordinary complete objects and source code. All focused tests passed.

[Round 7](review-code.md#round-7) retained all three obligations from rounds 5 and 6. It identified two counterexamples outside the original test matrix.

<a id="repair-7"></a>
### Multiline logs and early stopping ([round 7](review-code.md#round-7))

- [F-AUTH7-2](review-code.md#round-7-f-auth7-2). Independent Go tests using an external overlay reproduced a two-line registration with both secret fields and the closing brace on the second line. A one-result AgentOps search exposed the synthetic access value. Two rounds of matching complete and partial records still left a registration disclosure at this boundary.
- [F-AUTH7-1](review-code.md#round-7-f-auth7-1). The same overlay confirmed that formatting an ordinary Access and Refresh object or a source map could suppress it. The log reader rejected the ordinary query too. This could prevent checkpoint creation before a permitted write.
- `TestPlanCompleteDocuments` and `TestPlanWrappedLogs` failed outside the reviewed tree. The normal and race suites for the reviewed tree passed. The repeated disclosure and a conflict between context needed for classification and [AgentOps early stopping](../2026-0808-17255q-agent-architecture-decoupling/requirements.md) stopped automatic repair for a decision.

The interim [DEC-003 clarification](requirements.md) allowed up to 64 KiB of additional inspection for suspected credentials in AgentOps. It required ambiguous data to stay private. Ordinary log search still stopped at the limit.

The overlay counterexamples became regression tests under the scope then in effect. The checkpoint regression first had the file-copy arguments reversed. After correcting the fixture it reproduced the denial for a short public document and a document crossing a buffer boundary. A buffered log reader held the unfinished object, inspected suspicious fields before matching and left subsequent lines available to the scanner. Ordinary source, stored settings, registry results and checkpoint windows used whole-record context. Clipped command and file inputs retained a separate end-of-buffer check. Focused tests passed for the mixed layout, registration aliases, public logs through the registry, the exact 64 KiB boundary and one byte beyond it, backups, cancellation, line and match limits.

[Round 8](review-code.md#round-8) confirmed the original two-line and ordinary first-match fixtures. It retained the five obligations for additional cases involving nested structures, input boundaries, checkpoint windows and quoted braces. The shared report counts duplicate findings from the two reviewers once.

<a id="repair-8"></a>
### Nested entries and ordinary documents ([round 8](review-code.md#round-8))

- [F-AUTH8-1](review-code.md#round-8-f-auth8-1) and [F-AUTH8-5](review-code.md#round-8-f-auth8-5). The public nested metadata test failed because the most recent brace belonged to a sibling. Searching beyond the buffered data also swallowed an injected read failure. The reader tracked enclosing objects outside quoted strings, resolved a suspect field from its own object and kept a deferred read error until the scanner reached it. The same input passed for both a one-match stop and a longer query that must report the error.
- [F-AUTH8-2](review-code.md#round-8-f-auth8-2), [F-AUTH8-4](review-code.md#round-8-f-auth8-4) and [F-8-PRI2](review-code.md#round-8-f-8-pri2). A 5,000-byte value starting in one buffer and ending in the next escaped backup checks. Quoted braces in an email split the record. Ordinary scheduling and access-control documents also triggered the old patterns. A shared field scanner retained object and quote state across reads and distinguished a Fox registration from ordinary fields. An initial version counted the Accounts key before confirming its map value, hiding a Go source fixture. Requiring the object delimiter restored source readability. Regressions cover both registration field orders, braces, clipping, the long value and ordinary examples.
- [F-AUTH8-3](review-code.md#round-8-f-auth8-3). Ordinary YAML failed the file read, edit and command checks because a complete input was assumed to be a prefix. File, memory, command, benchmark and automation consumers used the actual truncation state. Separate tests covered whole inputs and retained prefixes.

The focused checks passed in 15 packages and the static checks passed.

[Round 9](review-code.md#round-9) verified the mixed-line layout, complete YAML, quoted braces, delayed read errors and ordinary access-control examples. Reviewers found a separate JSON string encoding, quoted words and an input path to generated artifacts. The coordinator retained the union of unresolved checks.

<a id="repair-9"></a>
### Quoted reports, backlog intake and the command buffer ([round 9](review-code.md#round-9))

- [F-AUTH9-1](review-code.md#round-9-f-auth9-1). Serializing a registration as a diagnostic string hid its opening brace from the field scanner. The new tests failed for a whole and clipped result and a checkpoint split at a string escape. The second pass separated inner quotes from the enclosing diagnostic and carried escape state between buffers. Both compact and formatted records are covered.
- [F-9-PRI2](review-code.md#round-9-f-9-pri2) and [F-AUTH9-2](review-code.md#round-9-f-auth9-2). Three ordinary inputs prevented the next public line from being returned. The log reader decoded the original bytes and distinguished a quoted word in free text from a field requiring inspection. Ordinary and sensitive log tests passed together.
- [F-9-PRI3](review-code.md#round-9-f-9-pri3). The test admitted a copied registration in a normal backlog file. Direct delivery to a model was unproven. The actual copy path through the ledger and generated requirements established the impact. The parser rejected this input before materialization while preserving accepted descriptions exactly as required by [backlog intake](../2026-0630-210373-backlog-add/requirements.md).
- [M-AUTH9-1](review-code.md#round-9-m-auth9-1). Two concurrent buffers held identical limit and filtering logic. The command, read-only and supervised modes now share the internal shell buffer. The final check on injected results remains in place. Focused tests in 15 packages passed.

[Round 10](review-code.md#round-10) verified ordinary source, metadata, wrapped lines, backups, plain quoted words, backlog handling and the shared command buffer. It retained the diagnostic, clipping and JSON logging checks for additional quoting, interruption and value-position examples.

<a id="repair-10"></a>
### Partial commands and public log values ([round 10](review-code.md#round-10))

- [F-AUTH10-1](review-code.md#round-10-f-auth10-1). The previous string projection missed an additional pair of quotes around the record, including a quoted diagnostic passed to structured logging. Full output, a clipped value and the chunked file check failed. The projection tracked backslash runs and the beginning of a quoted object independently of its surrounding message. The compact, formatted and nested examples passed.
- [F-AUTH10-2](review-code.md#round-10-f-auth10-2). Command cancellation left a partial value below the byte cap. The timeout test and Autodev test both returned it. After removing an unused test import the benchmark case also reproduced the problem when the opposite stream overflowed. Command readers conveyed interruption independently of capacity, including inherited cancellation and termination. The original timeout, exit status and truncation reporting remain separate.
- [F-10-PRI1](review-code.md#round-10-f-10-pri1). A public JSON value at the end of a line caused a long second line to be read before the limit check. Both quoted values reproduced this behavior. The reader checked the position of an apparent key before requesting context. A one-match query returned the first line without further reads.

[Round 11](review-code.md#round-11) verified command interruption, ordinary quoted prose and complete JSON fields. It kept the value and diagnostic checks open for arrays and for a log source ending during serialization.

<a id="repair-11"></a>
### Array boundaries, quoted records and CLI references ([round 11](review-code.md#round-11))

- [F-11-PRI1](review-code.md#round-11-f-11-pri1). Both reviewers found that the comma between array items could trigger a read after the first public match. `TestPlanLogArrays` reproduced that extra read for both names, including after a nested array. The reader tracked object and array boundaries independently. Only objects can introduce a field after a comma.
- [F-AUTH11-2](review-code.md#round-11-f-auth11-2). In the initial fixture a second key on the same line prevented disclosure. Moving it to the following line reproduced disclosure with large metadata in either the parent or the record itself. The reader preserved structural positions when old bytes expired. It retained recent nested context and hid fields whose enclosing object could no longer be checked.
- [F-11-PRI2](review-code.md#round-11-f-11-pri2). A diagnostic can end inside a credential before a Fox reader has imposed any limit. `TestPlanLogBoundary` reproduced this in both direct and quoted serialization. An additional test found the same outcome with literal quotes around a plain diagnostic. The reader checked interrupted strings and continued bounded inspection of ordinary multiline objects. All variants passed for both credential fields.
- [M-11-PRI1](review-code.md#round-11-m-11-pri1). The flag help and setup chapters included the subscription mode, but the common CLI references omitted it. Updated both languages and checked the login, status, sign-out and profile requirements against the CLI. No command behavior changed.

Fresh tests in the log search, private file, AgentOps, CLI, configuration and tool packages passed.

[Round 12](review-code.md#round-12) verified ordinary values, arrays, long prefixes, reader limits, full and chunked registrations and both CLI references. It retained the interrupted diagnostic obligations.

<a id="repair-12"></a>
### Interrupted diagnostics ([round 12](review-code.md#round-12))

- [F-12-PRI1](review-code.md#round-12-f-12-pri1). If a service shortens the diagnostic before serializing it, the enclosing JSON can supply the inner record's missing closing delimiter. In this case the log reader returned the synthetic value at the one-match limit.
- [F-AUTH12-2](review-code.md#round-12-f-auth12-2). A source ending during serialization was protected by the log reader, but the ordinary reader, command output filter and backup check accepted the same bytes. Each finished its own read successfully.
- An external Go test overlay exercised both credential names and both orders of truncation. `TestPlanSourceBoundary` failed 14 of 16 checks. The ordinary suite and race suite were green for the reviewed tree. No real credentials were involved.

The two earlier attempts to protect interrupted diagnostic strings in [round 10](#repair-10) and [round 11](#repair-11) left an exposure when the source itself was incomplete. Automatic repair stopped for a decision on interpreting incomplete data outside the credential directory. Both findings and the two remaining incoming obligations were carried into the next review.

The next [interim decision](requirements.md) covered interrupted records bearing Fox registration and account identity as well as a credential field. Ordinary permission fields remained readable. The cases involved synthetic copies made outside Fox. No ordinary sign-in, renewal or model request was found to log account records.

The two counterexamples became `TestPlanSourceBoundary`, covering files, command output, log search and checkpoint input. Additional cases covered both credential names, a plain source, quotation, nested messages and a 64 KiB file boundary. `TestPlanExternalCopies` moved the cut through the value one byte at a time. The tests initially exposed both the original leaks and a further loss of context in nested messages. `TestPlanExternalPermissions` reproduced a separate denial for ordinary permissions.

The initial replacement missed a combination of a plain prefix and an escaped key at a Fox output limit. Restoring the original content check reproduced its previous green package result and its recorded file digest. A full identity check on the original inventory no longer applied because the new test file had been added. The corrected reader retained the cap-specific checks and evaluated unfinished objects at the end of each quoted message or input stream. Enclosing delimiters could no longer complete the inner registration.

`TestPlanPublicReportSelection` showed that the registry could classify one selected line of a public report as if it were the entire source. The interim implementation marked selected log lines as already checked and continued checking whole records and quoted diagnostics at the registry. Six focused packages passed, including architecture checks.

[Round 13](review-code.md#round-13) verified the two serialization orders, the file and checkpoint consumers and escaped messages. It retained the plain diagnostic check for bracketed text.

<a id="repair-13"></a>
### Line boundaries in copied reports ([round 13](review-code.md#round-13))

`TestPlanLogStoreContext` reproduced all three findings for both credential names. The experimental log reader carried the shared detector's field state across physical lines. An open credential field triggered inspection on a copy of that state, ending at the relevant object boundary. This removed the separate history buffer and JSON parser from log search.

- [F-13-PRI1](review-code.md#round-13-f-13-pri1). Store identity remained visible even when the host field followed the accounts map. Both key orders and an unfinished record passed.
- [F-AUTH13-1](review-code.md#round-13-f-auth13-1). The experimental detector recognized an interrupted plain registration inside a diagnostic with brackets on the same or a preceding line.
- [F-AUTH13-2](review-code.md#round-13-f-auth13-2). A subsequent ordinary log line no longer made an unrelated permission fragment private. At a known source end the detector checked account identity. The inspection limit still hid ambiguous records.

Fresh tests passed in the private file, log search, tool, AgentOps and checkpoint packages.

[Round 14](review-code.md#round-14) verified store identity and ordinary permission lines under the earlier scope. It still reported a plain-text diagnostic in an outer unterminated object.

## Final credential scope and compatibility

<a id="repair-14"></a>
### Removing external fragment detection ([round 14](review-code.md#round-14))

[F-14-PRI1](review-code.md#round-14-f-14-pri1) combined the two reviewers' examples. A synthetic record following an unfinished permission line or enclosed in the plain output of a Go struct escaped detection. The initial repair still depended on the next message's quotes. Tests passed after separating those boundaries. The examples required an external program to copy and rewrite a registration. No corresponding normal Fox producer was identified.

The user questioned the scope of this work and explicitly withdrew external fragment detection in the [final DEC-003 decision](requirements.md). This superseded the 64 KiB lookahead and the requirement to reconstruct diagnostic messages. The earlier findings, severity assignments and tests above describe the scope at the time. The external format variations and their tests were removed. The original scanner and early stopping were restored, keeping opened-file identity checks and filtering direct account-file dumps. The file guard recognizes the store Fox writes, including the header before output limits. The general diagnostic parser, the registry exception for selected lines and special tracking of command interruption were removed.

`TestPlanOrdinaryLogLimit` and `TestPlanStoreBoundary` reproduced unintended denials under the previous implementation. With the narrower behavior those checks and the direct credential-file, alias, shell and checkpoint tests passed. Ten focused packages passed. The next independent review evaluated the remaining requirements.

Restricted and default runs of `go test ./...` and `go test -race ./...` each passed all 82 tested packages under the December 15 decision. Vet, formatting, diff and package coverage checks also passed.

[Round 15](review-code.md#round-15) independently confirmed that the final DEC-003 decision superseded the three external message obligations. It identified two distinct whole-file paths and one ordinary log compatibility defect.

<a id="repair-15"></a>
### Encrypted files and ordinary statistics ([round 15](review-code.md#round-15))

- [F-15-PRI1](review-code.md#round-15-f-15-pri1). Checks for JSON could miss an independent copy of the Windows DPAPI ciphertext. This did not demonstrate plaintext disclosure. A synthetic sealed file failed output and backup checks. A non-secret signature now identifies new encrypted files without decryption. Windows still accepts the unsigned prototype format on read. `TestPlanWrittenStore` checks the actual file created by the host platform. The Windows packages and test binaries were cross-compiled, with DPAPI runtime validation still outstanding.
- [F-15-PRI2](review-code.md#round-15-f-15-pri2). `TestPlanStoreAdmission` recorded one run for an accidental complete file input. The initial repair checked task and display text before persistence. The [December 16 decision](#repair-17) removed this check. An isolated CLI binary with a temporary home rejected a synthetic store redirected to `fox exec` without echoing the marker. No run record or marker was present in the eight output and configuration files.
- [F-AUTH15-2](review-code.md#round-15-f-auth15-2). `TestPlanAccountStatistics` reproduced the denial for one-line and two-line metrics documents. The initial repair checked the account record shape in the store. Both statistics cases pass through the original log search and the registry unchanged.

The focused checks passed across eight packages. The credential, settings and file protection packages cross-built for Windows, Linux, FreeBSD and Plan 9 on amd64.

The first limited normal and race runs each had one worker timeout. `TestWorkerScenarioDelegationPersistsUntrustedChildTask` timed out during fixture installation and `TestRealProbeFailureRetainsSuccessfulSelection/core` during a package candidate probe. Both tests passed in isolation with their original timeouts. Serial and default full ordinary and race runs then passed all 82 tested packages without code changes. Vet, formatting, diff and package coverage checks passed.

[Round 16](review-code.md#round-16) verified the Windows file signature and the ordinary task admission check. It found two remaining problems with the scope of that protection.

<a id="repair-16"></a>
### File signatures and temporary input checks ([round 16](review-code.md#round-16))

- [F-16-PRI1](review-code.md#round-16-f-16-pri1). A public permissions report and a compact report containing IDs and counts both failed `TestPlanAccountStatistics`. Ordinary JSON fields could not reliably distinguish a service report from the account file. The compact JSON written by Fox now starts with a dedicated format identifier. Direct output checks compare fixed headers. Backup checks read only the length of the longer signature at offset zero. This removed the generic JSON decoder and regular expression. Tests use the same synthetic document across packages and `TestPlanWrittenStore` separately verifies a file written by the actual client. Backup tests cover both native formats. Externally padded or reordered JSON is outside the final decision.
- [F-AUTH16-2](review-code.md#round-16-f-auth16-2). Reproduction required directly supplying the complete account file. `TestPlanCompactionInput` observed a call to the compactor. `TestPlanWorkflowFile` observed delivery to a permissive worker and return through its progress and result channels. `TestPlanQuestionInput` received the user answer with quoted credentials. The initial repair checked headers before forwarding or quoting input. The [December 16 decision](#repair-17) removed those checks. No normal login or inference flow produced these inputs.

All four regressions and thirteen affected packages passed. The CLI redirection check again rejected the synthetic document without a run record or persisted marker. Windows, Linux, FreeBSD and Plan 9 amd64 package builds and Windows account and private file test compilation passed. Both offline CodexSpec compatibility tests passed.

The initial full run had three candidate worker probe timeouts during fixture installation in `internal/packageloader` (service borrowing, project reinstallation and worker isolation). Those cases passed together in 3.7 seconds with their original five-second deadlines. With `GOMAXPROCS=2`, serial and default package scheduling passed all 82 tested packages in both ordinary and race modes. Vet, formatting, package and diff checks passed.

[Round 17](review-code.md#round-17) confirmed that ordinary log search was restored and that complete files were protected on the tested paths. It raised additional examples requiring someone to submit the file contents directly.

<a id="repair-17"></a>
### Input supplied by users and extensions ([round 17](review-code.md#round-17))

The ordinary and race suites passed at this point. The four findings below were independently reproduced with a temporary Go test overlay and a synthetic store. They did not arise during sign-in, model selection or an ordinary request. No real grant was used.

- [F-17-PRI1](review-code.md#round-17-f-17-pri1). A forked slash command received the marker value from a pasted account file after argument parsing removed the quotes. This kept the task input obligation from round 15 open after two repair attempts.
- [F-AUTH17-1](review-code.md#round-17-f-auth17-1). An approval responder submitted the entire file as denial feedback. The permission wrapper returned that text outside the base registry.
- [F-17-PRI2](review-code.md#round-17-f-17-pri2). A worker supplied the entire file as the partial output of a failed invocation. The public error chain retained a second reference. This kept the workflow output obligation from round 16 open.
- [F-17-PRI3](review-code.md#round-17-f-17-pri3). A worker supplied the file as a progress notification. The router returned an ordinary error. Inspection of the client confirmed that this classification closes the shared connection. The overlay checked the error type without starting a live worker.

The repeated task input issue triggered the two-attempt stop. The four new and two unresolved obligations were retained for reconciliation with the user decision about explicit input and third-party extension data.

### December 16 scope decision

The [confirmed decision](requirements.md) limits the protection to credentials Fox manages and data it obtains through its own file readers and command capture. A person submitting text as input and an extension sending independently obtained content remain responsible for those data.

The guards on run admission, manual summaries, question answers, prepared slash text, the general registry and workflow messages were removed. Slash command output is still checked at capture. This removed the new progress rejection that could disconnect the worker. No checks were added to permission feedback or slash arguments. The previous CLI redirection result and whole-input tests are historical, and users should keep private data out of input and extension messages.

Before the removal, temporary Go overlay tests with synthetic data failed on task input, manual compaction, direct answers, a registered tool and a worker's arguments, results and progress. After the removal, the same tests passed in `runtime`, `tools` and `scenarioexec`, including two successful worker calls with two progress events. The general registry, session admission, compaction, scenario messages and slash execution files were compared to the original Git versions. The subscription changes in those files are gone.

The 15-package focused run passed, including the original progress handling, private file and command output checks. All 82 tested packages passed `go test ./...` and `go test -race ./...` with `GOMAXPROCS=2`. Formatting, vet, package test coverage and diff checks passed.

[Round 18](review-code.md#round-18) checked the restored input and message paths against the revised requirements. It closed all six follow-ups and identified two model catalog usability defects.

## Model selection and error messages

<a id="repair-18"></a>
### Current model and recovery after [round 18](review-code.md#round-18)

- [F-18-PRI1](review-code.md#round-18-f-18-pri1). `TestPlanUnlistedModel` opened the picker with a previously selected model missing from the latest catalog. It showed only the candidates. The picker now identifies the active ID as unlisted in the scrollable details. The available list and order remain unchanged. Escape preserves the existing model.
- [F-18-PRI2](review-code.md#round-18-f-18-pri2). `TestPlanLoginRecovery` reproduced an unusable `/model` suggestion in a session using another provider. `TestCatalog` found the same problem for a malformed catalog, invalid entry and HTTP 404. `TestPlanWizard` reproduced a missing recovery step. Catalog errors now avoid inference advice, the wizard directs users to `fox config login` and the terminal preserves the successful authorization and usage notice. Only an active subscription session recommends `/model`. Otherwise Fox explains how to select the saved account, create a profile and start a session with it.

The four focused package runs passed, including the existing narrow terminal and extra-long ID tests.

[Round 19](review-code.md#round-19) verified the active ID and the ordinary recovery actions. It retained the catalog recovery check for a separate timeout path.

<a id="repair-19"></a>
### Timeout guidance after [round 19](review-code.md#round-19)

[F-19-AUTH1](review-code.md#round-19-f-19-auth1) identified a deadline that could leave the user with only the underlying context error. `TestPlanDeadlines` reproduced this for both login and catalog operations with an already expired context. Login now identifies sign-in and recommends repeating the command. A catalog timeout suggests checking the connection and retrying. Both preserve the timeout classification. The test also verified that cancellation stays distinct and the saved registration remains active. Targeted tests passed in the four affected packages.

[Round 20](review-code.md#round-20) verified the wizard and terminal recovery instructions. It found another way for timeout guidance to be lost after response headers arrived.

<a id="repair-20"></a>
### Interrupted responses and effort advice after [round 20](review-code.md#round-20)

- [F-20-PRI1](review-code.md#round-20-f-20-pri1). `TestLogin` and `TestCatalogBodyInterruption` supplied successful HTTP headers followed by a cancelled or timed-out body. The token, signing key and model list decoders all replaced those errors with invalid data messages. The client now preserves cancellation and deadline errors and still hides untrusted response details. All six cases passed and the catalog test verified that the saved account stayed signed in.
- [F-20-PRI2](review-code.md#round-20-f-20-pri2). `TestEffortAdvice` reproduced an unsupported command in both HTTP and stream errors. The message now directs the user to open `/effort` and select `auto`. The existing command test confirms that the picker rejects inline arguments.

After each of the changes from rounds 18 through 20, the four focused package checks, vet, formatting, diff and package coverage checks passed. Both `go test ./...` and `go test -race ./...` passed across 82 tested packages with `GOMAXPROCS=2`.

[Round 21](review-code.md#round-21) verified interrupted response bodies and the effort instructions. The full ordinary and race suites were green. The following temporary tests exercised additional failures that those tests did not cover.

<a id="repair-21"></a>
### Recovery guidance checkpoint after [round 21](review-code.md#round-21)

- [F-21-PRI1](review-code.md#round-21-f-21-pri1). Temporary tests supplied an internal refresh deadline before and after headers, then a short probe deadline while opening and reading the stream. All four returned only `context deadline exceeded`. The saved refresh grant remained present. The existing public host contract in `TestPublicObservationUsesCanonicalCause` requires that a wrapped deadline remain recognizable.
- [F-21-AUTH1](review-code.md#round-21-f-21-auth1). A transport timeout independent of the application deadline affected both the authorization exchange and the signing key request. A normal connection failure produced the same result. In three synthetic login cases the message was `ChatGPT connection failed, retry later`. It did not distinguish a failed sign-in from a failed model call.

The coordinator retained the login timeout obligation from round 19 after confirming the specialist's counterexample. After two rounds of fixes, the general requirement to identify a failed sign-in and the next action still had a gap. Work paused for a decision on recovery guidance. The tests used a Go overlay with local callback and fake network responses.

The user authorized only a wording change for login, automatic renewal and the optional connection test, retaining the existing behavior. The shared transport still suppresses server details. Login distinguishes connection failures and tells the user to repeat the sign-in command. Renewal and probe deadlines now identify the operation and suggest checking the connection before retrying. The public deadline classification and cancellation behavior are unchanged.

`TestLogin`, `TestPlanRenewalDeadline` and `TestPlanProbeDeadline` reproduced all seven failures before the change and passed afterward. They check that login and renewal retain the account, that a test request is sent only once and that a deadline is still identifiable. Targeted checks in six packages included the existing host cancellation test.

Both `go test ./...` and `go test -race ./...` passed across all 82 tested packages with `GOMAXPROCS=2`. Vet, formatting, package coverage and diff checks passed.

[Round 22](review-code.md#round-22) passed incremental review and verified the three remaining checks. These covered the login and catalog deadlines, transport failures during login and recovery instructions for renewal and the optional connection test. No maintenance suggestion remained open.

[Round 23](review-code.md#round-23) checked the entire feature, including the project tooling. It identified two further compatibility and error reporting issues.

## Provider and project compatibility

<a id="repair-23"></a>
### Existing defaults and temporary service errors after [round 23](review-code.md#round-23)

- [F-23-PRI1](review-code.md#round-23-f-23-pri1). `TestLegacyDefaultOverwrite` failed with both Ollama and API-key profiles when the user approved an edit to the current default but declined to set the default again. The guard now applies only when either the old or new profile uses ChatGPT. The test confirms that the ordinary model changes and the default ID stays the same. `TestPlanDeclineDefault` verifies protection when switching billing methods.
- [F-23-AUTH1](review-code.md#round-23-f-23-auth1). `TestLogin` and `TestPlanGuardRefresh` reproduced the wrong sign-in or identity error for 429 and 503 during code exchange, signing key lookup and renewal. The client now identifies the operation and distinguishes rate limits from temporary service unavailability. It suggests retrying later. Neither path changes authorization or retries the request automatically.

The two ordinary default cases and six service cases failed before the change and passed afterward. Targeted tests passed in six packages.

The regular suite passed. The first race run passed 81 packages and timed out in `TestCompositionMountsActualPackageAndMCPTools/package` while starting a fixture worker. No race was reported. The same case passed twice in isolation using the original time limit. Serial and normal race runs and a final ordinary run all passed across 82 tested packages with `GOMAXPROCS=2`. Vet, formatting, package coverage and diff checks passed.

[Round 24](review-code.md#round-24) passed incremental review. It verified the two remaining obligations for ordinary profile edits and temporary authorization service errors.

[Round 25](review-code.md#round-25) found a compatibility problem in the handling of optional project files.

<a id="repair-25"></a>
### Missing optional files after [round 25](review-code.md#round-25)

[F-25-AUTH1](review-code.md#round-25-f-25-auth1). `TestOptionalPromptLink` reproduced the failure for both `AGENTS.md` and working memory. A link to a document that had yet to be generated blocked prompt assembly for all providers. `TestMissingLinkRead` verified the difference between opening an absent file and creating one through a link. The shared reader now returns a confirmed missing-file error to optional readers. It never opens the protected target. The tests check that a later ordinary document is loaded, that a later credential file is refused and that write protection remains active.

All three regression cases passed after the change, along with focused checks in seven packages.

Both `go test ./...` and `go test -race ./...` passed across all 82 tested packages with `GOMAXPROCS=2`. Vet, formatting, package coverage and diff checks passed.

[Round 26](review-code.md#round-26) passed incremental review. It verified missing optional files, later creation, alias rejection and continued write protection. No follow-up remained open.

<a id="final-checks"></a>
## Final verification

[Round 27](review-code.md#round-27) passed the complete review on the same code as [round 26](review-code.md#round-26). All six review areas were checked by an independent primary reviewer and the two specialists. The 117 reviewed entries cover the feature and the preceding CodexSpec update. The two process records were checked separately.

| Area | Result on the final target |
|---|---|
| Go verification on macOS arm64 | `go test ./...` and `go test -race ./...` passed all 82 packages with tests. In the final review each used 81 cached package results. The suite also passed after the last code change. Uncached specialist runs exercised 11 packages. Vet, formatting, package coverage and Git whitespace checks passed. |
| CLI and account locking | A native CLI build ran `fox config status` in a temporary home. The second process waited for an externally held account lock and succeeded on release. The account and settings packages compiled for macOS, Windows and Linux on amd64 and arm64. An optional Windows amd64 CLI build was interrupted. A separate build on the same target completed successfully. |
| Project tooling | The two compatibility tests, script syntax and helper comparison passed. The specialist checked the original distribution hashes, ten filename cases and temporary index lock handling, including failed writes. The test did not commit to a real Git index. |
| Delivery records | The scenario and review cross-references, dated scope decisions, finding dispositions, formal reports and reviewed files were checked against the task list, test sources, review results and non-record file digests. |

### Limits of verification

Browser consent, actual model access and deductions from a real plan have not been exercised. The tests used synthetic accounts, local callbacks and simulated service responses. Cross-compilation does not verify Windows credential encryption or file locking on other operating systems. No release was packaged.
