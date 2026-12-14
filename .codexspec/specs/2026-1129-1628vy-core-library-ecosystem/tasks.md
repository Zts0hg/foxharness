# Tasks: Reusable Fox Core and Scenario Packages

**Feature**: `2026-1129-1628vy-core-library-ecosystem`  
**Created**: 2026-12-10  
**Status**: T001–T036 implemented and verified; final complete-feature acceptance is recorded externally  
**Authority**: [requirements.md](requirements.md) → [spec.md](spec.md) → [design.md](design.md) → [plan.md](plan.md)  
**Plan gate**: [review-plan.md](review-plan.md), round 1, PASS, 100/100  
**Reviewed plan SHA-256**: `3682314ccf7ca6bc2b9602fba9e168cc0d24ad90fc8204e19ea232c94b907eb6`

## Execution Rules

- All feature source/test/document writes and commands use `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1129-1628vy-core-library-ecosystem`. Only the explicitly requested research navigation update in T035 uses the separately named research directory. Preserve caller-owned changes and do not edit `vendor/`. This checklist does not independently grant staging, commit or merge authorization; those actions follow the owning workflow and established repository rules.
- P0 is a hard gate: complete T001–T004 before production ownership/dependency changes. Existing baseline/characterization checks are expected green; never manufacture a failing baseline, regenerate old fixtures to accept differences or hide a proven pre-existing defect in migration.
- For every task marked **New behavior**, first write each applicable named scenario test, run it and record an expected failure before implementing that behavior. Then implement the minimum change, observe green and refactor while green. An earlier phase's tests or a compiler success do not substitute for the task's scenario proof. Integration acceptance expects completed behavior to be green; any new defect correction still requires its observed red test first.
- Scenario IDs identify acceptance cases, not invented test function names. On implementation, map each ID to its concrete test/subtest and recorded command/result in the task evidence/compatibility inventory. Keep fixtures hermetic: controlled model HTTP, local Git, temporary user/project roots and independently built workers; no production credentials/services or uncontrolled network. Every new Go package has meaningful tests and complete block documentation.
- Process/source tests apply existing project process-tree and rooted-file patterns: supervise Git and worker descendants, bound stdout/stderr, escalate TERM to KILL and reap with terminal evidence. Cancellation cleanup uses a fresh bounded context only for terminal work, never to begin another stage or retry an acquisition. Filesystem tests exercise opened-root confinement and post-open regular-file checks. Model observations are keyed by run/input so compaction or background activity cannot overwrite the foreground assertion.
- `Paths` lists existing files/package directories or explicitly proposed additions; it does not claim new paths already exist. Within a listed new package, choose focused source/test filenames consistent with repository conventions. Exact import rules and `docs/package-dependencies.md` must change together when reviewed edges are introduced; the historical violation ledger stays empty.
- `[P]` appears only on P2/P3 branch tasks. It permits concurrency with ready tasks in the other branch, never with an unmet dependency or another owner editing the same path. All other tasks remain sequential as declared. No production placeholder, duplicate loop, speculative adapter API, business agent or existing-feature extraction is authorized.

## Tasks by Approved Plan Phase

## P0 — Establish the compatibility authority

- [x] **T001 — Record the affected-behavior authority**

  **Outcome**: A compatibility inventory maps every affected existing entry, capability and persisted artifact to a current test or a precisely identified missing characterization case. Include all seven old profiles, later MCP behavior and the immutable historical fixture hashes; distinguish new acceptance from old authority.

  **Paths**: .codexspec/specs/2026-1129-1628vy-core-library-ecosystem/compatibility.md (new); .codexspec/specs/2026-0808-17255q-agent-architecture-decoupling/characterization-trace.md (read); testdata/characterization/v1/ (read)

  **Dependencies**: Reviewed requirements/spec/design/plan; no prior implementation task.
  **Covers**: REQ-018, NFR-002, NFR-003; **Plan**: P0.1
  **Mode**: Documentation

  **Verification**: Document-only: resolve every listed source/test path, record the selected source baseline and current runnable commands, and check the inventory against the P0 affected-surface list. Do not regenerate historical fixtures or infer coverage from the pre-edit green build.

  No new behavioral test scenarios: this task records or checks documentation/verification evidence; its deterministic checks are stated above.

- [x] **T002 — Freeze legacy application, skill and TUI behavior**

  **Outcome**: Any gaps in existing app/skill/TUI/composition authority are covered before changing production code. Reuse adequate tests and add only missing characterization.

  **Paths**: internal/app/; internal/slash/; internal/tui/; cmd/fox/; .codexspec/specs/2026-1129-1628vy-core-library-ecosystem/compatibility.md

  **Dependencies**: T001
  **Covers**: REQ-003, REQ-005, REQ-018, NFR-002, NFR-003; **Plan**: P0.2
  **Mode**: Characterization

  **Verification**: Characterization is expected GREEN against unchanged production code. Run the mapped package tests and record each scenario’s actual existing/new test name and result; a discovered pre-existing defect is a separate TDD correction, not a changed baseline.

  **Test Scenarios**:

  - **T002-S01**: Ordinary app outcomes retain current partial-result filtering, including known run failures that currently return no presentation outcome. Intended test package(s): `./internal/app`.
  - **T002-S02**: With an application Run held in flight, a concurrent Run and NewSession remain serialized by existing admission; neither enters execution or replaces/closes the current binding before the first operation completes. Intended test package(s): `./internal/app`.
  - **T002-S03**: Updating model, effort or collaboration mode while a Run is suspended leaves that run's captured values unchanged and changes the next run's defaults only. Use synchronized, run/input-keyed observations. Intended test package(s): `./internal/app ./cmd/fox`.
  - **T002-S04**: Raw ParseArguments retains its current empty-quoted, literal-quote and no-escape boundary behavior; record exact current values rather than correcting the legacy parser. Intended test package(s): `./internal/slash`.
  - **T002-S05**: A failing fork retains its current partial/error report and runs the owning after hook exactly once; failure does not cause another execution or hook. Intended test package(s): `./internal/slash`.
  - **T002-S06**: The real cmd runtimeForkRunner maps failure to its current failure text and typed subagent.OutcomeError carrying the outcome, rather than a preformatted TUI test stub. Intended test package(s): `./cmd/fox`.
  - **T002-S07**: Reuse current authority for legacy empty allowed-tools, standalone precedence/refresh, completion/submission, busy/cancel/queue behavior, hook policy, formal-plan restrictions and management-before-LLM routing; add a test only where T001 identifies a remaining gap. Intended test package(s): `./internal/slash ./internal/tui ./cmd/fox`.

- [x] **T003 — Freeze runtime, child, MCP and stored-data behavior**

  **Outcome**: Runtime/service/data authority covers every touched existing entry and state transition while retaining the historical immutable payloads. Existing seven-profile and stored-data authority is reused where already adequate; this task does not require duplicating it or creating new payloads without a demonstrated gap.

  **Paths**: internal/runtime/; internal/session/; internal/childruntime/; internal/mcpintegration/; internal/testsupport/entryfixture/; testdata/characterization/core-library-ecosystem/v1/ (new supplemental fixtures only); .codexspec/specs/2026-1129-1628vy-core-library-ecosystem/compatibility.md

  **Dependencies**: T002
  **Covers**: REQ-003, REQ-018, NFR-002, NFR-003; **Plan**: P0.2
  **Mode**: Characterization

  **Verification**: Characterization is expected GREEN. Run mapped current runtime/session/child/MCP and existing remote/benchmark/Autodev checks. Supplemental payloads carry provenance and hashes; never rewrite testdata/characterization/v1/ to accept new output.

  **Test Scenarios**:

  - **T003-S01**: All seven existing profile snapshots, selection semantics, supported tools and permission/read-only/depth ceilings match their frozen authority. Intended test package(s): `./internal/runtime; mapped CLI/TUI/remote/benchmark/Autodev packages`.
  - **T003-S02**: Create/open/run/finish-recovery/close and existing stored transcripts/session payloads retain compatible behavior and readability. Intended test package(s): `./internal/runtime ./internal/session ./internal/testsupport/entryfixture`.
  - **T003-S03**: Child execution preserves complete runtime outcomes and outer cleanup/recovery behavior before the current lossy report adaptation. Intended test package(s): `./internal/runtime ./internal/childruntime`.
  - **T003-S04**: MCP owner/borrowed mounting, parent connection lifetime, denied child reconnect and cancellation retain existing behavior. Intended test package(s): `./internal/mcpintegration ./internal/childruntime`.
  - **T003-S05**: Passing an unknown SessionServices implementation to existing mcpintegration.Mount returns its current rejection without mutating the registry. Intended test package(s): `./internal/mcpintegration`.

- [x] **T004 — Close the pre-change compatibility gate**

  **Outcome**: The compatibility record demonstrates that all affected existing behavior has adequate frozen authority and all required pre-change checks pass.

  **Paths**: .codexspec/specs/2026-1129-1628vy-core-library-ecosystem/compatibility.md; internal/architecturetest/ (checks); internal/testsupport/entryfixture/ (checks)

  **Dependencies**: T003
  **Covers**: REQ-018, NFR-001, NFR-002, NFR-003; **Plan**: P0.3
  **Mode**: Verification record

  **Verification**: Verification record only, expected GREEN: run the inventory’s affected suites, fixture/hash checks, go test ./internal/architecturetest ./internal/testsupport/entryfixture and go test ./.... Record real commands/results and unresolved gaps. No production task below may start with a failed or incomplete gate.

  No new behavioral test scenarios: this task records or checks documentation/verification evidence; its deterministic checks are stated above.

**Checkpoint**: T004 must record complete passing authority before T005 or any production task.

## P1 — Establish public contracts and package validation

- [x] **T005 — Publish the leaf agent contracts**

  **Outcome**: Public host/session/run/scenario/tool/observer DTOs and small interfaces express the reviewed contract without internal aliases or implementation imports. Document nil/empty selections, complete outcomes, warnings, callback restrictions and close/recovery states.

  **Paths**: agent/ (new public package); internal/architecturetest/

  **Dependencies**: T004
  **Covers**: REQ-001, REQ-002, REQ-003, REQ-006, REQ-008, REQ-017, NFR-001, NFR-004; **Plan**: P1.1
  **Mode**: New behavior

  **Verification**: Red → green: observe the focused external-contract/serialization/import assertions fail before adding the contracts, then pass them; use no concrete host placeholder. Document all exported identifiers with required block comments.

  **Test Scenarios**:

  - **T005-S01**: A small external-package consumer can declare/use the agent interfaces and DTOs using public/standard-library imports only. Intended test package(s): `./agent ./internal/architecturetest`.
  - **T005-S02**: JSON options distinguish omitted tools from an explicit empty selection and preserve structured arguments and supported outcome/error/warning evidence. Intended test package(s): `./agent`.
  - **T005-S03**: Forbidden internal aliases/imports are rejected by the public-boundary check rather than becoming public compatibility dependencies. Intended test package(s): `./internal/architecturetest`.

- [x] **T006 — Validate manifest identity, versions and declarations**

  **Outcome**: Strict manifest validation accepts the reviewed skill-only/programmatic/mixed/tool-only forms and rejects invalid identity, paths, declarations and compatibility ranges before effects.

  **Paths**: internal/packageconfig/ (new); go.mod; go.sum (only if direct-use bookkeeping changes)

  **Dependencies**: T005
  **Covers**: REQ-004, REQ-005, REQ-006, REQ-007, REQ-014, REQ-015, NFR-003, NFR-004; **Plan**: P1.2
  **Mode**: New behavior

  **Verification**: Red → green in packageconfig with data fixtures. Promote the already pinned jsonschema-go v0.4.3 to direct use without upgrading dependencies. Manifest validation performs no executable/source effects.

  **Test Scenarios**:

  - **T006-S01**: Valid skills-only, worker-only, mixed and tool-only declarations separate public entries from auxiliary skills and use the advertised execution names. Intended test package(s): `./internal/packageconfig`.
  - **T006-S02**: Host API interval boundaries use independent three-integer versions; malformed/empty ranges, unsupported versions and unsupported execution-affecting fields fail. Intended test package(s): `./internal/packageconfig`.
  - **T006-S03**: Invalid/reserved/overlong names, duplicate identities, unsupported package combinations, missing resources and escaping paths fail with attributable diagnostics. Intended test package(s): `./internal/packageconfig`.
  - **T006-S04**: Manifest size and entry/tool name limits accept their valid boundary and reject excess before enabling capabilities. Intended test package(s): `./internal/packageconfig`.

- [x] **T007 — Enforce the pinned argument and tool schema contract**

  **Outcome**: Argument/tool schema validation implements the reviewed Draft 2020-12 contract and bounded validation without silently adding defaults or fetching remote resources.

  **Paths**: internal/packageconfig/ (new)

  **Dependencies**: T006
  **Covers**: REQ-006, REQ-007, REQ-014, NFR-003, NFR-004; **Plan**: P1.2
  **Mode**: New behavior

  **Verification**: Red → green schema/instance fixtures in packageconfig; all references and inputs remain local and deterministic.

  **Test Scenarios**:

  - **T007-S01**: Valid local-reference worker argument/tool schemas accept matching values and reject invalid instances without rewriting the input. Intended test package(s): `./internal/packageconfig`.
  - **T007-S02**: Unsupported drafts/required vocabularies, unresolved references and remote loading attempts fail instead of being advertised as enforced. Intended test package(s): `./internal/packageconfig`.
  - **T007-S03**: Schema/argument size boundaries are enforced, and format/content annotations and defaults retain the documented non-asserting/non-rewriting behavior. Intended test package(s): `./internal/packageconfig`.

- [x] **T008 — Enforce the reviewed public/private dependency graph**

  **Outcome**: Executable import rules and architecture documentation permit only reviewed edges for new packages/composition roots while retaining runtime/engine/app ceilings and an empty historical violation ledger.

  **Paths**: internal/architecturetest/; docs/package-dependencies.md

  **Dependencies**: T007
  **Covers**: REQ-001, REQ-018, NFR-001, NFR-003; **Plan**: P1.3
  **Mode**: New behavior

  **Verification**: Red → green for new executable boundary assertions before extending rules; run go test ./internal/architecturetest. Check the documentation and rules in the same change. Subsequent tasks update exact reviewed edges in both places when needed.

  **Test Scenarios**:

  - **T008-S01**: The public agent leaf and extension helper retain their standard-library/agent-only project dependencies; default assembly remains outside those contracts. Intended test package(s): `./internal/architecturetest`.
  - **T008-S02**: Forbidden app/runtime/engine back-edges, public internal-type leakage and historical allowlist expansion remain rejected. Intended test package(s): `./internal/architecturetest`.

## P2 — Implement scope records and transactional installation

- [x] **T009 [P] — Implement scoped records and generation leases**

  **Outcome**: Scope records provide atomic, exclusive selection changes and generation-use synchronization, preserving unrelated metadata and source ownership.

  **Paths**: internal/packageconfig/ (new)

  **Dependencies**: T008
  **Covers**: REQ-011, REQ-012, REQ-013, REQ-016, NFR-003, NFR-004; **Plan**: P2.1
  **Mode**: New behavior

  **Verification**: Red → green isolated filesystem/lock tests, including platform-appropriate lock cases and controlled concurrency; no live user configuration.

  **Test Scenarios**:

  - **T009-S01**: User/project records resolve to their declared roots, preserve unrelated metadata and retain whole-package project precedence. Intended test package(s): `./internal/packageconfig`.
  - **T009-S02**: Nearest Git/worktree-marker resolution, outside-Git workdir and explicit project root follow the reviewed contract without changing legacy skill traversal. Intended test package(s): `./internal/packageconfig`.
  - **T009-S03**: Atomic-write/lock failures leave the previous record intact, and malformed or invalid selected project state cannot silently select a user fallback. Intended test package(s): `./internal/packageconfig`.
  - **T009-S04**: Startup acquires a selected-generation lease under ordered scope synchronization; cleanup cannot delete a leased generation, including process-released lock cases supported on the runner. Intended test package(s): `./internal/packageconfig`.
  - **T009-S05**: Rooted record/lease access rejects symlink/replacement escapes and non-regular opened objects; failed rooted temporary-write/rename operations retain the previous selected record. Intended test package(s): `./internal/packageconfig`.

- [x] **T010 [P] — Acquire immutable local and fixed-Git generations**

  **Outcome**: The installer builds validated managed generations from local snapshots or resolved fixed Git commits without altering developer-owned source or tracking a moving head.

  **Paths**: internal/packageinstall/ (new); internal/packageconfig/ (new); internal/testsupport/hermetic/ (reuse); internal/processtree/ (reuse)

  **Dependencies**: T009
  **Covers**: REQ-004, REQ-010, REQ-012, REQ-013, REQ-014, REQ-016, NFR-003, NFR-004; **Plan**: P2.2
  **Mode**: New behavior

  **Verification**: Red → green temporary-directory and local-Git tests. Inject a consumer-owned candidate-probe interface; programmatic candidates cannot be selected when probing is unavailable or fails. Actual transport binding is completed at T015.

  **Test Scenarios**:

  - **T010-S01**: A local package is copied to an immutable managed generation with required resources/modes while VCS internals remain excluded; the original directory remains unchanged. Intended test package(s): `./internal/packageinstall`.
  - **T010-S02**: A local Git revision resolves to a stored full commit; repeat update without a new revision uses that commit, while an explicit new revision changes the selection candidate. Intended test package(s): `./internal/packageinstall`.
  - **T010-S03**: Missing/unreadable sources, invalid resources, special files and path/link replacement escapes fail before selection; rooted opens and post-open regular-file checks validate the object actually copied rather than only its cleaned path. Intended test package(s): `./internal/packageinstall`.
  - **T010-S04**: Skill-only candidates need no executable probe; a programmatic candidate requires successful bounded validation/probing and cannot bypass the injected probe. Intended test package(s): `./internal/packageinstall`.
  - **T010-S05**: Cancelling Git acquisition, overflowing its independently bounded stdout/stderr or a descendant outliving its immediate parent causes supervised TERM/KILL/reap and visible bounded cleanup evidence; the cancelled operation cannot publish/select a candidate or start a retry. Intended test package(s): `./internal/packageinstall`.

- [x] **T011 [P] — Publish updates and remove only managed ownership**

  **Outcome**: Install/update/remove atomically change explicit-scope selections, retain a last successful installation on detectable failure and distinguish selection removal from managed cleanup.

  **Paths**: internal/packageinstall/ (new); internal/packageconfig/ (new)

  **Dependencies**: T010
  **Covers**: REQ-010, REQ-012, REQ-013, REQ-014, REQ-016, NFR-003, NFR-004; **Plan**: P2.2, P2.3
  **Mode**: New behavior

  **Verification**: Red → green fault-injected publication/configuration/probe/removal tests; use a deterministic fake probe until T015 binds the real transport.

  **Test Scenarios**:

  - **T011-S01**: First install selects a valid generation; same-scope duplicate install requires update; candidate identity must match the record being updated. Intended test package(s): `./internal/packageinstall`.
  - **T011-S02**: Source, validation, probe, publication or configuration failure cannot replace/corrupt the prior successful record/generation; failed first install has no fabricated fallback. Intended test package(s): `./internal/packageinstall`.
  - **T011-S03**: Removal deletes only the selected relationship and unreferenced/unleased managed content; cleanup failure is reported separately and original local source survives. Intended test package(s): `./internal/packageinstall`.
  - **T011-S04**: Local updates resnapshot explicitly, fixed-Git updates do not follow moved refs implicitly, and failures leave any harmless unselected generation distinct from committed selection. Intended test package(s): `./internal/packageinstall`.
  - **T011-S05**: Cancelled/timed-out source acquisition retains the previous successful record and generation, reports cancellation plus any cleanup failure, and removes only unselected owned staging after its descendants are accounted for. Intended test package(s): `./internal/packageinstall`.

## P3 — Implement the bidirectional worker boundary

- [x] **T012 [P] — Provide the worker author protocol helper**

  **Outcome**: An independently built worker can register/serve declared entries and tools, handle concurrent protocol dispatch and receive cancellation using public extension/agent contracts only.

  **Paths**: extension/ (new public package); internal/testsupport/scenariofixture/ (new independently built fixture worker)

  **Dependencies**: T008
  **Covers**: REQ-004, REQ-006, REQ-007, REQ-014, REQ-017, NFR-001, NFR-003; **Plan**: P3.1
  **Mode**: New behavior

  **Verification**: Red → green helper and fixture-build tests; build the fixture outside host assembly. The helper imports only agent and the standard library, and routes logs to stderr.

  **Test Scenarios**:

  - **T012-S01**: An independently built valid worker confirms the exact manifest entry/tool registrations and schema identities through initialization. Intended test package(s): `./extension ./internal/testsupport/scenariofixture`.
  - **T012-S02**: Malformed/duplicate/mismatched registration and unsupported wire initialization are rejected explicitly. Intended test package(s): `./extension`.
  - **T012-S03**: Handler contexts receive invocation/execution cancellation and serving continues to dispatch responses/nested requests while a workflow awaits a stage. Intended test package(s): `./extension`.

- [x] **T013 [P] — Implement correlated transport and bounded worker ownership**

  **Outcome**: The host starts, probes, initializes and owns package workers over bounded newline JSON-RPC with independent read dispatch, synchronized writes and attributable pending-call failure.

  **Paths**: internal/extensionproc/ (new); extension/ (new); internal/processtree/ (reuse)

  **Dependencies**: T012
  **Covers**: REQ-002, REQ-004, REQ-007, REQ-014, REQ-017, NFR-003, NFR-004; **Plan**: P3.2
  **Mode**: New behavior

  **Verification**: Red → green controlled-process/pipe tests with deterministic synchronization. Verify reviewed size/startup/cleanup limits; do not introduce a shell, installer hook, runtime download or hidden restart.

  **Test Scenarios**:

  - **T013-S01**: Valid correlated requests use distinct direction IDs and exactly one response while concurrent writes remain correctly framed. Intended test package(s): `./internal/extensionproc`.
  - **T013-S02**: Invalid JSON/framing/version, oversized frames, unknown/late responses and registration mismatch fail or reject according to the wire contract without ordinary-prompt fallback. Intended test package(s): `./internal/extensionproc`.
  - **T013-S03**: Missing executable/interpreter, startup/probe timeout and unexpected exit produce attributable package failure; probe mode forbids core execution. Intended test package(s): `./internal/extensionproc`.
  - **T013-S04**: Cancellation/close use fresh bounded terminal cleanup to terminate, escalate and reap the owned process tree; cleanup failure remains visible, cancelled status is retained and cleanup cannot start a new stage or hidden worker restart. Intended test package(s): `./internal/extensionproc`.
  - **T013-S05**: Protocol/stdout and stderr collection enforce independent bounds; overflow or surviving descendants after the immediate process exits triggers supervised tree cleanup with attributable pending-call failures. Intended test package(s): `./internal/extensionproc`.

- [x] **T014 [P] — Prove nested requests and tool-only cancellation**

  **Outcome**: The protocol completes workflow → host stage → same-worker tool execution without deadlock and gives ordinary/child/scenario tools run-owned execution contexts.

  **Paths**: internal/extensionproc/ (new); extension/ (new); internal/testsupport/scenariofixture/ (new)

  **Dependencies**: T013
  **Covers**: REQ-002, REQ-003, REQ-007, REQ-017, NFR-003, NFR-004; **Plan**: P3.3
  **Mode**: New behavior

  **Verification**: Red → green deterministic handshake/channel tests, then targeted race coverage. Use injected bound stage behavior, not a second production loop or a dependency on the later concrete host.

  **Test Scenarios**:

  - **T014-S01**: A waiting workflow receives a host stage result after that stage invokes and completes a nested tool on the same worker. Intended test package(s): `./internal/extensionproc ./extension`.
  - **T014-S02**: Ordinary and child tool-only requests carry session/run/call identities without a scenario token; optional scenario attribution does not grant core.run authority. Intended test package(s): `./internal/extensionproc ./extension`.
  - **T014-S03**: Owning run cancellation cancels the transport wait and tool handler via execution.cancel; scenario cancellation additionally rejects new stages and cancels its executions. Intended test package(s): `./internal/extensionproc ./extension`.
  - **T014-S04**: Unknown/expired capabilities, concurrent stages, tool attempts to invoke the active parent and stale responses cannot start or complete another execution. Intended test package(s): `./internal/extensionproc ./extension`.

**Checkpoint**: Both independent foundations finish at T011 and T014 before T015 joins them. No programmatic candidate selection may bypass probing.

## P4 — Bind startup packages and session capabilities

- [x] **T015 — Activate one validated startup catalog**

  **Outcome**: Host startup leases an immutable effective catalog, initializes programmatic packages and exposes enabled/rejected selections. Bind the real restricted worker candidate probe into installation before any public management path can select a programmatic package.

  **Paths**: internal/packageloader/ (new); internal/packageinstall/ (new); internal/extensionproc/ (new)

  **Dependencies**: T011, T014
  **Covers**: REQ-004, REQ-005, REQ-011, REQ-012, REQ-013, REQ-014, REQ-015, REQ-018, NFR-003, NFR-004; **Plan**: P4.1, P2.2
  **Mode**: New behavior

  **Verification**: Red → green loader/install/transport integration with temporary roots and real fixture workers. Repeat startup validation independently of install-time success.

  **Test Scenarios**:

  - **T015-S01**: Skill-only packages load without a process; valid worker/mixed/tool-only packages initialize before becoming executable. Intended test package(s): `./internal/packageloader`.
  - **T015-S02**: Project selection replaces a user package as a whole; invalid project selection is visibly rejected without old/user substitution or mixed-generation resources. Intended test package(s): `./internal/packageloader`.
  - **T015-S03**: Incompatibility, invalid resources/registration/prerequisites and core/effective-legacy/new-programmatic entry conflicts reject the affected whole package; colliding new packages are all rejected and ordinary Fox remains usable. Intended test package(s): `./internal/packageloader`.
  - **T015-S04**: Catalog/worker generation stays fixed across management changes and legacy refresh; startup failure releases newly acquired resources while active generation leases remain protected. Intended test package(s): `./internal/packageloader`.
  - **T015-S05**: The real candidate probe cannot call core execution; its failure leaves the successful installation selected, and later startup rejection never silently falls back. Intended test package(s): `./internal/packageinstall ./internal/packageloader`.

- [x] **T016 — Compose borrowed capabilities with concrete MCP mounting**

  **Outcome**: Composite session services implement the standard service port and ChildRunner’s additional Borrow contract. A narrow MCP provider port unwraps retained owner/borrowed handles before concrete mounting in both parent and child composition.

  **Paths**: internal/packageloader/ (new service adapters); internal/mcpintegration/; internal/childruntime/; internal/architecturetest/; docs/package-dependencies.md

  **Dependencies**: T015
  **Covers**: REQ-003, REQ-007, REQ-018, NFR-001, NFR-002, NFR-003; **Plan**: P4.2, P4.3
  **Mode**: New behavior

  **Verification**: Red → green focused service/MCP/child tests before changing composition. Keep runtime/public contracts free of concrete MCP types and update exact architecture rules/docs together if required.

  **Test Scenarios**:

  - **T016-S01**: A composite parent provides combined capabilities; ChildRunner can borrow a matching view without external-services-borrowing errors. Intended test package(s): `./internal/packageloader ./internal/childruntime`.
  - **T016-S02**: Closing a borrowed view releases only its references and cannot reconnect/close the parent MCP connection or host worker; owner cleanup retains correct ordering. Intended test package(s): `./internal/packageloader ./internal/mcpintegration ./internal/childruntime`.
  - **T016-S03**: Both owner and child composition unwrap the true MCP host/borrowed handle before Mount; direct existing MCP callers retain their current behavior. Intended test package(s): `./internal/mcpintegration ./internal/childruntime`.
  - **T016-S04**: Child read-only/permission/depth ceilings still narrow borrowed capabilities, and no implementation back-edge leaks into runtime/app/public contracts. Intended test package(s): `./internal/childruntime ./internal/architecturetest`.

- [x] **T017 — Mount one permission-bounded tool selection**

  **Outcome**: Package and host tool registrations can be mounted before permission decorators and frozen snapshots using a single advertised/allowed/executable selection; worker/generation ownership remains host-bound.

  **Paths**: internal/packageloader/ (new capability adapters); internal/childruntime/; cmd/fox/ (composition seams); internal/testsupport/scenariofixture/ (new)

  **Dependencies**: T016
  **Covers**: REQ-003, REQ-007, REQ-012, REQ-013, REQ-014, REQ-018, NFR-001, NFR-002, NFR-003, NFR-004; **Plan**: P4.2, P4.3
  **Mode**: New behavior

  **Verification**: Red → green deterministic composition/child tests using injected mounting collaborators; preserve existing tool catalogs and profile limits. Actual public host construction follows in T024.

  **Test Scenarios**:

  - **T017-S01**: Selected package/host tools execute through the existing constrained pipeline with matching advertised definitions, allowed names and executor names. Intended test package(s): `./internal/packageloader ./internal/childruntime ./cmd/fox`.
  - **T017-S02**: New tools remain write-capable/untrusted and not parallel-safe unless host policy explicitly permits otherwise; manifest claims cannot enlarge a read-only/child ceiling. Intended test package(s): `./internal/packageloader ./internal/childruntime`.
  - **T017-S03**: A worker failure makes its calls unavailable with evidence while ordinary tools and other packages remain usable. Intended test package(s): `./internal/packageloader ./cmd/fox`.
  - **T017-S04**: Updates/removals during a borrowed/active session cannot release its worker or delete its leased generation before owned references are closed. Intended test package(s): `./internal/packageloader ./internal/packageinstall`.

## P5 — Implement shared scenario execution and complete evidence

- [x] **T018 — Preserve structured skill arguments through assessed plans**

  **Outcome**: Add slice-based skill planning and prepared-plan execution that consume the same assessed metadata without reparsing structured arguments. Legacy raw entry points keep their parser and shared underlying semantics.

  **Paths**: internal/slash/

  **Dependencies**: T017
  **Covers**: REQ-005, REQ-006, REQ-008, REQ-009, REQ-018, NFR-002, NFR-003; **Plan**: P5.1
  **Mode**: New behavior

  **Verification**: Red → green additive slice/prepared-plan tests, then rerun frozen legacy parser/executor checks. No legacy quoting/empty-argument correction belongs to this task.

  **Test Scenarios**:

  - **T018-S01**: Structured arguments preserve empty values, whitespace and literal quotes through expansion and execution. Intended test package(s): `./internal/slash`.
  - **T018-S02**: Prepared execution consumes the exact assessed plan and original frontmatter/tool restrictions; explicit empty selections are not collapsed to inherited tools. Intended test package(s): `./internal/slash`.
  - **T018-S03**: Legacy raw Plan/Execute still use ParseArguments and produce the frozen output, permission and inline/fork behavior. Intended test package(s): `./internal/slash`.

- [x] **T019 — Observe raw skill hook diagnostics per invocation**

  **Outcome**: An optional invocation-local observer captures original hook phase/error before existing wrappers discard it, retaining legacy logging, return values and non-blocking policy.

  **Paths**: internal/slash/

  **Dependencies**: T018
  **Covers**: REQ-005, REQ-009, REQ-017, REQ-018, NFR-002, NFR-003; **Plan**: P5.1
  **Mode**: New behavior

  **Verification**: Red → green hook boundary tests with controlled failures; no global log interception or new legacy failure behavior.

  **Test Scenarios**:

  - **T019-S01**: Preparation/after-hook failures yield the original phase/error once to the invocation observer while existing wrappers/logging retain their behavior. Intended test package(s): `./internal/slash`.
  - **T019-S02**: Hooks that succeed produce no failure warning, and one invocation cannot receive another invocation’s hook diagnostic. Intended test package(s): `./internal/slash`.
  - **T019-S03**: Legacy callers without the observer retain non-blocking hook failure semantics and frozen hook counts/order. Intended test package(s): `./internal/slash`.

- [x] **T020 — Capture canonical fork outcomes and live child progress**

  **Outcome**: An invocation-local child adapter captures complete ChildRunResult and final outer error immediately after child.Run, before report adaptation, and forwards the correlated observer through ChildRunRequest.Observer.

  **Paths**: internal/childruntime/; internal/slash/ (consumer-owned observation seam); internal/runtime/ (existing ChildRunRequest.Observer reuse)

  **Dependencies**: T019
  **Covers**: REQ-005, REQ-009, REQ-017, REQ-018, NFR-002, NFR-003; **Plan**: P5.1
  **Mode**: New behavior

  **Verification**: Red → green child adapter tests, then frozen legacy fork/report regression. Reuse the existing child runtime and retain its authoritative finish/recovery/cleanup.

  **Test Scenarios**:

  - **T020-S01**: A successful fork retains canonical child session/run result and live correlated facts while returning the unchanged legacy string/report. Intended test package(s): `./internal/childruntime ./internal/slash`.
  - **T020-S02**: A failed/cancelled run retains partial/canonical evidence; successful model completion followed by outer cleanup/recovery failure remains an invocation failure. Intended test package(s): `./internal/childruntime`.
  - **T020-S03**: A rejected child with no run ID is attributed without inventing a run; concurrent invocation-local observers cannot cross-contaminate evidence. Intended test package(s): `./internal/childruntime`.
  - **T020-S04**: Frozen parent session/model/permission binding is used instead of later future-run defaults, and the report/hook is not executed a second time. Intended test package(s): `./internal/childruntime ./internal/slash`.

- [x] **T021 — Execute skill entries through the shared dispatcher**

  **Outcome**: The shared dispatcher validates explicit entries/arguments, freezes restrictions, assesses/prepares skills and returns actual inline/fork outcomes with invocation warnings.

  **Paths**: internal/scenarioexec/ (new); internal/slash/; internal/childruntime/

  **Dependencies**: T020
  **Covers**: REQ-003, REQ-005, REQ-006, REQ-008, REQ-009, REQ-017, REQ-018, NFR-001, NFR-003, NFR-004; **Plan**: P5.2
  **Mode**: New behavior

  **Verification**: Red → green dispatcher tests using deterministic bound stage/policy collaborators, without creating a runtime, copying the loop or requiring the later public host.

  **Test Scenarios**:

  - **T021-S01**: A valid inline entry maps instructions/defaults to supplemental task context and returns the executed bound-core result, not only expanded prompt text. Intended test package(s): `./internal/scenarioexec`.
  - **T021-S02**: Unknown/missing/unavailable entry and invalid structured arguments fail before effects without selecting another entry or ordinary prompt. Intended test package(s): `./internal/scenarioexec`.
  - **T021-S03**: Host/caller/entry/frontmatter tool intersections, explicit empty selection, permissions and Formal Plan restrictions apply before preparation or execution. Intended test package(s): `./internal/scenarioexec`.
  - **T021-S04**: Preparation failure/cancellation stops before a model run; a shell error embedded in text cannot justify continuing after cancellation. Intended test package(s): `./internal/scenarioexec`.
  - **T021-S05**: Inline after hooks run at most once; fork returns its already-executed canonical child result without a second model run/hook; raw hook failures remain nonterminal invocation warnings. Intended test package(s): `./internal/scenarioexec`.

- [x] **T022 — Bind worker workflows to serial core stages**

  **Outcome**: Lifetime-bound scenario capabilities route sequential worker stages through the supplied caller-session runner, aggregate complete evidence and preserve runtime authority over terminal outcomes.

  **Paths**: internal/scenarioexec/ (new); internal/extensionproc/ (new)

  **Dependencies**: T021
  **Covers**: REQ-003, REQ-006, REQ-007, REQ-008, REQ-017, NFR-001, NFR-003, NFR-004; **Plan**: P5.3
  **Mode**: New behavior

  **Verification**: Red → green dispatcher/transport integration with the independently built worker and a deterministic bound runner; retain the reviewed strict aggregation policy.

  **Test Scenarios**:

  - **T022-S01**: Two stages run sequentially in the same frozen session binding, receive supported narrowed options and return stage results plus supplemental worker JSON. Intended test package(s): `./internal/scenarioexec`.
  - **T022-S02**: Concurrent/reentrant/unknown/expired requests and model/tool/budget enlargement are rejected before another core admission. Intended test package(s): `./internal/scenarioexec ./internal/extensionproc`.
  - **T022-S03**: Failed/cancelled stages and transport failure retain all known results and make the invocation non-successful; worker JSON cannot relabel them, while a tool-level failure inside a successful canonical run retains that run’s status. Intended test package(s): `./internal/scenarioexec`.
  - **T022-S04**: Runtime fact order and invocation/stage progress remain correlated and ordered; cancellation rejects subsequent stages and cancels owned work. Intended test package(s): `./internal/scenarioexec ./internal/extensionproc`.

## P6 — Deliver the public embedded host

- [x] **T023 — Add the core-owned Embedded profile and session source**

  **Outcome**: The additive Embedded profile defines explicit create/open, serial multi-run sessions, supported limits/tool ceilings and session-only memory without changing seven existing profiles or data encodings.

  **Paths**: internal/runtime/profile.go; internal/runtime/profile_catalog.go; internal/runtime/; internal/session/

  **Dependencies**: T022
  **Covers**: REQ-001, REQ-002, REQ-003, REQ-007, REQ-018, NFR-001, NFR-002, NFR-003; **Plan**: P6.1
  **Mode**: New behavior

  **Verification**: Red → green Embedded/source tests, then all frozen old profile and persisted-data assertions. Add enumeration expectations explicitly instead of weakening existing seven-profile authority.

  **Test Scenarios**:

  - **T023-S01**: Embedded defaults use 20 turns/five-minute timeout, fixed workspace, per-run configured models, session-only memory and automatic compaction without auto-memory extraction. Intended test package(s): `./internal/runtime`.
  - **T023-S02**: Supported positive bounds, including the 200-turn ceiling, are validated; absent required permission-response capability denies/unavailable rather than implicitly approving. Intended test package(s): `./internal/runtime`.
  - **T023-S03**: All seven old profile snapshots/selection semantics and old stored payloads remain compatible; embedded source cannot contaminate existing CLI latest-session selection. Intended test package(s): `./internal/runtime ./internal/session ./cmd/fox`.
  - **T023-S04**: Delegation, when included by host configuration, obeys the existing depth-one child and inherited permission/capability rules. Intended test package(s): `./internal/runtime`.

- [x] **T024 — Compose the reusable model-matched embedded runtime**

  **Outcome**: The private default composition reuses existing stores/providers/context/compaction/tools/policy/session services and supplies per-run model-matched dependencies and journals.

  **Paths**: internal/agenthost/ (new); internal/packageloader/ (new adapters); internal/architecturetest/; docs/package-dependencies.md

  **Dependencies**: T023
  **Covers**: REQ-001, REQ-002, REQ-003, REQ-007, REQ-018, NFR-001, NFR-002, NFR-003; **Plan**: P6.1
  **Mode**: New behavior

  **Verification**: Red → green assembly tests with controlled HTTP providers/tools; retain headless boundaries and do not reuse CLI singleton journals or one-run drain-and-close.

  **Test Scenarios**:

  - **T024-S01**: Changing a configured model changes the actual provider request plus matching context budget/compactor, not only RunSpec metadata. Record immutable observations keyed by run/direct input so background or compaction calls cannot replace the asserted foreground request. Intended test package(s): `./internal/agenthost`.
  - **T024-S02**: Per-run journals and observation adapters remain isolated across successive/concurrent sessions; ordinary completion leaves session resources available. Intended test package(s): `./internal/agenthost`.
  - **T024-S03**: Host/package/MCP tools mount before permission and frozen snapshots, and nil/inherit versus explicit-empty narrowing reaches the existing constrained executor correctly. Intended test package(s): `./internal/agenthost`.
  - **T024-S04**: Unsupported protocol/model/configuration or required permission capability fails clearly before model/tool effects; assembly imports do not make runtime depend on TUI/package management. Intended test package(s): `./internal/agenthost ./internal/architecturetest`.

- [x] **T025 — Implement public reusable run results and admission**

  **Outcome**: Public sessions create/open/run/invoke through the same authoritative runtime and expose complete canonical outcomes/progress with serial outer operation admission and nonblocking cancellation.

  **Paths**: internal/agenthost/ (new); agent/ (new)

  **Dependencies**: T024
  **Covers**: REQ-001, REQ-002, REQ-003, REQ-008, REQ-009, REQ-017, NFR-001, NFR-003, NFR-004; **Plan**: P6.2
  **Mode**: New behavior

  **Verification**: Red → green deterministic public-interface tests, including callbacks synchronized without timing sleeps; a bound scenario stage bypasses only the public outer gate and retains core admission.

  **Test Scenarios**:

  - **T025-S01**: Create/run/run-again and open/continue retain supported history and return known IDs, finish reason, usage, text, partial/error details, artifacts and warnings. Intended test package(s): `./internal/agenthost`.
  - **T025-S02**: Run failure/cancellation still returns known run IDs and partial evidence alongside the error; stage results include failed/cancelled stages. Intended test package(s): `./internal/agenthost`.
  - **T025-S03**: Run/InvokeScenario calls while busy, including observer/tool callbacks, return session_busy promptly without recursive admission; Cancel remains callable and nonblocking. Intended test package(s): `./internal/agenthost`.
  - **T025-S04**: Ordered correlated observers see authoritative runtime facts and scenario boundaries without terminal rendering or mutation authority; scenario stages retain per-stage runtime admission. Intended test package(s): `./internal/agenthost`.

- [x] **T026 — Implement cancel-before-busy close and recovery release**

  **Outcome**: Session/host close stops new admissions, cancels active work and supports explicit retry after operation completion; idle cleanup recovers finish persistence before releasing owned resources.

  **Paths**: internal/agenthost/ (new)

  **Dependencies**: T025
  **Covers**: REQ-002, REQ-017, NFR-001, NFR-003, NFR-004; **Plan**: P6.2
  **Mode**: New behavior

  **Verification**: Red → green session/host lifecycle tests with blocked callbacks, fault-injected finish persistence and counted resource references; targeted race coverage.

  **Test Scenarios**:

  - **T026-S01**: Close during an active operation first signals cancellation and returns retryable busy/closing without waiting, including when invoked from a callback; new admissions are stopped. Intended test package(s): `./internal/agenthost`.
  - **T026-S02**: After the owner receives the operation outcome, idle Close drains owned work, recovers supported finish persistence and releases resources under fresh bounded terminal contexts; it preserves cancellation evidence, cannot begin new workflow/model/tool work and successful repeat Close is idempotent. Intended test package(s): `./internal/agenthost`.
  - **T026-S03**: Recovery failure returns recovery_required and retains retryable state/leases rather than claiming release; a later supported recovery retry can complete close. Intended test package(s): `./internal/agenthost`.
  - **T026-S04**: Host Close closes sessions before terminating shared workers/releasing generation leases, and retains resources still in use when any session remains busy or recovery-blocked. Intended test package(s): `./internal/agenthost`.

- [x] **T027 — Expose construction through a separate public consumer**

  **Outcome**: fox.New constructs the reviewed default Host and an isolated separate Go module proves the complete public embedding contract without internal imports or chat UI.

  **Paths**: fox/ (new public constructor); agent/ (new); internal/agenthost/ (new); internal/testsupport/scenariofixture/ (new external consumer/worker fixtures)

  **Dependencies**: T026
  **Covers**: REQ-001, REQ-002, REQ-003, REQ-008, REQ-017, NFR-001, NFR-003, NFR-004; **Plan**: P6.3
  **Mode**: New behavior

  **Verification**: Red → green separate-module build/run tests using local module replacement, cached pinned dependencies, test-owned compatible HTTP model and public/worker callbacks. Do not use an internal test-only provider API as the consumer contract.

  **Test Scenarios**:

  - **T027-S01**: An outside module using only public agent/fox/extension imports creates, runs twice, closes, opens/continues and closes a session without launching a UI. Intended test package(s): `./fox; generated external consumer module`.
  - **T027-S02**: The consumer selects supported model/tools, consumes ordered progress/full outcomes and observes cancellation through public contracts. Intended test package(s): `./fox; generated external consumer module`.
  - **T027-S03**: The consumer exercises actual public tool callbacks and an independently built worker tool with controlled failures; configured model changes reach provider and compaction behavior. Intended test package(s): `./fox; generated external consumer module`.
  - **T027-S04**: Invalid configuration and unavailable package/model selections return supported diagnostics without requiring real credentials, user state or uncontrolled network. Intended test package(s): `./fox; generated external consumer module`.

**Checkpoint**: A separate public consumer has exercised the complete confirmed core capability set before existing-Fox adapter changes.

## P7 — Connect existing Fox commands and management

- [x] **T028 — Add application ports and a complete frozen stage runner**

  **Outcome**: App-owned scenario/management DTOs and ports support a frozen-binding stage helper returning complete results, while ordinary Run retains its old projection and app’s runtime-only dependency ceiling.

  **Paths**: internal/app/; cmd/fox/; internal/architecturetest/; docs/package-dependencies.md

  **Dependencies**: T027
  **Covers**: REQ-003, REQ-006, REQ-008, REQ-009, REQ-017, REQ-018, NFR-001, NFR-002, NFR-003; **Plan**: P7.1
  **Mode**: New behavior

  **Verification**: Red → green app/cmd adapter tests before helper extraction, then frozen ordinary-run filtering/hooks; architecture rules and docs stay synchronized.

  **Test Scenarios**:

  - **T028-S01**: Scenario stages use the current run body and full canonical results while preserving BeforeRun/AfterRun, permission and runtime admission. Intended test package(s): `./internal/app ./cmd/fox`.
  - **T028-S02**: Ordinary Run still returns its frozen filtered presentation outcomes and hook behavior, including legacy mid-run failures. Intended test package(s): `./internal/app`.
  - **T028-S03**: App ports use app-owned DTOs and injected collaborators without imports of public default assembly, dispatcher/worker mechanisms or other forbidden concrete packages. Intended test package(s): `./internal/architecturetest ./internal/app`.

- [x] **T029 — Guard interactive scenario admission and frozen settings**

  **Outcome**: Interactive scenarios own one outer operation admission; bound stages avoid reacquiring it and retain the selected session/model/permission snapshot throughout invocation.

  **Paths**: internal/app/; cmd/fox/

  **Dependencies**: T028
  **Covers**: REQ-003, REQ-006, REQ-008, REQ-009, REQ-017, REQ-018, NFR-001, NFR-002, NFR-003; **Plan**: P7.1
  **Mode**: New behavior

  **Verification**: Red → green synchronized app/cmd integration; rerun frozen ordinary operations and future-run selection tests.

  **Test Scenarios**:

  - **T029-S01**: A multi-stage scenario holds one application admission and each bound stage enters the runtime without calling locked a.Run recursively. Intended test package(s): `./internal/app ./cmd/fox`.
  - **T029-S02**: Busy submission and session-mutating compact/rewind/restore operations cannot replace active scenario state or cancel owner. Intended test package(s): `./internal/app ./cmd/fox`.
  - **T029-S03**: Future-run default changes cannot alter the active invocation’s model/tools/permission/session binding; cancellation still reaches its current stage/preparation. Intended test package(s): `./internal/app ./cmd/fox`.

- [x] **T030 — Keep scenario action identity and structured arguments in TUI**

  **Outcome**: TUI completion/menu selections carry explicit scenario identity and structured arguments into the application port, independent of legacy textual command dispatch.

  **Paths**: internal/tui/; cmd/fox/

  **Dependencies**: T029
  **Covers**: REQ-006, REQ-008, REQ-009, REQ-014, REQ-015, REQ-017, REQ-018, NFR-002, NFR-003, NFR-004; **Plan**: P7.2
  **Mode**: New behavior

  **Verification**: Red → green completion/argument/submission tests with injected app ports; preserve existing standalone command behavior.

  **Test Scenarios**:

  - **T030-S01**: Menu/completion and the programmatic request select the same package entry; empty/whitespace/quoted argument values reach the shared slice contract unchanged. Intended test package(s): `./internal/tui ./cmd/fox`.
  - **T030-S02**: The convenience /scenario launcher appears only when free; explicit menu invocation stays available when a legacy core/name/alias occupies it. Intended test package(s): `./internal/tui`.
  - **T030-S03**: Missing/unavailable entry and invalid arguments yield attributed failures without resolving another entry or falling through to ordinary prompt submission. Intended test package(s): `./internal/tui ./cmd/fox`.

- [x] **T031 — Preserve one TUI scenario operation and terminal owner**

  **Outcome**: Running scenarios integrate with TUI busy/cancel/queue/result rendering using one outer operation and one terminal/after-hook owner.

  **Paths**: internal/tui/; cmd/fox/

  **Dependencies**: T030
  **Covers**: REQ-006, REQ-008, REQ-009, REQ-017, REQ-018, NFR-002, NFR-003, NFR-004; **Plan**: P7.2
  **Mode**: New behavior

  **Verification**: Red → green deterministic model/message tests, then all frozen standalone queue/cancel/terminal cases.

  **Test Scenarios**:

  - **T031-S01**: Busy slash/scenario commands cannot start another operation or overwrite active cancel/session state. Intended test package(s): `./internal/tui`.
  - **T031-S02**: Stage completion/progress does not finish the outer scenario or drain queued prompts; one final scenario outcome triggers one terminal presentation. Intended test package(s): `./internal/tui`.
  - **T031-S03**: Cancellation and inline/fork completion retain full evidence without duplicate model execution, after hooks or terminal processing; ordinary standalone behavior remains frozen. Intended test package(s): `./internal/tui ./cmd/fox`.

- [x] **T032 — Expose credential-independent scoped package management**

  **Outcome**: fox package install/list/update/remove parse against app-owned ports and dispatch before LLM resolution, exposing reviewed scope/source/activation/ownership semantics.

  **Paths**: internal/packagecmd/ (new); internal/app/; cmd/fox/packages.go (new); cmd/fox/main.go; internal/packageinstall/ (new)

  **Dependencies**: T031
  **Covers**: REQ-010, REQ-011, REQ-012, REQ-013, REQ-014, REQ-015, REQ-016, NFR-003, NFR-004; **Plan**: P7.3
  **Mode**: New behavior

  **Verification**: Red → green parser/composition tests with temporary roots/local Git and missing LLM credentials. Bind the real installer/probe/loader paths; do not expose an unchecked candidate-selection shortcut.

  **Test Scenarios**:

  - **T032-S01**: Explicit project/user local and fixed-Git install/update/remove route to the correct owned scope; missing/invalid/conflicting arguments and duplicate install fail clearly. Intended test package(s): `./internal/packagecmd ./cmd/fox`.
  - **T032-S02**: List distinguishes selected source/revision/version/scope, shadowed user state and pending/static rejection; a running catalog reports its own active generation rather than another process’s live state. Intended test package(s): `./internal/packagecmd ./cmd/fox`.
  - **T032-S03**: Managed failure retains the previous successful selection, first failure has no fallback, and removal/cleanup failures preserve original local source with distinct diagnostics. Intended test package(s): `./internal/packagecmd ./cmd/fox`.
  - **T032-S04**: Every management command works without LLM credentials; ordinary CLI parsing/management routing remains compatible. Intended test package(s): `./cmd/fox`.

## P8 — Prove independent delivery and finish documentation

- [x] **T033 — Prove shared entries with independently delivered fixtures**

  **Outcome**: External skills-only and mixed fixtures execute the same public entries through interactive and programmatic adapters with equivalent input/result semantics.

  **Paths**: internal/testsupport/scenariofixture/ (new); internal/tui/ (adapter acceptance); cmd/fox/ (composition acceptance); fox/ (public acceptance)

  **Dependencies**: T032
  **Covers**: REQ-001, REQ-004, REQ-005, REQ-006, REQ-007, REQ-008, REQ-009, REQ-014, REQ-015, REQ-017, NFR-001, NFR-002, NFR-003, NFR-004; **Plan**: P8.1
  **Mode**: Integrated acceptance

  **Verification**: Acceptance is expected GREEN over completed behavior. If a missing acceptance assertion exposes a defect, observe its expected RED before the deterministic implementation correction; never redefine frozen legacy authority.

  **Test Scenarios**:

  - **T033-S01**: A skills-only package needs no worker and a mixed package uses skill instructions, actual custom tools and sequential core stages through both adapters. Intended test package(s): `./internal/testsupport/scenariofixture ./cmd/fox ./fox`.
  - **T033-S02**: Cross-adapter identity, structured arguments and executed inline/fork outcomes match, including canonical child outer errors/progress and raw hook warnings. Intended test package(s): `./internal/testsupport/scenariofixture ./internal/tui ./fox`.
  - **T033-S03**: Unknown/invalid/unavailable entries, namespace conflicts, preparation/stage/tool cancellation and worker failure yield compatible attributed outcomes without fallback. Intended test package(s): `./internal/testsupport/scenariofixture ./cmd/fox ./fox`.
  - **T033-S04**: Ordinary and child tool-only use works without workflow tokens, with conservative permissions and owning execution cancellation. Intended test package(s): `./internal/testsupport/scenariofixture ./cmd/fox ./fox`.

- [x] **T034 — Prove next-start updates without rebuilding Fox**

  **Outcome**: One unchanged Fox build installs/updates/removes independently built fixture packages from both source kinds/scopes while preserving active generations and successful prior selections.

  **Paths**: internal/testsupport/scenariofixture/ (new); internal/packageinstall/ (new); internal/packageloader/ (new); cmd/fox/ (management acceptance)

  **Dependencies**: T033
  **Covers**: REQ-004, REQ-010, REQ-011, REQ-012, REQ-013, REQ-014, REQ-015, REQ-016, REQ-018, NFR-002, NFR-003, NFR-004; **Plan**: P8.1
  **Mode**: Integrated acceptance

  **Verification**: Acceptance is expected GREEN. Use local Git, isolated roots, controlled process failures and measured executable/build identity; no real remote, LLM or user-installed state.

  **Test Scenarios**:

  - **T034-S01**: Both local and fixed-Git fixtures install in project/user scopes; compatible package resource/worker updates leave Fox executable/build identity unchanged. Intended test package(s): `./internal/testsupport/scenariofixture ./cmd/fox`.
  - **T034-S02**: An old host/task retains its catalog/worker/resources while selected changes are pending; a new startup activates the selection and legacy standalone refresh remains independent. Intended test package(s): `./internal/testsupport/scenariofixture ./internal/packageloader`.
  - **T034-S03**: An active borrowed generation survives update/removal; after release, cleanup affects only unreferenced managed artifacts and source ownership remains intact. Intended test package(s): `./internal/testsupport/scenariofixture ./internal/packageinstall`.
  - **T034-S04**: Failed candidate acquisition/validation/probe/publication/configuration retains the last success; incompatible next-start selection is rejected visibly without old/user substitution. Intended test package(s): `./internal/testsupport/scenariofixture ./cmd/fox`.

- [x] **T035 — Document public use and package authoring**

  **Outcome**: Public godoc, technical examples and focused guides explain the delivered core/worker/skills/management contracts, ownership/version relationships and cancellation/close/recovery behavior; research navigation reflects delivered document locations.

  **Paths**: agent/; fox/; extension/; docs/ (new focused core/package guides); /Users/xiaoming/code/000 blogs/pi-agent-ecosystem-research/README.md

  **Dependencies**: T034
  **Covers**: REQ-001, REQ-004, REQ-005, REQ-006, REQ-008, REQ-010, REQ-011, REQ-012, REQ-013, REQ-014, REQ-017, NFR-001, NFR-004; **Plan**: P8.2
  **Mode**: Documentation

  **Verification**: Document-only: check every public exported identifier has required block documentation, all links/commands/schema/range/status descriptions match the implementation, and examples use public imports without a business-agent deliverable. Run any executable godoc/examples against controlled fixtures; do not claim unrun platform support.

  No new behavioral test scenarios: this task records or checks documentation/verification evidence; its deterministic checks are stated above.

- [x] **T036 — Complete compatibility checks and independent implementation review**

  **Outcome**: The implementation workflow has recorded passing required checks, preserved legacy authority and resolved independent code-review findings without unrelated changes or leaked public contracts.

  **Paths**: .codexspec/specs/2026-1129-1628vy-core-library-ecosystem/compatibility.md; internal/architecturetest/; docs/package-dependencies.md; all changed Go packages (verification only)

  **Dependencies**: T035
  **Covers**: REQ-018, NFR-001, NFR-002, NFR-003, NFR-004; **Plan**: P8.3
  **Mode**: Verification record

  **Verification**: Verification record only, expected GREEN: rerun mapped frozen authority, go test ./internal/architecturetest ./internal/testsupport/entryfixture, go test ./..., targeted go test -race for actual changed concurrency packages, go vet ./..., and gofmt verification. Check unchanged old fixture hashes/empty historical ledger, public visibility, block comments, final diff and scenario-to-actual-test mapping. Record unavailable platform checks honestly. Invoke the owning implementation workflow’s independent review and resolve only verified defects. Preserve the worktree; no automatic merge/delete is part of this task.

  No new behavioral test scenarios: this task records or checks documentation/verification evidence; its deterministic checks are stated above.

**Checkpoint**: Completion requires all pending tasks, concrete scenario/test mappings, full compatibility checks and the independent implementation review.

## Dependency Summary

`T001 → T002 → T003 → T004 → T005 → T006 → T007 → T008`

After T008, only two branches may proceed concurrently: installation `T009 → T010 → T011` and worker transport `T012 → T013 → T014`. T015 depends on both T011 and T014. From T015 through T036, each task depends on the immediately preceding task. This is an acyclic graph; listed ordering also protects shared legacy-source ownership.

T010/T011 use an injected candidate-probe contract and deterministic fake probe; T015 binds the real restricted transport probe before the public management path exists. T014 and T021/T022 use deterministic bound collaborators; T024/T027 supply the real reusable core composition. These test collaborators are not production placeholder implementations.

## Plan Deliverable Coverage

| Plan unit | Task(s) |
| --- | --- |
| P0.1 | T001 |
| P0.2 | T002, T003 |
| P0.3 | T004 |
| P1.1 | T005 |
| P1.2 | T006, T007 |
| P1.3 | T008 |
| P2.1 | T009 |
| P2.2 | T010, T011, T015 |
| P2.3 | T011 |
| P3.1 | T012 |
| P3.2 | T013 |
| P3.3 | T014 |
| P4.1 | T015 |
| P4.2 | T016, T017 |
| P4.3 | T016, T017 |
| P5.1 | T018, T019, T020 |
| P5.2 | T021 |
| P5.3 | T022 |
| P6.1 | T023, T024 |
| P6.2 | T025, T026 |
| P6.3 | T027 |
| P7.1 | T028, T029 |
| P7.2 | T030, T031 |
| P7.3 | T032 |
| P8.1 | T033, T034 |
| P8.2 | T035 |
| P8.3 | T036 |

## Requirement Coverage

| Requirement | Task(s) |
| --- | --- |
| REQ-001 | T005, T008, T023, T024, T025, T027, T033, T035 |
| REQ-002 | T005, T013, T014, T023, T024, T025, T026, T027 |
| REQ-003 | T002, T003, T005, T014, T016, T017, T021, T022, T023, T024, T025, T027, T028, T029 |
| REQ-004 | T006, T010, T012, T013, T015, T033, T034, T035 |
| REQ-005 | T002, T006, T015, T018, T019, T020, T021, T033, T035 |
| REQ-006 | T005, T006, T007, T012, T018, T021, T022, T028, T029, T030, T031, T033, T035 |
| REQ-007 | T006, T007, T012, T013, T014, T016, T017, T022, T023, T024, T033 |
| REQ-008 | T005, T018, T021, T022, T025, T027, T028, T029, T030, T031, T033, T035 |
| REQ-009 | T018, T019, T020, T021, T025, T028, T029, T030, T031, T033 |
| REQ-010 | T010, T011, T032, T034, T035 |
| REQ-011 | T009, T015, T032, T034, T035 |
| REQ-012 | T009, T010, T011, T015, T017, T032, T034, T035 |
| REQ-013 | T009, T010, T011, T015, T017, T032, T034, T035 |
| REQ-014 | T006, T007, T010, T011, T012, T013, T015, T017, T030, T032, T033, T034, T035 |
| REQ-015 | T006, T015, T030, T032, T033, T034 |
| REQ-016 | T009, T010, T011, T032, T034 |
| REQ-017 | T005, T012, T013, T014, T019, T020, T021, T022, T025, T026, T027, T028, T029, T030, T031, T033, T035 |
| REQ-018 | T001, T002, T003, T004, T008, T015, T016, T017, T018, T019, T020, T021, T023, T024, T028, T029, T030, T031, T034, T036 |
| NFR-001 | T004, T005, T008, T012, T016, T017, T021, T022, T023, T024, T025, T026, T027, T028, T029, T033, T035, T036 |
| NFR-002 | T001, T002, T003, T004, T016, T017, T018, T019, T020, T023, T024, T028, T029, T030, T031, T033, T034, T036 |
| NFR-003 | T001, T002, T003, T004, T006, T007, T008, T009, T010, T011, T012, T013, T014, T015, T016, T017, T018, T019, T020, T021, T022, T023, T024, T025, T026, T027, T028, T029, T030, T031, T032, T033, T034, T036 |
| NFR-004 | T005, T006, T007, T009, T010, T011, T013, T014, T015, T017, T021, T022, T025, T026, T027, T030, T031, T032, T033, T034, T035, T036 |

## Scenario-to-Task and Test-Package Mapping

Each range below contains the individually enumerated scenarios under that task. Package names identify intended tests, including a generated external module where applicable; implementation records the actual test/subtest for each ID. Documentation and verification-record tasks use deterministic checks rather than fabricated behavior scenarios.

| Task | Scenario IDs | Intended test package(s) |
| --- | --- | --- |
| T001 | Not applicable: documentation | Deterministic checks in task |
| T002 | T002-S01–T002-S07 | `./internal/app`; `./internal/app ./cmd/fox`; `./internal/slash`; `./cmd/fox`; `./internal/slash ./internal/tui ./cmd/fox` |
| T003 | T003-S01–T003-S05 | `./internal/runtime; mapped CLI/TUI/remote/benchmark/Autodev packages`; `./internal/runtime ./internal/session ./internal/testsupport/entryfixture`; `./internal/runtime ./internal/childruntime`; `./internal/mcpintegration ./internal/childruntime`; `./internal/mcpintegration` |
| T004 | Not applicable: verification record | Deterministic checks in task |
| T005 | T005-S01–T005-S03 | `./agent ./internal/architecturetest`; `./agent`; `./internal/architecturetest` |
| T006 | T006-S01–T006-S04 | `./internal/packageconfig` |
| T007 | T007-S01–T007-S03 | `./internal/packageconfig` |
| T008 | T008-S01–T008-S02 | `./internal/architecturetest` |
| T009 | T009-S01–T009-S05 | `./internal/packageconfig` |
| T010 | T010-S01–T010-S05 | `./internal/packageinstall` |
| T011 | T011-S01–T011-S05 | `./internal/packageinstall` |
| T012 | T012-S01–T012-S03 | `./extension ./internal/testsupport/scenariofixture`; `./extension` |
| T013 | T013-S01–T013-S05 | `./internal/extensionproc` |
| T014 | T014-S01–T014-S04 | `./internal/extensionproc ./extension` |
| T015 | T015-S01–T015-S05 | `./internal/packageloader`; `./internal/packageinstall ./internal/packageloader` |
| T016 | T016-S01–T016-S04 | `./internal/packageloader ./internal/childruntime`; `./internal/packageloader ./internal/mcpintegration ./internal/childruntime`; `./internal/mcpintegration ./internal/childruntime`; `./internal/childruntime ./internal/architecturetest` |
| T017 | T017-S01–T017-S04 | `./internal/packageloader ./internal/childruntime ./cmd/fox`; `./internal/packageloader ./internal/childruntime`; `./internal/packageloader ./cmd/fox`; `./internal/packageloader ./internal/packageinstall` |
| T018 | T018-S01–T018-S03 | `./internal/slash` |
| T019 | T019-S01–T019-S03 | `./internal/slash` |
| T020 | T020-S01–T020-S04 | `./internal/childruntime ./internal/slash`; `./internal/childruntime` |
| T021 | T021-S01–T021-S05 | `./internal/scenarioexec` |
| T022 | T022-S01–T022-S04 | `./internal/scenarioexec`; `./internal/scenarioexec ./internal/extensionproc` |
| T023 | T023-S01–T023-S04 | `./internal/runtime`; `./internal/runtime ./internal/session ./cmd/fox` |
| T024 | T024-S01–T024-S04 | `./internal/agenthost`; `./internal/agenthost ./internal/architecturetest` |
| T025 | T025-S01–T025-S04 | `./internal/agenthost` |
| T026 | T026-S01–T026-S04 | `./internal/agenthost` |
| T027 | T027-S01–T027-S04 | `./fox; generated external consumer module` |
| T028 | T028-S01–T028-S03 | `./internal/app ./cmd/fox`; `./internal/app`; `./internal/architecturetest ./internal/app` |
| T029 | T029-S01–T029-S03 | `./internal/app ./cmd/fox` |
| T030 | T030-S01–T030-S03 | `./internal/tui ./cmd/fox`; `./internal/tui` |
| T031 | T031-S01–T031-S03 | `./internal/tui`; `./internal/tui ./cmd/fox` |
| T032 | T032-S01–T032-S04 | `./internal/packagecmd ./cmd/fox`; `./cmd/fox` |
| T033 | T033-S01–T033-S04 | `./internal/testsupport/scenariofixture ./cmd/fox ./fox`; `./internal/testsupport/scenariofixture ./internal/tui ./fox` |
| T034 | T034-S01–T034-S04 | `./internal/testsupport/scenariofixture ./cmd/fox`; `./internal/testsupport/scenariofixture ./internal/packageloader`; `./internal/testsupport/scenariofixture ./internal/packageinstall` |
| T035 | Not applicable: documentation | Deterministic checks in task |
| T036 | Not applicable: verification record | Deterministic checks in task |

## Unmapped Work and Open Items

None. All 27 plan units and all 22 specification requirements have task coverage. All tasks implement an approved plan deliverable or its required verification; no task introduces a new product decision. Task review, cross-artifact analysis and any automatic next-stage invocation remain the owning workflow’s responsibility and have not been performed by this authoring step.
