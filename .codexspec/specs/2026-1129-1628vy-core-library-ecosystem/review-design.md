# Design Review Report

## Summary

- **Overall Status**: PASS
- **Compatibility Score**: 100/100
- **Authority Mode**: Requirements-first
- **Readiness**: Ready for Planning
- **Review Round**: 2
- **Reviewed On**: 2026-12-10
- **Feature**: `2026-1129-1628vy-core-library-ecosystem`

All 22 specification requirements retain identifiable design coverage. The three Warning and two Minor findings from Round 1 are resolved in the revised design. No residual or newly substantiated defect was found. These resolutions establish the implementation contracts; they do not claim that production code or tests have already implemented them.

The design preserves the confirmed reusable core, independently installed skill-only/mixed packages, common interactive/programmatic entry behavior, no-host-rebuild delivery and package-management policies. Existing features remain in the current repository, standalone skill behavior stays intact, and no business-agent deliverable or core-runtime takeover is introduced.

## Authority and Provenance

The binding inputs are [requirements.md](requirements.md) and [spec.md](spec.md), followed by [constitution 2.1.0](../../memory/constitution.md), applicable project constraints and prepared architecture history. The selected feature workspace was reused. Existing repository evidence remains at baseline `dd842f27a7592485212539e4fe8ba4692d4b4402`.

Reviewed input SHA-256 values:

- `requirements.md`: `ba38cf651ed4fd7e58ce7d03fb3395468e9916a2987f86146b40874611fce5c0`
- `spec.md`: `0b2699be504b900c4cec5402559915f52ae7ed4890df191bc7d2f2a9ec3044a3`
- `design.md`: `dca6eac766aa91a77eae4c3191fe54c314e41be254d88e881414543b7304b71e`

Requirements and specification are unchanged from Round 1. The previous design snapshot was `cec9170ff95e724aad4dc4099a6c00e5d39edd2027096c3e310cb5f4c05793bd`. This review examined the complete revised design and its corrections against the already verified source behavior. It did not run implementation tests or modify production code. Only this report was updated.

## Requirement Coverage

References identify headings in [design.md](design.md). All component, interface, data-model and decision coverage declarations were checked; each referenced REQ/NFR identifier resolves to the specification.

| Requirement | Design Reference | Result |
| --- | --- | --- |
| REQ-001 | Public contracts/construction; default core assembly; Decisions 1/2/5; public contract | Covered. |
| REQ-002 | Embedded profile; session/run/close ownership; invocation and execution cancellation | Covered, including ordinary-run tools without a scenario. |
| REQ-003 | Supported frozen configuration; shared dispatcher; composite borrowing and MCP/tool composition | Covered. |
| REQ-004 | Manifest, immutable installation, startup catalog and workers; Decisions 1–4 | Covered. |
| REQ-005 | Manifest v1; skills-only startup; shared slice/prepared-plan execution | Covered without requiring executable code for skill-only packages. |
| REQ-006 | Explicit identity/schema validation; structured skill arguments and prepared execution | Covered, including empty values and literal quotes without legacy reparsing. |
| REQ-007 | Bound core stages; custom tools; bidirectional transport; non-owning borrowed services | Covered. |
| REQ-008 | Explicit TUI action; public InvokeScenario; common dispatcher, arguments and outcomes | Covered. |
| REQ-009 | Skill-backed sequence; invocation-local typed fork result and observation bridge | Covered, including outer errors and no invented run for rejected children. |
| REQ-010 | Local snapshots/fixed Git commits; source records and explicit update selection | Covered. |
| REQ-011 | Whole-package project precedence; synchronized startup selection and scope roots | Covered. |
| REQ-012 | Scoped management; selected versus active reporting; source ownership and leases | Covered. |
| REQ-013 | Immutable startup catalog and generations; next-start activation; separate legacy refresh | Covered. |
| REQ-014 | Interface range and schema checks; bounded candidate probe; startup rejection | Covered. |
| REQ-015 | Manifest registration checks; whole-package rejection; typed menu action independent of legacy spelling | Covered without replacing standalone precedence. |
| REQ-016 | Staging, generation publication, atomic selection and retention after managed failure | Covered. |
| REQ-017 | Canonical results/ordered facts; child progress; run/tool-call ownership and cancellation | Covered. |
| REQ-018 | Unchanged old profiles/resources/data; additive skill interfaces; child borrowing/MCP bridge | Covered. |
| NFR-001 | Acyclic public/private graph; focused components; owned DTOs and source-feasible interfaces | Covered. |
| NFR-002 | Characterization before migration; legacy semantics retained; separate proven-defect corrections | Covered. |
| NFR-003 | Hermetic package/process/consumer fixtures; local Git/fake HTTP; TDD and architecture gates | Covered. |
| NFR-004 | Explicit diagnostics/statuses; invocation warnings; source/selected/active distinctions | Covered. |

The revised result-preserving seams fit existing source responsibilities: `runtime.ChildRunResult` already owns the full child runtime outcome, `ChildRunRequest.Observer` accepts correlated facts, `SubstituteArguments` already consumes a slice, and hook errors exist at the underlying execution site. Composite borrowing now explicitly meets the existing runtime protocol while MCP mounting retains its concrete handle. These are proposed additive adaptations rather than claims that the current lossy interfaces already supply those values.

## Resolved Findings from Round 1

| Finding | Prior Severity | Resolution in the Reviewed Design | Result |
| --- | --- | --- | --- |
| RD-W001 — Canonical fork outcome/progress lost before legacy adaptation | Warning | Public core and scenario operations, line 258, defines an invocation-local child observer before `childruntime.adaptResult`, preserving complete `ChildRunResult`, final outer error and live facts. The package adapter returns the old string/error to legacy callers. Child cleanup/recovery failures and rejected children retain correct attribution. Skill-backed step 5 uses this bridge. | Resolved in design. |
| RD-W002 — Skill string arrays cannot round-trip through the raw parser | Warning | Shared dispatcher and Skill-backed steps 1/2, lines 326–327, require direct structured slices, additive slice-based planning and execution of the exact assessed plan. Empty values, whitespace and literal quotes are retained; legacy raw parsing remains unchanged. | Resolved in design. |
| RD-W003 — Composite session services lacked the required borrowing contract | Warning | Worker workflow and custom tool, lines 361–363, defines `Borrow() runtime.SessionServices`, non-owning worker/MCP references, the retained actual MCP borrowed handle and an internal unwrapping provider port that also works in child composition. Borrowed close/reconnect cannot mutate parent ownership. | Resolved in design. |
| RD-M001 — Hook errors were logged but unavailable to package outcomes | Minor | `ScenarioResult.Warnings`, line 247, and lines 260/330 define an optional invocation-local observer at the original hook-error site. Diagnostics become nonterminal scenario warnings; logging, ignored-error returns and non-blocking legacy semantics remain intact. | Resolved in design. |
| RD-M002 — Ordinary-run and tool-only worker calls lacked an execution owner | Minor | Worker wire contract, lines 277/280/284, requires session/run/tool-call identity, makes scenario invocation identity optional and defines `execution.cancel` tied to the owning operation. Transport waits cancel and late responses cannot complete later requests. Tool execution does not acquire a workflow core-stage token. | Resolved in design. |

These five distinct findings have no remaining score deductions. Implementation acceptance must still verify the specified interfaces and behavior under the design's test-first and compatibility gates.

## Verified Defects

### Critical

None.

### Warnings

None.

### Minor

None.

## Risk Advisories

### A-001 — Workflow recovery semantics remain an explicit design limit

The public-result section retains the rule that a failed or cancelled core stage makes the scenario non-successful. If a future confirmed workflow needs an explicit recovery/fallback stage, this policy may limit composition even when individual run outcomes remain truthful. No confirmed requirement establishes such recovery behavior. This advisory is optional and non-scoring, was not automatically corrected, and does not block planning under the current design.

## Design Opportunities

None. No additional product capability or implementation requirement is introduced by this review.

## Score Derivation

- Current Critical root causes: 0
- Current Warning root causes: 0
- Current Minor root causes: 0
- Resolved prior findings: 3 Warning and 2 Minor
- Advisory root causes affecting score: 0
- Formula: no current validated defects = 100.
- **Final score**: 100/100.
