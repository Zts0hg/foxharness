# Code Review Record for the Vulpine TUI development preview

## Current Review Status

- **Latest review**: [Round 22](#round-22) · PASS
- **Latest scope / code state**: complete · sha256:aeb8b9c1d0ead7e50e14d56407c69b64a651f2ebcf6e558ab39eb5354bffb2ef
- **Final complete review**: [Round 22](#round-22) · PASS
- **Implementation delivery**: [Complete](implementation.md)
- **Archive validation**: Passed for 22 formal reports, their source manifests, reviewer assignments, evidence, verdicts and cross-links. The user approved the private build strategy after [Round 11](#round-11).
- **Open findings**: None. [Round 21](#round-21) verified the final compiler correction. [Round 22](#round-22) independently assessed the complete feature. All 48 finding records and four maintenance suggestions have linked dispositions.

## Review Rounds

<a id="round-1"></a>

### Round 1 — complete review

- **Scope** · complete from origin/main
- **Reviewed state** · sha256:253d04316f2bb3619aa48ce31f2968484170aba735e1bca1192b1c43d4d3013b
- **Verdict** · FAIL
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview` with preview_primary_1 and preview_specialist_1
- **Implementation context** · [Implementation 1](implementation.md#implementation-1)

#### Formal Report

#### Verdict

**FAIL** — Ten reproducible behavior and lifecycle defects remain despite the passing automated suites.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0f2cc066c0388022e445d5f800a550ace4757612. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is complete. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:253d04316f2bb3619aa48ce31f2968484170aba735e1bca1192b1c43d4d3013b includes 33 paths (1 committed, 0 staged, 5 unstaged and 27 untracked). Reviewed 31 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-253d04316f2bb3619aa48ce31f2968484170aba735e1bca1192b1c43d4d3013b.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.

#### Findings

- [F-01][P2] internal/tuipreview/run.go:53 — Initial binary can miss a save. Save B after go run compiled A but before Run takes the first source fingerprint. The worker associates B with A and ignores B indefinitely, even if B does not compile. RC-01. The initial executable has no verified pre-build source identity. Checked Run, watcher.poll/current, supervise/adoption and TestLatestBuild. Later builds check their starting revision. The initial scan is the only scan taken after the corresponding build.
- [F-02][P2] internal/tuipreview/controller.go:77 — Grouped menu keystrokes are dropped. The terminal delivers /approval as a single KeyRunes message followed by a space and highlight. The menu does not open and the space may start playback. RC-02. Shortcut dispatch treats a group of ordinary runes as a single control. Checked Bubble Tea v1.3.10 key.go:665–704, Update, control and menuKey. The input decoder groups consecutive ordinary runes. The open menu processes slices but control compares the whole string. Bracketed paste is distinct.
- [F-03][P2] internal/tui/preview_forms.go:63 — Run-owned overlays appear idle. Select approval, plan or question with the activity status line visible. The transcript lacks a submitted prompt and the status says idle. Formal Plan appears off during review and after cancellation. RC-03. A form message is injected without the run or mode that produced it. Checked formPreviews, cmd/vulpine/tui_runtime.go:582–598, model.go:1429–1452,2177,2357 and view.go:1891. Ordinary submit_plan is mounted for a Formal Plan run. Approval and question share the idle seed. Permissions and effort are local. The original comparison used the same idle state.
- [F-04][P2] internal/tui/preview_forms.go:105 — Appearance changes break semantic replay. Change the rewind cursor glyph or visible Restore wording while inspecting rewind/conversation. Replay stops before the chosen step even though the selector still reaches it. RC-04. The checkpoint compares presentation strings instead of semantic selection. Checked rewindShows, selector/model.go:49–105, selector/view.go:56,116, preview_connections.go:36,68. ANSI stripping still leaves the glyph and wording. Other affected comparisons include literal cancellation statuses in account flows.
- [F-05][P2] internal/tui/preview_connections.go:32 — Sign-in bypasses account selection. Choose the ChatGPT option in the sign-in sequence. A user cannot inspect the ordinary saved or new account choice or the authorized model list with usage details. RC-05. The provider seed requests authorization directly and omits distinct account results. Checked cmd/vulpine/connections.go:127–141,575–586,626–628, connection_dialog.go:145 and all connection fixtures. The ordinary accounts result includes a new-account option even without saved accounts. The general model list is a separate state.
- [F-06][P2] internal/tui/preview_forms.go:87 — Question review is absent. Search the catalog for checkbox selections, question tabs or the answer review screen. The distinct layouts cannot be reached because the only question submits immediately. RC-06. A single question cannot activate the multi-question review path. Checked askform.go:65–73,218–253,314–349,379–433,451–469, all question seeds and the published inventory. The ordinary form renders tabs and answer review only with multiple questions. Existing inventory tests check listed scenes only.
- [F-07][P3] internal/tui/preview.go:124 — New user startup lacks the ordinary setup reason. Start with no configured providers or credentials. The setup entry has different text and wrapping from the ordinary new-user screen. RC-07. The disconnected configuration omits ConnectionHint. Checked cmd/vulpine/discovery.go:45–70, cmd/vulpine/main.go:152, model.go:475–477 and TestPreviewMatchesOrdinaryModel. Discovery returns No models available. The old comparator omitted the reason on both sides. All disconnected scenes use that seed.
- [F-08][P3] internal/tuipreview/run.go:176 — Interrupted builds can leave compiler scratch data. Quit or time out after go build has created its work directory. The instance cleans the executable but can leave a go-build directory. One empty directory remained in the isolated exit test. RC-08. Only the binary destination is private. Forced tree termination bypasses Go cleanup. Checked withInstance, showTerminal, runBuild, processtree/tree_unix.go:143–148,192–201, lifecycle and cancellation tests. The compiler inherits its temp location. Normal Go exit performs cleanup. The cancellation path uses SIGKILL and the owner cleans only its private root.
- [F-09][P3] internal/tuipreview/build.go:78 — New embedded file changes are missed. Add a go:embed input such as internal/tui/prompt.txt and then edit or recreate only that input. The updated content or a correction to a missing-file error can remain invisible until another Go edit. RC-09. Asset filtering hardcodes the two original embed directories. Checked revision, buildInput, TestBuildInputs and current embed declarations in tui and packageconfig. The suffix filter skips prompt.txt outside the hardcoded directories. Directory filtering separately affects embedded testdata.
- [F-10][P3] internal/tuipreview/run.go:195 — Reload loses the latest terminal blur. Save while the pane is blurred and no new focus event arrives after replacement. The replacement draws the editor cursor as if the pane were focused. RC-10. The observed terminal focus is dropped during the private handoff. Checked controller.Update, newController, adoption, showTerminal, preview.go:149, model.go:559 and view.go:1647. WithReportFocus handles subsequent events. Both resumption paths carry only the selection and revision.

##### Maintenance Suggestions

- [M-01] internal/tui/preview.go:43 — Keep status examples and menu options in one ordered definition. The name list and item switch must be edited separately. Rendering silently retains defaults for a listed but unhandled example. Derive both menu options and copied status items from the same ordered definitions. A single definition connects a visible example with its contents and removes duplicate maintenance. Keep the four IDs, existing order, product default, copied slices and temporary-only behavior. PreviewStatuslines lists four IDs. PreviewScene.start separately dispatches the non-default item lists at lines 140–147. Affected files include internal/tui/preview.go, internal/tui/preview_test.go.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. The controller uses real production rendering and synthetic external events. The findings identify missing interaction states and incomplete refresh, input and lifecycle behavior. Both reviewers identified the same initial revision defect. It is counted once.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/2a380f823a16f874cd27d87c061a783e/work/source. Go 1.26 used readonly module mode, package parallelism 1, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Archival Navigation

<a id="round-1-f-01"></a>

- **F-01** · Initial binary can miss a save · [Repair 1](implementation.md#repair-1)

<a id="round-1-f-02"></a>

- **F-02** · Grouped menu keystrokes are dropped · [Repair 1](implementation.md#repair-1)

<a id="round-1-f-03"></a>

- **F-03** · Run-owned overlays appear idle · [Repair 1](implementation.md#repair-1)

<a id="round-1-f-04"></a>

- **F-04** · Appearance changes break semantic replay · [Repair 1](implementation.md#repair-1)

<a id="round-1-f-05"></a>

- **F-05** · Sign-in bypasses account selection · [Repair 1](implementation.md#repair-1)

<a id="round-1-f-06"></a>

- **F-06** · Question review is absent · [Repair 1](implementation.md#repair-1)

<a id="round-1-f-07"></a>

- **F-07** · New user startup lacks the ordinary setup reason · [Repair 1](implementation.md#repair-1)

<a id="round-1-f-08"></a>

- **F-08** · Interrupted builds can leave compiler scratch data · [Repair 1](implementation.md#repair-1)

<a id="round-1-f-09"></a>

- **F-09** · New embedded file changes are missed · [Repair 1](implementation.md#repair-1)

<a id="round-1-f-10"></a>

- **F-10** · Reload loses the latest terminal blur · [Repair 1](implementation.md#repair-1)

<a id="round-1-m-01"></a>

- **M-01** · Keep status examples and menu options in one ordered definition · [Repair 1](implementation.md#repair-1)

- **Later review** · [Round 2](#round-2)

<a id="round-2"></a>

### Round 2 — incremental review

- **Scope** · incremental from sha256:253d04316f2bb3619aa48ce31f2968484170aba735e1bca1192b1c43d4d3013b
- **Reviewed state** · sha256:b1a277f72b457d91d0e7957979a3b513a3113b476a85838ca54ecea8a897cda0
- **Verdict** · FAIL
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview --incremental-from sha256:253d04316f2bb3619aa48ce31f2968484170aba735e1bca1192b1c43d4d3013b` with preview_primary_2 and preview_specialist_2
- **Implementation context** · [Repair 1](implementation.md#repair-1)

#### Formal Report

#### Verdict

**FAIL** — Seven actionable replay, visibility, input coverage and lifecycle issues require correction.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0f2cc066c0388022e445d5f800a550ace4757612. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is incremental since sha256:253d04316f2bb3619aa48ce31f2968484170aba735e1bca1192b1c43d4d3013b. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:b1a277f72b457d91d0e7957979a3b513a3113b476a85838ca54ecea8a897cda0 includes 34 paths (1 committed, 0 staged, 6 unstaged and 27 untracked). Reviewed 32 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-b1a277f72b457d91d0e7957979a3b513a3113b476a85838ca54ecea8a897cda0.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.
- The delta covers 12 paths. The integration partition affects every retained item and all six contracts. No coverage was carried forward.
- Incoming checks covered R1-O-01, R1-O-02, R1-O-03, R1-O-04, R1-O-05, R1-O-06, R1-O-07, R1-O-08, R1-O-09, R1-O-10. 7 verified against this target.

#### Findings

- [F-01][P2] internal/tuipreview/build.go:57 — Valid local sources and conditional assets can remain invisible. Import assets/theme.go with an embedded palette, or enable a tagged embed using GOFLAGS, then edit only the asset. The worker can keep the old palette after a change or deletion. RC-01. Source selection infers build inputs using a fixed top-level allowlist and default build tags. Checked revision, buildInput, build.ImportDir, sourceWatcher, watcher.initial and adoption. The root filter skips the package and Go build.Default lacks custom BuildTags. Initial checks, polls and handoff share revision. Existing tests cover default source roots.
- [F-02][P3] internal/tuipreview/controller.go:58 — A replacement can override a delivered quit. Deliver q or Ctrl+C and a replacement before Bubble Tea dispatches the asynchronous QuitMsg, in either order. The supervisor can start another worker after the user requested exit. RC-02. The controller records replacement but retains no terminal exit decision. Checked controller.Update and control, run.go:111–132 and 180–207, worker_darwin.go:38–42, Bubble Tea command dispatch. Both keyboard exits leave the candidate revision intact. Parent cancellation already suppresses a replacement independently.
- [F-03][P3] internal/tui/preview_forms.go:101 — Approval shows the wrong Bash action. Inspect the approval request for go test ./... or cancel the form. The prompt says $ run a shell command and the denial records the wrong action. RC-03. The approval fixture and comparison independently repeat the same placeholder action. Checked tools/permission.go:71, permission/policy.go:54, interactionruntime/adapters.go:114, approval_form.go:168–173, model.go:1469, preview_test.go:244. The production action carries the bash prefix and command. Rendering removes the prefix. Permission denial also consumes Action.
- [F-04][P2] internal/tuipreview/controller.go:189 — Notices can hide the entire reached frame. Select login highlight at 22×6. The warning from the actual picker is overwritten and the menu truncates the failed step and recovery reason despite free rows. RC-04. Notices overwrite from row zero while the menu enforces a separate one-line cap. Checked controller.View and menuView, preview.go:87–90, view.go:183, TestPreviewBlockedPicker and TestShortMenuShowsPhysicalSizeAndSelection. A one-line picker recovery message leaves five spare rows. STALE and replay share the overlay. The short-menu test checks only the choice.
- [F-05][P2] internal/tui/preview_connections.go:14 — Synthetic completions can hide a wrong handler outcome. Make the chooser request row zero despite highlighting the second model. Replay can report sample-large even when the actual handler requested the first model. RC-05. The fixture checks a pending state and injects the expected completion without validating the originating request. Checked connection_dialog.go:69–145 and 270, previewConnection, model and account sequences. The model handler checks sequence and active request only. Reuse and new-account waits have identical flags.
- [F-06][P3] internal/tui/preview.go:62 — Distinct editor and connection layouts lack examples. Search for queued messages, a collapsed paste, shell input mode or visible custom provider fields. Developers cannot inspect those production layouts through the available preset controls. RC-06. Representative seeds omit reachable rendering branches. Checked model.go:1725–1734 and 2314, view.go:1378–1417 and 1659–1710, connection_dialog.go:303–309 and 344–352, guide inventory. Inline newlines do not activate paste summary. A running transcript alone lacks queue overflow, and masked API credentials do not show a plain URL field.
- [F-07][P3] internal/tui/preview_forms.go:27 — Escape can conceal an incorrect completion. Return askDoneMsg from the approval closure after marking the form done. Normal dispatch would retain the approval, while the preview incorrectly clears it. RC-07. Local cancellation replaces the returned command with an assumed completion. Checked cancelForm, approval, permission, plan, question and effort closures, model.go:691–733 and 1413–1475. All five handlers return local completion commands. A non-nil command and done state alone do not establish message type or lifetime.

##### Maintenance Suggestions

- [M-01] internal/tui/preview.go:147 — Check initial setup guidance against real discovery. The independent fixture and comparison repeat the same empty-installation wording. An ordinary discovery change alone would leave the comparison green. Use an isolated empty-installation discovery result as the parity reference. The preview comparison detects a real startup wording change. Keep empty and unusable provider reasons distinct. Preserve imports and avoid discovery from a live preview. cmd/vulpine/discovery.go:45 sets the empty reason. internal/tui/preview_test.go:207 and preview.go:147 each supply it independently. Affected files include internal/tui/preview.go, internal/tui/preview_test.go, cmd/vulpine/discovery.go, cmd/vulpine/discovery_test.go.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. The two reviewers verified seven incoming obligations and kept three open. The primary verified default embed patterns. The specialist identified remaining input gaps in other packages and tagged files. Both verified the ordered status definition. The new maintenance item concerns independent startup evidence.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/c35bd1eddd474f791fdb5231e1557d0e/work/source. Go 1.26 used readonly module mode, package parallelism 3, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

Seven of ten incoming checks were verified. [R1 F-04](#round-1-f-04) and [R1 F-05](#round-1-f-05) remain open for completion identity. [R1 F-09](#round-1-f-09) remains open for tagged assets and local packages. Both reviewers verified [R1 M-01](#round-1-m-01).

#### Archival Navigation

<a id="round-2-f-01"></a>

- **F-01** · Valid local sources and conditional assets can remain invisible · [Repair 2](implementation.md#repair-2)

<a id="round-2-f-02"></a>

- **F-02** · A replacement can override a delivered quit · [Repair 2](implementation.md#repair-2)

<a id="round-2-f-03"></a>

- **F-03** · Approval shows the wrong Bash action · [Repair 2](implementation.md#repair-2)

<a id="round-2-f-04"></a>

- **F-04** · Notices can hide the entire reached frame · [Repair 2](implementation.md#repair-2)

<a id="round-2-f-05"></a>

- **F-05** · Synthetic completions can hide a wrong handler outcome · [Repair 2](implementation.md#repair-2)

<a id="round-2-f-06"></a>

- **F-06** · Distinct editor and connection layouts lack examples · [Repair 2](implementation.md#repair-2)

<a id="round-2-f-07"></a>

- **F-07** · Escape can conceal an incorrect completion · [Repair 2](implementation.md#repair-2)

<a id="round-2-m-01"></a>

- **M-01** · Check initial setup guidance against real discovery · [Repair 2](implementation.md#repair-2)

- **Later review** · [Round 3](#round-3)

<a id="round-3"></a>

### Round 3 — incremental review

- **Scope** · incremental from sha256:b1a277f72b457d91d0e7957979a3b513a3113b476a85838ca54ecea8a897cda0
- **Reviewed state** · sha256:7e42872d0a70b2719f1b72d7d39fcf75adf2b50ef8d2aa53d4514222d6eab3a9
- **Verdict** · FAIL
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview --incremental-from sha256:b1a277f72b457d91d0e7957979a3b513a3113b476a85838ca54ecea8a897cda0` with preview_primary_3 and preview_specialist_3
- **Implementation context** · [Repair 2](implementation.md#repair-2)

#### Formal Report

#### Verdict

**FAIL** — Four defects remain in replay identity, short-pane diagnostics and coverage.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0f2cc066c0388022e445d5f800a550ace4757612. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is incremental since sha256:b1a277f72b457d91d0e7957979a3b513a3113b476a85838ca54ecea8a897cda0. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:7e42872d0a70b2719f1b72d7d39fcf75adf2b50ef8d2aa53d4514222d6eab3a9 includes 36 paths (1 committed, 0 staged, 8 unstaged and 27 untracked). Reviewed 34 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-7e42872d0a70b2719f1b72d7d39fcf75adf2b50ef8d2aa53d4514222d6eab3a9.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.
- The delta covers 13 paths. The integration partition affects every retained item and all six contracts. No coverage was carried forward.
- Incoming checks covered R2-O-01, R2-O-02, R2-O-03, R2-O-04, R2-O-05, R2-O-06, R2-O-07, R1-O-04, R1-O-05, R1-O-09. 7 verified against this target.

#### Findings

- [F-01][P3] internal/tui/preview_forms.go:85 — Uncorrelated cancellations can appear successful. Return a completion of the expected type with a missing request lifetime from a question, plan or approval form. Production ignores the completion, but the preview clears the form and reports success. RC-01. The fixture leaves lifetime nil even though the real incoming requests always carry an identity. Checked preview_forms.go:85,111–113,130, asker.go, permission_bridge.go, plan_reviewer.go, model.go:696–724 and all local completion handlers. TestLocalCancellationIdentity substitutes the wrong type. Equal nil channels make same-type omissions invisible. Permissions and effort carry no such identity.
- [F-02][P2] internal/tuipreview/controller.go:204 — Oversized frames crop the diagnostic. Trigger a failed replay or send a failed build notice in a short 80×6 pane where the ordinary view exceeds its height. The terminal may show only the bottom rows and hide the stale or stopped indication entirely. RC-02. The notice is overlaid before the terminal renderer drops the rows above the visible viewport. Checked controller.View, Model.contentDimensions, view.go:1622, Bubble Tea v1.3.10 standard_renderer.go:186–187. The production transcript retains at least one row. Bubble Tea takes the last height rows. Short frames already retain their warnings. STALE and Replay use the same overlay.
- [F-03][P3] internal/tui/preview_connections.go:55 — The logout example lacks a login identity. Inspect logout while the handler strips a login identity from the request. The example still reports removal with a request rejected by normal logout. RC-03. The simulated forget action identifies only a provider, not a saved login. Checked cmd/vulpine/connections.go:287–300,536,588, preview_connections.go:55,144–147, requestConnection and related choice predicates. The runtime requires an account or a key reference with snapshot. The saved-account path can use a synthetic account ID.
- [F-04][P3] internal/tui/preview.go:295 — No scenario argument editor is available. Inspect the argument editor for an installed scenario entry. Its two guide rows, special footer and changed editor geometry cannot be inspected. RC-04. The fixture supplies no scenario catalog or selected entry. Checked cmd/vulpine/tui_runtime.go:747, scenarios.go:56,127, model.go:2204,2287, view.go:1427–1443,1533,1606,1631,1900. Existing slash, paste, shell and selection sequences do not set pendingScenario or drive the argument guide.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. Seven incoming obligations were verified. The lifetime issue was reported independently by both reviewers and is counted once. Short product frames and ordinary account selection work. Oversized frames and logout still have gaps. Ordinary empty-installation discovery now checks preview startup independently.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/902b75e7668266264b23aaeb9fb6c0f3/work/source. Go 1.26 used readonly module mode, parallelism 3 for the initial checks, 1 for the ordinary retry and 2 for race detection, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- The first go test ./... exited 1. The unchanged internal/tools TestRunBashCommandContextCancelStopsInfiniteOutput exceeded its 500 ms bound. No selected path changes that runner. `go test ./internal/tools -run ^TestRunBashCommandContextCancelStopsInfiniteOutput$ -count=3` exited 0. A serial retry passed with unchanged sources and deadlines.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

The review verified all three remaining checks from [Round 1](#round-1) and four from [Round 2](#round-2). The remaining checks concern correlated form replies, visible diagnostics and logout identity. Both reviewers confirmed [Round 2 M-01](#round-2-m-01).

#### Archival Navigation

<a id="round-3-f-01"></a>

- **F-01** · Uncorrelated cancellations can appear successful · [Repair 3](implementation.md#repair-3)

<a id="round-3-f-02"></a>

- **F-02** · Oversized frames crop the diagnostic · [Repair 3](implementation.md#repair-3)

<a id="round-3-f-03"></a>

- **F-03** · The logout example lacks a login identity · [Repair 3](implementation.md#repair-3)

<a id="round-3-f-04"></a>

- **F-04** · No scenario argument editor is available · [Repair 3](implementation.md#repair-3)

- **Later review** · [Round 4](#round-4)

<a id="round-4"></a>

### Round 4 — incremental review

- **Scope** · incremental from sha256:7e42872d0a70b2719f1b72d7d39fcf75adf2b50ef8d2aa53d4514222d6eab3a9
- **Reviewed state** · sha256:61372f793e3eefe1e0f32711b3f5b958ab86f48fb08e0dc4c086e0caecc2f361
- **Verdict** · FAIL
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview --incremental-from sha256:7e42872d0a70b2719f1b72d7d39fcf75adf2b50ef8d2aa53d4514222d6eab3a9` with preview_primary_4 and preview_specialist_4
- **Implementation context** · [Repair 3](implementation.md#repair-3)

#### Formal Report

#### Verdict

**FAIL** — The cursor demonstration and source link monitoring need correction.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is incremental since sha256:7e42872d0a70b2719f1b72d7d39fcf75adf2b50ef8d2aa53d4514222d6eab3a9. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:61372f793e3eefe1e0f32711b3f5b958ab86f48fb08e0dc4c086e0caecc2f361 includes 38 paths (2 committed, 0 staged, 8 unstaged and 28 untracked). Reviewed 36 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-61372f793e3eefe1e0f32711b3f5b958ab86f48fb08e0dc4c086e0caecc2f361.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.
- The delta covers 9 paths. The integration partition affects every retained item and all six contracts. No coverage was carried forward.
- Incoming checks covered R3-O-01, R3-O-02, R3-O-03, R3-O-04, R2-O-04, R2-O-05, R2-O-07. 7 verified against this target.

#### Findings

- [F-01][P3] internal/tui/preview.go:317 — A retained selection hides the demonstrated cursor. Inspect editor/cursor in a focused 120×36 color terminal. The editor does not draw the expected cursor over 入 despite the checkpoint passing. RC-01. A successful drag remains active through Ctrl+J, text insertion and cursor movement. Checked model.go:1045–1081 and 1794, view.go:1462–1466, editor steps, focused and blurred controller tests. Only the editor sequence carries a selection into the cursor demonstration. Input rendering bypasses cursor styling on selected rows. Scenario and form cursors are separate.
- [F-02][P3] internal/tuipreview/build.go:67 — A compiler-visible local source link is missed. Link internal/tui/theme.go to the in-tree regular file theme.go.in and edit the target. Go compiles different theme data but the active preview retains the old source revision. RC-02. Directory entry type is used in place of the linked source file type. Checked revision, buildInput, ordinary and embedded input walks, watcher.initial, poll, current and adoption. Every generation uses the same scan. A local go list -export probe accepted theme.go and changed its build ID after the linked input changed. Embedded links follow separate compiler restrictions. No tracked symlinks were present.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. Both reviewers verified the seven incoming obligations. Inspection of the ordinary cursor path and a separate local Go build probe established two distinct issues.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/03266570eba6dc1e10d729f150d7fea6/work/source. Go 1.26 used readonly module mode, package parallelism 2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- In a private temporary module, `go list -export -f "{{.GoFiles}} {{.BuildID}}" .` exited 0 twice. The compiler selected theme.go and produced different build IDs after a content-only edit to its in-tree link target.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

All seven remaining checks from [Round 2](#round-2) and [Round 3](#round-3) were verified against this target. The retained selection and linked file type affect distinct code paths.

#### Archival Navigation

<a id="round-4-f-01"></a>

- **F-01** · A retained selection hides the demonstrated cursor · [Repair 4](implementation.md#repair-4)

<a id="round-4-f-02"></a>

- **F-02** · A compiler-visible local source link is missed · [Repair 4](implementation.md#repair-4)

- **Later review** · [Round 5](#round-5)

<a id="round-5"></a>

### Round 5 — incremental review

- **Scope** · incremental from sha256:61372f793e3eefe1e0f32711b3f5b958ab86f48fb08e0dc4c086e0caecc2f361
- **Reviewed state** · sha256:49cef84f588bae3b65d820f4a92027f571313170cc06e0acc1c2ffc8c3615fc5
- **Verdict** · FAIL
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview --incremental-from sha256:61372f793e3eefe1e0f32711b3f5b958ab86f48fb08e0dc4c086e0caecc2f361` with preview_primary_5 and preview_specialist_5
- **Implementation context** · [Repair 4](implementation.md#repair-4)

#### Formal Report

#### Verdict

**FAIL** — Invalid source and embed entries need distinct revisions to surface errors and recover on removal.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is incremental since sha256:61372f793e3eefe1e0f32711b3f5b958ab86f48fb08e0dc4c086e0caecc2f361. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:49cef84f588bae3b65d820f4a92027f571313170cc06e0acc1c2ffc8c3615fc5 includes 38 paths (2 committed, 0 staged, 8 unstaged and 28 untracked). Reviewed 36 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-49cef84f588bae3b65d820f4a92027f571313170cc06e0acc1c2ffc8c3615fc5.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.
- The delta covers 5 paths. The integration partition affects every retained item and all six contracts. No coverage was carried forward.
- Incoming checks covered R4-O-01, R4-O-02. 1 verified against this target.

#### Findings

- [F-01][P2] internal/tuipreview/build.go:94 — Removing a dangling source link cannot clear a stale build. Delete the target of a valid optional theme.go link, then remove the link after compilation fails. The revision matches the failed baseline and recovery is skipped. Adding a dangling link alone also misses the diagnostic. RC-01. Unresolvable source links and absent entries have the same revision. Checked localSource, source walk, ctx.OpenFile, watcher.initial, poll, current, adoption, TestLinkedSource. Go build exited 0, 1 and 0 for absent, dangling and removed states. On failure poll saves the baseline. Regular local targets, retargeting, restoration and external content exclusion have separate tests.
- [F-02][P2] internal/tuipreview/build.go:169 — Changes to embed validity can leave the previous revision intact. Add assets/go.mod beside the embedded font, or add a directly matched link or empty directory to a wildcard with another regular match. Rejected builds may go unnoticed. Deleting the offending entry can leave the preview stale. RC-02. Matching file contents omit module boundaries and directly matched irregular or empty entries. Checked source and embed walks, embedMatch, snapshot_html.go:17, TestEmbeddedInputs, TestModuleInputs. Go rejected a nested module at a literal asset path, a directly matched symlink and an empty wildcard directory. The same inputs compiled after removal. The wildcard case uses a new package fixture.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. The cursor check passed. Removal of an unresolved link remains open. Two issues affect REQ-006 and REQ-007.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/6786da98a4c8553cfaa82bf0440d2ddf/work/source. Go 1.26 used readonly module mode, package parallelism 2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- In disposable modules, `go build -buildvcs=false -o run-me .` rejected a dangling source link, an embedded file across a module boundary and wildcard matches against a link or empty directory. Builds succeeded after removal.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

The focused and blurred cursor checks from [Round 4](#round-4) passed. Valid linked inputs were tracked, but one removal case remained open. Compiler checks distinguished this transition and identified related behavior for embedded resources.

#### Archival Navigation

<a id="round-5-f-01"></a>

- **F-01** · Removing a dangling source link cannot clear a stale build · [Repair 5](implementation.md#repair-5)

<a id="round-5-f-02"></a>

- **F-02** · Changes to embed validity can leave the previous revision intact · [Repair 5](implementation.md#repair-5)

- **Later review** · [Round 6](#round-6)

<a id="round-6"></a>

### Round 6 — incremental review

- **Scope** · incremental from sha256:49cef84f588bae3b65d820f4a92027f571313170cc06e0acc1c2ffc8c3615fc5
- **Reviewed state** · sha256:6a338e568f25bb4f602e4fd30e6d8330d55ec736ca0be02f038a50f60bc576db
- **Verdict** · FAIL
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview --incremental-from sha256:49cef84f588bae3b65d820f4a92027f571313170cc06e0acc1c2ffc8c3615fc5` with preview_primary_6 and preview_specialist_6
- **Implementation context** · [Repair 5](implementation.md#repair-5)

#### Formal Report

#### Verdict

**FAIL** — Two filesystem alias cases and an invalid replacement type can disrupt updates.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is incremental since sha256:49cef84f588bae3b65d820f4a92027f571313170cc06e0acc1c2ffc8c3615fc5. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:6a338e568f25bb4f602e4fd30e6d8330d55ec736ca0be02f038a50f60bc576db includes 38 paths (2 committed, 0 staged, 8 unstaged and 28 untracked). Reviewed 36 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-6a338e568f25bb4f602e4fd30e6d8330d55ec736ca0be02f038a50f60bc576db.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.
- The delta covers 2 paths. The integration partition affects every retained item and all six contracts. No coverage was carried forward.
- Incoming checks covered R5-O-01, R5-O-02, R4-O-02. 2 verified against this target.

#### Findings

- [F-01][P2] internal/tuipreview/build.go:219 — Literal asset and module lookups use a different case rule from the filesystem. On a case-insensitive macOS volume declare assets/Good.txt and edit, delete or restore assets/good.txt. The compiler output changes while the preview can retain old output or STALE. RC-01. Literal input comparison ignores equivalent filesystem names. Checked embedMatch, buildInput, snapshot_html.go:17, module markers, prerequisites. The compiler accepted the alternate spelling, changed the binary after an edit, failed on deletion and recovered after restoration. The same issue affects Go.mod. Glob matching has distinct semantics.
- [F-02][P2] internal/tuipreview/build.go:28 — An absolute path spelling can exclude a local source. Inside Repo link theme.go to the same directory addressed as repo/src.in on case-insensitive storage. Edits to the accepted file fail to refresh the running preview. RC-02. A lexical relative path is used as the sole containment check for equivalent root directories. Checked localSource, linked source lookup, embed package discovery, TestLinkedSource. Rel returned ../repo/src.in and IsLocal was false while go run observed the updated constant. Normal spelling, removal and external exclusion were checked separately.
- [F-03][P3] internal/tuipreview/build.go:264 — A successful library build can evict the preview. Rename the command package and its test package together from main to preview. The supervisor exits on an unlaunchable archive and a corrected save cannot recover the preview. RC-03. Successful compiler exit alone does not establish a runnable command. Checked sourceWatcher, initial, poll, adoption, runChild, supervisor, controller replacement. An isolated package produced an archive with mode 0644. An actual terminal replacement exited with permission denied. A mismatched test package also affects compiler success, so correcting only the test declaration after a failed rename needs coverage.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. Two incoming checks are verified. The distinct alias case keeps the in-checkout link check open. The three findings affect REQ-006 and REQ-007.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/ae5512aeaf62c5775d8e6fd397b08f6b/work/source. Go 1.26 used readonly module mode, package parallelism 2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- Isolated `go build` and `go run` probes confirmed alternate literal asset, Go.mod and checkout spellings. A non-command package produced an archive. A temporary terminal lost its worker on that archive. Running `go build -buildmode=exe` on the same non-command package rejected it. A mismatched test package failed compilation and correction restored success.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

Both invalid-input transitions from [Round 5](#round-5) passed. The original regular local link and dangling removal cases are covered. The different-spelling alias involves a separate filesystem identity check, so the broader [Round 4 link obligation](#round-4-f-02) remains open. Both reviewers independently identified the spelling issues. The specialist also identified a library accepted as an executable.

#### Archival Navigation

<a id="round-6-f-01"></a>

- **F-01** · Literal asset and module lookups use a different case rule from the filesystem · [Repair 6](implementation.md#repair-6)

<a id="round-6-f-02"></a>

- **F-02** · An absolute path spelling can exclude a local source · [Repair 6](implementation.md#repair-6)

<a id="round-6-f-03"></a>

- **F-03** · A successful library build can evict the preview · [Repair 6](implementation.md#repair-6)

- **Later review** · [Round 7](#round-7)

<a id="round-7"></a>

### Round 7 — incremental review

- **Scope** · incremental from sha256:6a338e568f25bb4f602e4fd30e6d8330d55ec736ca0be02f038a50f60bc576db
- **Reviewed state** · sha256:cf8f31c50658ed58dc59382c393d565a1fcaf5d99c76fe2b33b8403ff0c352c0
- **Verdict** · FAIL
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview --incremental-from sha256:6a338e568f25bb4f602e4fd30e6d8330d55ec736ca0be02f038a50f60bc576db` with preview_primary_7 and preview_specialist_7b
- **Implementation context** · [Repair 6](implementation.md#repair-6)

#### Formal Report

#### Verdict

**FAIL** — Failed test scans and abrupt worker shutdown require recovery.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is incremental since sha256:6a338e568f25bb4f602e4fd30e6d8330d55ec736ca0be02f038a50f60bc576db. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:cf8f31c50658ed58dc59382c393d565a1fcaf5d99c76fe2b33b8403ff0c352c0 includes 38 paths (2 committed, 0 staged, 8 unstaged and 28 untracked). Reviewed 36 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-cf8f31c50658ed58dc59382c393d565a1fcaf5d99c76fe2b33b8403ff0c352c0.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.
- The delta covers 2 paths. The integration partition affects every retained item and all six contracts. No coverage was carried forward.
- Incoming checks covered R6-O-01, R6-O-02, R6-O-03, R4-O-02. 3 verified against this target.

#### Findings

- [F-01][P3] internal/tuipreview/build.go:386 — A failed test input scan can prevent recovery. Add a self-referential loop_test.go to the command, save an ordinary source edit, then remove only the link. Go can compile again but the unchanged production revision remains stale. RC-01. A failed retry scan is represented as absence of retry work. Checked scanInputs, sourceWatcher, initial, current, poll, showTerminal, adoption. Go returned ELOOP and then succeeded on removal. Other failed pre-build test scans can lose the retry fingerprint in the same way. Normal source scan failures invalidate their baseline.
- [F-02][P2] internal/tuipreview/run.go:203 — Abrupt worker death can leave an active compiler behind. Terminate just the private terminal worker while its compiler group is active. The supervisor exits and removes the directory but the delayed compiler continues running. RC-02. Only the terminal worker owns the reload compiler group handle. Checked runChild, showTerminal, runBuild, processtree/tree_unix.go:47 and 159–168, both output slots. An attached compiler shim wrote a delayed marker after the supervisor exited. The anchor exits on input EOF without signalling surviving members. Initial builds and normal quit have explicit cancellation.
- [F-03][P2] internal/tuipreview/run.go:118 — Worker failure can leave the terminal in raw mode. Terminate a worker after it enters the alternate screen and enables mouse reporting. The supervisor returns with a hidden cursor and altered terminal settings. RC-03. Only the worker restores terminal state. Checked runChild start and wait, supervisor failure, normal quit, showTerminal, both handoff paths. A private terminal retained the alternate screen, enabled mouse and raw flags on abrupt death. Normal quit restored the primary screen, mouse settings and cursor. An unsuccessful start cannot have changed the terminal.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. All three path obligations passed. Recovery after a test scan failure remains open. The same scan issue was identified independently by both reviewers. The specialist also identified two cleanup issues.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/0ce5221e0ca18af055ca1537e0668105/work/source. Go 1.26 used readonly module mode, package parallelism 2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- A disposable `go build` rejected loop_test.go with ELOOP and succeeded after removal. In an isolated tmux instance with both build slots previously executable, a package rename displayed STALE and a two-part correction recovered. A controlled worker SIGKILL during compilation retained raw settings, alternate screen and mouse mode and allowed a delayed marker. Normal q suppressed that marker and restored interactive modes.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

The first specialist attempt (preview_specialist_7) stopped as inconclusive after a status query exposed earlier agent output. Its assessment was discarded. A fresh isolated specialist repeated the entire partition on the unchanged target. Only the completed independent components above contributed to this verdict. The broader link check from [Round 4](#round-4) and both path checks from [Round 6](#round-6) passed. The failed test-input scan is distinct from an invalid executable.

#### Archival Navigation

<a id="round-7-f-01"></a>

- **F-01** · A failed test input scan can prevent recovery · [Repair 7](implementation.md#repair-7)

<a id="round-7-f-02"></a>

- **F-02** · Abrupt worker death can leave an active compiler behind · [Repair 7](implementation.md#repair-7)

<a id="round-7-f-03"></a>

- **F-03** · Worker failure can leave the terminal in raw mode · [Repair 7](implementation.md#repair-7)

- **Later review** · [Round 8](#round-8)

<a id="round-8"></a>

### Round 8 — incremental review

- **Scope** · incremental from sha256:cf8f31c50658ed58dc59382c393d565a1fcaf5d99c76fe2b33b8403ff0c352c0
- **Reviewed state** · sha256:ac60939d369798275c721a2ac317117bfa770eea23cd6c03cf6ff76cdc6f15c8
- **Verdict** · PASS
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview --incremental-from sha256:cf8f31c50658ed58dc59382c393d565a1fcaf5d99c76fe2b33b8403ff0c352c0` with preview_primary_8 and preview_specialist_8
- **Implementation context** · [Repair 7](implementation.md#repair-7)

#### Formal Report

#### Verdict

**PASS** — All four incoming checks are verified with no admitted defects. One comment needs a maintenance update.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is incremental since sha256:cf8f31c50658ed58dc59382c393d565a1fcaf5d99c76fe2b33b8403ff0c352c0. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:ac60939d369798275c721a2ac317117bfa770eea23cd6c03cf6ff76cdc6f15c8 includes 38 paths (2 committed, 0 staged, 8 unstaged and 28 untracked). Reviewed 36 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-ac60939d369798275c721a2ac317117bfa770eea23cd6c03cf6ff76cdc6f15c8.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.
- The delta covers 6 paths. The integration partition affects every retained item and all six contracts. No coverage was carried forward.
- Incoming checks covered R7-O-01, R7-O-02, R7-O-03, R6-O-03. 4 verified against this target.

#### Findings

None.

##### Maintenance Suggestions

- [M-001] internal/tuipreview/run.go:65 — Identify the supervisor as the fallback retry owner. The fallback comment still assigns retries to the worker after the supervisor took ownership of builds. Describe how the supervisor retries from an unknown revision while the worker displays the fallback. Troubleshooting a fallback should lead directly to the current watcher owner. Preserve control flow, public behavior and the private protocol. runChild creates and starts the watcher at run.go:188–203. showTerminal displays incoming notices and does not run the compiler. Affected files include internal/tuipreview/run.go.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. The independent reviewers verified all four incoming checks on the current source, including abrupt child failure and test-only correction. The specialist separately identified a stale ownership comment.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/becf9b366f29eff2dd6dcd1a4e4d0902/work/source. Go 1.26 used readonly module mode, package parallelism 2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- The coordinator verified two occupied executable slots, an invalid output and two-step correction, removal of a failed test link, worker death during compilation, independent ordinary and preview windows and native PTY resize and refresh.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

All three checks from [Round 7](#round-7) and the remaining package correction check from [Round 6](#round-6) were independently verified. The maintenance suggestion concerns the explanation of retries and has no effect on this defect verdict.

#### Archival Navigation

<a id="round-8-m-001"></a>

- **M-001** · Identify the supervisor as the fallback retry owner · [Repair 8](implementation.md#repair-8)

- **Later review** · [Round 9](#round-9)

<a id="round-9"></a>

### Round 9 — complete review

- **Scope** · complete from origin/main
- **Reviewed state** · sha256:f3d46532551e884ec629258431c2e31ae8db1bbc551cb2d624514e76c34f21f8
- **Verdict** · FAIL
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview` with preview_primary_9 and preview_specialist_9
- **Implementation context** · [Repair 8](implementation.md#repair-8)

#### Formal Report

#### Verdict

**FAIL** — A source change reversed within one compilation can hide the need for a retry.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is complete. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:f3d46532551e884ec629258431c2e31ae8db1bbc551cb2d624514e76c34f21f8 includes 38 paths (2 committed, 0 staged, 8 unstaged and 28 untracked). Reviewed 36 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-f3d46532551e884ec629258431c2e31ae8db1bbc551cb2d624514e76c34f21f8.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.

#### Findings

- [F-01][P2] internal/tuipreview/build.go:400 — A transient source file can leave a permanently stale result. Add a Go source after the pre-build scan and remove it before the post-build scan while it is being compiled. An intermediate binary or error can become the baseline even though the file is no longer present. RC-01. Identical endpoint inventories can hide intervening directory changes during compilation. Checked source and asset walks, initial, current, poll, adoption, TestInitialBuild, TestLatestBuild, TestBrokenInputRecovery. A real compilation failed on transient.go. Its diagnostic remained after 16.2 seconds without the file. A successful intermediate build shares the check. Initial and later compiles use the same producer.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. The primary review found no defects. The specialist traced a change during compilation that violates REQ-006 and REQ-007. Both independently verified the supervisor ownership comment.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/73d7777bce67c43f3073ccfc0c001796/work/source. Go 1.26 used readonly module mode, package parallelism 2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- A disposable macOS terminal ran a real Go build while transient.go existed only between the two endpoint scans. The invalid file was removed before the compiler wrapper returned. STALE still named it after 16.2 seconds.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

Both reviewers confirmed [Round 8 M-001](#round-8-m-001). A separately verified compiler timing case affected both executable generations. The earlier readiness and adoption checks covered saves that were still visible at the next scan.

#### Archival Navigation

<a id="round-9-f-01"></a>

- **F-01** · A transient source file can leave a permanently stale result · [Repair 9](implementation.md#repair-9)

- **Later review** · [Round 10](#round-10)

<a id="round-10"></a>

### Round 10 — incremental review

- **Scope** · incremental from sha256:f3d46532551e884ec629258431c2e31ae8db1bbc551cb2d624514e76c34f21f8
- **Reviewed state** · sha256:5b93dd3bf85383b5fa9b9101c85c0e75a86be2d91a11e9ea2c016f788a4ee275
- **Verdict** · FAIL
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview --incremental-from sha256:f3d46532551e884ec629258431c2e31ae8db1bbc551cb2d624514e76c34f21f8` with preview_primary_10 and preview_specialist_10
- **Implementation context** · [Repair 9](implementation.md#repair-9)

#### Formal Report

#### Verdict

**FAIL** — Build invalidation needs narrower directory tracking and coverage of linked targets. Verbose compiler errors can lose their reason.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is incremental since sha256:f3d46532551e884ec629258431c2e31ae8db1bbc551cb2d624514e76c34f21f8. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:5b93dd3bf85383b5fa9b9101c85c0e75a86be2d91a11e9ea2c016f788a4ee275 includes 38 paths (2 committed, 0 staged, 8 unstaged and 28 untracked). Reviewed 36 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-5b93dd3bf85383b5fa9b9101c85c0e75a86be2d91a11e9ea2c016f788a4ee275.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.
- The delta covers 2 paths. The integration partition affects every retained item and all six contracts. No coverage was carried forward.
- Incoming checks covered R9-O-01. 0 verified against this target.

#### Findings

- [F-01][P2] internal/tuipreview/build.go:137 — Unrelated generated files can prevent preview startup or refresh. Create and remove output files in dist during each compile while all build inputs are stable. Every attempt can be rejected before display or correction. RC-01. The additional scan observes directory timestamps without regard to compiler relevance. Checked root and module directory handling, compile, initial, poll, TestTransientInputs. The scan includes the repository root and ordinary output directories. Recording every timestamp change keeps both publication paths retrying. The idle scratch test does not exercise concurrent writes.
- [F-02][P3] internal/tuipreview/build.go:152 — Transient linked source replacements can escape observation. Link a Go file to a target under .generated or testdata, temporarily replace it while compiling and restore it by rename. The worker can retain a temporary error or executable when the original target has returned. RC-02. The link target directory can be outside the ordinary directory walk. Checked linked source walk, testdata and hidden directories, regular and dangling targets, embed walk, initial, poll, adoption. A private terminal still showed an error after 16.22 s for a linked target that had been restored by rename. A temporary target of a dangling link has the same issue. Both reviewers traced this variant.
- [F-03][P3] internal/tuipreview/build.go:454 — Verbose compiler output can hide the actionable failure. Set GOFLAGS=-x and save a type error in the approval source. Neither the stale notice nor the menu identifies the file, line or error. RC-03. The build log and display both keep only the beginning of the diagnostic. Checked buildLog.Write, runChild, diagnostic, menu paging, TestLatestBuild. The real command emitted 69,515 bytes with the undefined name at offset 69,501. The existing oversized test puts the error first. Both orders require bounded handling.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. The primary and specialist independently traced transient linked targets. The primary also identified output-directory churn. The specialist confirmed a diagnostic limitation. REQ-001, REQ-006 and REQ-007 are affected.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/96081085d29963bfdde8fabff102aecf/work/source. Go 1.26 used readonly module mode, package parallelism 2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- In disposable projects, a restored source link target left a diagnostic after 16.22 seconds. A verbose `go build` of the preview failed on a type error near the end of 69,515 bytes of output.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

The previously demonstrated transient source and embedded assets passed, but the [Round 9](#round-9) check remains open for target directories skipped by the ordinary module walk. Both reviewers identified that case. The other concerns are directory churn and loss of late error text.

#### Archival Navigation

<a id="round-10-f-01"></a>

- **F-01** · Unrelated generated files can prevent preview startup or refresh · [Repair 10](implementation.md#repair-10)

<a id="round-10-f-02"></a>

- **F-02** · Transient linked source replacements can escape observation · [Repair 10](implementation.md#repair-10)

<a id="round-10-f-03"></a>

- **F-03** · Verbose compiler output can hide the actionable failure · [Repair 10](implementation.md#repair-10)

- **Later review** · [Round 11](#round-11)

<a id="round-11"></a>

### Round 11 — incremental review

- **Scope** · incremental from sha256:5b93dd3bf85383b5fa9b9101c85c0e75a86be2d91a11e9ea2c016f788a4ee275
- **Reviewed state** · sha256:adcf29b815cca53d468395f3a7bbcfe4d4114a022390aada2f43d11d8a1b6c26
- **Verdict** · FAIL
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview --incremental-from sha256:5b93dd3bf85383b5fa9b9101c85c0e75a86be2d91a11e9ea2c016f788a4ee275` with preview_primary_11 and preview_specialist_11
- **Implementation context** · [Repair 10](implementation.md#repair-10)

#### Formal Report

#### Verdict

**FAIL** — Two build consistency defects remain under concurrent edits.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is incremental since sha256:5b93dd3bf85383b5fa9b9101c85c0e75a86be2d91a11e9ea2c016f788a4ee275. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:adcf29b815cca53d468395f3a7bbcfe4d4114a022390aada2f43d11d8a1b6c26 includes 38 paths (2 committed, 0 staged, 8 unstaged and 28 untracked). Reviewed 36 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-adcf29b815cca53d468395f3a7bbcfe4d4114a022390aada2f43d11d8a1b6c26.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.
- The delta covers 3 paths. The integration partition affects every retained item and all six contracts. No coverage was carried forward.
- Incoming checks covered R10-O-01, R10-O-02, R10-O-03, R9-O-01. 2 verified against this target.

#### Findings

- [F-01][P2] internal/tuipreview/build.go:289 — A linked source can restore output-driven build starvation. Link internal/tui/theme.go to ../../theme.in while another process continually creates and removes editor.tmp at the root. Every compile can be discarded, suppressing startup, corrected output or diagnostics. RC-01. Whole-directory activity is treated as evidence of a change to a single watched target. Checked observeTargets, observeDirectory, link creation, missing ancestors, dist targets, startup, poll. Both reviewers found this case. In an isolated terminal the old label remained after 19 seconds of root churn. It changed after the writer stopped. Links into an output directory and missing ancestors share the problem.
- [F-02][P2] internal/tuipreview/build.go:143 — A transient first source file or module descriptor can change the accepted result. Save an import of a new local package. Provide its only source during compilation and remove it before the compiler returns. The preview can adopt a binary that no longer builds. A transient go.work can leave a permanent error instead. RC-02. Matching endpoint inventories fail to establish compiler inputs outside currently recognized directories. Checked buildInput, source and embed walks, compile, initial, retryIdentity, poll, adoption, TestTransientInputs. Both reviewers traced the existing-package assumption. In a real terminal the new label appeared but a fresh build failed for the missing import. An already removed go.work left STALE after 12.35 s. Existing-package and covered asset cases pass.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. Both reviewers reported the same two P2 defects. Linked target observation and late diagnostics were independently verified. The output activity and transient input checks remain open under REQ-001, REQ-006 and REQ-007.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/f45de8e9f20a686758ef0c8fa07322cf/work/source. Go 1.26 used readonly module mode, package parallelism 2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- In disposable macOS terminals a transient new package was adopted although a subsequent ordinary build failed. A removed go.work still produced STALE. With a source link to the root, concurrent output writing prevented a change for 19 seconds. Stopping the writer allowed the change to appear at 20.5 seconds.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

Both independent reviewers reported the same two findings. The target-directory and diagnostic checks from [Round 10](#round-10) passed. The unrelated-output check remains open for combined links and directory writes. The [Round 9 transient-input check](#round-9-f-01) remains open after two verified repair sets. The compiler can consume an input that neither endpoint inventory contains.

#### Archival Navigation

<a id="round-11-f-01"></a>

- **F-01** · A linked source can restore output-driven build starvation · [Repair 11](implementation.md#repair-11)

<a id="round-11-f-02"></a>

- **F-02** · A transient first source file or module descriptor can change the accepted result · [Repair 11](implementation.md#repair-11)

- **Later review** · [Round 12](#round-12)

<a id="round-12"></a>

### Round 12 — incremental review

- **Scope** · incremental from sha256:adcf29b815cca53d468395f3a7bbcfe4d4114a022390aada2f43d11d8a1b6c26
- **Reviewed state** · sha256:a7b8516a448f054370b73a5bb808d192d95466e3726295000c01f513c9cd1299
- **Verdict** · FAIL
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview --incremental-from sha256:adcf29b815cca53d468395f3a7bbcfe4d4114a022390aada2f43d11d8a1b6c26` with preview_primary_12 and preview_specialist_12
- **Implementation context** · [Repair 11](implementation.md#repair-11)

#### Formal Report

#### Verdict

**FAIL** — Three consistency and progress defects remain in private builds.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is incremental since sha256:adcf29b815cca53d468395f3a7bbcfe4d4114a022390aada2f43d11d8a1b6c26. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:a7b8516a448f054370b73a5bb808d192d95466e3726295000c01f513c9cd1299 includes 39 paths (2 committed, 0 staged, 8 unstaged and 29 untracked). Reviewed 37 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-a7b8516a448f054370b73a5bb808d192d95466e3726295000c01f513c9cd1299.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.
- The delta covers 14 paths. The integration partition affects every retained item and all six contracts. No coverage was carried forward.
- Incoming checks covered R11-O-01, R11-O-02, R10-O-01, R9-O-01. 0 verified against this target.

#### Findings

- [F-01][P2] internal/tuipreview/build.go:320 — Captured inputs can be published under a different revision. After the outer scan, insert a temporary source before snapshot capture. Keep it through the full post-build check, then remove it before the ordinary revision check. The wrong binary can remain active. A stale diagnostic may also persist after the source or a conflicting test has been removed. RC-01. The revision and failure retry identities come from scans outside the captured input set. Checked watcher.compile, initial, poll, buildSnapshot, retryIdentity, current, adoption, TestTransientInputs, TestRequireExecutable. Both reviewers traced this through initial and reload paths for source, workspace and embedded inputs. The specialist traced the test-only failure variant. Disposable compiler probes for brief.go and brief_test.go each gave one stale error and no further attempt in six polls.
- [F-02][P2] internal/tuipreview/build.go:112 — Unrelated disappearing directories can abort scans. Remove an empty output directory after its parent is listed and before descent. Repeated ENOENT aborts can suppress initial display, updates and corrected diagnostics during output activity. RC-02. The input walk treats vanished directory entries as persistent scan failures. Checked source and embed walks, marker checks, poll, initial, buildSnapshot, handoff, TestBuildDirectoryActivity. The specialist identified this variant beyond regular file writes. Creating and removing 75 empty dist subdirectories caused 62 of 100 revision scans in a disposable checkout to fail.
- [F-03][P2] internal/tuipreview/snapshot.go:133 — Absolute checkout references in go.work prevent private builds. Reference the current checkout as the only module with an absolute use path in a root go.work. Ordinary go run works, but every subsequent private build fails because the copied command lies outside the named module. RC-03. Relocating the workspace file retains its absolute reference to the original checkout. Checked sourceSnapshot.write, sourceSnapshot.compile, buildInput, TestSnapshotBuildPath, relative use, GOWORK=off. Both reviewers identified the case. A real Go 1.26 build succeeded in the original module and rejected its copy as outside the workspace. This affects the documented single-module checkout.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. The compiler now reads private copies and tolerates unrelated file traffic. REQ-001, REQ-006 and REQ-007 still have failing cases spanning capture, directory removal and an absolute checkout reference.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/a8fef8c8f769bd34bbc591dafbce8441/work/source. Go 1.26 used readonly module mode, package parallelism 2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- With disposable source and a compiler shim, a temporary source or conflicting test spanning capture and verification left a stale result. Repeated removal of empty output directories failed 62 of 100 scans. A root go.work with an absolute reference to the checkout failed only in the copied module. In a macOS terminal a file existing only inside compilation was safely ignored, and ordinary file churn allowed an update in 6.30 s.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

The primary and specialist independently identified the revision and workspace failures. The specialist added a directory removal case. The coordinator confirmed that case and kept the related obligations open despite successful checks for ordinary file traffic. The workspace problem blocks every preview update in an affected checkout, so the combined priority is P2. The private copy resolves the original compiler-only examples. This target still needs a single source identity from capture through adoption.

#### Archival Navigation

<a id="round-12-f-01"></a>

- **F-01** · Captured inputs can be published under a different revision · [Repair 12](implementation.md#repair-12)

<a id="round-12-f-02"></a>

- **F-02** · Unrelated disappearing directories can abort scans · [Repair 12](implementation.md#repair-12)

<a id="round-12-f-03"></a>

- **F-03** · Absolute checkout references in go.work prevent private builds · [Repair 12](implementation.md#repair-12)

- **Later review** · [Round 13](#round-13)

<a id="round-13"></a>

### Round 13 — incremental review

- **Scope** · incremental from sha256:a7b8516a448f054370b73a5bb808d192d95466e3726295000c01f513c9cd1299
- **Reviewed state** · sha256:fcea63f5c4193419ef5ea2949aecf1890e70e841ed8edf3cd67a9e0d4ff11972
- **Verdict** · FAIL
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview --incremental-from sha256:a7b8516a448f054370b73a5bb808d192d95466e3726295000c01f513c9cd1299` with preview_primary_13 and preview_specialist_13
- **Implementation context** · [Repair 12](implementation.md#repair-12)

#### Formal Report

#### Verdict

**FAIL** — Relocating a workspace can conceal invalid duplicate module references.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is incremental since sha256:a7b8516a448f054370b73a5bb808d192d95466e3726295000c01f513c9cd1299. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:fcea63f5c4193419ef5ea2949aecf1890e70e841ed8edf3cd67a9e0d4ff11972 includes 39 paths (2 committed, 0 staged, 8 unstaged and 29 untracked). Reviewed 37 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-fcea63f5c4193419ef5ea2949aecf1890e70e841ed8edf3cd67a9e0d4ff11972.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.
- The delta covers 3 paths. The integration partition affects every retained item and all six contracts. No coverage was carried forward.
- Incoming checks covered R12-O-01, R12-O-02, R12-O-03, R11-O-01, R11-O-02, R10-O-01, R9-O-01. 6 verified against this target.

#### Findings

- [F-01][P3] internal/tuipreview/snapshot.go:180 — Workspace relocation silently repairs duplicate module entries. While a preview is open, save a go.work listing the same checkout through use . and an absolute or relative alias. The private build succeeds on an invalid workspace and omits the required stale diagnostic. RC-01. Dropping the alias and upserting the dot entry collapses the duplicate. Checked relocateWorkspace, sourceSnapshot.compile, watcher.compile, watcher.poll, supervise, TestSnapshotAbsoluteWorkspace. Both reviewers identified the issue. Go 1.26 rejected duplicate entries using an absolute path, ../original, ./. or two identical absolute names. Applying the relocation flags yielded a successful private build in each case. Initial and later builds share the helper. Disabled workspaces bypass it.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. Six incoming checks passed, including captured source and retry identity, directory churn and transient inputs. The duplicate workspace error remains under REQ-006 and REQ-007.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/9d515404efc888cf0aeac18f1155419d/work/source. Go 1.26 used readonly module mode, package parallelism 2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- Ordinary Go rejected the duplicate workspace entries in four isolated examples. The helper's edit flags removed the duplicate and the copy built. A macOS terminal also updated with a single absolute checkout reference and concurrent removal of temporary directories. The workspace stayed intact.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

Both isolated reviewers identified the same duplicate workspace problem. All six other incoming checks were verified, including the transient source and directory activity cases.

#### Archival Navigation

<a id="round-13-f-01"></a>

- **F-01** · Workspace relocation silently repairs duplicate module entries · [Repair 13](implementation.md#repair-13)

- **Later review** · [Round 14](#round-14)

<a id="round-14"></a>

### Round 14 — incremental review

- **Scope** · incremental from sha256:fcea63f5c4193419ef5ea2949aecf1890e70e841ed8edf3cd67a9e0d4ff11972
- **Reviewed state** · sha256:43562a0829aabf2819f3d49206a76e4cb46b83b2f4d1f55a2fd3662e45f8fced
- **Verdict** · PASS
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview --incremental-from sha256:fcea63f5c4193419ef5ea2949aecf1890e70e841ed8edf3cd67a9e0d4ff11972` with preview_primary_14 and preview_specialist_14
- **Implementation context** · [Repair 13](implementation.md#repair-13)

#### Formal Report

#### Verdict

**PASS** — Both workspace checks passed. The incremental result requires a fresh complete review.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is incremental since sha256:fcea63f5c4193419ef5ea2949aecf1890e70e841ed8edf3cd67a9e0d4ff11972. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:43562a0829aabf2819f3d49206a76e4cb46b83b2f4d1f55a2fd3662e45f8fced includes 39 paths (2 committed, 0 staged, 8 unstaged and 29 untracked). Reviewed 37 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-43562a0829aabf2819f3d49206a76e4cb46b83b2f4d1f55a2fd3662e45f8fced.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.
- The delta covers 2 paths. The integration partition affects every retained item and all six contracts. No coverage was carried forward.
- Incoming checks covered R13-O-01, R12-O-03. 2 verified against this target.

#### Findings

None.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. Both reviewers verified the two incoming checks with no additional findings. All six affected contracts were assessed without carrying prior coverage.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/18e8c94315c8749f9332c7f593379f88/work/source. Go 1.26 used readonly module mode, package parallelism 2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- TestSnapshotAbsoluteWorkspace passed twice on macOS. An independent Go 1.26 probe built each single checkout alias including ./, ../original/, ./. and an absolute path with a trailing slash both in the original module and in a private copy with the relocation flags. In the terminal a duplicate kept the prior selection and showed a go.work error. Correction restored the selection in 10.48 s.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

All seven earlier input checks are now verified across [Round 13](#round-13) and this review. The complete review is still required.

- **Later review** · [Round 15](#round-15)

<a id="round-15"></a>

### Round 15 — complete review

- **Scope** · complete from origin/main
- **Reviewed state** · sha256:43562a0829aabf2819f3d49206a76e4cb46b83b2f4d1f55a2fd3662e45f8fced
- **Verdict** · FAIL
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview` with preview_primary_15 and preview_specialist_15
- **Implementation context** · [Repair 13](implementation.md#repair-13)

#### Formal Report

#### Verdict

**FAIL** — Four publication, input and diagnostic cases require correction.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is complete. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:43562a0829aabf2819f3d49206a76e4cb46b83b2f4d1f55a2fd3662e45f8fced includes 39 paths (2 committed, 0 staged, 8 unstaged and 29 untracked). Reviewed 37 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-43562a0829aabf2819f3d49206a76e4cb46b83b2f4d1f55a2fd3662e45f8fced/rounds/99be6872bbc4583c7c7ff2a2e30cdba1.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.

#### Findings

- [F-01][P3] internal/tuipreview/build.go:136 — An explicitly imported package under an excluded directory is absent from the snapshot. Import a first-party palette package in an underscore directory from an ordinary source file. The ordinary module builds, but the private compilation fails and subsequent package edits are missed. RC-01. Directory exclusions for wildcard discovery also suppress explicit imports. Checked scanInputs, sourceSnapshot.write, buildSnapshot, revision, retryScan, embed walk, TestBuildInputs, TestModuleInputs. The primary traced the shared startup and reload paths. A standalone Go module compiled imports from _palette, .palette and testdata/palette. All three were skipped in the source walk.
- [F-02][P3] internal/tuipreview/build.go:379 — A pending build can publish after a test package declaration changes. Insert a conflicting test declaration after the full check and before the terminal handoff, or remove one before a pending failure is published. A stale error is briefly visible or a binary is adopted despite the changed package conflict. RC-02. The last checks omit test declarations that participated in capture. Checked initial, watcher.current, buildSnapshot, supervise, adoption, TestRequireExecutable, TestSnapshotRevision. The specialist distinguished publication from idle test-only edits. In a disposable module adoption accepted the candidate while a new Go build failed on the test package. The test file removed before poll publication can also produce a superseded error.
- [F-03][P3] internal/tuipreview/build.go:409 — A scan error can keep naming a corrected file. Block reads of two source files in order and fix the first. The preview still names the corrected file and hides the remaining cause. RC-03. One boolean suppresses every consecutive scan error. Checked watcher.poll, scanInputs, retryIdentity, buildFailure. The specialist traced the suppression. Using two unreadable files, the next scan named b.go while all four following polls left the display at a.go.
- [F-04][P3] internal/tuipreview/run.go:70 — The initial fallback drops the first build diagnostic. Let go run succeed and the supervisor's first build fail, then delay the retry. The previous frame looks current despite an already known compiler failure. RC-04. The fallback launches with an empty resumption record. Checked Run, supervise, runChild, showTerminal, controller, TestInitialBuild. The specialist traced the missing diagnostic to launch. With a private compiler shim failing the first build and holding the second, the real terminal still had no STALE indication after two seconds.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. The complete review covered all six contracts. Explicit local package imports, package declaration changes before publication and stale diagnostics still affect REQ-001, REQ-006 and REQ-007.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/99be6872bbc4583c7c7ff2a2e30cdba1/work/source. Go 1.26 used readonly module mode, package parallelism 2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- Disposable modules confirmed explicit imports under three kinds of directory, adoption despite a test-package conflict, an obsolete scan message after a permission fix and a missing diagnostic in a macOS terminal when the first private build failed.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

The primary reviewer traced direct imports under otherwise skipped paths. The process specialist traced test package declarations across publication and both diagnostic cases. The coordinator reproduced each issue in a disposable module or isolated terminal.

#### Archival Navigation

<a id="round-15-f-01"></a>

- **F-01** · An explicitly imported package under an excluded directory is absent from the snapshot · [Repair 15](implementation.md#repair-15)

<a id="round-15-f-02"></a>

- **F-02** · A pending build can publish after a test package declaration changes · [Repair 15](implementation.md#repair-15)

<a id="round-15-f-03"></a>

- **F-03** · A scan error can keep naming a corrected file · [Repair 15](implementation.md#repair-15)

<a id="round-15-f-04"></a>

- **F-04** · The initial fallback drops the first build diagnostic · [Repair 15](implementation.md#repair-15)

- **Later review** · [Round 16](#round-16)

<a id="round-16"></a>

### Round 16 — incremental review

- **Scope** · incremental from sha256:43562a0829aabf2819f3d49206a76e4cb46b83b2f4d1f55a2fd3662e45f8fced
- **Reviewed state** · sha256:d8e3fa0015040f69d994631992a068c42f1922008e5229080400312a6f7df07a
- **Verdict** · FAIL
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview --incremental-from sha256:43562a0829aabf2819f3d49206a76e4cb46b83b2f4d1f55a2fd3662e45f8fced` with preview_primary_16 and preview_specialist_16
- **Implementation context** · [Repair 15](implementation.md#repair-15)

#### Formal Report

#### Verdict

**FAIL** — One invalid workspace can be accepted under the private directory name.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is incremental since sha256:43562a0829aabf2819f3d49206a76e4cb46b83b2f4d1f55a2fd3662e45f8fced. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:d8e3fa0015040f69d994631992a068c42f1922008e5229080400312a6f7df07a includes 40 paths (2 committed, 0 staged, 8 unstaged and 30 untracked). Reviewed 38 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-d8e3fa0015040f69d994631992a068c42f1922008e5229080400312a6f7df07a.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.
- The delta covers 5 paths. The integration partition affects every retained item and all six contracts. No coverage was carried forward.
- Incoming checks covered R15-O-01, R15-O-02, R15-O-03, R15-O-04. 4 verified against this target.

#### Findings

- [F-01][P3] internal/tuipreview/snapshot.go:179 — A missing workspace reference can become valid in the private copy. Save a root go.work with use ../src while running from a checkout named vulpine with no such sibling. The private build succeeds despite an invalid workspace. The preview adopts a frame without reporting the error. RC-01. Unresolved use directives are interpreted relative to the private directory, where ../src points to the snapshot itself. Checked sourceSnapshot.write, compile, relocateWorkspace, watcher.initial, poll, checkedAdoption, TestSnapshotAbsoluteWorkspace. The primary identified the path alias. An ordinary build in a disposable vulpine module could not find ../src/go.mod. The same bytes and Go command in snapshot/src returned success. This is independent of duplicate reference handling.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. Both components verified all four incoming checks. The missing workspace reference affects REQ-006 and REQ-007.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/edd8dabcb99cc3a6b4667356f3d094eb/work/source. Go 1.26 used readonly module mode, package parallelism 2 and GOMAXPROCS=2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- An ordinary build failed for use ../src and the private copy passed with unchanged source. The real terminal displayed the first build failure, both successive permission errors and the corrected state. A hidden package edit refreshed in 9.16 s and the isolated native PTY refresh took 4.63 s.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

The four [Round 15](#round-15) checks passed. The primary reviewer identified the missing reference and the coordinator confirmed it with two ordinary builds. The specialist reported no other finding.

#### Archival Navigation

<a id="round-16-f-01"></a>

- **F-01** · A missing workspace reference can become valid in the private copy · [Repair 16](implementation.md#repair-16)

- **Later review** · [Round 17](#round-17)

<a id="round-17"></a>

### Round 17 — incremental review

- **Scope** · incremental from sha256:d8e3fa0015040f69d994631992a068c42f1922008e5229080400312a6f7df07a
- **Reviewed state** · sha256:0beb41ad0808cbfb3f82537a0358e8251b62dbc5e601f918506e2dd6617e3a29
- **Verdict** · PASS
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview --incremental-from sha256:d8e3fa0015040f69d994631992a068c42f1922008e5229080400312a6f7df07a` with preview_primary_17 and preview_specialist_17
- **Implementation context** · [Repair 16](implementation.md#repair-16)

#### Formal Report

#### Verdict

**PASS** — The original workspace reference check passed. Incremental success requires a fresh complete review.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is incremental since sha256:d8e3fa0015040f69d994631992a068c42f1922008e5229080400312a6f7df07a. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:0beb41ad0808cbfb3f82537a0358e8251b62dbc5e601f918506e2dd6617e3a29 includes 40 paths (2 committed, 0 staged, 8 unstaged and 30 untracked). Reviewed 38 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-0beb41ad0808cbfb3f82537a0358e8251b62dbc5e601f918506e2dd6617e3a29.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.
- The delta covers 2 paths. The integration partition affects every retained item and all six contracts. No coverage was carried forward.
- Incoming checks covered R16-O-01. 1 verified against this target.

#### Findings

None.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. Both reviewers verified R16-O-01. All six contracts were assessed and no additional findings or maintenance were reported.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/8c9ffdf1569040b81a44e74765420532/work/source. Go 1.26 used readonly module mode, package parallelism 2 and GOMAXPROCS=2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- TestSnapshotAbsoluteWorkspace passed three times on macOS. A missing ../src produced a STALE diagnostic in a real terminal. The prior approval stayed selected and the corrected frame returned after 2.52 s.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

Both reviewers traced workspace identity checks from the supervisor’s working directory through the private rewrite. The missing-path and recovery probe is recorded in [Repair 16](implementation.md#repair-16). The next review must cover the complete target.

- **Later review** · [Round 18](#round-18)

<a id="round-18"></a>

### Round 18 — complete review

- **Scope** · complete from origin/main
- **Reviewed state** · sha256:0beb41ad0808cbfb3f82537a0358e8251b62dbc5e601f918506e2dd6617e3a29
- **Verdict** · FAIL
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview` with preview_primary_18 and preview_specialist_18
- **Implementation context** · [Repair 16](implementation.md#repair-16)

#### Formal Report

#### Verdict

**FAIL** — The active permission warning has no preview checkpoint.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is complete. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:0beb41ad0808cbfb3f82537a0358e8251b62dbc5e601f918506e2dd6617e3a29 includes 40 paths (2 committed, 0 staged, 8 unstaged and 30 untracked). Reviewed 38 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-0beb41ad0808cbfb3f82537a0358e8251b62dbc5e601f918506e2dd6617e3a29/rounds/29f2dee1ed6a11dbdcf91147bf297ff2.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.

#### Findings

- [F-01][P3] internal/tui/preview_forms.go:94 — The persistent Full Access warning is unreachable. Edit the active permission warning or its spacing and inspect the permissions sequence and the login picker. No checkpoint shows that footer or the row it reserves in the picker, so those layout edits cannot be inspected. RC-01. All preview runners report Ask. The permissions sequence cancels the confirmation before any effective Full Access presentation. Checked formPreviews, previewRunner, snapshotRunner.PermissionState, connectionPreviews, PreviewStatuslines, fullAccessWarning, renderKeybinds, connectionHeight, connectionCard. The primary identified the missing state. The coordinator traced snapshot.go:348 and preview_forms.go:94–104 to the footer and independent picker height check in view.go:154–180 and 1884–1898. TestConnectionWarning and TestFullAccessWarningRendersAtBottom cover the production behavior. None of the four status examples enables it.

##### Maintenance Suggestions

- [M-001] internal/tui/preview.go:295 — Use the operation’s notification sink for streaming state. The preview creates a fresh sink for each event and infers a completed stream from the last transcript role. Keep a production notification sink for each synthetic replay operation. Preview stream replacement should follow the production delta and final transitions, with no second implementation of stream detection. Retain independent renders, operation identities, inert commands and the current final frame. model.go:3607 uses one sink per run. reporter.go:98 and 111–118 record and clear the streaming flag in that sink. preview.go:295 instead derives the flag from a displayed entry. The current sample shows no visible mismatch. Affected files include internal/tui/preview.go, internal/tui/preview_test.go.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. The missing persistent footer affects NEED-003 and REQ-003. Both reviewers checked operation isolation. The separate sink suggestion concerns maintainability.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/29f2dee1ed6a11dbdcf91147bf297ff2/work/source. Go 1.26 used readonly module mode, package parallelism 2 and GOMAXPROCS=2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- The coordinator checked the active-mode presentation against approval DEC-022, the production connection and footer tests, and all permission and connection fixtures. The existing confirmation and the active warning use different rendering paths.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

The existing confirmation remained useful, but the active warning changes both the bottom row and the available picker height. The notification maintenance is independent of the coverage finding. Production retains stream state in the sink across events. The existing preview sample already renders the final content.

#### Archival Navigation

<a id="round-18-f-01"></a>

- **F-01** · The persistent Full Access warning is unreachable · [Repair 18](implementation.md#repair-18)

<a id="round-18-m-001"></a>

- **M-001** · Use the operation’s notification sink for streaming state · [Repair 18](implementation.md#repair-18)

- **Later review** · [Round 19](#round-19)

<a id="round-19"></a>

### Round 19 — incremental review

- **Scope** · incremental from sha256:0beb41ad0808cbfb3f82537a0358e8251b62dbc5e601f918506e2dd6617e3a29
- **Reviewed state** · sha256:ac8dc4bd819c13b6de7c2a2769a43d1cd9995725b2df020c39cd37ea99ff6ed9
- **Verdict** · PASS
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview --incremental-from sha256:0beb41ad0808cbfb3f82537a0358e8251b62dbc5e601f918506e2dd6617e3a29` with preview_primary_19 and preview_specialist_19
- **Implementation context** · [Repair 18](implementation.md#repair-18)

#### Formal Report

#### Verdict

**PASS** — Both the persistent warning and stream handling were verified. The incremental result requires a complete review.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is incremental since sha256:0beb41ad0808cbfb3f82537a0358e8251b62dbc5e601f918506e2dd6617e3a29. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:ac8dc4bd819c13b6de7c2a2769a43d1cd9995725b2df020c39cd37ea99ff6ed9 includes 40 paths (2 committed, 0 staged, 8 unstaged and 30 untracked). Reviewed 38 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-ac8dc4bd819c13b6de7c2a2769a43d1cd9995725b2df020c39cd37ea99ff6ed9.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.
- The delta covers 4 paths. The integration partition affects every retained item and all six contracts. No coverage was carried forward.
- Incoming checks covered R18-O-01. 1 verified against this target.

#### Findings

None.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. Both reviewers verified R18-O-01 and separately verified M-001 against this source. The active permission fixture and its 3 steps bring the inventory to 26 scenes and 113 checkpoints.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/316e40a2a33188f188546b29c0dcd6d2/work/source. Go 1.26 used readonly module mode, package parallelism 2 and GOMAXPROCS=2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- A macOS terminal showed the persistent warning at the footer, in the picker and during the 80×6 blocked state. The picker recovered at 100×32. The ordinary login picker had no warning. One final Markdown reply replaced the partial stream.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

Both components checked the active warning against the confirmation form, verified the independent stream sink and reviewed the code changes described in [Repair 18](implementation.md#repair-18). At 80×1 the controller gives its only row to the replay error. The production frame carries the warning underneath. The 80×6 terminal probe displayed both messages.

- **Later review** · [Round 20](#round-20)

<a id="round-20"></a>

### Round 20 — complete review

- **Scope** · complete from origin/main
- **Reviewed state** · sha256:ac8dc4bd819c13b6de7c2a2769a43d1cd9995725b2df020c39cd37ea99ff6ed9
- **Verdict** · FAIL
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview` with preview_primary_20 and preview_specialist_20
- **Implementation context** · [Repair 18](implementation.md#repair-18)

#### Formal Report

#### Verdict

**FAIL** — An inherited Go file override can select live compiler inputs.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is complete. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:ac8dc4bd819c13b6de7c2a2769a43d1cd9995725b2df020c39cd37ea99ff6ed9 includes 40 paths (2 committed, 0 staged, 8 unstaged and 30 untracked). Reviewed 38 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-ac8dc4bd819c13b6de7c2a2769a43d1cd9995725b2df020c39cd37ea99ff6ed9/rounds/c7372f79a68a0be08687a9f855003b70.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.

#### Findings

- [F-01][P2] internal/tuipreview/snapshot.go:148 — Inherited Go input overrides can bypass the private snapshot. Run with GOWORK=off and GOFLAGS naming a checkout-local module file by absolute path. Change that file during a preview build and restore it before the next scan. An obsolete diagnostic or result can pass the freshness check. A correction confined to an alternate module file does not change the retry identity. Relative module overrides can fail only in the private copy. RC-01. The compiler inherits input-selection flags while the watcher identifies only the captured module and source files. Checked sourceSnapshot.compile, relocateWorkspace, buildInput, scanInputs, buildSnapshot, watcher.current, watcher.poll, runBuild, checkedAdoption. The specialist traced the module override on launch and reload. The coordinator reproduced it with private copies and Go 1.26. Even an absolute override pointing at the live standard go.mod read a temporary syntax error. An alternate relative dev.mod worked in the original and failed in the copy. A live overlay JSON descriptor can also change the outcome.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. The issue affects the private snapshot and correction behavior in REQ-006 and REQ-007. No other defect or maintenance suggestion was reported.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/c7372f79a68a0be08687a9f855003b70/work/source. Go 1.26 used readonly module mode, package parallelism 2 and GOMAXPROCS=2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- A controlled Go 1.26 probe used a standalone local module with offline dependencies. Changing just the original module file or overlay descriptor broke an unchanged private copy. Restoring those files restored the build. Explicitly clearing the two overrides in the compiler command isolated those test builds.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

The machine had no default GOFLAGS. In a disposable module, the selected Go command honored inherited module and overlay flags even in a different working directory. Passing explicit empty overrides to the private compiler made the observed result independent of those live files. All ordinary and race tests passed before correction.

#### Archival Navigation

<a id="round-20-f-01"></a>

- **F-01** · Inherited Go input overrides can bypass the private snapshot · [Repair 20](implementation.md#repair-20)

- **Later review** · [Round 21](#round-21)

<a id="round-21"></a>

### Round 21 — incremental review

- **Scope** · incremental from sha256:ac8dc4bd819c13b6de7c2a2769a43d1cd9995725b2df020c39cd37ea99ff6ed9
- **Reviewed state** · sha256:aeb8b9c1d0ead7e50e14d56407c69b64a651f2ebcf6e558ab39eb5354bffb2ef
- **Verdict** · PASS
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview --incremental-from sha256:ac8dc4bd819c13b6de7c2a2769a43d1cd9995725b2df020c39cd37ea99ff6ed9` with preview_primary_21 and preview_specialist_21
- **Implementation context** · [Repair 20](implementation.md#repair-20)

#### Formal Report

#### Verdict

**PASS** — Compiler file overrides were verified. The incremental pass requires fresh complete review.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is incremental since sha256:ac8dc4bd819c13b6de7c2a2769a43d1cd9995725b2df020c39cd37ea99ff6ed9. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:aeb8b9c1d0ead7e50e14d56407c69b64a651f2ebcf6e558ab39eb5354bffb2ef includes 40 paths (2 committed, 0 staged, 8 unstaged and 30 untracked). Reviewed 38 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-aeb8b9c1d0ead7e50e14d56407c69b64a651f2ebcf6e558ab39eb5354bffb2ef.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.
- The delta covers 3 paths. The integration partition affects every retained item and all six contracts. No coverage was carried forward.
- Incoming checks covered R20-O-01. 1 verified against this target.

#### Findings

None.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. Both reviewers verified R20-O-01 with no additional findings or maintenance. The preview-owned command builds the fixed checkout snapshot.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/59fa861a22a5fd3edf776425c4e9286b/work/source. Go 1.26 used readonly module mode, package parallelism 2 and GOMAXPROCS=2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- In a disposable module, go work edit read and rewrote a private workspace with both invalid live overrides present. The private build passed with an explicit workspace and empty overrides. The terminal refreshed in 5.12 s under invalid live overrides, surfaced a captured go.mod error, then recovered on correction.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

Both reviewers verified the startup and reload boundary in [Repair 20](implementation.md#repair-20). The workspace intersection was also checked with Go 1.26 in a disposable module. The external go run remains subject to the developer environment.

- **Later review** · [Round 22](#round-22)

<a id="round-22"></a>

### Round 22 — complete review

- **Scope** · complete from origin/main
- **Reviewed state** · sha256:aeb8b9c1d0ead7e50e14d56407c69b64a651f2ebcf6e558ab39eb5354bffb2ef
- **Verdict** · PASS
- **Source evidence** · `$codexspec:review-code --feature /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview/.codexspec/specs/2026-1219-0920s0-tui-design-preview` with preview_primary_22 and preview_specialist_22
- **Implementation context** · [Repair 20](implementation.md#repair-20)

#### Formal Report

#### Verdict

**PASS** — Complete review passed with all six contracts covered and no open findings.

#### Scope

- The default selector covers /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1219-0920s0-tui-design-preview on 2026-1219-0920s0-tui-design-preview, HEAD 0a1f59fa39b1ea740b8bf7943b1c1ea04cd603a4. Base origin/main resolves to a4a9db2a448800b37069cd93d946292ac85d0e9a, merge base a4a9db2a448800b37069cd93d946292ac85d0e9a. Commit and parent selectors do not apply.
- Review scope is complete. The explicit feature .codexspec/specs/2026-1219-0920s0-tui-design-preview is complete. Decision mode is reviewer. No focus filters or scenario decisions apply.
- Target sha256:aeb8b9c1d0ead7e50e14d56407c69b64a651f2ebcf6e558ab39eb5354bffb2ef includes 40 paths (2 committed, 0 staged, 8 unstaged and 30 untracked). Reviewed 38 retained paths. The codexspec-process-records-v1 projection withholds only .codexspec/specs/2026-1219-0920s0-tui-design-preview/implementation.md and .codexspec/specs/2026-1219-0920s0-tui-design-preview/review-code.md. Both are assessed separately for delivery. No other exclusions.
- Two fresh isolated reviewers completed independent primary and process execution reviews. The coordinator verified the union and checked the mirror. Six contracts cover entry isolation, real events, controls, refresh, cleanup and feature scope across five completed partitions. Records are stored in /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-aeb8b9c1d0ead7e50e14d56407c69b64a651f2ebcf6e558ab39eb5354bffb2ef/rounds/4c4f496bd5dba9c7e23d784c65b918a1.
- Trust, filesystem, process execution, concurrency, parsing, transient state, secrets, CLI and build risks arise from compiler inputs, pipes, terminal data, source selection and replacement. Provider and login paths were traced to exclude live effects.
- LOG and BUS cover checkpoint transitions, latest-save identity and actual state. SEC and CON cover the inert application boundary, private pipes and process lifetime. ROB covers errors and resource ownership. PER covers poll volume, replay cost and serial builds. MAI covers definition sharing. Go and Shell checkpoints cover signals, channels and literal shell fixtures. All applicable checks completed. No other implementation languages or frameworks participate.

#### Findings

None.

##### Maintenance Suggestions

None.

#### Requirements Coverage

Complete assessment of REQ-001 through REQ-007, NFR-001 through NFR-003 and all ten confirmed decisions. Both independent components assessed all 38 retained paths within their assignments. The inventory has 26 scenes and 113 checkpoints. No incoming checks, pending maintenance or scenario decisions remain.

#### Verification Summary

Read-only checks in an independent detached macOS Git mirror at /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/rounds/4c4f496bd5dba9c7e23d784c65b918a1/work/source. Go 1.26 used readonly module mode, package parallelism 2 and GOMAXPROCS=2, offline dependencies and an external cache. Source identity and Git status remained unchanged before and after every check.
- The coordinator checked the local 84-package ordinary and race suites, Windows amd64 compilation of both commands, and the ordinary dependency graph after the final repair. The same implementation was exercised under macOS with invalid live file overrides, an approval edit and a go.mod error followed by successful recovery. Historical terminal evidence includes native PTY and private tmux, multiple instances, interrupted builds and worker exit.
- `go list -m -f "{{.Dir}}"` exited 0.
- `test -z "$(gofmt -l cmd internal benchmarks)"` exited 0.
- `sh scripts/check-package-tests.sh` exited 0.
- `git diff --check` exited 0.
- `go test ./cmd/tui-preview ./internal/tuipreview ./internal/tui ./internal/architecturetest` exited 0 with 4 packages passing.
- `go vet ./...` exited 0.
- `go test ./...` exited 0 with 84 packages passing.
- `go test -race ./...` exited 0 with 84 packages passing.

#### Coverage Gaps

None.

#### Supporting Evidence

This complete review assessed the same implementation as [Round 21](#round-21) with two new reviewers and a separate mirror. All eight commands completed successfully. The implementation record distinguishes terminal observations made on earlier revisions from tests repeated on this target.
