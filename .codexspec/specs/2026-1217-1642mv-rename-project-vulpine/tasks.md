# Tasks: Vulpine Project Identity

## Runtime and module

### T001 — Characterize renamed runtime identity

- **Outcome:** Tests identify the expected new command, runtime variable, and storage roots and fail against old behavior.
- **Paths:** `cmd/fox/*_test.go`, `internal/**/*_test.go`, `scripts/install_test.sh` as applicable.
- **Dependencies:** None.
- **Covers:** REQ-002, REQ-003, REQ-004, REQ-005, NFR-001; Plan: phases 1–2.
- **Test Scenarios:** S001 Go package imports compile under the new module path; S002 a fresh run reads `VULPINE_*` configuration; S003 user data is saved and reloaded under `~/.vulpine/`; S004 project commands and skills load from `.vulpine/`; S005 missing required settings report the new path; S006 the app does not automatically copy old-root data.
- **Verify:** Run relevant focused Go tests and confirm the expected red failure before production changes.

### T002 — Rename module, entry point, runtime configuration, and storage

- **Outcome:** The Go module and CLI build under Vulpine; runtime paths and variables satisfy T001.
- **Paths:** `go.mod`, `cmd/fox/` → `cmd/vulpine/`, affected `internal/` and `agent/` Go files.
- **Dependencies:** T001.
- **Covers:** REQ-002, REQ-003, REQ-004, REQ-005, NFR-001; Plan: phase 2.
- **Test Scenarios:** S007 `go test ./...` resolves all in-repository imports. S008 `go build -o /tmp/vulpine-rename-check ./cmd/vulpine` succeeds. S009 S002–S006 pass with the renamed implementation.
- **Verify:** `gofmt -w` on changed Go files; focused tests and `go test ./...`.

## Distribution and presentation

### T003 — Rename release and installer interfaces

- **Outcome:** Release workflow and installers build, name, download, and install Vulpine artifacts.
- **Paths:** `.github/workflows/release.yml`, `scripts/install.sh`, `scripts/install-foxdev.sh` → `scripts/install-vulpinedev.sh`, `scripts/install_test.sh`.
- **Dependencies:** T002.
- **Covers:** REQ-002, REQ-003, NFR-001; Plan: phase 3.
- **Test Scenarios:** S010 installer selects a `vulpine_*` archive and installs `vulpine`; S011 missing or invalid archive and checksum inputs still fail clearly; S012 development installer produces `vulpinedev`.
- **Verify:** Run shell installer tests and compare workflow output names with installer inputs.

### T004 — Update presentation and documentation

- **Outcome:** Current product text and maintained language docs use Vulpine and its new commands, URLs, variables, and paths.
- **Paths:** `README.md`, `README.zh-CN.md`, `README.zh-TW.md`, `README.ja.md`, branded assets, and affected terminal strings.
- **Dependencies:** T002, T003.
- **Covers:** REQ-001, REQ-002, REQ-003, REQ-004; Plan: phase 4.
- **Verify:** Search exact old identifiers, inspect remaining historical references, and inspect user-visible assets.

## Verification and external delivery

### T005 — Verify local rename

- **Outcome:** Local code, installer, and documentation checks establish readiness for the GitHub settings change.
- **Dependencies:** T002–T004.
- **Covers:** REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, NFR-001; Plan: phase 5.
- **Test Scenarios:** S013 full Go suite passes; S014 release and development binaries build; S015 installer tests pass; S016 old-name search finds no current-behavior references requiring change.
- **Verify:** `go test ./...`, build checks, shell tests, and targeted identity search.

### T006 — Rename GitHub repository and verify URLs

- **Outcome:** The authorized GitHub repository setting uses `Zts0hg/vulpine`, and public repository and release addresses resolve.
- **Dependencies:** T005.
- **Covers:** REQ-002; Plan: phase 6.
- **Verify:** Inspect the GitHub repository identity and reachable URLs after the settings change. Do not claim release assets exist until published.

### T007 — Complete internal name scan

- **Outcome:** Current internal identifiers derived from the old product name use Vulpine equivalents.
- **Paths:** Affected packages in `cmd/`, `internal/` and `vulpine/`, and maintained documentation.
- **Dependencies:** T005.
- **Covers:** REQ-006, NFR-001; Plan: phase 7.
- **Verify:** Search current-state source and docs for old-name identifiers, inspect any remaining matches, run `gofmt` and the full Go test suite.

### T008 — Stabilize race verification

- **Outcome:** The CI race suite passes reliably without masking changed-file defects.
- **Paths:** `internal/checkpoint/snapshot_test.go`, `cmd/vulpine/tui_runtime_test.go`, and the CI verification job.
- **Dependencies:** T007.
- **Covers:** REQ-007, NFR-001; Plan: phase 8.
- **Test Scenarios:** S017 a same-size edit with a later modification time advances the snapshot version. S018 an unchanged file retains its backup. S019 worker startup stays within the existing deadline in the race suite. S020 ordinary Go tests pass. S021 background memory extraction does not add a fourth turn to the three foreground plan stages.
- **Verify:** Reproduce the version mismatch and extra foreground call before correcting the fixtures. Run focused race tests, `go test ./...` and the full CI race command.

## Coverage

| Plan component | Requirements | Tasks and scenarios |
|---|---|---|
| Phase 1: tests | REQ-002–REQ-005, NFR-001 | T001, S001–S006 |
| Phase 2: module and runtime | REQ-002–REQ-005, NFR-001 | T002, S007–S009 |
| Phase 3: distribution | REQ-002–REQ-003, NFR-001 | T003, S010–S012 |
| Phase 4: presentation | REQ-001–REQ-004 | T004 |
| Phase 5: verification | REQ-001–REQ-005, NFR-001 | T005, S013–S016 |
| Phase 6: external rename | REQ-002 | T006 |
| Phase 7: internal names | REQ-006, NFR-001 | T007 |
| Phase 8: race verification | REQ-007, NFR-001 | T008, S017–S021 |
