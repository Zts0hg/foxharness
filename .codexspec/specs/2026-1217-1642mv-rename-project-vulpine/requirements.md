# Confirmed Requirements: Rename Project to Vulpine

**Feature ID**: `2026-1217-1642mv`
**Status**: Confirmed
**Last Confirmed**: 2026-12-17

## Authority Rules

- Only entries with `Status: confirmed` are binding downstream inputs.
- Later explicit user decisions supersede earlier ones on the same matter.
- Unrelated confirmed requirements in other features remain applicable.

## Needs

### NEED-001: Product name

- **Status**: confirmed
- **Statement**: The project's user-facing name MUST be Vulpine, using `vulpine` where a lowercase identifier is appropriate. User-facing documentation, examples, and branding MUST use the new name.
- **User Evidence**: The user chose "vulpine" and confirmed the full-rename summary.

### NEED-002: Repository and Go module identity

- **Status**: confirmed
- **Statement**: The intended GitHub repository identity MUST be `Zts0hg/vulpine`, and the Go module path MUST be `github.com/Zts0hg/vulpine`. Source imports, installation URLs, and documentation MUST use that identity.
- **User Evidence**: The user confirmed the full-rename summary, including retaining the `Zts0hg` owner.

### NEED-003: Executables and distribution

- **Status**: confirmed
- **Statement**: The released command MUST be `vulpine` and the development command MUST be `vulpinedev`. Their source entry point, build and installation scripts, release archive names, download URLs, installer variables currently prefixed `FOX_`, and shell configuration markers MUST use the new name and `VULPINE_` prefix where applicable.
- **User Evidence**: The user confirmed the full-rename summary covering commands, releases, and installation.

### NEED-004: Runtime configuration and storage identity

- **Status**: confirmed
- **Statement**: Runtime environment variables currently prefixed `FOXHARNESS_` MUST use `VULPINE_`. User-level configuration, session, memory, credential, and related data currently rooted at `~/.foxharness/` MUST use `~/.vulpine/`. Project-level commands, skills, and configuration currently rooted at `.foxharness/` MUST use `.vulpine/`. Related documentation and tests MUST reflect these paths.
- **User Evidence**: The user confirmed the full-rename summary covering runtime variables and both directory roots.

### NEED-005: Internal identity names

- **Status**: confirmed
- **Statement**: Internal identifiers that retain the previous product name, including `foxConfig`, MUST be renamed consistently to Vulpine equivalents. Scan current code, tests, scripts, and maintained documentation for analogous old-name identifiers; historical decision records need not be rewritten.
- **User Evidence**: The user explicitly requested "foxConfig 也要一并更新，并且全面扫描是否还有类似的情况。"

### NEED-006: Stable race verification before merge

- **Status**: confirmed
- **Statement**: Investigate and correct the race-suite failures found while reviewing the Vulpine PR, so the full CI verification can finish reliably without hiding a product defect or simply suppressing failing tests.
- **User Evidence**: The user selected "调查并修复 race 测试不稳定的问题" as the next task.

## Constraints

### CON-001: Fresh identity without legacy compatibility

- **Status**: confirmed
- **Statement**: Treat Vulpine as a new design with no requirement to accept old commands, environment variables, file paths, or project directories. Do not add automatic migration of old user data. The user will handle any personal data from the old installation.
- **User Evidence**: "认为是一个全新的没有上一个版本兼容考虑的设计"; the user explicitly declined automatic migration.

### CON-002: Preserve unrelated functionality

- **Status**: confirmed
- **Statement**: The rename MUST preserve existing product functionality apart from the confirmed identity changes. Unrelated historical requirements remain in force.
- **User Evidence**: The user confirmed the summary specifying preservation of existing product behavior.

## Decisions

### DEC-001: Full identity rename

- **Status**: confirmed
- **Decision**: Apply the Vulpine name to the product, repository and module, executables, distribution, environment variables, and user and project storage roots.
- **Alternatives Rejected**: Rename only display text; rename the product and module while retaining the `fox` command and `.foxharness` paths.
- **Reason**: The user selected the full-rename direction after reviewing the current and proposed values.

### DEC-002: No automatic migration

- **Status**: confirmed
- **Decision**: Use the new storage roots without migrating the old roots automatically.
- **Alternatives Rejected**: Automatic migration with conflict handling.
- **Reason**: The user stated there are currently no other users and will handle personal old data.

### DEC-003: GitHub repository rename sequence

- **Status**: confirmed
- **Decision**: Prepare and test the code rename first. After the code and tests are ready, the agent is authorized to rename the GitHub repository to `Zts0hg/vulpine` and verify the resulting public repository and release addresses.
- **Reason**: The new module and download URLs require the external repository identity to exist.
- **User Evidence**: The user selected "代码与测试准备好后，授权你在 GitHub 改名并验证".

## Out of Scope

### OUT-001: External repository settings during discovery

- **Status**: confirmed
- **Statement**: The requirements discovery stage does not rename the GitHub repository in GitHub settings or modify product code. The later delivery workflow must account for the external repository rename needed to make the intended URL real.
- **User Evidence**: The user confirmed the stage summary identifying this boundary.

## Open Questions

None.

## Superseded Entries

None. The user's initial preference for automatic migration was revised before it was recorded as a confirmed requirement.

## Confirmation Log

### Session 2026-12-17

- **Summary Presented**: Full rename to Vulpine across product, repository and Go module, commands, distribution, environment variables, and user and project directories; no legacy compatibility or automatic migration; preserve unrelated behavior; no GitHub settings or product code changes during discovery.
- **User Confirmation**: The user selected "确认，按此记录" after clarifying that Vulpine should be treated as a new design without previous-version compatibility.
- **Entries Confirmed**: NEED-001, NEED-002, NEED-003, NEED-004, CON-001, CON-002, DEC-001, DEC-002, OUT-001.

### Follow-up 2026-12-17

- **Summary Presented**: The new module and release URLs require a GitHub repository settings rename after code and tests are ready.
- **User Confirmation**: The user authorized the agent to perform the GitHub repository rename and verification at that point.
- **Entries Confirmed**: DEC-003.

### Follow-up 2026-12-17: Internal identifiers

- **Summary Presented**: A code review identified `foxConfig` and similar private identifiers retaining the prior product name.
- **User Confirmation**: The user explicitly required updating `foxConfig` and scanning for similar identifiers.
- **Entries Confirmed**: NEED-005.

### Follow-up 2026-12-17: Race verification

- **Summary Presented**: The PR race job failed on TUI call counts and checkpoint snapshots in separate attempts. A local race run hit worker startup deadlines.
- **User Confirmation**: The user explicitly requested investigation and repair of race test instability.
- **Entries Confirmed**: NEED-006.
