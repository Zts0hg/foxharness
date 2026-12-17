# Implementation Plan: Vulpine Project Identity

## Context

Implements [design.md](design.md) for the confirmed full identity rename. The repository uses one Go module and contains runtime identity references, a release workflow, an installer, documentation, and tests. The GitHub repository settings change is authorized after code and tests are ready.

## Goals / Non-Goals

**Goals:** Make the product, module, command, distribution, configuration, and storage identity Vulpine while preserving unrelated behavior.

**Non-Goals:** Automatic old-data migration, old-name compatibility, unrelated architecture changes.

## Plan-Level Decisions

### Decision 1: Change and verify by boundary

**Context:** Identity references span independent build, runtime, release, and documentation paths.

**Decision:** Update tests and production paths together by boundary, using the project's test-first rule for behavioral path and environment changes. Review exact old-name search results before replacing historical material.

**Rationale:** Keeps failures attributable to a boundary and preserves unrelated behavior.

### Decision 2: Rename GitHub after local verification

**Context:** Source can be tested before the external repository URL exists.

**Decision:** Complete local code and test verification, then rename the repository under the user's authorization and verify public addresses. Coordinate any push or publication separately according to repository state.

**Rationale:** This follows DEC-003 and avoids pointing a release process at a repository that has not yet been renamed.

## Implementation Phases

1. Update characterization and path tests for new module, command, variable, and storage names; observe expected failures. **Covers: REQ-002, REQ-003, REQ-004, REQ-005, NFR-001; Design: Module and build identity; Runtime configuration and storage identity.**
2. Rename module, imports, executable entry point, runtime variables, and storage roots; run focused and full Go tests. **Covers: REQ-002, REQ-003, REQ-004, REQ-005, NFR-001; Design: Module and build identity; Runtime configuration and storage identity.**
3. Update release workflow, installers, related shell tests, and distribution examples; verify local build and installer tests. **Covers: REQ-002, REQ-003, NFR-001; Design: Distribution and installer identity.**
4. Update maintained language docs, terminal text, and branded assets; review exact old-name references for current-state versus historical context. **Covers: REQ-001, REQ-002, REQ-003, REQ-004; Design: Presentation and documentation.**
5. Run `go test ./...`, build the released and development commands, run installer checks, and inspect remaining old-name references. **Covers: REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, NFR-001; Design: All components.**
6. After code and tests are ready, rename `Zts0hg/foxharness` to `Zts0hg/vulpine` in GitHub settings and verify public repository and release addresses. **Covers: REQ-002; Design: External repository rename as a delivery dependency.**
7. Scan remaining current-state source and maintained documentation for old-product identifiers, rename them consistently, and verify unchanged behavior. **Covers: REQ-006, NFR-001; Design: Internal identifier consistency.**
8. Reproduce the extra TUI observation and the snapshot version mismatch, isolate their timing dependencies in the tests and verify worker startup under a full race run. Preserve production behavior and all test assertions. **Covers: REQ-007, NFR-001; Design: Race verification reliability.**

## Risks and Verification

| Risk | Impact | Mitigation |
|---|---|---|
| Hard-coded old identity outside main CLI | Broken auxiliary entry points | Search exact identifiers; compile all packages |
| Shell installer and release archive mismatch | Failed installation | Run installer tests and compare workflow archive names |
| Existing personal data under old roots | Data invisible to new app | Document the confirmed manual handling boundary |
| External rename before local readiness | Broken public URLs | Perform GitHub settings change after local checks |

## Requirements Coverage

| Spec requirement | Design component | Plan coverage |
|---|---|---|
| REQ-001 | Presentation and documentation | Phases 4–5 |
| REQ-002 | Module, distribution, external repository | Phases 1–3, 5–6 |
| REQ-003 | Module and distribution | Phases 1–3, 5 |
| REQ-004 | Runtime configuration and storage | Phases 1–2, 4–5 |
| REQ-005 | Runtime configuration and storage | Phases 1–2, 5 |
| NFR-001 | All components | Phases 1–5, 7–8 |
| REQ-006 | Internal identifier consistency | Phase 7 |
| REQ-007 | Race verification reliability | Phase 8 |
