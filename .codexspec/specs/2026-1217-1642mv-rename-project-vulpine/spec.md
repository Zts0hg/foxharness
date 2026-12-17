# Feature Specification: Vulpine Project Identity

## Context and Goal

The Go project currently presents itself as `foxharness`, builds the `fox` command, and uses `FOXHARNESS_*` variables and `.foxharness` storage. It is a single Go module. This feature establishes Vulpine as its consistent product and technical identity while preserving unrelated behavior. The intended repository owner remains `Zts0hg`.

## User Scenarios

### Install and launch Vulpine

A new user follows the documented installation instructions, obtains the `vulpine` executable from a `vulpine_*` release archive or the Go module, runs `vulpine`, and sees Vulpine branding.

### Configure and resume work

A user configures Vulpine using `VULPINE_*` environment variables and `~/.vulpine/` settings. Subsequent runs read sessions and other user data from `~/.vulpine/`. Project commands and skills load from `.vulpine/`.

### Run a development build

A contributor uses the development installer and launches `vulpinedev` independently of the released `vulpine` command.

## Functional Requirements

### REQ-001: Product presentation

User-facing product text, documentation, examples, and branding MUST use Vulpine or `vulpine` as context requires. Existing references to Fox or foxharness that identify this product MUST be updated. Brand imagery must not present the old product name.

**Sources:** NEED-001, DEC-001.

**Acceptance:** The main documentation in each maintained language, terminal help and startup surfaces, and branded assets consistently identify Vulpine.

### REQ-002: Repository and module identity

The Go module MUST be `github.com/Zts0hg/vulpine`; in-repository imports and Go installation examples MUST use it. Repository and release URLs in the project MUST target `Zts0hg/vulpine`.

**Sources:** NEED-002, DEC-001.

**Acceptance:** Go packages resolve under the new module path, and documented repository URLs and installation commands use the intended new identity. GitHub settings must be renamed separately before those URLs can serve a release.

### REQ-003: Commands and distribution

The released command and corresponding entry point MUST be `vulpine`; the development command MUST be `vulpinedev`. Build, release, and installer paths MUST produce and consume binaries and archives bearing the new names. Installer environment variables currently prefixed `FOX_` and shell profile markers MUST use the corresponding `VULPINE_` names.

**Sources:** NEED-003, DEC-001.

**Acceptance:** A release build produces the named executable and archives, the installer installs `vulpine`, and the development installer installs `vulpinedev`. Invalid or missing installer inputs continue to produce actionable errors under the new names.

### REQ-004: Runtime variables and storage

Runtime environment variables currently prefixed `FOXHARNESS_` MUST use `VULPINE_`. User settings, sessions, memory, credentials, and other product data MUST use `~/.vulpine/`. Project commands, skills, and configuration MUST use `.vulpine/`. Documentation and tests MUST match the executable behavior.

**Sources:** NEED-004, DEC-001.

**Acceptance:** Fresh configuration, session persistence, memory, credentials, and project extensions work under the new paths. Missing required configuration produces an actionable error referring to the new names and paths.

### REQ-005: Fresh identity

The new executable MUST operate using Vulpine names and paths without an automatic migration from old directories. Old command names, environment variables, and directory roots have no compatibility requirement. Existing old files remain untouched by the new application's migration logic.

**Sources:** CON-001, DEC-002.

**Acceptance:** A fresh installation works without old directories. The app does not require or automatically copy data from `~/.foxharness/` or `.foxharness/`.

### REQ-006: Internal identity names

Current code, tests, scripts, and maintained documentation MUST use Vulpine-based names for internal identifiers previously named after Fox or foxharness. Historical decision records remain historical evidence.

**Sources:** NEED-005.

**Acceptance:** A targeted search finds no remaining old-product-name identifiers in current implementation and maintained documentation outside historical records.

### REQ-007: Stable race verification

The full CI race suite MUST finish reliably. Its failing tests and the corresponding runtime paths MUST be investigated, and fixes MUST preserve the verified behavior rather than skipping tests or ignoring errors.

**Sources:** NEED-006, CON-002.

**Acceptance:** The full race test job passes with the repaired code and its regression checks; ordinary Go tests continue to pass.

## Nonfunctional Requirements

### NFR-001: Preserve unrelated functionality

The identity change MUST preserve existing product behavior other than the explicitly renamed interfaces and paths. Applicable historical requirements remain in force.

**Sources:** CON-002.

**Acceptance:** Existing behavior tests pass after updating identity expectations; installer and release checks exercise the new names.

## Constraints and Decisions

- Vulpine is a full identity rename, not a display-only change. **Sources:** DEC-001.
- No automatic migration or old-version compatibility is required. **Sources:** CON-001, DEC-002.
- GitHub repository settings must be changed outside requirements discovery to make `Zts0hg/vulpine` reachable. **Sources:** NEED-002, OUT-001.
- After renamed code and tests are ready, the agent is authorized to rename the GitHub repository and verify its public addresses. **Sources:** DEC-003.

## Out of Scope

- Renaming GitHub repository settings or changing product code during requirements discovery. Later delivery must coordinate the external repository rename. **Sources:** OUT-001.
- Automatic migration of old personal data. **Sources:** CON-001, DEC-002.

## Open Questions

None.

## Traceability

| Confirmed entry | Coverage |
|---|---|
| NEED-001 | REQ-001 |
| NEED-002 | REQ-002 |
| NEED-003 | REQ-003 |
| NEED-004 | REQ-004 |
| NEED-005 | REQ-006 |
| NEED-006 | REQ-007 |
| CON-001 | REQ-005; Constraints and Decisions |
| CON-002 | NFR-001 |
| DEC-001 | REQ-001 through REQ-004; Constraints and Decisions |
| DEC-002 | REQ-005; Constraints and Decisions |
| DEC-003 | Constraints and Decisions |
| OUT-001 | Out of Scope; REQ-002 acceptance |
