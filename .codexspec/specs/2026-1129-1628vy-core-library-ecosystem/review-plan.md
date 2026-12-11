# Plan Review Report

## Summary

- **Overall Status**: PASS
- **Compatibility Score**: 100/100
- **Authority Mode**: Requirements-first
- **Readiness**: Ready for Tasks
- **Review Round**: 1
- **Reviewed On**: 2026-12-10 (Asia/Singapore)
- **Scope**: Fidelity to confirmed requirements and the reviewed design, component coverage, dependency order, source feasibility, and verification gates. This review does not authorize implementation, staging, commits, or changes to approved architecture.

## Review Provenance

The reviewed feature is `2026-1129-1628vy-core-library-ecosystem` in `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1129-1628vy-core-library-ecosystem`. Workspace resolution returned `ready` with baseline `dd842f27a7592485212539e4fe8ba4692d4b4402`. Its remote-fetch warning does not change this local artifact review; remote freshness was not asserted. Destination containment and the absence of symbolic links were checked before creating this report.

| Input | SHA-256 |
| --- | --- |
| `requirements.md` | `ba38cf651ed4fd7e58ce7d03fb3395468e9916a2987f86146b40874611fce5c0` |
| `spec.md` | `0b2699be504b900c4cec5402559915f52ae7ed4890df191bc7d2f2a9ec3044a3` |
| `design.md` | `dca6eac766aa91a77eae4c3191fe54c314e41be254d88e881414543b7304b71e` |
| `plan.md` | `3682314ccf7ca6bc2b9602fba9e168cc0d24ad90fc8204e19ea232c94b907eb6` |
| `review-design.md` | `7dd586f4ae83ba67c84e3166dbd73559aae9adbfc5d4a5566c8961a008223c8a` |
| `.codexspec/memory/constitution.md` | `ad74be86ef839cc4777bff3996bc4ad61e0c90cd2a3dfd2a5bef6f63de86fe84` |
| `.agents/skills/codexspec-review-plan/SKILL.md` | `31a71c76d4d993673f19df82333fc74c724a6b3d30f3d8ac8327014281467298` |

The requirements include the final consolidated confirmation. The design gate is round 2, PASS, with the five earlier result, argument, borrowing, hook, and tool-execution ownership findings resolved. The constitution, applicable project constraints, and prepared architecture/MCP history remain the authority for preserving existing behavior. This review inspected documents and relevant source; it did not execute Go tests or claim that implementation gates have passed. The plan's pre-edit test result is not a substitute for P0.

## Requirement Coverage

| Requirement | Plan Reference | Result |
| --- | --- | --- |
| REQ-001 | P1.1/P1.3; P6.1–P6.3; P8.1/P8.2 | Covered: public contracts, default construction, separate consumer, and independent verification. |
| REQ-002 | P1.1; P3.2/P3.3; P6.1–P6.3; P8.1 | Covered: serial reusable sessions, cancellation, complete outcomes, close/busy/recovery ownership. |
| REQ-003 | P0.2; P1.1; P3.3; P4.2/P4.3; P5; P6; P7.1 | Covered: supported configuration, frozen capability intersections, policy and model/compactor consistency. |
| REQ-004 | P1.2; P2.2; P3; P4.1; P7; P8.1/P8.2 | Covered: independent installation, loading, worker delivery, and unchanged host build. |
| REQ-005 | P0.2; P1.2; P4.1; P5.1/P5.2; P8.1 | Covered: skill-only/mixed packages and auxiliary resources without mandatory executable code. |
| REQ-006 | P1.1/P1.2; P3.1; P5; P7.1/P7.2; P8.1 | Covered: explicit entry identity, structured arguments, validation, and clear failure without prompt fallback. |
| REQ-007 | P1.2; P3; P4.2/P4.3; P5.3; P6.1; P8.1 | Covered: instructions, custom tools and multi-stage workflows over the shared runtime. |
| REQ-008 | P1.1; P5; P6.2/P6.3; P7.1/P7.2; P8.1 | Covered: one dispatcher with interactive and programmatic adapters. |
| REQ-009 | P5.1/P5.2; P6.2; P7.1/P7.2; P8.1 | Covered: executed inline/fork results, complete child evidence, and once-only hooks. |
| REQ-010 | P2; P7.3; P8.1/P8.2 | Covered: local snapshots, fixed Git identity, explicit revision changes, and management. |
| REQ-011 | P2.1; P4.1; P7.3; P8.1 | Covered: project/user isolation and whole-package precedence without mixed versions. |
| REQ-012 | P2; P4.1/P4.3; P7.3; P8.1/P8.2 | Covered: scoped management, selected/active reporting, source ownership, and lease-aware cleanup. |
| REQ-013 | P2; P4.1/P4.3; P7.3; P8.1 | Covered: manual next-start activation and fixed active resources separate from legacy refresh. |
| REQ-014 | P1.2; P2.2; P3; P4.1/P4.3; P7.2/P7.3; P8.1 | Covered: compatibility/probe checks, rejected selections, and unaffected host operation. |
| REQ-015 | P1.2; P4.1; P7.2/P7.3; P8.1 | Covered: programmatic-entry conflicts and explicit menu actions without changing legacy precedence. |
| REQ-016 | P2.1–P2.3; P7.3; P8.1 | Covered: transactional candidate selection, retained old installation, and distinct first-install/removal failures. |
| REQ-017 | P1.1; P3; P5; P6.2/P6.3; P7.1/P7.2; P8.1 | Covered: canonical results, ordered progress, typed child capture, and cancellation attribution. |
| REQ-018 | P0; P1.3; P4.2/P4.3; P5.1; P6.1; P7.1/P7.2; P8.1/P8.3 | Covered: existing features stay in place and old profiles, resources, presentation and stored data retain their authority. |
| NFR-001 | P1.1/P1.3; P3.1; P4.2; P5; P6; P7.1; P8.2/P8.3 | Covered: focused contracts, composition roots, external consumer and synchronized import documentation. |
| NFR-002 | P0; P4.2; P5.1; P6.1; P7.1/P7.2; P8.1/P8.3 | Covered: freeze before production movement; separate new behavior and proven-defect corrections. |
| NFR-003 | P0–P8; Verification Strategy | Covered: test-first implementation, controlled fixtures, isolation, regression and race/static checks. |
| NFR-004 | P1; P2; P3.2/P3.3; P4; P5.2; P6.2; P7; P8.2/P8.3 | Covered: precise statuses, diagnostics, source/active distinctions and public documentation. |

## Design Component Coverage

| Reviewed Design Component | Plan Reference | Result |
| --- | --- | --- |
| Public contracts and construction | P1.1/P1.3; P6.3 | Covered without exporting internal aliases or changing the module organization. |
| Default core assembly | P4.2; P6.1/P6.2 | Covered with the new Embedded profile, reusable lifecycle and per-run dependencies. |
| Package manifest and validation / Manifest v1 | P1.2 | Covered with pinned validation semantics and all supported package forms. |
| Scope records and managed installation / persistent state | P2.1–P2.3 | Covered with atomic selection, immutable generations, locking and source ownership. |
| Startup package loader and active catalog | P4.1/P4.3 | Covered with fixed selection, leases, conflict validation and rejection metadata. |
| Shared scenario dispatcher / skill-backed execution | P5.1/P5.2 | Covered with additive arguments, child/hook evidence and pre-effect assessment. |
| Worker transport and author helper / wire contract | P3.1–P3.3; P5.3 | Covered with bidirectional dispatch, bounded process ownership and ordinary/scenario cancellation. |
| Fox application and presentation adapters | P7.1–P7.3 | Covered with app-owned ports, frozen bound stages, explicit actions and credential-independent management. |
| Dependency and ownership overview | P1.3; P4.2; P7.1; P8.3 | Covered without broadening the historical violation ledger. |
| Public core/scenario lifecycle and observations | P1.1; P5; P6.2/P6.3 | Covered, including no reentry, recovery retry, canonical errors and nonterminal warnings. |
| Candidate updates and management reporting | P2; P3.2; P4.1/P4.3; P7.3; P8.1 | Covered without bypassing the worker probe or conflating selected and active state. |
| Behavioral authority and deterministic verification | P0; P8; Verification Strategy | Covered before production changes and at final acceptance. |

## Ordering and Source Feasibility

The dependency order is feasible: P0 closes the affected-behavior gate before production changes; P1 establishes contracts and validation; P2 installation and P3 transport may proceed independently; P4 joins those foundations before loader/service binding; P5 tests dispatch using injected bound collaborators; P6 constructs the public host; P7 connects existing application/TUI/management adapters; P8 proves integration and completes documentation. P2.2 expressly prohibits selecting programmatic candidates without their worker probe. No earlier phase requires a concrete host or a second production agent loop as a placeholder.

Relevant source claims were checked against the selected worktree:

- `testdata/characterization/v1/manifest.json` is frozen at `9d5f010e64920adc72ec262c1031d3956d883156`; `internal/testsupport/entryfixture/manifest_test.go:134` verifies integrity/copying and line 172 verifies persisted-session readability. P0 supplements rather than regenerates this authority and explicitly includes all seven old entry profiles and later MCP behavior.
- `internal/architecturetest/imports_test.go:38` enforces the ledger/ceiling; line 554 implements import rules. `allowlist.json` is empty. P1.3 changes permitted architecture rules and documentation together without reopening that ledger.
- `internal/app/runtime_application_test.go:195` freezes ordinary mid-run result filtering, while `internal/tui/slash_registry_test.go:480` freezes legacy empty-list behavior. P0, P5.1 and P7.1 keep those assertions distinct from new complete-result/explicit-empty semantics.
- `internal/app/interactive_runtime_application.go:91` and line 165 use the existing run admission. P7.1 retains a single outer admission and a frozen bound stage helper, includes compact/rewind/restore exclusion, and does not recursively call the locked application Run.
- `internal/slash/executor.go:23`, `internal/childruntime/runner.go:264` and line 387 show the lossy legacy fork interfaces. P5.1 explicitly places typed result/progress capture before adaptation; the plan does not assume the old report carries canonical evidence. Hook capture likewise observes the raw execution boundary rather than nil-returning wrappers.
- `internal/runtime/child_runner.go:243` requires Borrow, and `internal/mcpintegration/tools.go:40` mounts concrete MCP handles. P4.2/P4.3 cover the reviewed composite borrowing/provider bridge in parent and child composition.
- `internal/tui/model.go:2106`, line 2266 and line 3122 confirm that existing slash submission/queue/operation state cannot be reused indiscriminately. P7.2 preserves explicit scenario identity, rejects busy submission and excludes ordinary-prompt fallback and duplicate terminal/hook handling.
- `cmd/fox/main.go:68` dispatches management commands before ordinary parsing and LLM resolution. P7.3 uses that integration point; `cmd/fox/mcp_test.go:10` is existing evidence for credential-independent management. The listed source/test paths exist; proposed package paths are identified as additions.

The plan preserves the reviewed architecture and scope. It does not require a business agent, migrate existing features to another repository, add another language SDK, or replace the existing runtime. Its P0/P8 gates, separate external consumer and independently built workers provide a basis for task expansion. Passing those implementation gates remains future work.

## Verified Defects

### Critical

None.

### Warnings

None.

### Minor

None.

## Risk Advisories

None required for this gate. The plan already records the applicable transport, ownership, compatibility and platform-verification risks; unexecuted platform checks must remain explicitly unclaimed.

## Design Opportunities

None required. This review introduces no architectural replacement or additional product scope.

## Score Derivation

- Critical root causes: 0
- Warning root causes: 0
- Minor root causes: 0
- Formula: no verified defects → 100/100.
- Advisory deductions: none.
- Result: PASS; ready for task generation against the reviewed input hashes.
