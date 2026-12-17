# Implementation Record: Vulpine Project Identity

**Delivery status:** Local implementation and verification complete; GitHub repository renamed; feature branch publication and pull request pending. The latest public release still contains `fox_*` assets. A formal CodexSpec defect-gate code review has not been performed.

## E001 — Identity changes

Updated the module and internal imports, moved the primary command to `cmd/vulpine` and the public Go package to `vulpine`, renamed runtime environment variables and storage roots, changed installer and release naming, and updated maintained documentation and architecture diagrams. Replaced the banner with Vulpine artwork. No automatic old-data migration was added. These changes implement [requirements.md](requirements.md) and [tasks.md](tasks.md).

## E002 — Test-first evidence

Changed `TestFileStoreStoresSessionsUnderHomeProjectDirectory` to expect `~/.vulpine/`. Before changing production code, its focused test failed because the implementation still returned `~/.foxharness/`. After the rename, the test passed.

## E003 — Verification

- `go test ./...`: passed after the final code and project-directory rename.
- `sh scripts/install_test.sh`: 51 passed, 0 failed.
- `go build -o /tmp/vulpine-rename-check ./cmd/vulpine`: passed.
- `git diff --check`: passed.
- Exact old-name search outside historical CodexSpec records: no current product references found. The worktree's `.git` pointer retains the source repository's filesystem name.

## E004 — GitHub repository identity

Under the user's explicit authorization, renamed `Zts0hg/foxharness` to `Zts0hg/vulpine`. GitHub API confirmed the new repository URL. The latest release remains v0.1.37 with `fox_*` assets, so new `vulpine_*` download URLs cannot work until a new release is published. The user chose to decide merge and release later.

## Remaining delivery work

Publish the verified feature branch and open the user-requested pull request. A formal CodexSpec defect-gate review remains unperformed; this record does not claim its verdict.
