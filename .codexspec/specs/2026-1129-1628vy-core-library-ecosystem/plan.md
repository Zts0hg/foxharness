# Implementation Plan: Reusable Fox Core and Scenario Packages

**Related Spec**: [spec.md](spec.md)  
**Related Design**: [design.md](design.md)  
**Confirmed Requirements**: [requirements.md](requirements.md)  
**Created**: 2026-12-10  
**Status**: Proposed implementation sequence, subject to automatic plan review  
**Design gate**: [review-design.md](review-design.md), round 2, PASS, 100/100

## Context

Implement the reviewed design in the existing feature worktree and Go module. Public core use, installed scenario execution and management are one feature; neither core-only export nor package-only loading completes it. The design defines the components and contracts. This plan orders their implementation and verification without changing those decisions.

The selected branch is `2026-1129-1628vy-core-library-ecosystem`, based on `dd842f27a7592485212539e4fe8ba4692d4b4402`. All feature writes/checks use `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1129-1628vy-core-library-ecosystem`. Research summaries remain in the explicitly requested `/Users/xiaoming/code/000 blogs/pi-agent-ecosystem-research` directory. The source checkout is not the implementation destination.

An initial `go test ./...` against the selected worktree passed on 2026-12-10 before production edits. This is a baseline result, not a substitute for the affected-behavior characterization gate below. The user-authorized CodexSpec installation update and existing unrelated files must not be discarded, silently staged with feature code or treated as implementation changes.

## Goals / Non-Goals

**Goals**:

- Deliver the reviewed public Go contracts/default host and independent installable skill/programmatic packages.
- Exercise the same package entries through interactive and programmatic adapters, with executed results and progress.
- Complete local/fixed-Git management, scope precedence, next-start selection, visible rejection and retained successful installations.
- Preserve existing entry/profile/permission/session/data/standalone-resource behavior through frozen authority and regression verification.

**Non-goals**:

- Building any named business agent or extracting existing features into other repositories.
- Splitting the core into multiple Go modules, adding another agent loop, generic TUI framework, marketplace, scheduler, daemon or extra language SDK.
- Hot reload, automatic package updates, arbitrary storage/provider replacement or universal extension fault isolation.

## Tech Stack

- Go module/toolchain compatibility: existing `go 1.25.0`; ordinary Go packages and interfaces.
- Core: existing runtime/engine/session/provider/tool/permission/context implementations.
- Transport: standard-library JSON-RPC framing over process pipes and existing `internal/processtree` ownership.
- Validation: existing pinned `github.com/google/jsonschema-go v0.4.3`, promoted to direct use without a version upgrade.
- Storage: scope-local JSON selection records, managed directory generations, rooted file operations and existing pinned `x/sys` for platform lock implementations.
- Presentation: existing application contracts and Bubble Tea TUI; CLI management is dispatched before LLM resolution.

## Existing Constraints and Evidence

The constitution requires test-first new behavior, characterization before legacy changes, block documentation comments and complete public documentation. `vendor/` remains untouched. `gofmt` and `go test ./...` are required. Changes to architecture rules and `docs/package-dependencies.md` stay synchronized; the historical violation ledger remains empty.

Relevant existing authority is reusable, but current tests must be identified rather than copying obsolete command lines from historical artifacts:

| Area | Verified existing evidence |
| --- | --- |
| Frozen history/data | `.codexspec/specs/2026-0808-17255q-agent-architecture-decoupling/characterization-trace.md`; `testdata/characterization/v1/manifest.json`; `internal/testsupport/entryfixture/manifest_test.go` |
| Dependency gates | `internal/architecturetest/imports_test.go`, `application_contracts_test.go`, `tui_interaction_boundary_test.go`, `tui_state_boundary_test.go`, `child_adapters_test.go`; `docs/package-dependencies.md` |
| App lifecycle/result behavior | `internal/app/runtime_application_test.go`; `interactive_runtime_application_test.go` |
| Skill/TUI command behavior | `internal/slash/{registry,discovery,executor,hooks,arguments}_test.go`; `internal/tui/slash_registry_test.go`; `model_test.go`; `tui_profile_contract_test.go`; `tui_presentation_contract_test.go` |
| Composition and CLI routing | `cmd/fox/{main,cli_runtime,tui_runtime,mcp,formal_plan_restriction}_test.go`; existing remote/benchmark/Autodev suites |
| Deterministic helpers | `internal/testsupport/hermetic/`, including local Git/process/transport/model helpers; `runtimecontract/`; `entryfixture/`; `mcpfixture/` |

The historical trace includes paths deleted by the completed refactor. It remains behavioral evidence; obsolete test commands are not executable gate definitions. Preserve its frozen fixtures/hashes, and supplement them for current affected behavior and later capabilities such as MCP.

**Covers**: REQ-018, NFR-001, NFR-002, NFR-003; **Design**: Behavioral authority and compatibility; Deterministic verification boundary.

## Plan-Level Decisions

### Decision 1: Freeze affected behavior before production dependency changes

**Context**: Existing tests pass, but new admission, child observation and service composition touch behavior that cannot be inferred from a green build alone.

**Decision**: Finish P0's coverage inventory, characterization additions and immutable fixture/hash evidence before any production ownership/dependency change. Introduce new contracts/behavior with red tests after that gate. Record each affected legacy case and the current passing command that exercises it.

**Alternatives**: A final regression-only comparison cannot establish omitted behavior; regenerating authority after production edits would capture the changed implementation.

**Trade-off**: The initial test work precedes visible feature behavior. Existing adequate tests are reused rather than duplicated merely to increase count. Proven pre-existing defects are separate TDD changes and never silently reclassified as migration.

**Covers**: REQ-018, NFR-002, NFR-003; **Design**: Behavioral authority and compatibility.

### Decision 2: Build independent foundations before concrete composition

**Context**: The loader depends on manifest/storage and worker transport; the dispatcher depends on a bound stage-runner contract, not the concrete public host.

**Decision**: Establish contracts first, then develop installation (P2) and transport/helper (P3) independently. Build the loader/services (P4), dispatcher (P5), default embedded assembly (P6), then existing-Fox adapters (P7). A dispatcher test supplies a deterministic bound runner before the concrete host exists; no second production loop or production placeholder is introduced.

**Alternatives**: Starting in TUI/default assembly would mix parsing, persistence, transport and runtime changes in one debugging surface. Implementing the core constructor before its collaborators would encourage stubs or duplicate dispatch.

**Trade-off**: Only P2/P3 are independently parallelizable after P1. Shared legacy source and final composition changes remain ordered to avoid competing ownership edits.

**Covers**: REQ-001, REQ-004, REQ-007, REQ-008, NFR-001, NFR-003; **Design**: Public contracts and construction; Scope records and managed installation; Worker transport and author helper; Shared scenario dispatcher.

### Decision 3: Record new acceptance separately from legacy authority

**Context**: New package argument/result semantics intentionally differ from some old presentation/parser behavior, while the old behavior must remain compatible.

**Decision**: Keep old fixtures and baseline assertions intact. Add package-specific tests for structured arguments, full outcomes and hook warnings. Extend additive profile/source enumeration expectations explicitly while retaining byte/semantic checks for all seven old profile snapshots and old stored payloads. Never weaken a legacy test to make a new path pass.

**Trade-off**: Tests deliberately cover both legacy projection and new complete-result contracts. They must identify which authority applies, particularly for empty tool lists, raw arguments, ignored hook errors and mid-run result filtering.

**Covers**: REQ-005, REQ-006, REQ-009, REQ-018, NFR-002, NFR-003; **Design**: Skill-backed entry; Behavioral authority and compatibility.

### Decision 4: Use independently built technical fixtures for delivery proof

**Context**: Independent package delivery and public embedding cannot be proved only by internal package tests.

**Decision**: Test an external consumer module with a temporary local module replacement, and independently build a fixture worker using only public `extension`/`agent` packages. Point model configuration at a controlled HTTP server. Use isolated roots and local Git repositories. Compare Fox executable/build identity across package updates.

**Trade-off**: These focused integration tests incur process/build setup, but directly prove module visibility, protocol integration and no-host-rebuild delivery. They require cached/pinned Go dependencies, not live package sources, LLM credentials or production services during acceptance execution.

**Covers**: REQ-001, REQ-004, REQ-008, REQ-009, REQ-010, NFR-001, NFR-003; **Design**: Deterministic verification boundary.

All decisions above are implementation-level sequencing/verification choices. Architecture, data models and public behavior remain those of `design.md`.

## Implementation Phases

### P0 — Establish the compatibility authority

**Depends on**: Reviewed requirements/spec/design. **Covers**: REQ-003, REQ-005, REQ-018, NFR-001, NFR-002, NFR-003; **Design**: Behavioral authority and compatibility; Fox application and presentation adapters.

- **P0.1 — Inventory authority**: Add feature `compatibility.md` mapping affected capabilities to existing tests, frozen fixtures, source baseline and checks. Reuse current implementation-neutral helpers and old immutable fixtures. Identify missing observable cases before edits. Include all seven old entry profiles and relevant later behavior, not only TUI/public embedding. **Covers**: REQ-018, NFR-002, NFR-003; **Design**: Behavioral authority and compatibility.
- **P0.2 — Fill gaps before changes**: Add hermetic characterization for the exact touched app/TUI/skill/child/MCP/composition surfaces. Where payload fixtures are necessary, place new supplemental authority under `testdata/characterization/core-library-ecosystem/v1/` with provenance/hashes; do not regenerate `testdata/characterization/v1/`. Freeze ordinary-run filtering, raw parsing, empty-tool behavior, hook ordering/non-blocking failures, fork output, future-run selections, cancellation/session mutation and service borrowing. **Covers**: REQ-003, REQ-005, REQ-018, NFR-002, NFR-003; **Design**: Behavioral authority and compatibility; Skill-backed entry.
- **P0.3 — Close the gate**: Run mapped affected suites, fixture checks, architecture checks and `go test ./...`; record actual commands/results and authority completeness. No production migration proceeds on an unresolved gap or failure. **Covers**: REQ-018, NFR-002, NFR-003; **Design**: Behavioral authority and compatibility.

### P1 — Establish public contracts and package validation

**Depends on**: P0. **Covers**: REQ-001, REQ-003, REQ-005, REQ-006, REQ-007, REQ-014, REQ-015, REQ-017, NFR-001, NFR-003, NFR-004; **Design**: Public contracts and construction; Package manifest and validation; Manifest v1.

- **P1.1 — Contract values and documentation**: Add `agent/` interfaces/DTOs for the reviewed host/session/run/scenario/tool/observer contracts, including nil/empty selection, status/error/warning semantics and callback/busy/close behavior. Validate the public leaf has only standard-library imports. **Covers**: REQ-001, REQ-002, REQ-003, REQ-006, REQ-008, REQ-017, NFR-001, NFR-004; **Design**: Public contracts and construction; Public core and scenario operations.
- **P1.2 — Manifest validation**: Add `internal/packageconfig/` manifest/version/schema validation and manifest fixtures. Promote the pinned schema dependency in `go.mod` without upgrading versions. Exercise skills-only, worker-only, mixed and tool-only declarations, entries versus auxiliary resources, range boundaries, duplicates, invalid paths and unsupported contracts before source/executable effects. **Covers**: REQ-004, REQ-005, REQ-006, REQ-007, REQ-014, REQ-015, NFR-003, NFR-004; **Design**: Package manifest and validation; Manifest v1; Decision 6.
- **P1.3 — Executable dependency rules**: Extend exact allowed rules for the reviewed new public/private packages and composition roots in `internal/architecturetest/`, updating `docs/package-dependencies.md` in the same change. Retain runtime/engine/app ceilings, no public internal aliases, no broadened historical allowlist. Later phases update the exact rule/document together if concrete source reveals a necessary edge already permitted by the reviewed design. **Covers**: REQ-001, REQ-018, NFR-001, NFR-003; **Design**: Dependency and ownership overview.

### P2 — Implement scope records and transactional installation

**Depends on**: P1. May proceed independently of P3. **Covers**: REQ-010, REQ-011, REQ-012, REQ-013, REQ-016, NFR-003, NFR-004; **Design**: Scope records and managed installation; Persistent selection and active state; Candidate update and host activation.

- **P2.1 — Scoped records/locking**: Implement scope resolution, atomic selection records, exclusive mutation and generation-use locking in `internal/packageconfig/`. Preserve unrelated metadata and normalize ownership safely. Verify project/user isolation, whole-record precedence, no fallback for invalid project selection and startup-versus-cleanup synchronization. **Covers**: REQ-011, REQ-012, REQ-013, REQ-016, NFR-003; **Design**: Persistent selection and active state.
- **P2.2 — Sources and generations**: Add `internal/packageinstall/` local snapshots, fixed-commit Git acquisition, manifest/resource validation, publication and record selection. Plug in the worker candidate probe via its reviewed interface when P3 is available; selection may not bypass that validation for programmatic packages. **Covers**: REQ-004, REQ-010, REQ-012, REQ-013, REQ-014, REQ-016, NFR-003, NFR-004; **Design**: Scope records and managed installation; Installation commands and state reporting.
- **P2.3 — Failure and removal ownership**: Verify failed first install, failed source/validation/publication/configuration update, identity mismatch, explicit Git revision changes, leased-generation cleanup and original-local-source preservation. Removal selection and cleanup outcomes remain distinct. **Covers**: REQ-010, REQ-012, REQ-013, REQ-016, NFR-003, NFR-004; **Design**: Candidate update and host activation.

### P3 — Implement the bidirectional worker boundary

**Depends on**: P1. May proceed independently of P2. **Covers**: REQ-002, REQ-004, REQ-006, REQ-007, REQ-014, REQ-017, NFR-001, NFR-003, NFR-004; **Design**: Worker transport and author helper; Worker wire contract.

- **P3.1 — Protocol/helper**: Add public `extension/` wire values/author helper, context cancellation and registration confirmation. Add a technical fixture worker under `internal/testsupport/scenariofixture/` and/or isolated testdata as appropriate. It imports no private host assembly. **Covers**: REQ-004, REQ-006, REQ-007, REQ-014, REQ-017, NFR-001, NFR-003; **Design**: Worker transport and author helper.
- **P3.2 — Host transport**: Add `internal/extensionproc/` framing, correlated pending calls, independent reader dispatch, serialized writes, initialization/probe, tool execution, scenario invocation and bounded process-tree lifecycle. Enforce the reviewed sizes/timeouts and late/unknown response handling. **Covers**: REQ-002, REQ-004, REQ-007, REQ-014, REQ-017, NFR-003, NFR-004; **Design**: Worker wire contract.
- **P3.3 — Reentrancy/cancellation proof**: Drive workflow → host stage → same worker tool request while the workflow awaits the response. Cover ordinary/child tool-only calls without scenario tokens, all owning cancellation paths, malformed handshake/frame, process exit and cleanup failure. No active-stage/tool callback may wait on a recursively started parent run. **Covers**: REQ-002, REQ-003, REQ-007, REQ-017, NFR-003, NFR-004; **Design**: Worker workflow and custom tool; Worker wire contract.

### P4 — Bind startup packages and session capabilities

**Depends on**: P2 and P3. **Covers**: REQ-003, REQ-004, REQ-005, REQ-007, REQ-011, REQ-012, REQ-013, REQ-014, REQ-015, REQ-018, NFR-001, NFR-003, NFR-004; **Design**: Startup package loader and active catalog; Worker workflow and custom tool.

- **P4.1 — Fixed catalog**: Add `internal/packageloader/` startup resolution, leases, explicit skill/public-entry catalog, compatibility/registration/conflict checks, worker startup and per-package rejection. Include both enabled and rejected selection metadata without allowing legacy refresh to rescan managed content. **Covers**: REQ-004, REQ-005, REQ-011, REQ-012, REQ-013, REQ-014, REQ-015, REQ-018; **Design**: Startup package loader and active catalog.
- **P4.2 — Tool and service binding**: Implement the reviewed composite services/borrowed views and custom-tool mounting as focused capability adapters used by composition. Preserve actual MCP owner/borrowed handles through the narrow provider port in `internal/mcpintegration/`; mount package/host tools in parent and `internal/childruntime/` composition before permissions and tool snapshots. Advertised/allowed/executable lists use the same frozen selection. **Covers**: REQ-003, REQ-007, REQ-018, NFR-001, NFR-002, NFR-003; **Design**: Worker workflow and custom tool; Default core assembly.
- **P4.3 — Ownership acceptance**: Prove child Borrow does not close/reconnect parents, conservative read-only/parallel classifications cannot be widened by a manifest, worker failures do not disable ordinary Fox, and update/remove cannot delete an active generation. **Covers**: REQ-003, REQ-007, REQ-012, REQ-013, REQ-014, REQ-018, NFR-003, NFR-004; **Design**: Worker workflow and custom tool; Candidate update and host activation.

### P5 — Implement shared scenario execution and complete evidence

**Depends on**: P4. **Covers**: REQ-003, REQ-005, REQ-006, REQ-007, REQ-008, REQ-009, REQ-017, REQ-018, NFR-001, NFR-002, NFR-003, NFR-004; **Design**: Shared scenario dispatcher; Skill-backed entry; Public core and scenario operations.

- **P5.1 — Additive skill seams**: Add slice-based planning/prepared-plan execution in `internal/slash/`, invocation-local raw hook diagnostics and correlated typed child outcome/progress capture in `internal/childruntime/` before legacy adaptation. Keep existing raw parser, string signatures, logging, hook non-blocking policy and legacy output unchanged. **Covers**: REQ-005, REQ-006, REQ-008, REQ-009, REQ-017, REQ-018, NFR-002, NFR-003; **Design**: Skill-backed entry; Public core and scenario operations.
- **P5.2 — Dispatcher**: Add `internal/scenarioexec/` explicit lookup/validation, entry instructions/defaults, frozen restrictions, pre-effect assessment, preparation, inline/fork outcomes and once-only hooks. Use deterministic bound stage/policy collaborators in tests. Store complete stage results plus invocation warnings/failures, including child outer cleanup/recovery errors. **Covers**: REQ-003, REQ-005, REQ-006, REQ-008, REQ-009, REQ-017, NFR-001, NFR-003, NFR-004; **Design**: Shared scenario dispatcher; Skill-backed entry.
- **P5.3 — Worker workflows**: Bind lifetime-limited scenario tokens to the caller session and runner, enforce inherited options and serial stage admission, preserve strict reviewed outcome aggregation and correlated progress, and reject unknown/expired/reentrant requests. **Covers**: REQ-003, REQ-006, REQ-007, REQ-008, REQ-017, NFR-001, NFR-003; **Design**: Worker workflow and custom tool; Worker wire contract.

### P6 — Deliver the public embedded host

**Depends on**: P5. **Covers**: REQ-001, REQ-002, REQ-003, REQ-007, REQ-008, REQ-009, REQ-017, REQ-018, NFR-001, NFR-002, NFR-003, NFR-004; **Design**: Public contracts and construction; Default core assembly; Public core and scenario operations.

- **P6.1 — Core-owned Embedded profile**: Add the reviewed profile and additive session source in `internal/runtime/{profile,profile_catalog}.go` and `internal/session/` as appropriate. Preserve all seven old snapshots/selection/data semantics. Wire supported existing providers, compaction, journals, tools, permissions and session services in `internal/agenthost/`; use per-run model-matched dependencies and per-run journals. **Covers**: REQ-001, REQ-002, REQ-003, REQ-007, REQ-018, NFR-001, NFR-002, NFR-003; **Design**: Default core assembly.
- **P6.2 — Public lifecycle/results**: Implement the public session/host interfaces, including complete canonical results, ordered progress, busy/no-reentry, nonblocking cancel, close-admission/cancel-before-busy, recovery retry and final resource release. Ordinary completion leaves the session reusable. Bind scenario calls to the same session/dispatcher. **Covers**: REQ-001, REQ-002, REQ-003, REQ-008, REQ-009, REQ-017, NFR-001, NFR-003, NFR-004; **Design**: Public core and scenario operations.
- **P6.3 — Constructor and external consumer**: Add `fox/` default construction and documentation. Exercise create/run/run-again/open/cancel/close through a separate generated consumer module with only public imports, fake compatible HTTP model and public/worker tools. Prove model changes alter both actual provider request and context/compaction selection, not just metadata. **Covers**: REQ-001, REQ-002, REQ-003, REQ-008, REQ-017, NFR-001, NFR-003; **Design**: Public contracts and construction; Deterministic verification boundary.

### P7 — Connect existing Fox commands and management

**Depends on**: P6. **Covers**: REQ-004, REQ-006, REQ-008, REQ-009, REQ-010, REQ-011, REQ-012, REQ-013, REQ-014, REQ-015, REQ-017, REQ-018, NFR-001, NFR-002, NFR-003, NFR-004; **Design**: Fox application and presentation adapters; Installation commands and state reporting.

- **P7.1 — Application admission/complete stages**: Add app-owned scenario/management ports and DTOs in `internal/app/`. Refactor the ordinary `Run` body into a frozen-binding helper with unchanged legacy projection; the scenario bound runner uses complete results without reacquiring the outer lock. Prevent session-mutating compact/rewind/restore operations during a scenario. Future-run default changes do not mutate the active invocation snapshot. Inject adapters in `cmd/fox/`. **Covers**: REQ-003, REQ-006, REQ-008, REQ-009, REQ-017, REQ-018, NFR-001, NFR-002, NFR-003; **Design**: Fox application and presentation adapters.
- **P7.2 — Interactive entry actions**: Extend existing command completion/menu in `internal/tui/` with explicit scenario action identity preserved through arguments and submission. Provide the convenience launcher only when free; the explicit action remains available when a legacy name/alias occupies it. Handle unavailable/invalid entries without ordinary-prompt fallback. Reject busy operations, preserve one outer cancel/terminal owner, and avoid duplicate stage-finished/after-hook processing. **Covers**: REQ-006, REQ-008, REQ-009, REQ-014, REQ-015, REQ-017, REQ-018, NFR-002, NFR-003, NFR-004; **Design**: Fox application and presentation adapters.
- **P7.3 — Management entry**: Add `internal/packagecmd/` parsing against app-owned management contracts and `cmd/fox/packages.go` composition, dispatching before LLM resolution in `cmd/fox/main.go`. Implement the reviewed explicit-scope local/Git install/list/update/remove commands and precise selected/pending/active/rejected/shadowed reporting. Management does not require LLM credentials. **Covers**: REQ-010, REQ-011, REQ-012, REQ-013, REQ-014, REQ-015, REQ-016, NFR-003, NFR-004; **Design**: Installation commands and state reporting; Fox application and presentation adapters.

### P8 — Prove independent delivery and finish the public documentation

**Depends on**: P7. **Covers**: REQ-001 through REQ-018, NFR-001 through NFR-004; **Design**: Deterministic verification boundary; Behavioral authority and compatibility; all delivered components.

- **P8.1 — Integrated acceptance**: Install external skills-only and mixed fixtures from local directories/local Git; invoke the same entries through both adapters, exercise actual model/tool stages and compare identity/arguments/outcomes. Update fixture resources/worker without changing the Fox executable and verify startup/pending/leased-old-generation behavior. Include all spec failure scenarios and the corrected fork/args/borrow/hook/ordinary-tool seams. **Covers**: REQ-001 through REQ-018, NFR-002, NFR-003, NFR-004; **Design**: Deterministic verification boundary.
- **P8.2 — Public documentation/examples**: Document core embedding, worker authoring, skills-only/mixed manifests, supported schemas/ranges, command/menu invocation, source/scope/update ownership, cancellation/close/recovery and version relationships. Add only technical examples; no business agent. Use focused repository `docs/` documents and package godoc/examples; refresh research navigation/status links in the requested research directory. **Covers**: REQ-001, REQ-004, REQ-005, REQ-006, REQ-008, REQ-010, REQ-011, REQ-012, REQ-013, REQ-014, REQ-017, NFR-001, NFR-004; **Design**: Public contracts and construction; Manifest v1; Worker wire contract; Installation commands and state reporting.
- **P8.3 — Final compatibility and review**: Re-run frozen/mapped authority and full required checks, inspect the implementation diff for unrelated changes or leaked contracts, and complete the implementation workflow's independent code review. Record real results and limitations. Preserve the worktree and do not automatically merge/delete it. **Covers**: REQ-018, NFR-001, NFR-002, NFR-003, NFR-004; **Design**: Behavioral authority and compatibility; Dependency and ownership overview.

## Verification Strategy

Every new behavior follows red → green → refactor. Task expansion must identify separate happy-path/boundary/error scenarios and map them to real tests, rather than treating a build success as behavior proof. Exact new test filenames are chosen in task expansion within the package paths above.

| Check | Purpose and timing |
| --- | --- |
| Existing fixture hashes and mapped current characterization | P0 establishes authority; rerun after touched production changes and at P8. Do not regenerate authority to resolve a failure. |
| Focused new package tests | Run on each red/green unit for manifests, records, sources, transport, dispatcher and assembly. |
| External consumer and independent worker fixtures | Verify public import visibility, same core use, actual results and no host rebuild in P6/P8. |
| Cross-adapter acceptance | Compare supported identity/argument/execution semantics for skill and worker entries; allow only presentation differences. |
| `go test ./internal/architecturetest ./internal/testsupport/entryfixture` | Confirm exact import/rule alignment and frozen fixture integrity after boundary changes. |
| `go test ./...` | Required full regression gate at P0 and final integration; initial pre-edit baseline already passed. |
| Targeted `go test -race` | Cover changed transport, lease/record, loader/service, dispatcher, host/session, app/child and TUI/composition concurrency. Enumerate actual existing package targets after implementation; do not run obsolete historical commands. |
| `go vet ./...` and `gofmt` verification | Final static/format verification for the delivered Go changes. |

Tests explicitly isolate user/project configuration and environment. Fixtures use local Git and controlled model/process failure; no real LLM, external credentials, production services or user-installed package state is part of acceptance. Supported platform-specific lock/process behavior receives platform-appropriate tests; unsupported execution on the current runner is reported rather than claimed.

## Risks / Trade-offs

| Delivery risk | Treatment | Covers; Design |
| --- | --- | --- |
| Legacy behavior accidentally changes during helper extraction | Close P0 first; retain old parser/projection/hook expectations and rerun mapped suites with additive new tests. | REQ-018, NFR-002; Behavioral authority and compatibility |
| New public types compile only inside the module | Separate consumer module and import-boundary checks before delivery. | REQ-001, NFR-001; Public contracts and construction |
| Transport/session locks fail only under nested calls | Deterministic nested callback and cancellation tests, plus race checks; do not rely on timing sleeps. | REQ-002, REQ-007, NFR-003; Worker wire contract |
| Final integration hides missing package management/skill-only behavior | Distinct fixture acceptance for skill-only/mixed/tool-only, both scopes and both invocation adapters. | REQ-005, REQ-008, REQ-010, REQ-011, REQ-012; Deterministic verification boundary |
| Platform execution cannot be fully exercised on this runner | Use existing platform patterns, run available platform checks, record any unexecuted platform result explicitly. | NFR-003, NFR-004; Scope records and managed installation; Worker transport and author helper |

No unresolved requirement or design choice blocks task expansion. A newly discovered architecture contradiction returns to the design workflow; it is not silently solved by expanding scope in implementation.

## Requirements Coverage

| Spec Requirement | Design Component | Plan Coverage |
| --- | --- | --- |
| REQ-001 | Public contracts; default core assembly | P1.1/P1.3, P6, P8 |
| REQ-002 | Public lifecycle; worker cancellation | P1.1, P3.2/P3.3, P6.1/P6.2/P6.3, P8.1 |
| REQ-003 | Supported configuration; shared dispatcher; tool/service binding | P0.2, P1.1, P3.3, P4.2/P4.3, P5, P6, P7.1, P8.1 |
| REQ-004 | Manifest, install, loader and worker | P1.2, P2.2, P3, P4.1, P8.1/P8.2 |
| REQ-005 | Skills-only/mixed resources; reused skill pipeline | P0.2, P1.2, P4.1, P5.1/P5.2, P8.1/P8.2 |
| REQ-006 | Identity/schema/arguments; explicit dispatch | P1.1/P1.2, P3.1, P5, P7.1/P7.2, P8.1/P8.2 |
| REQ-007 | Bound stages, custom tools and core authority | P1.2, P3, P4.2/P4.3, P5.3, P6.1, P8.1 |
| REQ-008 | Shared dispatcher; UI/public adapters | P1.1, P5, P6.2/P6.3, P7.1/P7.2, P8.1/P8.2 |
| REQ-009 | Executed skill/fork results | P5.1/P5.2, P6.2, P7.1/P7.2, P8.1 |
| REQ-010 | Source records; fixed Git/local snapshots | P2, P7.3, P8.1/P8.2 |
| REQ-011 | Scoped whole-package selection | P2.1, P4.1, P7.3, P8.1/P8.2 |
| REQ-012 | Management, active/selected reporting and ownership | P2, P4.1/P4.3, P7.3, P8.1/P8.2 |
| REQ-013 | Fixed startup catalog and leased generations | P2, P4.1/P4.3, P7.3, P8.1/P8.2 |
| REQ-014 | Compatibility, probe/startup rejection | P1.2, P2.2, P3, P4.1/P4.3, P7.2/P7.3, P8.1/P8.2 |
| REQ-015 | New programmatic-entry conflict validation | P1.2, P4.1, P7.2/P7.3, P8.1 |
| REQ-016 | Transactional update and retained selection | P2.1/P2.2/P2.3, P7.3, P8.1 |
| REQ-017 | Complete results, observations and cancellation | P1.1, P3, P5, P6.2/P6.3, P7.1/P7.2, P8.1/P8.2 |
| REQ-018 | Existing entry/profile/resource/data behavior | P0, P1.3, P4.2/P4.3, P5.1, P6.1, P7.1/P7.2, P8.1/P8.3 |
| NFR-001 | Focused public/private components and exact imports | P1.1/P1.3, P3.1, P4.2, P5, P6, P7.1, P8.2/P8.3 |
| NFR-002 | Authority before migration | P0, P4.2, P5.1, P6.1, P7.1/P7.2, P8.1/P8.3 |
| NFR-003 | Isolated test-first verification | P0–P8, Verification Strategy |
| NFR-004 | Precise terminology/status/diagnostics and docs | P1, P2, P3.2/P3.3, P4, P5.2, P6.2, P7, P8.2/P8.3 |

All reviewed design components are implemented by the phases named above. No plan unit is an unconfirmed product addition.
