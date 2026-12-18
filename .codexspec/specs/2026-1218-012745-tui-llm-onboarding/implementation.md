# Implementation record — Interactive model setup

## Current status

- **Delivery status**: Complete
- **Scope**: All nine [tasks](tasks.md) are complete against the [confirmed decisions](requirements.md). The feature remains in its dedicated workspace.
- **Latest code review**: [Round 48](review-code.md#round-48) — PASS
- **Final complete review**: [Round 48](review-code.md#round-48) — PASS
- **Verification**: All 34 named scenarios and six acceptance criteria passed. See [delivery checks](#delivery-checks) for coverage and limits.
- **Review history**: [Code review](review-code.md)

## Acceptance summary

The 12 confirmed entries cover setup inside the editor, deliberate model selection and task admission. [The complete review](review-code.md#round-48) closed with no findings or outstanding obligations. Across the review history 82 findings were repaired, one was refuted and fourteen maintenance suggestions were applied.

In a terminal, start `vulpine` and use `/login` for a ChatGPT account, a preset or a custom connection. Use `/model` to switch and `/logout` to remove a stored login. Press ↑ to recall a blocked message and submit it manually. The conversation stays open. Check the displayed provider before sending because interactive discovery can change the billing source. Only explicit confirmation changes the shared default.

- A missing or incomplete login permits interactive setup. A verified conflict must be resolved before automatic selection. See [selection rules](#response-22), [omitted subscription fields](#response-23), [credential binding](#response-24) and [authentication](#response-25).
- The standalone wizard preserves readable documents it cannot merge safely. The wizard still supports rebuilding invalid syntax, a null document or an isolated legacy numeric model with an optional default. See [settings recovery](#response-20).
- Feishu and AgentOps check the original login before new work. A prepared task keeps its client. Logout leaves an open response intact, but a later ChatGPT request in the same task can fail authorization. [Registration checks](#response-33) share a local lookup without refreshing credentials. See [task admission](#response-11) and [the local Pi comparison](#response-22).
- The [queue and account checks](#response-27) covered FIFO delivery, cancellation, shutdown receipts and login status. [Form dismissal and interruption](#response-28) also covered recovering unsent input and rejecting a stale registration choice. [Command admission and recall](#response-29) distinguish delayed dispatch and automatic restoration from deliberate session reset. [Session creation](#response-31) retains new input received while earlier project history refreshes.
- The [legacy key and catalog checks](#response-39) cover conflicting inputs and the difference between account access and Codex. The [account and credential checks](#response-46) cover first selection and comparison of saved keys. The [input history change](#response-44) keeps rejected prompts available for manual submission. The [exit message](#response-37) covers both kinds of saved login. Account tests used local fixtures. The [verification summary](#delivery-checks) describes the commands, intermittent failures and coverage limits.

## Initial implementation

<a id="implementation-1"></a>

Baseline `a637277` on Go 1.26.0, module language level 1.25. No prior implementation or review records existed.

### T001

S1.1–S1.4 in `TestProtectedKeys` initially failed on missing store operations. Added endpoint-bound references, owner and alias checks, atomic private writes, and shared resolution. The original raw file signature matched its own Go source. Escaping quotes in source retained the exact runtime header and restored `TestPlanStoreBoundary`. `go test ./internal/{settings,privatefile,llmconfig,llmresolve}` passed using the worktree-local build cache after missing objects in the shared Go cache.

### T002

`TestDiscovery` (S2.1–S2.4) failed before interactive resolution existed. The strict settings reader and local discovery now distinguish absent, damaged and explicit inputs. Command and settings tests passed, including precedence, no implicit keyless endpoint and no unattended environment discovery.

### T003

S3.1–S3.4 in `TestSessionConnection` failed on missing runtime handoff and activation. The application now serializes publication against active runs. One session preserved its identity across same-ID routes, rejection and logout. Focused application and TUI composition tests passed.

### T004

`TestConnections` (S4.1–S4.6) failed on missing callbacks and then passed with preset, custom and account fixtures. The tests cover catalog retry, registration without displacing a working provider, explicit shared defaults, selective logout and a conflicting save. No live credentials were used.

### T005

S5.1–S5.2 in `TestFutureRoute` exposed the missing snapshot. Scenario and fork consumers now capture the selected protocol and Autodev can launch from the current model and effort. Focused session, scenario and Autodev tests passed. T006 connected the launcher to the snapshot.

### T006

`TestLaunchResolution` (S6.1–S6.3) failed before dispatch was added. Interactive discovery now runs only for TUI launches with a terminal. The terminal callback reads the current selection. Focused mode, argument, session and missing-provider diagnostics tests passed.

### T007

`TestNoModelEditor` S7.1–S7.3 reproduced an admitted prompt and unguarded compaction. Missing-model controls now show the cause, block execution before hooks or queueing, and preserve input recall. Focused view, queue, scenario and status line tests passed.

### T008

`TestConnectionDialog` S8.1–S8.5 failed on the missing dialog. The new terminal control supports masked paste, a custom protocol picker, cancellation, stale-result rejection, provider search, typed models, default confirmation and logout. Focused dialog, slash and account tests passed. Command tests separately cover authorization retry. No real browser or live model was used.

### T009

README examples in all four languages now describe entry, login, billing and command differences. The dependency document records the existing package edges. File and credential checks cover owner-only permissions, stored references and redirected endpoints. A separate account recovery test failed on renewal and ambiguous revocation. The updated flow allows explicit renewal and checks local account state after an unconfirmed remote logout. The new test passed. The isolated terminal check ran `go build` with an empty temporary home and a loopback API. A custom login and deliberate send returned the expected response in one process. No blocked text reached the server. `exec`, `-p` and CLI Autodev each exited 1 with setup guidance. `git diff --check`, `go test ./...`, `go vet ./...` and `go test -race ./internal/{llmconfig,llmresolve,settings,privatefile,app,tui} ./cmd/vulpine` passed. The full race results are recorded in the [first response](#response-1).

<a id="response-1"></a>

## [Review round 1](review-code.md#round-1)

Primary and trust reviewers completed the isolated assessment. The coordinator traced the affected call paths and accepted F-001 through F-018 for reproduction and repair. M-001 is applicable to the shared vault markers. Ownership checks with different platform contracts remain separate. See the subsequent repair evidence and review for individual dispositions.

### Reproduction and response

The original full race check and the first isolated verification both passed. Additional red tests exposed cases missed by that baseline. The changes below address the same confirmed boundaries without changing the workflow or the billing choice.

- F-001, F-009 and F-016. The home, padded-default and mixed scenarios accepted relative storage, unintended default selection and mixed authentication. Strict reads now require an absolute user root. Name reservation follows resolution. Plan validation also rejects saved API references.
- F-002, F-003, F-004 and F-010. Stale choices, aliases, busy removal and incomplete profiles failed in `TestLoginBoundaries`. Picker requests bind to the displayed route or credential. Logout lists references independently of usable models, checks the active reference and executes removal inside the publication gate when retiring it. `TestRetireConnection` covers both busy gates and a failed callback.
- F-005. A loopback gateway reflected API headers into both clients' ordinary and streamed errors. `TestCredentialErrors` now passes for both protocols. Retry logs omit server error bodies and reflected credentials produce safe status messages.
- F-006, F-007, F-008 and M-001. Damaged preferences, invalid vault structures and a conflict after loading changed files in the red tests. Preference saves now require strict reads. Fresh credentials are published only after preparing settings under one lock, with rollback on failed replacement. The guard and writers share format headers and derived lengths without changing disk formats. Existing platform-specific protection remains in place.
- F-011, F-012 and F-017. The terminal admitted pending prompts, hid progress and reopened cancelled catalogs. `TestPendingConnection`, `TestCancelledCatalog` and the cancellation boundary case now check visible feedback, manual recall and cancellation before showing options.
- F-013, F-014 and F-015. Catalog faults and incomplete aliases produced incorrect status or model choices. Account checks distinguish grant loss from a retryable listing and retain usage information. The unified picker marks the current selection, identifies unlisted models and scrolls complete details. The narrow-screen test initially checked contiguous text across a visual line break. Inspecting the rendered lines showed the suffix was present, so the assertion compares visible characters across wraps.
- F-018. Selected S3.3, S4.2 and S8.2 failed in isolation. Independent setup, busy admission and a rejection during a real application run now cover those paths. The isolated binary signed out and resumed via `-continue prefill-resume`. The earlier prompt and answer, editable prefill and `/login` hint were visible without a new request.

The first post-repair race run encountered a disappearing temporary PTY directory under the worktree while `productionImportEdges` recursively walked the source tree. Moving smoke data outside the checkout and isolating the checks avoids this interference. The exact architecture test, isolated S3.3, S4.2 and S8.2 checks, `git diff --check`, `go test ./...`, `go vet ./...` and `go test -race ./...` passed. No architecture assertion changed.

[Reassessment in round 2](review-code.md#round-2)

<a id="response-2"></a>

## [Review round 2](review-code.md#round-2)

The [first review response](#response-1) was verified for twelve incoming obligations and M-001. The six retained obligations concern variants in route identity, nested damage, empty-file conflicts and cancellation timing. The independent reviewers and coordinator also identified lock contention, redirect forwarding and status metadata loss. F-019 through F-026 require targeted regression tests. These cases extend the affected boundaries and do not change the confirmed decisions.

### Reproduction and response

- F-019. Matching names alone misidentified the current provider. The command layer compares resolved connections, including authentication source and destination, and passes a public marker to the picker. `TestAliasMarker` and `TestCurrentRouteMarker` cover same-name overrides and a valid positive match.
- F-020 and F-021. The first cancellation test interrupted the worker. `TestDismissBeforeDelivery` also reproduced Esc arriving after the worker finished but before dispatch. The editor now remembers dismissal, discards late choices and retains committed outcomes. `TestCommittedCatalogCancel` verifies both renewed and new authorizations retain account, usage and retry information.
- F-022 and F-023. `TestSettingsShape` reproduced lossy writes after invalid nested preference values and after a concurrent empty-file creation. Strict parsing checks known TUI structures. The publication guard compares file presence as well as bytes. Ordinary tolerant reading remains available to existing callers.
- F-024. `TestConcurrentVaultReads` reproduced a busy error from simultaneous reads. Readers now use a verified file handle over a complete atomic snapshot. Writers still serialize updates.
- F-025. Both clients forwarded the fake key to a second loopback port in the original `TestStoredKeyRedirect` run. Endpoint-bound clients now restrict redirects to the original origin. Both original requests were observed with zero forwarded credentials on recheck.
- F-026. A sanitized streaming 503 lost its retry classification in both protocols. `TestCredentialErrors` now also checks the typed safe status. The replacement retains no credential-bearing SDK cause.

All new reproductions passed after the changes. The [following review](review-code.md#round-3) reassessed the six retained items.

[Reassessment in round 3](review-code.md#round-3)

<a id="response-3"></a>

## [Review round 3](review-code.md#round-3)

The [second response](#response-2) resolved effective identity, cross-origin redirects and ordinary empty-file conflicts. The two reviewers found additional interleavings and distinct parsing, recovery and session-state variants in F-027 through F-033. M-002 applies to redundant production wiring. The fallback interface has independent consumers in compatibility tests and must stay usable.

### Reproduction and response

The original fixes for simultaneous readers, a typed 503 error and cancelled menu reads still passed. The new failures came from different events within those operations.

- F-027. `TestVaultRotation` swaps an actual file before and after opening it. These two cases originally rejected an unchanged key. Reads now verify a new handle on rotation and never accept an unverified handle. Repeated rotation reports a retryable launch error and cannot silently activate another billing route.
- F-028. Sanitizing a 400 response had erased capability and context errors. `TestCredentialRecovery` now verifies known recovery signals for streaming options, structured output and context limits. The public error preserves only recognized classifications and status metadata when a credential is reflected.
- F-029. `TestSessionConnection/effort-after-manual-change` initially restored the launch value after the user changed effort. Newer interactive choices now take priority per protocol, including an explicit automatic choice.
- F-030 and F-033. `TestBrokenSettingsLink` and `TestSettingsShape` reproduced replacement of a dangling link and conversion of a null list item to an empty string. Strict loading and conflict checks preserve the path and reject malformed input before mutation.
- F-031, F-032 and M-002. `TestGrantReceiptRecovery` covers an interrupted refresh denial and an unavailable status store. The bounded grant check is independent of catalog cancellation. `TestDismissAfterCommit` verifies that the selection survives dismissal without a new default dialog. Production now injects only account and usage metadata through `PlanControls`. `TestPlanLoginRecovery` uses the running service for both fresh and bound accounts. Existing callback contracts remain available for compatibility and offline presentations.

Each additional case reproduced before correction. The targeted rerun and the end-to-end loopback terminal check passed.

[Reassessment in round 4](review-code.md#round-4)

<a id="response-4"></a>

## [Review round 4](review-code.md#round-4)

The [third response](#response-3) was verified for rotation, effort, broken links, account status, dismissal and production control ownership. F-034 through F-037 concern additional inputs. Each differs from the earlier reproductions involving syntactically invalid JSON, null list elements, typed 503 responses or rejected stream options. The review retained five related obligations for another check.

### Reproduction and response

- F-034 and F-035. `TestStrictText` reproduced normalization of invalid UTF-8, unpaired Unicode surrogates, and explicit null scalar values in legacy permission or protocol settings. Strict reads validate JSON text before decoding and check known fields without requiring optional fields or rejecting nulls in unknown extensions. The same text check protects decrypted credential records. The test retains valid multilingual input and asserts unchanged bytes on failed vault updates.
- F-036 and F-037. `TestPrivateTransportErrors` reproduced a lost image-capability notice and a lost retry signal when a local placeholder matched a failing URL. Known capability rejection is retained for the original allowed HTTP status. Transport errors retain their original cancellation, deadline or transient classification without retaining the underlying credential-bearing response. The test also checks non-capability errors and permanent transport failures.

Both targeted test groups passed after the repairs. The distinct earlier cases involving HTTP 503 responses, rejected options and invalid preference types remain covered.

The feature workspace passed `git diff --check`, `go test ./...`, `go vet ./...` and `go test -race ./...`. One PTY trial reached the fixed two-second capture deadline before any frame appeared. Waiting for the actual setup hint with a bounded timeout instead allowed the same compiled flow to pass through logout and session restoration.

[Reassessment in round 5](review-code.md#round-5)

<a id="response-5"></a>

## [Review round 5](review-code.md#round-5)

The [fourth response](#response-4) cleared every incoming data integrity and recovery obligation. New cases F-038 and F-039 involve separate launch validation and profile enumeration paths. M-003 concerns the private content guard matching the test source itself.

### Reproduction and response

- F-038. `TestUnconfiguredEffort` reproduced rejection of every effort when the protocol was empty. The launch path now checks the value against supported protocols and preserves it for actual selection, which enforces the chosen protocol. The compiled PTY flow passed with `-effort high` before login and `-effort auto -continue` on resume.
- F-039. `TestSharedRegistrationProfiles` initially returned only one of two valid profiles. The service now fetches one live catalog per registration and offers it under every valid named profile. Tests verify distinct policies, ordering, labels, active status and independent global default promotion. A registration without any usable saved profile still supports first selection.
- M-003. Test payloads use the common vault header. A literal signature search under `internal` and `cmd` found no raw markers in source after the change. The credential guard itself did not change.

[Reassessment in round 6](review-code.md#round-6)

<a id="response-6"></a>

## [Review round 6](review-code.md#round-6)

The [fifth response](#response-5) passed both reviewers' effort and saved-profile checks. The specialist also traced a short-window path that escaped the ordinary and narrow-window tests. F-040 requires checking what remains visible during confirmation after resize.

### Reproduction and response

`TestSmallConnectionViewport` reproduced an invisible change of global default at 80×7 and an invisible logout action at 80×7 and 80×8. The editor now checks the dimensions of the complete connection card for both rendering and Enter. An undersized window displays an enlargement hint and cannot confirm a hidden action. Esc remains available. The regression also checks the actual width before the general layout clamp and confirmation after expansion. The constrained-window, scrolling, cancellation, pending input and complete dialog tests passed.

[Reassessment in round 7](review-code.md#round-7)

<a id="response-7"></a>

## [Review round 7](review-code.md#round-7)

Both reviewers verified the [small-window response](#response-6). The primary also identified F-041 at the flag parser boundary. The new case concerns explicitly supplied empty input.

### Reproduction and response

F-041. `TestEmptyConnectionFlags` reproduced 35 accepted empty or whitespace-only arguments across the seven connection flags. The parser now checks the final value of each supplied connection flag before resolution. It identifies an invalid flag without echoing its value. An omitted flag still permits normal resolution. With a synthetic preset key available, all fourteen compiled terminal probes returned flag-specific errors and left the temporary home untouched. The focused and full tests, vet, race detection and the existing terminal exercise passed.

[Reassessment in round 8](review-code.md#round-8)

<a id="response-8"></a>

## [Review round 8](review-code.md#round-8)

Both reviewers verified the [argument handling change](#response-7). F-042 concerns cancellation before a write or selection, distinct from an already committed change reaching a dismissed dialog. M-004 concerns a test that still called a superseded persistence helper.

### Reproduction and response

- F-042. `TestCancelBeforePublication` failed twice for each of seven cases. The default action skipped cancellation during credential lookup. Selection discarded the context before reading effort and preparing the provider. Default changes now recheck before starting the atomic save. Selection checks again after provider preparation under the run lock. A cancelled selection preserves any login already saved and displays a `/model` hint. `TestFirstAccountSelectionReceipt` also reproduced a lost exit message when a saved account received its first profile. The exit handler now retains that outcome through delivery.
- M-004. Only the rebind test called `saveSelectedModel`. The test now calls the actual default action and verifies both rejection after account replacement and success for the matching registration. The old helper was removed.

All seven cases passed twice. The receipt tests, the new account test, the uncached 31 scenarios, the full suite, vet, race detection and the compiled terminal exercise passed.

[Reassessment in round 9](review-code.md#round-9)

<a id="response-9"></a>

## [Review round 9](review-code.md#round-9)

The [eighth response](#response-8) cleared the remaining cancellation and registration checks. Both reviewers accepted F-042 and M-004. No further changes were requested.

The initial isolated race run exceeded the existing 500 ms deadline in `TestModelEscCancelsRunningBangCommand`. That fixture has no connection callbacks and uses the unchanged shell runner. On identical source, 15 focused race runs took 0.09–0.14 seconds each and the full suite passed. The single timeout was not reproduced. Its cause remains uncertain. No timeout was relaxed.

[Reassessment in round 10](review-code.md#round-10)

<a id="response-10"></a>

## [Review round 10](review-code.md#round-10)

The fresh complete assessment on the [same source](#response-9) exposed F-043 through F-047. These concern credentials that outlive their local login, stale confirmation, and inconsistent normalization. M-005 addresses the two lists of known provider fields.

### Scope clarification and response

The user confirmed that already running Feishu and AgentOps services must verify their original login when preparing each new task. An existing task keeps its connection. The [confirmed clarification](requirements.md) extends SC-004 and SC-005 through C6, P2.3 and T005. Three added cases bring the total to 34. T005 and the T009 integration checks were reopened and completed.

- F-043. A second consumer could retain an API key after logout. S5.3, S5.4 and S5.5 all failed before the change. The interactive gate checks local login status before dispatch, including commands and queued work. Feishu and AgentOps check the original connection at `PrepareTask` before creating a session or starting execution. Tests verify that selecting a new default cannot redirect an old client. Other logins and prepared tasks remain usable. A test cleanup originally used an already cancelled test context. The teardown now closes sessions independently.
- F-044. `TestInactiveLogin` reproduced a retained active model after a terminal refresh rejection. The command layer verifies local grant loss even when catalog delivery is cancelled. It retires the affected selection under the run lock and preserves a usable login after a transient outage. The account rebind fixture now supplies both signed-in registrations, so the test exercises the saved profile conflict.
- F-045. A concurrent edit to either the selected model or global default was overwritten in `TestStalePromotion`. The offer now carries a digest of the proposed choice, the target profile and the prior global selection through confirmation. The publication lock still guards changes during the write.
- F-046. All seven whitespace-only environment inputs were accepted in `TestWhitespaceEnvironment`. The resolver distinguishes nonempty blank values before discovery and respects higher-priority flags. The separate empty string cases are covered in [round 11](#response-11) and [round 12](#response-12).
- F-047. `TestProtectedKeys` initially rejected equivalent protocol spelling and padded URLs. Credential binding now uses the effective protocol and surrounding whitespace rules without accepting a destination or protocol change.
- M-005. The strict settings reader and writer now share the nine recognized profile fields. The focused settings tests passed before and after this consolidation.

The 34 uncached subtests, both compiled terminal exercises, full tests, vet, whitespace and race checks passed.

[Reassessment in round 11](review-code.md#round-11)

<a id="response-11"></a>

## [Review round 11](review-code.md#round-11)

The [tenth response](#response-10) resolved the configuration and authorization checks and M-005. The review retained R10-O1. F-048 concerns new work during an unrelated local command. F-049 concerns the existing subscription renewal contract. F-050 concerns the distinction between an empty and an absent process variable.

### Verification and response

- F-048. `TestBusyPromptAdmission` reproduced both inline and fork dispatches during a local shell operation. Prompt commands now respect the busy check. The running operation remains in control and the input stays in history without being queued.
- F-049 was refuted as an introduced defect. The new service check runs at task preparation only. A prepared task keeps its client and no cancellation is sent. The existing [subscription logout rule in DEC-003](../2026-1215-0226k2-chatgpt-subscription/requirements.md) requires local revocation even if remote revocation cannot be confirmed. The unchanged `internal/chatgpt/api.go` obtains authorization for each new request. Keeping a usable token after logout would defeat that protection. `TestSignoutStopsStaleWrites`, `TestPlanInterruptedLogout` and `TestPlanRejectedRefresh` passed. A temporary Go test overlay with a mock transport also verified that an open response remained readable, a further request with the revoked login failed locally, and a different registration remained usable. A multi-turn task may therefore still encounter an authorization error on a later turn.
- F-050. A real terminal with a preset key and an exported empty `VULPINE_LLM_PROVIDER` previously selected that provider. Interactive launch now preserves process variable presence for all seven overrides. Explicitly empty values are rejected unless a higher priority flag supersedes them. The unattended setup hint remains covered by `TestUICLI002ResolutionFlagsOnboardingAndErrorPrecedence`.

All 34 named scenarios passed uncached. Compiled terminal probes passed for every empty override, login, explicit send, resume, promotion, concurrent edits and logout across two windows. The workspace passed whitespace, tests, vet and race checks.

[Reassessment in round 12](review-code.md#round-12)

<a id="response-12"></a>

## [Review round 12](review-code.md#round-12)

Both reviewers verified the service admission, subscription revocation and busy command cases from the [eleventh response](#response-11). R10-O1, R11-O1 and R11-O2 are closed. F-051 concerns the scenario argument editor. R11-O3 remains open for F-052, an unattended launch with a saved default.

### Reproduction and response

- F-051. `TestScenarioLoginRecovery` first failed for removed, unavailable and missing logins, an existing command alias, and skill arguments. Selected submissions bypassed ordinary history because the editor stored the identity separately from the JSON. Rejected submissions now release the editor and preserve the identity alongside the original arguments. A second test exposed arguments being applied to another open scenario. Recalling a saved scenario now restores its own identity and navigating back restores the unfinished draft. Login alone never dispatches it. Tests also verify that a local command owning the `/scenario` alias cannot receive these arguments.
- F-052. `TestUnattendedEmptyOverrides` reproduced 21 configured cases where a zero-length override selected a stored billing key. All command and service entry points now preserve the environment presence bit through shared resolution. Composition assertions verify the presence-aware lookup in the same startup order. The empty installation still returns the setup diagnostic. A higher priority CLI value supersedes the matching variable. The benchmark and both service tests also cover blank input.

All 34 named subtests passed uncached. For a saved key and default, the compiled program rejected each of seven empty variables for `exec`, `-p`, `-print` and `autodev` with exit code 1 and zero requests. A valid print control succeeded. Both terminal exercises, the seven interactive probes, full tests, vet, race detection and whitespace checks passed.

[Reassessment in round 13](review-code.md#round-13)

<a id="response-13"></a>

## [Review round 13](review-code.md#round-13)

Both reviewers verified the [twelfth response](#response-12) and the remaining R11-O3 obligation. F-053 and F-054 concern unattended resolution with saved connections, respectively a missing default and damaged settings.

### Reproduction and response

- F-053. Six cases in `TestUnattendedSelection` reported a missing protocol because no profile was selected. The shared resolver now explains how to list saved IDs, select one for a CLI run or set a shared default. The compiled print check confirmed the instructions and `vulpine config list` showed the new ID. Tests cover the original empty installation, a selected profile missing its protocol, a one-off named selection and complete inline launches.
- F-054. `TestCorruptUnattendedProfile` reproduced successful resolution of a stored key with null authentication and invalid UTF-8. Truncated JSON also allowed a complete inline invocation to run. `TestUnreadableSettings` showed the same issue for a settings path that was a directory. All unattended commands, including service and benchmark entry points, now use the strict reader before resolution. A missing settings file and omitted optional authentication remain supported. The standalone wizard retains its own recovery path.

A compiled process rejected the damaged profile in `exec`, both print forms and Autodev with no file change or HTTP request. The wizard package, the 34 uncached scenarios, the terminal probes, full tests, vet, whitespace and race checks passed.

[Reassessment in round 14](review-code.md#round-14)

<a id="response-14"></a>

## [Review round 14](review-code.md#round-14)

The [thirteenth response](#response-13) resolved R13-O1. R13-O2 remains open because the strict reader and the typed decoder treat repeated object names differently. Both reviewers identified this distinct parsing case as F-055.

### Reproduction and response

F-055. `TestDuplicateSettings` reproduced 15 cases using the protected key despite repeated fields. The generic JSON map kept only the final object, while the typed reader could merge the two objects. The same ambiguity in a private file allowed a hidden key to be read and the file rewritten in `TestDuplicateCredentials`. The shared validation now checks each known object member before typed decoding. It rejects exact repeated names, including escaped names, and checks each known value for null. Legacy case aliases in settings and unknown extension values remain supported. Credential fields use their canonical names and credential IDs remain case-sensitive.

The new tests passed with `TestPlanMixedSettings`, `TestStrictText` and the prior damaged-file cases. All four unattended CLI forms rejected a repeated `llm` object with hidden null authentication before HTTP, preserving the original bytes. The wizard, 34 uncached cases, all compiled terminal probes, whitespace checks, full tests, vet and race detection passed.

[Reassessment in round 15](review-code.md#round-15)

<a id="response-15"></a>

## [Review round 15](review-code.md#round-15)

Recovered both completed reviews and the successful mirror checks after interruption. The selected evidence still matched the original projection. The primary and specialist reported the same TUI alias issue (F-056 and F-S15-1). The merged priority reflects the permission change on restart. F-057 is the separate specialist finding F-S15-2. Both earlier settings checks remain open for this different decoding path.

### Reproduction and response

- F-056. `TestTUISettingsAliases` reproduced acceptance of competing TUI objects and legacy permission fields. A single mixed-case branch also split into two after login. `TestDuplicateSettings` reproduced use of a stored key in three launch modes despite a damaged earlier TUI object. The strict reader now compares known field identities before decoding, with the existing merge exception limited to LLM settings. The writer updates the existing spelling. Case-sensitive map IDs and extension values remain intact.
- F-057. `TestConnectionWarning` failed for key entry, selection, logout and default confirmation. The early return skipped the ordinary footer. Cards now reserve the warning row when Full Access is effective. Pagination and confirmation use the same available height. The assertions cover normal, short, narrow and single-row terminals.

The affected packages and all 34 scenarios passed. Compiled loopback tests verified rejection of ambiguous preferences in all four unattended forms without a request or file change. Two terminals verified selection conflicts and logout. The first full race run timed out in the unchanged benchmark stdout overflow test. Ten isolated race repetitions passed unchanged, then full tests, vet, race checks and whitespace checks passed. The cross-feature JSON compatibility note is recorded separately at `4a60207`.

[Reassessment in round 16](review-code.md#round-16)

<a id="response-16"></a>

## [Review round 16](review-code.md#round-16)

The [previous response](#response-15) resolved R15-O2, R14-O1 and R13-O2. Both reviewers traced a separate writer mismatch inside the TUI map. F-058 also covers the specialist report F-S16-1. R15-O1 remains open for the save and reload sequence.

### Reproduction and response

F-058. All five cases in `TestTUIExtensionRoundTrip` failed before correction. The two preference keys failed after editing, two permission keys failed after login and an extension beside the legacy permissions object failed on the first read. The validator now distinguishes exact map keys from case-insensitive struct names and explicitly handles the historical LLM merge. The TUI map accepts differently spelled extensions without giving them any permission effect. Nested legacy permissions retain typed validation.

All five cases and the earlier duplicate, shape, text and compatibility tests passed. A compiled terminal login and default selection preserved the original mixed-case extensions and the effective Ask mode. A second process read the result. All 34 scenarios, the wizard, the two terminal exercises, the four command variants, whitespace checks, full tests, vet and race detection passed.

[Reassessment in round 17](review-code.md#round-17)

<a id="response-17"></a>

## [Review round 17](review-code.md#round-17)

The [previous response](#response-16) resolved R16-O1. R15-O1 remains open for a different cause at the terminal command layer. Both reviewers identified F-059 (F-P17-01 and F-AUTH-1). The priority reflects the effective permission after restart. F-060 comes from the specialist’s F-AUTH-2 and concerns conflicting scalar aliases.

### Reproduction and response

- F-059. `TestIndependentPreferences` reproduced the overwrite for theme changes and both status line actions. The earlier window restored Full Access even though the other had requested Ask. The same commands replaced each other's display settings. `TestPermissionModePreservesPeerAcknowledgment` also reproduced both directions of stale consent when changing mode. Each command now patches only its own fields after a strict read. Changing modes keeps the saved acknowledgment unless the user explicitly remembers the warning, as required by [DEC-023](../2026-0712-2126nk-approval-permission-mode/requirements.md). Three compiled terminals without a model verified the second window's Ask choice and status line, the first window's theme, and the absence of an active Full Access warning on the next launch.
- F-060. `TestDuplicateSettings` reproduced selection with conflicting values in a single profile, adjacent providers maps, two LLM branches and the default provider. All four cases used a stored login across three modes. The validator compares known scalar values by canonical field name and exact map ID across the supported aliases. Equal values, separate provider IDs differing by case, omitted authentication and extension fields remain supported. The four compiled unattended commands rejected conflicting references with no file change or request.

The preference, permission and alias tests, all 34 named scenarios, the standalone wizard, compiled exercises, whitespace check, full tests, vet and race checks passed.

[Reassessment in round 18](review-code.md#round-18)

<a id="response-18"></a>

## [Review round 18](review-code.md#round-18)

The [previous response](#response-17) resolved R17-O1 and R15-O1. Both reviewers verified same-field comparisons and identified F-061, a separate whole-profile replacement through nonoverlapping fields. R17-O2 remains open for that case.

### Reproduction and response

F-061. `TestCompetingProfiles` reproduced all 48 combinations across both object orders, two alias levels and three launch modes. A second profile provided an environment variable, inline key, unauthenticated access or no credential field. Go decodes each profile map entry as a replacement, so the validator now compares the complete typed definitions of a repeated ID, including the implicit authentication and image defaults. The earlier scalar check still applies within each definition. Unknown extension fields remain independent.

All 48 cases passed along with consistent references, case-sensitive IDs, mixed legacy settings and permission tests. All four compiled unattended forms rejected competing sources with identical file bytes and no requests. The 34 scenarios, wizard, loopback sessions, three-window permission check, full tests, vet, whitespace and race checks passed.

[Reassessment in round 19](review-code.md#round-19)

<a id="response-19"></a>

## [Review round 19](review-code.md#round-19)

The [previous response](#response-18) established the whole-profile checks at strict entry points. The specialist verified both incoming obligations there. The primary also traced an independent path from tolerant wizard reads to writes (F-P1-01, F-062). Both obligations remain open for the standalone writer. The historical recovery test covers broken syntax and a null document.

### Reproduction and response

F-062. `TestWizardPreservesConflicts` reproduced eight successful writes through default selection and unrelated profile creation. Both changed data that strict launch would reject. The first attempt to revalidate all JSON during save broke `TestPlanWizardSettingsRecovery`. The [earlier subscription work](../2026-1215-0226k2-chatgpt-subscription/implementation.md#repair-5) established recovery for rejected typed snapshots and a final explicitly cleared default. Reverting the attempt restored those cases.

Tolerant reads now retain an update error when a readable document contains competing fields or invalid terminal preferences. The shared writer checks that error before publication. Rejected snapshots and null documents still support rebuilding, and the wizard honors a cleared default. Strict launch behavior remains unchanged. Both package suites passed, including the original recovery tests and eight negative cases. The compiled `config default` command and four unattended forms preserved the ambiguous files without any request. The 34 named cases, loopback and terminal probes, full tests, vet, whitespace checks and race detection passed.

[Reassessment in round 20](review-code.md#round-20)

<a id="response-20"></a>

## [Review round 20](review-code.md#round-20)

The [previous response](#response-19) protected readable conflicting choices. The primary verified the new tests and historical controls. The specialist identified a typed read failure before that validation (F-P2-01, F-063). The first obligation remains open for this case.

### Reproduction and response

F-063. All six cases in `TestWizardPreservesTypedFailures` initially reported success and changed the original bytes. A type error returned an empty snapshot before the tolerant reader recorded its write restriction. The common writer now declines to replace a typed document that the reader cannot safely merge. The tests cover a lone invalid reference, a second spelling alongside a working default, additional profiles, extension data, repeated names and another key source.

The user asked to use Pi Agent as the first reference for boundary behavior. In a temporary home with synthetic data, the installed Pi Agent 1.4.0 `SettingsManager.setDefaultProvider` kept broken JSON and null input unchanged and reported load errors. For a readable object containing a numeric model it changed the selected field and preserved unrelated entries. `AuthStorage.modify` rejected broken JSON and retained an unrelated entry with an incorrectly typed key when the document was readable. Vulpine requires typed values. Refusing an unsafe merge preserves the data and makes the problem visible. The existing standalone recovery tests still allow rebuilding broken syntax, a null document or an isolated numeric model with an optional default. Strict launch continues to reject all three.

Both affected packages passed. All 34 named scenarios, local terminal and service checks, 82 packages under ordinary and race testing, vet and whitespace checks passed.

[Reassessment in round 21](review-code.md#round-21)

<a id="response-21"></a>

## [Review round 21](review-code.md#round-21)

Both reviewers verified [typed failure preservation](#response-20) and [conflicting settings](#response-19). The compiled config add command required interactive input. With terminal input, three unsafe updates failed with a file-specific error and identical bytes. A valid update retained the active default, preferences and an extension. The isolated legacy model recovered without assigning a declined default. No additional fix or maintenance work was required. This incremental pass closed the remaining two obligations.

[Reassessment in round 22](review-code.md#round-22)

<a id="response-22"></a>

## [Review round 22](review-code.md#round-22)

The complete feature review followed the [incremental pass](#response-21) on the same source. The primary identified a distinct error classification issue in startup discovery (F-001 in the primary partition, F-064 here). Both reviewers also examined the [subscription boundary](#response-11). After checking the unchanged request path, the specialist withdrew a preliminary concern about cancellation. The new check runs only at task admission.

In two offline Pi Agent 1.4.0 processes with synthetic subscription data, the first request was prepared, a peer signed out and the first signal remained active. The next request preparation in the same runtime failed while another provider remained available. Vulpine’s temporary transport overlay confirmed the corresponding stream, later request and unrelated account behavior. All three subscription regression controls passed.

### Reproduction and response

F-064. An overlay first reproduced automatic selection of another provider when the default supplied a stored reference alongside either a direct key or a named variable. Unattended resolution already reported the conflict. The permanent test then covered ten cases with both a saved alternative and an environment preset. All twenty interactive launches selected an alternative before the fix.

In the local offline Pi Agent 1.4.0 model resolver, a stored key took priority over a configured key and the environment. An incompatible stored authorization kept the configured provider selected without supplying request authorization. An absent login allowed the alternate provider. Pi has no exact equivalent of the mutually exclusive fields in Vulpine. The applicable [credential design](design.md) and CON-001 require the conflict to be visible.

The resolver now classifies incompatible key sources, ChatGPT overrides and a mismatch with a key’s approved endpoint or protocol as credential conflicts. The interactive search returns those errors. Valid higher-priority key overrides still replace the saved source before checking it. Missing credentials still allow discovery. `TestDiscoveryCredentialConflicts` and the six affected package suites passed. Thirty launches of the compiled executable across the terminal and four unattended forms rejected conflicting settings with original bytes intact and no fixture key in diagnostics. All 34 scenarios, the wizard, terminal and loopback probes, whitespace checks, vet and both 82-package suites passed.

[Reassessment in round 23](review-code.md#round-23)

<a id="response-23"></a>

## [Review round 23](review-code.md#round-23)

The [previous response](#response-22) restored conflict handling. Both reviewers independently found the same overclassification of an absent field (F-P1-01 and RC-IMPLICIT-AUTH, F-065 here). The specialist confirmed the explicit conflicts, ordinary missing keys and override cases. The primary retained R22-O1 for the missing subscription field.

Three isolated race attempts hit the five-second extension worker startup deadline. The affected tests were TestWorkerFailureLeavesOtherCapabilitiesUsable, TestPackageCLIIndependentDelivery and TestPublicToolCallbackCannotReenterItsSession. All three passed in serial focus and the first passed five additional race repetitions. The complete packageloader package then passed and the following 82-package race run reused that package result. The source digest matched throughout. No timeout, production behavior or assertion changed to obtain a pass. The timing cause remains unconfirmed.

### Reproduction and response

F-065. Pi Agent 1.4.0 selected an available alternate when its default subscription lacked authorization. With no other login its initial model was absent. The Vulpine overlay reproduced a blocked editor in both cases. The permanent test reproduced six blocked launches across three incomplete profiles and six accepted combinations of contradictory aliases in both orders.

The resolver now detects subscription fields before applying API authentication defaults. An omitted mode leaves a subscription incomplete. Explicit incompatible choices still raise a conflict. The profile comparison uses the same rule, so duplicate aliases cannot disguise that difference. Ordinary API defaults, explicit selection failures and unattended behavior remain covered.

The focused tests and all 34 named scenarios passed. A compiled terminal showed the login hint, a saved alternative and an environment preset in the three respective cases with unchanged settings. All 30 explicit conflict probes, the wizard, loopback sessions, vet, whitespace checks and 82 packages under ordinary and race testing passed.

[Reassessment in round 24](review-code.md#round-24)

<a id="response-24"></a>

## [Review round 24](review-code.md#round-24)

Both reviewers verified the [omitted authentication response](#response-23). The primary retained a case for [credential conflicts](#response-22). The specialist observed that the incomplete profile never transmitted its key. The primary identified a separate consequence for the selected billing route (F-P1-01, F-066).

The isolated race run hit the [worker startup deadline](#response-23) in TestScenarioGeneratedPromptsNeverAuthorizeLaterTUIActions, TestLoaderRejectsEveryCollidingNewPackage and TestRealProbeFailureRetainsSuccessfulSelection. The affected cmd/vulpine and internal/packageloader packages passed serially under race detection and the following complete suite passed, using the two cached results. The code fingerprint was unchanged.

### Reproduction and response

F-066. Offline Pi Agent 1.4.0 retained a stored OpenAI key with an endpoint override and selected another provider when the default model was absent. Pi has no equivalent per-key endpoint binding. Vulpine keeps that missing-model fallback for a compatible destination. Its own [binding requirement](design.md) also allows it to detect an explicit contradiction, which CON-001 requires it to surface.

`TestIncompleteBinding` reproduced five automatic substitutions and two cases where a missing field was treated like a mismatch. The protected reader now compares each supplied destination field independently and releases no secret for an incomplete destination. The resolver preserves the original field diagnostic unless a credential conflict is confirmed. The regression test covers missing fields, changed destinations and invalid image input.

Focused resolution, credential and discovery tests passed. All 34 scenarios, the compiled wizard, login and restore, 30 conflicting launches, three incomplete subscription launches, both 82-package suites, vet and whitespace checks passed.

[Reassessment in round 25](review-code.md#round-25)

<a id="response-25"></a>

## [Review round 25](review-code.md#round-25)

Both partitions identified the same unsupported authentication case (RC-AUTH-01 and F-P2-01, F-067 here). The [required-field fix](#response-24) and [source checks](#response-22) worked for recognized modes. A separate authentication guard could bypass both. Both reviewers retained the two incoming checks for this combination.

### Reproduction and response

F-067. Pi Agent 1.4.0 has no matching auth field. In offline tests an invalid recognized OAuth or authorization header setting produced a schema error, dropped the endpoint override and kept the original provider. An unknown field was ignored. Vulpine recognizes the authentication mode. With an unsupported value the old checks for API credentials were both unreachable. The five added cases reproduced ten unintended provider choices and ordinary validation errors in the two unattended modes.

The resolver now validates the effective mode after applying permitted overrides and before selecting the credential path. The stored reference checks share one guard. Intentional no-auth profiles skip key lookup and a valid explicit key can replace a stored choice. The focused tests passed along with 50 compiled conflict launches, three incomplete-plan terminals, the wizard, local loopback checks and all 34 named scenarios.

A workspace test run encountered the [worker startup deadline](#response-23) during the git/project variant of TestPackageCLIIndependentDelivery. The focused test and all 82 packages then passed on the same code. Vet, race detection and whitespace checks passed.

[Reassessment in round 26](review-code.md#round-26)

<a id="response-26"></a>

## [Review round 26](review-code.md#round-26)

Both reviewers verified [authentication validation](#response-25), [destination checks](#response-24) and [credential conflicts](#response-22). The three remaining checks closed.

The [worker deadline](#response-23) was reached in the isolated tests TestPackageCLIIndependentDelivery, TestWorkerScenarioDelegationPersistsUntrustedChildTask, TestLoaderActivatesSupportedPackageForms and TestCompositionMountsActualPackageAndMCPTools. Serial verification of cmd/vulpine, internal/packageloader and internal/agenthost passed. The subsequent ordinary and race suites passed using Go’s test cache. Before and after digests matched.

[Reassessment in round 27](review-code.md#round-27)

<a id="response-27"></a>

## [Review round 27](review-code.md#round-27)

The complete review followed the [incremental pass](#response-26). Its two findings concern prompt delivery (primary F-001, F-068) and account status (specialist P3, F-069). The primary also proposed migrating legacy picker coverage to the production callback (M-001 in that partition, M-006 here). The existing subscription request rule was checked against the [local revocation comparison](#response-22).

### Reproduction and response

F-068. [PF-TUI-005](../2026-0808-17255q-agent-architecture-decoupling/requirements.md) requires FIFO dispatch after success, error or cancellation. Pi Agent 1.4.0 starts the first queued prompt when compaction finishes. Its local queue handler submitted the first message and queued the second with a fake session. Vulpine left earlier prompts behind on ten terminal paths. A later picker could run first. Both the prompt-first and the model-command-first sequences now run through the connection callback. Completion checks the existing interaction gates, and a later picker waits while older items are deferred. A failed new session also resumes pending work. Successful creation still clears the old queue. The restriction test initially used a runner that supported restricted commands. Disabling that fixture capability exercised the rejection path.

F-069. The two main choices for registrations sharing an email omitted their sign-in state. Pi’s selector displayed configured and unconfigured states in an offline component check. Vulpine now identifies reuse and sign-in alongside the registration label. Explicit renewal remains available for the signed-in account. The mixed-registration test passed.

M-006. The production callback now has FIFO and shutdown-receipt coverage alongside cancellation and late-result tests. The legacy test identifies its distinct queue contract and points to the production pending-input check. Removing the callback itself would break an existing compatibility path retained under [M-002](#response-3). The receipt test exercises both paths.

The focused tests, all 34 named scenarios, 50 compiled conflict launches, three incomplete subscription launches, the wizard, loopback and terminal probes, vet, whitespace checks and both 82-package suites passed.

[Reassessment in round 28](review-code.md#round-28)

<a id="response-28"></a>

## [Review round 28](review-code.md#round-28)

Both reviewers verified the [registration display](#response-27) and the production and legacy callback coverage. The ordering obligation remains open for two additional cases. The primary and specialist independently reported the same three issues, numbered 1 through 3 in each partition and recorded here as F-070, F-071 and F-072.

### Reproduction and response

F-070. Eight form exits in `TestQueueAfterForm` left queued model selection idle after dismissal, save or failure. A later prompt also bypassed a waiting command. Permission, effort and rewind completion now check queue readiness after releasing the form. Later submissions respect the queue. The tests verify the selected model and the single delivered prompt. Successful session creation still discards the old queue.

F-071. The [cancellation and queue contracts](../2026-0808-17255q-agent-architecture-decoupling/requirements.md) require empty input and an empty queue before automatic rewind. The local Pi Agent 1.4.0 editor recovered both pending items and a draft in order on abort. Vulpine retains its confirmed FIFO behavior. If the login check fails, the pending text stays in history and is never sent automatically.

`TestCancelWithWaitingInput` exposed rewind scheduling despite queued input or an active draft. Four additional cases in `TestLateRestoreAfterSubmission` lost newer input when a completed rewind arrived late. The first correction resumed queued work immediately. That failed `TestAskFormCtrlCLeavesQueuedRunAndNextQuestionIntact`, which requires a separate event after the interrupted question closes. The updated handler dispatches on the next event without truncating history. Automatic rewind checks input and generation at delivery. Tests cover logout, a temporary read failure, queued model retirement, new input and a completed later run. The original question and cancellation tests passed unchanged.

F-072. Pi routes the selected authentication method directly. It has no equivalent multi-registration reuse menu. The local account fixture reproduced both unintended operations after a peer changed login state. The main option now records whether the user selected sign-in. The handler verifies that choice against the same registration and returns to `/login` on a mismatch. The unchanged choices, explicit renewal and catalog recovery tests passed.

All 34 named cases, 50 conflict launches, the three incomplete subscription launches, wizard, terminal and loopback checks passed. The workspace passed whitespace checks, vet and both 82-package suites.

[Reassessment in round 29](review-code.md#round-29)

<a id="response-29"></a>

## [Review round 29](review-code.md#round-29)

The reviewers verified [account revalidation](#response-28) and the [picker ordering obligation](#response-27). Both identified a separate command admission path (primary 1, specialist 2, F-073) and older history loss (primary 2, specialist 1, F-074). The latter is P2 because the specialist traced loss of a complete unsubmitted message in addition to the refused file command observed by the primary.

### Reproduction and response

F-073. The [deferred dispatch](#response-28) required by the question interaction created a short interval with no active run but an outstanding queue. `TestDeferredCommandAdmission` reproduced early admission of inline and fork commands, compaction, Autodev, typed and menu scenarios, effort, rewind and shell commands. The check for pending work now covers that interval. Both model selection and prompt delivery retain their order. The test verifies the final provider and message and checks explicit reset with both new-session aliases.

F-074. With an empty queue the rewind itself was legitimate, but it removed editor history predating the cancelled task. `TestAutomaticRestoreKeepsLocalHistory` returned a persisted turn instead of the refused file command. Automatic restoration now updates the transcript and draft without replacing local recall history. The test retrieves a refused command, the cancelled message, the unsubmitted scenario with its original identity and a blocked message from before login. Only explicit conversation rewind rebuilds recall from the truncated record. This keeps interrupted work recoverable as in the [Pi comparison](#response-28), while respecting the two independent Vulpine reset actions.

The regression tests, all 34 named scenarios, 50 conflicting launches, three incomplete subscriptions, wizard, loopback terminal checks, vet, whitespace and both 82-package suites passed.

[Reassessment in round 30](review-code.md#round-30)

<a id="response-30"></a>

## [Review round 30](review-code.md#round-30)

The reviewers independently verified the [form and interruption changes](#response-28) together with [deferred command admission and local history](#response-29). All four outstanding checks closed on this target.

[Reassessment in round 31](review-code.md#round-31)

<a id="response-31"></a>

## [Review round 31](review-code.md#round-31)

The [incremental review](#response-30) closed its four checks. The complete review identified a separate session refresh case (primary F-P1-01, F-075) and an account field mismatch in the model list (specialist RC-P2-01, F-076). The primary also noted obsolete instructions for the development build (M-P1-01, M-007).

### Reproduction and response

F-075. With a synthetic host, the local Pi Agent 1.4.0 clear handler left a history entry added while awaiting session creation intact. Vulpine also refreshes project history. `TestSessionRefreshKeepsNewInput` returned only the two project entries for both aliases. The new session command now captures the prior history length. The completion handler retains subsequent entries and adjusts their scenario indices when the project prefix changes. The test recalls both refused messages and a scenario in order without requeueing or running anything. Existing reset checks still clear preexisting work.

F-076. After correcting the fixture to provide the explicit environment lookup signature, `TestAccountFieldNormalization` reproduced a missing model for a whitespace-only account field. The model list uses the same subscription classification as local resolution. The test compares explicit launch with model selection for empty and whitespace-only account fields and a valid account with surrounding whitespace. Pi has no corresponding Vulpine registration field.

M-007. The development installer builds `cmd/vulpine`. All four README development sections now describe `/login` and the optional Zhipu key. The installation commands and key configuration examples were checked and retained.

Both focused tests, 34 scenarios, 50 CLI conflict checks, three incomplete subscription terminals, wizard, loopback and restore probes, vet, whitespace checks and both 82-package suites passed.

[Reassessment in round 32](review-code.md#round-32)

<a id="response-32"></a>

## [Review round 32](review-code.md#round-32)

Both reviewers verified the [session refresh and account field changes](#response-31). The primary checked M-007 in all four development sections against the installer and preset catalog. No checks remain open.

[Reassessment in round 33](review-code.md#round-33)

<a id="response-33"></a>

## [Review round 33](review-code.md#round-33)

Fresh reviewers completed the full assessment on the [same source](#response-32) without defects. They independently identified the same repeated status check (primary M-001 and the specialist suggestion, M-008 here). The project enables automatic maintenance. The three branches use the same public account summary and predicate but require different error handling.

### Maintenance response

M-008. `SignedInAccount` now uses the existing local reader and returns the matching public registration, its availability and any read error. Besides discovery, manual selection and admission, the two existing recovery checks after logout and catalog failures need precisely the same predicate. All five use the lookup. Each caller retains its context, receipt text, cancellation and error mapping. Explicit sign-in still checks signed-out registrations separately.

The targeted discovery, account, login, catalog and service tests and the full llmresolve package passed before and after consolidation. The source check found one shared signed-in predicate. All 34 cases, compiled wizard, loopback, restoration, 50 conflict launches, three partial subscription launches, vet, whitespace checks and both 82-package suites passed. The [following review](#response-34) assessed the maintenance change independently of the prior PASS.

[Reassessment in round 34](review-code.md#round-34)

<a id="response-34"></a>

## [Review round 34](review-code.md#round-34)

Both reviewers verified [M-008](#response-33), including the different contexts and recovery messages of the five consumers. The primary confirmed the established [subscription revocation rule](#response-22). The specialist identified a task notification issue in the Feishu caller (F-S34-01, F-077). It concerns cancellation during task preparation, independently of the shared lookup.

### Reproduction and response

F-077. The [Feishu cancellation rules](../2026-0808-17255q-agent-architecture-decoupling/requirements.md) require one correlated terminal outcome. [The delivery and cleanup convention](../../profile/pitfalls/P-2026-0808-17255q-4.md) explains why cancelled contexts cannot deliver that outcome. Pi has no equivalent Feishu task runner.

`TestTaskLoginDelivery` uses the real task provider, factory and runner with a local account reader and messenger. Before the fix, cancellation during lookup attempted delivery through an expired context. A simulated lookup deadline and a missing registration both produced messages without a task ID. The runner now recognizes cancellation at preparation, including wrapped deadline errors, and uses its bounded cancellation delivery. Other preparation failures retain their stage and actionable text with a task ID. In all three cases the test observes one receipt, one terminal message, one login check and no session creation. No Feishu message left the test.

The focused Feishu and AgentOps tests, all 34 scenarios, 50 conflicting launches, three incomplete subscription launches, the wizard, terminal and loopback checks, vet, whitespace checks and both 82-package suites passed.

[Reassessment in round 35](review-code.md#round-35)

<a id="response-35"></a>

## [Review round 35](review-code.md#round-35)

Both reviewers verified the [Feishu cancellation correction](#response-34). The specialist identified a distinct notification problem in AgentOps (F-AOP-01, F-078). Its bounded sender works, but it displays the error supplied by the task factory. The primary identified obsolete flag descriptions (M-001, M-009).

### Reproduction and response

F-078. The [AgentOps delivery contract](../2026-0808-17255q-agent-architecture-decoupling/requirements.md) and `internal/agentops/transport_contract_test.go` specify the cancellation notice. The initial `TestTaskLoginOutcome` run reproduced unnecessary configuration advice for shutdown, a wrapped deadline and a cancelled read. A storage error correctly retained recovery guidance.

Both task factories now return the shared check result. The check preserves cancellation and deadline causes, detects a task cancelled during lookup and attaches the configuration hint only to other login failures. The AgentOps runner test uses a real task factory with a local check and a recording messenger. It verifies one delivery to the intended chat and the original cancellation message. The [Feishu cases](#response-34) also pass. No actual service was contacted.

M-009. Protocol and authentication flag help now mention interactive login followed by model selection as well as the standalone login command. The usage comment agrees. The existing flag guidance test passed. Compiled `vulpine -h` printed both creation paths in both descriptions and retained the explicit provider flag.

All 34 scenarios, 50 conflict launches, three incomplete subscriptions, wizard, loopback and terminal checks, vet, whitespace and both 82-package suites passed.

[Reassessment in round 36](review-code.md#round-36)

<a id="response-36"></a>

## [Review round 36](review-code.md#round-36)

Both reviewers verified [AgentOps cancellation](#response-35) alongside [Feishu terminal delivery](#response-34). The primary confirmed M-009 against both profile creation paths and explicit selection. No obligations remain outstanding.

[Reassessment in round 37](review-code.md#round-37)

<a id="response-37"></a>

## [Review round 37](review-code.md#round-37)

Both reviewers completed the full assessment on the [same source](#response-36) without defects. The primary identified a shared sign-out message naming ChatGPT during API credential removal (M-P1-01, M-010). The two exits use the same operation state. Their behavior must stay consistent for both kinds of login.

### Maintenance response

M-010. During either kind of removal, Ctrl+C, `/exit` and `/quit` all displayed the ChatGPT-specific message. Both handlers now use the same neutral waiting message. `TestQuitDuringLogout` checks all six combinations, dismissal during logout, the selected target, the delivered receipt and successful exit after completion. The existing pending connection and shutdown receipt tests passed as well.

All 34 scenarios and the compiled probes passed, including CLI help, wizard, 50 conflict cases, three partial subscription terminals, loopback and restoration. Whitespace, vet and ordinary and race testing across 82 packages passed.

[Reassessment in round 38](review-code.md#round-38)

<a id="response-38"></a>

## [Review round 38](review-code.md#round-38)

Both reviewers verified [M-010](#response-37), including confirmation of removal, delivery of the result and the next quit request. There are no outstanding checks.

[Reassessment in round 39](review-code.md#round-39)

<a id="response-39"></a>

## [Review round 39](review-code.md#round-39)

The complete review followed the [incremental pass](#response-38). The primary reported F-079 and the specialist reported F-P2-01 (F-080). The callback coverage suggestion overlaps [M-006](#response-27). The production tests already exercise pending prompts, FIFO delivery and both shutdown receipts. [M-002](#response-3) removed duplicate production wiring. The fallback callback tests cover different supported input behavior. There is no further compatible migration in this suggestion.

### Reproduction and response

F-079. Pi Agent 1.4.0 has a single provider key field. Its offline resolver accepted either a literal or an environment reference. The [earlier comparison](#response-22) established precedence across different stores. Vulpine also permits different sources in each layer. [C2](design.md) treats alternatives within one layer as mutually exclusive. The [provider rules](../2026-0628-1441vu-llm-api-providers/requirements.md) retain cross-layer precedence and a separate no-auth mode.

`TestEffectiveKeyConflict` reproduced selection of a conflicting alternate and nine accepted combinations of legacy settings, environment or flags across terminal, print and Autodev. Each override now replaces the whole lower key source. After all overrides, API authentication rejects two effective sources without printing either value. An unambiguous higher-priority source and explicit no-auth still work. A user with both fields in a single profile must choose one, even when the variable happens to hold the same value.

F-080. [Subscription NEED-003](../2026-1215-0226k2-chatgpt-subscription/requirements.md) requires explaining upstream catalog differences. Pi Agent's offline command handler preserved the active model on a miss and opened a filtered picker. Vulpine retains the explicit rejection and points to `/model`. `TestCatalogAvailability` reproduced missing guidance on new login, reuse, renewal, the mixed list and a rejected ID. Successful ChatGPT catalogs now explain the difference from Codex once per list. The test checks the usage link, selection retention and an API-only list without this notice.

Both regressions, the credential, discovery, account and picker checks, all 34 scenarios, wizard, CLI help, three incomplete subscription launches, loopback and terminal checks passed. The compiled binary rejected 60 conflicting launches, including ten with the two legacy sources. Settings bytes were unchanged and the fixture key stayed out of the diagnostics. Whitespace checks, vet and both 82-package suites passed.

[Reassessment in round 40](review-code.md#round-40)

<a id="response-40"></a>

## [Review round 40](review-code.md#round-40)

Both reviewers verified [F-079 and F-080](#response-39). They confirmed that the effective key conflict blocks discovery and that a missing catalog item leaves a valid active selection in place. All follow-up obligations are closed.

[Reassessment in round 41](review-code.md#round-41)

<a id="response-41"></a>

## [Review round 41](review-code.md#round-41)

The full review followed the [incremental pass](#response-40). The primary identified a first-run diagnostic issue (F-001, F-081). The [interactive](#response-11) and [configured](#response-12) checks prevented unintended model selection. This case terminates before any selection, with an incorrect recovery instruction. Both reviewers examined the [existing ChatGPT request contract](#response-11). The primary suggested spelling out its effect for users (M-011).

### Reproduction and response

F-081. [First-run NEED-002](../2026-0629-2045a9-llm-config-onboarding/requirements.md) applies only when there are no overrides. The [CLI presentation contract](../2026-0808-17255q-agent-architecture-decoupling/requirements.md) also requires configuration errors before prompt validation. Pi Agent 1.4.0 has no equivalent of Vulpine’s seven process overrides. Its local key interpolation treated an empty value as unresolved and preserved whitespace. CON-001 governs the explicit Vulpine inputs.

`TestUnattendedEmptyOverrides` reproduced a missing variable name in all 42 cases with an empty home, seven variables, two blank forms and three launch modes. The shared resolver now returns an invalid override before considering whether the effective provider is empty. The first-run process fixture supplies an isolated environment without exports. Exporting seven empty values had simulated a different case. Its exact stderr, empty stdout, exit code and configuration-before-prompt assertions are unchanged.

M-011. The four README editions now explain that signing out leaves an open ChatGPT request alone and can prevent the next request in the same task. The [local transport check](#response-11) and [two-process Pi comparison](#response-22) support this distinction. The four passages were checked for the new explanation and the original service admission rule. Authorization behavior is unchanged.

The focused resolver, CLI, benchmark and service tests passed. The compiled `exec`, `-p`, `-print` and `autodev` checks preserved first-run guidance with no overrides. All 56 invalid cases named the variable, exited 1 and left the settings file absent. The 34 named scenarios, compiled help, wizard, 60 conflicting launches, three partial subscription launches, terminal and loopback checks, vet, whitespace and both 82-package suites passed.

[Reassessment in round 42](review-code.md#round-42)

<a id="response-42"></a>

## [Review round 42](review-code.md#round-42)

Both reviewers verified [F-081 and M-011](#response-41). The primary found F-082 in the benchmark tests. The ordinary suites passed, but the supplemental test in a process with an exported empty provider failed before either harness assertion. Production validation of these variables remains required.

### Reproduction and response

F-082. The [hermetic test requirement](../2026-0808-17255q-agent-architecture-decoupling/requirements.md) covers both the benchmark runtime fidelity test and its MCP integration test. A compiled test binary reproduced failures in seven of nine synthetic caller environments. Exporting an empty or whitespace-only provider, direct key or variable name blocked both tests. A malformed caller settings file blocked the first test. The tests passed with absent and populated variables.

Both tests now use a temporary home and explicit no-auth connection. The fixture registers cleanup before unsetting the three irrelevant inputs so the production lookup observes their absence. The tests still exercise the real harness, its published capabilities and MCP cleanup. Production code and validation are unchanged. The same binary test matrix passed in all nine environments with the invalid caller file untouched. The [test isolation record](../../profile/pitfalls/P-2026-1218-012745-2-isolate-empty-environment-variables-in-go-tests.md) connects this case to the [CLI fixture](#response-41).

The explicit empty-provider command passed both harness tests and the negative production check. All 34 named scenarios, the four onboarding controls, 56 invalid overrides, 60 conflicting launches, three incomplete subscription terminals, wizard, help, loopback and restoration checks, vet, whitespace and both 82-package suites passed.

[Reassessment in round 43](review-code.md#round-43)

<a id="response-43"></a>

## [Review round 43](review-code.md#round-43)

Both reviewers verified [the benchmark fixtures](#response-42). The primary identified a separate home lookup in the new session test (F-083). The production home selection is correct.

### Reproduction and response

F-083. The [test isolation requirement](../2026-0808-17255q-agent-architecture-decoupling/requirements.md) applies to session files as well as credentials. Go selects USERPROFILE on Windows. A temporary Go test overlay on macOS used that lookup for session creation, terminal startup and private file identity checks. The original tests succeeded but left 36 entries including session messages in a synthetic caller directory. A new directory assertion failed at startup against the same overlay.

The integration fixture now sets both HOME and USERPROFILE to the same temporary directory and passes it to the connection service. It checks that the actual session directory is under that home before submitting any prompt. The protected-key fixture also sets USERPROFILE for its implicit file identity checks. Both tests passed natively and under the overlay, which then left the caller directory empty. No production path changed.

The Vulpine CLI, shared resolver and benchmark test binaries cross-compiled for Windows amd64 with CGO disabled. They were not executed on Windows. All 34 named cases, 60 conflict launches, 56 invalid overrides, four first-run controls, three incomplete subscription terminals, wizard, help, loopback, restoration, nine benchmark environments, vet, whitespace and both 82-package suites passed.

[Reassessment in round 44](review-code.md#round-44)

<a id="response-44"></a>

## [Review round 44](review-code.md#round-44)

Both reviewers verified [F-083](#response-43) without further defects. M-012 concerns six repeated operations for every ordinary input disposition. The checks that decide these dispositions only read model, connection and pending work state.

### Maintenance response

M-012. The three ordinary prompt branches performed the same history update and editor reset. The checks for a missing model, a pending connection and queued work do not depend on the editor fields. The terminal now performs those six operations once before classifying the prompt. The identical sequence for double Esc, slash commands and accepted shell commands runs through the same helper at each original call site. Scenario entries keep their own identity and history handling.

Focused TUI checks passed before and after the change for input history, paste handling, recall, delayed dispatch, pending logins, slash and shell commands, scenarios, restoration and Esc. All 34 named cases, 60 conflicting launches, 56 invalid overrides, four onboarding controls, three partial subscriptions, help, wizard, loopback sessions, nine benchmark environments and the home lookup simulation passed. Three Windows test binaries cross-compiled. The workspace passed whitespace, vet and both 82-package suites.

[Reassessment in round 45](review-code.md#round-45)

<a id="response-45"></a>

## [Review round 45](review-code.md#round-45)

Both reviewers verified [M-012](#response-44) across blocked, queued and immediate submissions, local commands, scenarios, paste state and restoration. There are no outstanding checks.

[Reassessment in round 46](review-code.md#round-46)

<a id="response-46"></a>

## [Review round 46](review-code.md#round-46)

The independent complete review followed the [incremental pass](#response-45). M-013 concerns a new account profile that can originate in either login or model selection. M-014 concerns local credential comparison under [the security principle](../../memory/constitution.md). Both suggestions have a current use in the reviewed code.

### Maintenance response

M-013. The login catalog offers registration and the model menu offers first selection on a saved account. Both can create a profile. The receipt tracker and command handler now call `ConnectionRequest.CreatesAccountProfile`. The handler still activates an explicit model choice and preserves a usable model when another login is added. A temporary test overlay checked 24 combinations of action, account and provider.

M-014. The local credential check uses the resolved connection's key comparison. The active marker and shared default check use the same full configuration comparison. The key bytes are compared with `crypto/subtle.ConstantTimeCompare` before comparing copies of the remaining fields. This avoids a content-dependent early exit for equal-length secrets. Different lengths remain distinguishable. Duplicate profile, scalar and raw settings checks also handle legacy inline keys. The test overlay varied each saved and resolved field independently, compared exact copies, and tested six key values including same-length and different-length mismatches. It verified equality semantics, without measuring timing.

Before and after the change, the focused account, selection, store, service, key and receipt tests passed in seven packages. All 34 scenarios, compiled help, wizard, 60 conflicting launches, 56 invalid overrides, four first-run controls, three partial subscription terminals, loopback checks, nine benchmark environments and the home simulation passed. Three Windows test binaries cross-compiled. Whitespace checks, vet and ordinary testing passed. The first race run timed out in TestWorkerScenarioDelegationPersistsUntrustedChildTask while probing the package worker before session creation. This is the same startup deadline as [the earlier probes](#response-26). Three focused serial repetitions and an uncached full race run across all 82 packages passed. No timeout or assertion changed. The reason for the intermittent delay is unconfirmed.

[Reassessment in round 47](review-code.md#round-47)

<a id="response-47"></a>

## [Review round 47](review-code.md#round-47)

Both reviewers verified [M-013 and M-014](#response-46). They checked the first account selection receipt, cancellation before activation, rotation, current route marking and default confirmation. There are no outstanding checks.

[Reassessment in round 48](review-code.md#round-48)

<a id="response-48"></a>

## [Review round 48](review-code.md#round-48)

Fresh reviewers completed the full assessment on the [same source](#response-47). All five contracts and both partitions are complete. No findings, coverage gaps, maintenance suggestions or follow-up obligations remain.

<a id="delivery-checks"></a>

## Delivery checks

The [complete review](review-code.md#round-48) covered the full branch and working changes after the last incremental pass. A separate archive check compared the 48 formal reports with the external results, checked links and dispositions, and verified that publication preserved the reviewed code fingerprint. Reference checks with the local Pi Agent 1.4.0 covered [settings updates](#response-20), [logout and conflicting credentials](#response-22), [incomplete subscriptions](#response-23), [cancelled input](#response-28) and [new session handling](#response-31). [F-049](#response-11) was refuted as an introduced regression. All 83 follow-up obligations have been verified.

- SC-001 and SC-002. Verified the 34 named cases against [the task matrix](tasks.md), inspected their assertions and ran them uncached. Blank installation, missing credentials, selection precedence, strict file errors, restored history, prefill and manual resubmission were also checked through standalone processes.
- SC-003 and SC-004. A compiled terminal used a temporary home and a loopback provider to sign in, send deliberately, switch, promote a default, detect a conflicting choice and honor logout from another window. Three terminal processes checked display and permission persistence. Preset, keyless and ChatGPT flows used local fixtures. The checks did not sign in to a live account or incur charges.
- SC-005 and SC-006. The four unattended forms rejected bad settings and empty overrides without requests. [First-run checks](#response-41) distinguished 56 blank overrides from four genuinely unconfigured launches. Configured print succeeded. Feishu and AgentOps task tests used local adapters and temporary stores. Key masking, owner-only storage, reference binding and removal were checked locally. The [Feishu delivery check](#response-34) covers cancellation during lookup, deadline errors and removed credentials. The [AgentOps notification test](#response-35) checks the terminal message for the same kinds of interruption. No external service was deployed.
- On macOS arm64 with Go 1.26.0, the workspace and isolated source copy passed `git diff --check`, `go test ./...`, `go vet ./...` and `go test -race ./...`. The final mirror used uncached test execution. [Windows test binaries](#response-43) cross-compiled for amd64. The Windows home selection check used a macOS simulation. No Windows host ran the suite. Two benchmark fixtures also passed the [nine caller environments](#response-42), including a malformed settings file outside the test home. A terminal probe now waits for the [setup hint](#response-4) instead of taking a fixed-time capture. Earlier timeouts and the successful repetitions are recorded for [terminal cancellation](#response-9), [benchmark output](#response-15) and [worker startup](#response-23). See also the [workspace](#response-25) and [mirror](#response-26) reruns and the [scenario worker probe](#response-46).
