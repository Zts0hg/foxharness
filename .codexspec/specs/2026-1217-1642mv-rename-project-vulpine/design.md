# Design: Vulpine Project Identity

## Context

The project is one Go module with a CLI at `cmd/fox`, additional entry points under `cmd/`, release automation in `.github/workflows/release.yml`, and installation scripts under `scripts/`. Runtime files and environment variables use the old product identity across packages. The confirmed goal is a full Vulpine rename with no legacy compatibility or migration.

## Architecture & Components

### Module and build identity

Change the module declaration and all in-repository imports to `github.com/Zts0hg/vulpine`. Rename the primary command directory to `cmd/vulpine` and update build invocations that reference it. Keep the existing single-module package structure and dependency direction. **Covers: REQ-002, REQ-003, NFR-001.**

### Distribution and installer identity

Update release workflow binary and archive names, installer repository and archive selection, installed executable name, shell markers, and `FOX_*` installer inputs to their Vulpine counterparts. Update the development installer to produce `vulpinedev`. Keep the installer's existing validation and atomic publication behavior. **Covers: REQ-002, REQ-003, NFR-001.**

### Runtime configuration and storage identity

Change product-specific variable names from `FOXHARNESS_*` to `VULPINE_*` at their declaration and use sites. Change product-specific user and project roots to `~/.vulpine/` and `.vulpine/` across settings, sessions, memory, credentials, commands, skills, and other runtime persistence. Preserve subdirectory structure and data formats where the name itself is not part of the format. No old-root lookup or migration branch is added. **Covers: REQ-004, REQ-005, NFR-001.**

### Presentation and documentation

Update terminal strings, documentation in maintained languages, examples, install instructions, and branded assets that contain the old identity. Historical decision records remain historical evidence; documentation describing current operation uses Vulpine. **Covers: REQ-001, REQ-002, REQ-003, REQ-004.**

### Internal identifier consistency

Rename private types, import aliases, constants, test names, and diagram identifiers whose names still carry the old product identity. Preserve their existing behavior and package boundaries. **Covers: REQ-006, NFR-001.**

### Race verification reliability

The TUI plan test records the foreground model calls separately from background memory extraction. The snapshot test gives the second edit an explicit modification time after the first backup. Both tests still check the original lifecycle and version expectations. Preserve the existing checkpoint timestamp policy and worker startup deadlines. **Covers: REQ-007, NFR-001.**

## Key Design Decisions

### Keep existing component boundaries

**Context:** This is an identity change in a single-module codebase.

**Decision:** Rename identifiers at existing boundaries without adding a compatibility layer or restructuring packages beyond the command entry point.

**Alternatives considered:** Introduce aliases for old identifiers, or use the rename to reorganize packages.

**Trade-off:** Old installations require manual data handling, as explicitly confirmed. Existing architecture remains recognizable and unrelated behavior can be compared directly.

**Covers: REQ-002, REQ-003, REQ-004, REQ-005, NFR-001.**

### Treat external repository rename as a delivery dependency

**Context:** Source changes can reference `Zts0hg/vulpine`, but they cannot create that GitHub repository identity.

**Decision:** Configure project source and release references for the intended URL. After the code and tests are ready, rename the GitHub repository under the user's authorization, then verify the public repository and release addresses.

**Covers: REQ-002.**

## Risks & Trade-offs

Identity literals occur in code, tests, scripts, release automation, and docs. Search by exact old identifier and review each occurrence so historical records and unrelated fixture strings are not blindly rewritten. Verify executable, archive, and runtime paths through targeted tests and the full Go suite. **Covers: REQ-001, REQ-002, REQ-003, REQ-004, NFR-001.**

## Requirements Coverage

| Requirement | Design coverage |
|---|---|
| REQ-001 | Presentation and documentation |
| REQ-002 | Module and build; distribution; documentation; external repository dependency |
| REQ-003 | Module and build; distribution |
| REQ-004 | Runtime configuration and storage; documentation |
| REQ-005 | Runtime configuration and storage; existing boundaries decision |
| NFR-001 | All components; existing boundaries decision; verification risk |
| REQ-006 | Internal identifier consistency |
| REQ-007 | Race verification reliability |
