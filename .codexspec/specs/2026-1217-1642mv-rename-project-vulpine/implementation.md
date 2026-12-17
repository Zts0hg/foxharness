# Implementation Record: Vulpine Project Identity

The renamed repository hosts [draft PR #73](https://github.com/Zts0hg/vulpine/pull/73). The initial review identified remaining internal names and two intermittent CI failures. The latest public release still contains `fox_*` assets.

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

## E005 — Branch publication

Commit `be8a54e` was pushed to `2026-1217-1642mv-rename-project-vulpine`, and draft PR #73 was opened against `main`. The first push failed because the GitHub OAuth token lacked `workflow` scope; after the user authorized a scope refresh, the push succeeded. The GitHub connector could not create the PR because its identity was not a collaborator, so the authenticated `gh` CLI created it.

## E006 — Internal names and review findings

The review of `f96c4b5` identified `foxConfig` as a remaining private name. A case-insensitive scan also found import aliases, command source constants, test identifiers and a diagram identifier. These now use Vulpine names. The only remaining text match for `fox` outside historical specs, profile records and vendored files is part of a dependency checksum in `go.sum`. No tracked path contains the old name.

## E007 — Race test failures

Two attempts of [CI run 50032182126](https://github.com/Zts0hg/vulpine/actions/runs/50032182126) failed on distinct assertions. Neither attempt reported a data race.

- The TUI test sometimes counted background memory extraction as a fourth plan turn. A regression test reproduces that order with identical tool lists. The test provider records foreground calls through `GenerateWithOptions` and responds separately to extraction through `Generate`. The plan test still checks all three stages.
- The snapshot test could retain version 1 for both edits when the filesystem timestamp preceded the first backup. Setting an earlier timestamp reproduced this outcome. The test now dates the second edit after the first backup and still requires versions 1 and 2. The production timestamp check and its existing test remain unchanged.
- A local race run also hit worker startup deadlines. With the original deadlines, all 82 tested packages passed both `go test -race -p 2 -count=1 ./...` and `go test -race -count=1 ./...`. The focused TUI and checkpoint tests passed ten race-enabled repetitions. The full ordinary Go suite, the original CI race command, vet, formatting and package coverage checks passed locally.

## Remaining delivery work

The user will decide when to merge and publish a new release. The initial review could not establish a passing verdict because verification failed on the reviewed revision.
