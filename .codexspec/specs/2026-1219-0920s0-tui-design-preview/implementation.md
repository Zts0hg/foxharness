# Implementation Record for the Vulpine TUI development preview

## Current Status

- **Delivery status**: complete
- **Current work / blockers**: None. All six tasks and all 26 acceptance scenarios are complete. The [preview guide](../../../docs/tui-preview.md) includes the launch command and the full inventory.
- **Latest code review**: [Round 22](review-code.md#round-22) · PASS
- **Final complete review**: [Round 22](review-code.md#round-22) · PASS
- **Verification**: The initial 22 scenarios and four additional snapshot scenarios are listed below. The catalog has 26 sequences and 113 checkpoints. [Round 13](review-code.md#round-13) verified the concurrent edit and directory cases. [Round 14](review-code.md#round-14) verified workspace relocation and duplicate references. [Round 17](review-code.md#round-17) verified resolution of missing workspace paths.
- **Record checks**: Passed for all 22 reports. The checks covered source identity, review evidence, scenario coverage, all findings and maintenance dispositions, cross-links and current status.
- **Authority**: [requirements.md](requirements.md), [tasks.md](tasks.md)
- **Review history**: [review-code.md](review-code.md)

## Initial Implementation

<a id="implementation-1"></a>

### Implementation 1 — Production TUI replay and development command

- **T001 / P1** — Added deterministic model inputs and verified replay through the production event and rendering paths. Empty project paths previously fell back to indexing the current directory, so only the internal constructor takes a file index supplier. The public constructor still loads the project index. Commands from Update are discarded. Inert replies, an isolated clipboard substitute and regular form events model the external boundaries.
- **Verification** — S1.1–S1.6 initially failed with missing preview types. An additional hidden-picker test demonstrated a false success on a 22×6 terminal. Checking the actual production card visibility fixed that case. `go test ./internal/tui/...` passed, including direct vs sequential checkpoints and the 109/110 column transition.

- **T002 / P2** — Added the transient catalog, appearance choices, physical resize and focus handling, generation-tagged playback, and bounded error notices. Exact scene matches precede descriptive matches after the first search test exposed an ambiguous approval label.
- **Verification** — S2.1–S2.4 failed first on the missing controller. `go test ./internal/tuipreview` passed, including direct navigation, stale ticks, default and temporary settings, real-frame equality, constrained geometry and recovery.

- **T003 / P3** — Added source polling, consecutive matching revisions, post-build validation, bounded compiler output and process-tree cancellation. Caught promoted ReadFrom bypassing a Write limit. The log now contains a private named buffer. The separate knowledge commit 0f2cc06 covers only this Go pitfall.
- **Verification** — S3.1–S3.4 initially failed with undefined build functions. `go test ./internal/tuipreview -count=1` passed after testing rename, edits during builds, stale results, oversized diagnostic recovery and cancellation with a descendant process.

- **T004 / P3** — A separate command owns a private directory and two alternating executable paths. Initially a terminal worker started its own watcher, reported a paused selection and revision over a pipe, and released the terminal before adoption. [Repair 7](#repair-7) moved the watcher and compiler to the supervisor. The owner checks the revision again. A save across handoff leaves the old baseline pending for the next scan. Dependency rules and the package graph constrain the developer entry.
- **Verification** — S4.1–S4.4 failed on the missing entry and three forbidden import edges before implementation. `go test ./cmd/tui-preview ./internal/tuipreview ./internal/architecturetest` passed. An initial Windows build found an incompatible descriptor type. Isolating worker descriptors in the Darwin file allowed both `GOOS=windows GOARCH=amd64 go build` targets to pass. A disposable macOS tmux instance started, switched through tools and approval, exited and released its private working directory.

- **T005 / P4** — The initial guide covered 18 replay sequences and 75 checkpoints. Subsequent repairs extended both the guide and tested inventory. Tests caught a missing inventory, a generic Ready diagnostic on a wrong approval selection, and a clipped three-row menu. Error messages now identify the reached choice. Narrow menus reserve a row for selection.
- **Environment and recovery** — An initial parallel suite scanned a disposable source copy under the checkout, counting its imports a second time. Several external worker tests also exceeded their existing deadlines during concurrent builds. The disposable projects were removed after their terminal tests. With no source mirrors beneath the checkout, `GOFLAGS=-p=1 go test ./...` passed all 84 packages. No project test deadlines were changed.

- **Review** · [Round 1](review-code.md#round-1) · FAIL

## Repairs and Significant Events

<a id="repair-1"></a>

### Repair 1 — Replay fidelity, controls, source tracking and process ownership

- [F-01](review-code.md#round-1-f-01) · In a private terminal, building A and then saving B before launch showed A indefinitely. The first controlled compilation now checks revisions on both sides of the build. The Go launcher is only a fallback with an unknown baseline. The same probe showed B. TestInitialBuild also rejected a superseded failure.
- [F-02](review-code.md#round-1-f-02) · TestGroupedMenu reproduced lost queries for all three shortcuts in a single input message. The controller splits the menu shortcut from the search text, with paste and modified input kept out of control dispatch.
- [F-03](review-code.md#round-1-f-03) · TestPreviewFormRun observed idle forms and default mode. Approval, plan and question steps now submit prompts and tool notifications. The plan uses /plan before submission. The active operation survives local cancellation. The independent approval comparison includes its user and tool entries.
- [F-04](review-code.md#round-1-f-04) · TestPreviewRewindIdentity rejected a renamed checkpoint and accepted a different checkpoint with the old label. The selector exposes its sequence and action. Connection cancellation uses pending and dismissal state. In a live terminal a cursor glyph edit retained rewind/conversation. Deliberate approval misnavigation still reported the actual choice.
- [F-05](review-code.md#round-1-f-05) · TestPreviewSurfaces could not reach an account list or an authorized catalog. Synthetic accounts now pass through the actual provider, saved or new account, wait, retry, cancel and model selection handlers. The authorized picker showed plan credit information in the terminal.
- [F-06](review-code.md#round-1-f-06) · The missing multi-question sequence now toggles two checkboxes, advances to a second question, reviews both answers and cancels. The single-question sequence retains free text. State assertions and terminal capture covered the distinct review screen.
- [F-07](review-code.md#round-1-f-07) · Including the ordinary setup reason in the independent model exposed a difference at 81 columns. The empty provider fixture now supplies the discovery result. The three-width comparison passed.
- [F-08](review-code.md#round-1-f-08) · A killed Go process left an empty work directory outside the instance. TestCompilerScratch reproduced unowned paths for four exit modes. Each compiler now receives a private temporary directory that is removed after waiting. Success, failure, timeout and quit passed, including a real quit during compilation.
- [F-09](review-code.md#round-1-f-09) · TestEmbeddedInputs missed content-only edits and recreation outside two hardcoded directories. The watcher reads Go embed patterns and matches files and nested directories, including quoted names, explicit testdata and all: patterns. Unrelated files stayed ignored.
- [F-10](review-code.md#round-1-f-10) · Both handoff paths lost blur in serialization. The owner now retains the latest observed focus along with the selection even when a newer save invalidates the executable. TestAdoptionPreservesFocus compared restored editor frames and verified a subsequent focus event.
- [M-01](review-code.md#round-1-m-01) · Applied under enabled automatic maintenance. The four example names and item lists were separately maintained. One ordered definition now serves the menu and renderer. TestPreviewStatusExamples checks ordering and copy isolation.
- **Additional navigation correction** · A real grouped search for `questions review` selected the opening tab. Matching the scene title had put the first row ahead of the exact step. TestEveryMenuCheckpoint exposed five collisions, including Markdown and selection. Exact IDs now take priority. Both search forms reached each of 90 checkpoints, and the repeat terminal test displayed the answer summary.

**Disposition** · Targeted assertions passed for T001–T005. Full suites passed after the exact-match correction. Three obligations carried into Repair 2.

- **Review** · [Round 2](review-code.md#round-2) · FAIL

<a id="repair-2"></a>

### Repair 2 — Build selection, exit, response identity and terminal coverage

- [F-01](review-code.md#round-2-f-01) · TestModuleInputs reproduced the missed styles in a top-level assets package and a file conditioned on a custom build tag. The same source selector now walks the current module and includes conditional declarations. Tests cover removal and recovery as well as unrelated nested modules and worktrees. This extends [F-09 from Round 1](review-code.md#round-1-f-09).
- [F-02](review-code.md#round-2-f-02) · TestExitWins returned a replacement after q or Ctrl+C in both message orders. A recorded keyboard exit now suppresses handoff even if asynchronous quit processing overlaps the build.
- [F-03](review-code.md#round-2-f-03) · The ordinary Bash assessment includes the command after a bash prefix. The three-width comparison failed at 81 columns with the correct assessment. The fixture now shows the requested command and records the same action on denial.
- [F-04](review-code.md#round-2-f-04) · TestNoticeSpace reproduced the missing one-line picker and truncated reason at 22×6. Notices use spare rows and the menu can page through longer diagnostics without losing selection.
- [F-05](review-code.md#round-2-f-05) · A changed Enter handler dispatched the first row and replay still showed the second model. An optional request receipt in the inert model records the action and selection without secrets. Checkpoints compare the issued request before waiting or replying. TestPreviewRequestIdentity checks four mismatches.
- [F-06](review-code.md#round-2-f-06) · TestPreviewSurfaces exposed missing queue, paste, shell draft and plain connection fields. Direct and sequential playback now cover these distinct branches, with no submitted shell command.
- [F-07](review-code.md#round-2-f-07) · A wrong local completion could dismiss a form only in preview. Each cancelled form now checks the actual local Escape message and lifetime before dispatch. TestLocalCancellationIdentity verifies the rejection and correct subsequent delivery. Other commands remain discarded.
- [M-01](review-code.md#round-2-m-01) · Applied under automatic maintenance. TestEmptyInstallationPreview compares the startup frame with the actual isolated ordinary discovery result in cmd/vulpine. No runtime imports or discovery behavior changed.

**Verification** · T001–T005 passed their targeted and full checks after these changes. A disposable terminal exposed false success on approval cancellation, model switching and new-account selection. Repeating the same three mutations after repair stopped at the correct checkpoints. The real provider picker, grouped review search, rewind glyph change, dual-instance rapid saves, compilation error and recovery, and quit during compilation also passed. Under concurrent verification, three saves settled in 20.7 s and correction took 13.47 s. Three checks carried into Repair 3.

- **Review** · [Round 3](review-code.md#round-3) · FAIL

<a id="repair-3"></a>

### Repair 3 — Request correlation, visible diagnostic rows and scenario inputs

- [F-01](review-code.md#round-3-f-01) · The real bridges correlate each approval, plan and question with a distinct non-nil lifetime. TestCorrelatedFormCompletion reproduced acceptance of empty same-type messages. Each synthetic request now has its own open channel. Missing and different identities fail, and the matching Escape response succeeds. A deliberate edit dropping the lifetime stopped at approval/cancel in the terminal.
- [F-02](review-code.md#round-3-f-02) · TestNoticesInTerminalViewport initially lost both notices when a six-row terminal showed the bottom of an eight-row startup or fourteen-row queue frame. The controller places notices relative to Bubble Tea’s visible rows. An 80×6 terminal displayed STALE and Replay together. Normal frames are unchanged. Local profile commit 0a1f59f documents the verified viewport behavior.
- [F-03](review-code.md#round-3-f-03) · TestPreviewLogoutAccount reproduced a logout with no login identity. An inert account ID now connects the displayed login and removal request. TestPreviewSavedProfile also exposed missing profile identity on model selection. Both saved-model choices now include synthetic provider and snapshot values. No keys are needed.
- [F-04](review-code.md#round-3-f-04) · The initial missing-scene test covered scenario selection, JSON editing and cancellation. A scene-local application now supplies two synthetic entries. Real picker navigation reaches the JSON guide, edits the draft and clears it through the Escape timeout. The scenario is never invoked. A terminal capture confirmed the selected entry, argument guide and footer.

**Verification** · Targeted tests, 84-package ordinary and race suites, vet, formatting, package coverage, Windows builds and diff checks passed. A new native PTY test refreshed a label in 5.88 s and the independent ordinary picker remained unchanged. The prior review’s unrelated Bash cancellation timeout passed three focused runs, then a serial full run with the original deadline.

- **Review** · [Round 4](review-code.md#round-4) · FAIL

<a id="repair-4"></a>

### Repair 4 — Visible cursor and linked source files

- [F-01](review-code.md#round-4-f-01) · TestPreviewCursorPaint reproduced the retained drag and missing cursor. The replay clicks to clear the selection through the production mouse handler before adding the second line. The test checks the previous selection, compares focused and blurred rendering with ordinary input and verifies the cursor over 入. A real color terminal painted that character with background code 45.
- [F-02](review-code.md#round-4-f-02) · A Go export probe changed build IDs after an in-tree link target changed. TestLinkedSource initially missed link creation, target edits, retargeting, dangling links, restoration and removal. The watcher now resolves compiler inputs within the checkout, preserving the original package path for embedded assets. Tests cover those transitions, relative and absolute links, asset changes and excluded external target edits. In a disposable checkout, changing only approval_form.go.in refreshed the linked approval_form.go after 6.49 s at the same selected approval.
- **Verification** · Both focused regressions and all five affected test packages passed. In two live instances three saves settled on the latest change in 14.85 s. A compilation error preserved the working screen. A correction took 15.55 s. A deliberately incorrect selection gave the actual choice and the intended step. No private build directories remained on exit.

- **Review** · [Round 5](review-code.md#round-5) · FAIL

<a id="repair-5"></a>

### Repair 5 — Detecting invalid inputs and their removal

- [F-01](review-code.md#round-5-f-01) · A local link that lost its target changed the build outcome. Removing the remaining link restored a valid build but failed to change the previous scan. TestLinkedSource now checks both transitions. Hashing the source link name and link text before resolution distinguishes removal while keeping external target contents out of the scan. This completes the case left open by [Round 4 F-02](review-code.md#round-4-f-02).
- [F-02](review-code.md#round-5-f-02) · Independent Go builds failed for a nested module beside a literal asset, an irregular wildcard match and an empty matched directory. The asset walk records directory and irregular entry names, types and module boundaries without following directory links.
- **Verification** · Before correction all four TestBrokenInputRecovery cases emitted no build result. Each now issues one failed build and one successful recovery. In the disposable terminal an optional source lost its target. Removing the dangling link restored the approval highlight in 9.65 s. Adding a nested module invalidated the embedded font. Removing that marker restored the same highlight in 7.2 s. Both errors showed STALE with the prior frame. Quit released the private instance directory.

- **Review** · [Round 6](review-code.md#round-6) · FAIL

<a id="repair-6"></a>

### Repair 6 — Filesystem identity and executable builds

- [F-01](review-code.md#round-6-f-01) · Alternate literal asset and root module names were valid on this Mac, yet TestFilesystemNames missed additions, edits and removal. The scanner now compares directory entries for alternate literal spellings. Wildcard segments still match actual names. A real font deletion reported an error and restoration under the lowercase name returned to the selected approval in 4.07 s.
- [F-02](review-code.md#round-6-f-02) · Go accepted a target below the same checkout under a differently cased root name. A lexical path check classified it as external. The fallback now requires an ancestor with the same filesystem identity as the checkout. An actual approval source reached through that alias updated in 4.15 s. This is distinct from a skipped file type in [Round 4](review-code.md#round-4-f-02) or removal of an invalid entry in [Round 5](review-code.md#round-5-f-01).
- [F-03](review-code.md#round-6-f-03) · Renaming the entry and test packages produced a library archive and terminated the terminal worker. TestRequireExecutable also reproduced no recovery when a test declaration alone corrected a package conflict. Explicit exe mode rejected the archive but rebuilt dependencies in a different mode from go run. The final build keeps Darwin’s default mode, verifies the executable before handoff and checks for test-only corrections after failed builds. A regular test edit does not trigger a healthy preview.
- **Verification** · The isolated terminal started in 8.27 s with cached dependencies. Changing both package declarations preserved the previous screen with STALE. Correcting only the source exposed a package mismatch. Correcting the test declaration returned to the approval highlight. Both regressions passed, as did the affected packages and final local baseline.

- **Review** · [Round 7](review-code.md#round-7) · FAIL

<a id="repair-7"></a>

### Repair 7 — Retry capture and worker failure cleanup

- [F-01](review-code.md#round-7-f-01) · A self-referential test link caused the retry scan and Go package loading to fail. TestRetryInputError emitted only the error and never recovered. Failed scans now have a retry identity, so removing just the offending link triggers another build. A terminal test retained the approval and then displayed the updated label after removing only the link.
- [F-02](review-code.md#round-7-f-02) · A private test compiler wrote its delayed marker after abrupt worker failure. TestBuildStopsOnWorkerFailure also showed the supervisor could not start a build independently of the terminal. The supervisor now owns and joins the watcher and its compiler tree. The private input pipe carries the initial selection and bounded build notifications. Notification of a successful build stops the watcher before adoption. No delayed marker or private compiler directory survived the repeated failure probe.
- [F-03](review-code.md#round-7-f-03) · After terminating only the isolated terminal worker, the original terminal retained raw flags, alternate screen, hidden cursor and mouse reporting. The surviving supervisor snapshots terminal settings before launch and restores them on abnormal exit. Repeating the same termination with a compiler active produced the original stty settings, primary screen, visible cursor and disabled mouse mode. Normal quit retained the shell’s interactive modes.
- **Verification** · Targeted and race checks passed. Native PTY refresh took 6.05 s. Two live instances retained different selections and appearances. Three rapid saves settled on the latest source in 14.13 s and correction took 6.59 s. The physical size boundary, grouped search, failure, correction, replay divergence, exit during compilation and independent ordinary picker were rechecked. Both rotating slots had held executables when a library was rejected. The original highlight survived the two-step package correction.

- **Review** · [Round 8](review-code.md#round-8) · PASS

<a id="repair-8"></a>

### Repair 8 — Correct the fallback ownership comment

- [M-001](review-code.md#round-8-m-001) · Applied with automatic maintenance enabled. The fallback comment identifies the supervisor as the retry owner and explains why the initial revision remains unknown. Removing block comments yielded identical Go code before and after this edit.
- **Verification** · The preview packages, all ordinary and race tests, vet, package checks, Windows builds, formatting and diff checks passed.

- **Review** · [Round 9](review-code.md#round-9) · FAIL

<a id="repair-9"></a>

### Repair 9 — Reject transient compiler inputs

- [F-01](review-code.md#round-9-f-01) · TestTransientInputs reproduced eight incorrect adoptions across startup and reload, a source and a matched asset, and both compilation outcomes. File inventories can agree even when the compiler consumed a file that was removed before the second scan. Additional scans around each compile compare directory modification times. Idle scans still ignore scratch files. A broad temporary directory prefix exclusion missed an ordinary package with that prefix in TestModuleInputs. The final exclusion compares the actual private directory identity.
- **Verification** · Regressions and baseline passed. A controlled compiler wrapper in a disposable terminal initially left STALE after 16.2 s when a temporary invalid source existed only inside one build. Repeating that sequence after the fix displayed the corrected label in 5.6 s without a further save. A successful intermediate build contained a startup panic in the transient file. The preview skipped it, retried and displayed the intended choice in 11.96 s. Two live instances repeated resize, rapid saves, correction, divergent replay and cleanup.

- **Review** · [Round 10](review-code.md#round-10) · FAIL

<a id="repair-10"></a>

### Repair 10 — Relevant build directories, source links and bounded compiler errors

- [F-01](review-code.md#round-10-f-01) · TestBuildDirectoryActivity originally rejected four consecutive builds during unrelated writes. Only Go source, matched embed and linked target directories now contribute activity stamps. An external writer added and removed files in the root and dist every 45 ms. Startup, update in 7.55 s, failed build and correction all worked during those writes.
- [F-02](review-code.md#round-10-f-02) · A restored target in a hidden directory left a stale error. Linked inputs now contribute the parent of each local target, including absent targets and links through testdata. Initial and reload tests cover existing, missing and chained targets. The live retry completed after 5.37 s without another save. The direct source cases from [Round 9](review-code.md#round-9-f-01) were repeated for both a compiler error and a successful intermediate build.
- [F-03](review-code.md#round-10-f-03) · GOFLAGS=-x placed a real type error at the end of a 69,515-byte build log. TestVerboseDiagnostics lost the ending with both short and long writes. Compiler capture and display now retain the beginning and end within their previous byte limits. A real terminal showed approval_form.go, the line and undefined identifier in the menu. A correction restored the step.
- **Verification** · Focused packages, all project tests, race detection, vet, package checks, formatting, diff checks and both Windows builds passed.

- **Review** · [Round 11](review-code.md#round-11) · FAIL

<a id="repair-11"></a>

### Repair 11 — Controlled stop before further changes

- [F-01](review-code.md#round-11-f-01) · **Open at the controlled stop.** When a source file points into the project root, activity in that parent directory can invalidate every build. Both reviewers identified the case. A separate writer created and removed unrelated files every 45 ms. The previous label remained for 19 s. The edit appeared at 20.5 s after the writer stopped. Links into output directories and missing ancestors can have the same effect.
- [F-02](review-code.md#round-11-f-02) · **Open at the controlled stop.** Both reviewers found that an unrecognized input directory could appear and disappear within one build. In a disposable checkout, the only source of a newly imported package was present during compilation. The terminal adopted the updated label even though a fresh build could no longer resolve the import. In a second probe, a removed go.work still caused STALE after 12.35 s.

**Disposition at the stop** · [Round 9 F-01](review-code.md#round-9-f-01) was still reproducible after [Repair 9](#repair-9) and [Repair 10](#repair-10). Section 7.5 of codexspec:implement-tasks stops automatic repairs without success. That cycle stopped without an acceptance waiver. The user approved T006 below. [Repair 12](#repair-12) completed the changes for concurrent saves and [Round 13](review-code.md#round-13) confirmed both cases.

#### T006 — Private source snapshot

After the stop the user confirmed the DEC-002 supplement in [requirements.md](requirements.md). Design D4 and phases P3 and P4 now require an isolated source copy. Four retained obligations cover the two findings above. The new tests use a real child process to change the checkout while observing its separate compiler directory.

- **Initial failures** · With the old strategy, transient go.work and first-package files reversed both success and failure. The compiler saw live files. Unrelated writes beside a root-linked source suppressed both reload attempts. A first snapshot implementation also changed the absolute build path on every save. TestSnapshotBuildPath recorded this before the instance began recreating a clean copy at the same private path for Go cache reuse.
- **Implementation** · The inventory hashes the bytes captured for the private tree, including local link payloads, test package declarations and matched embedded data. Missing targets, invalid embed links, empty directories and nested module boundaries remain observable. A single supervisor builds from this copy and checks current inputs after both outcomes. It removes the copy before rechecking and retains the existing revision guard across handoff.
- **Verification** · The new targeted tests and affected packages passed. The first PTY harness stopped reading after the terminal returned to its primary screen and the harness waited on child exit. Repeating with the PTY drained through exit confirmed status zero, no remaining preview directory and a restored screen.

- **Review** · [Round 12](review-code.md#round-12) · FAIL

<a id="repair-12"></a>

### Repair 12 — Tie revisions to captured inputs, tolerate vanished directories and relocate workspace references

- [F-01](review-code.md#round-12-f-01) · Both reviewers traced this through initial and reload paths for source, workspace and embedded inputs. The specialist traced the test-only failure variant. Disposable compiler probes for brief.go and brief_test.go each gave one stale error and no further attempt in six polls. TestSnapshotRevision also failed on intermediate successes and embedded data. The same capture now computes both the ordinary identity checked against the request and the full retry identity including test inputs. Rejecting a different source before compilation protects launch and reload. A test-only correction can invalidate the actual failed input set.
- [F-02](review-code.md#round-12-f-02) · The specialist identified this variant beyond regular file writes. Creating and removing 75 empty dist subdirectories caused 62 of 100 revision scans in a disposable checkout to fail. TestVanishingOutputDirectories reproduced the error with a linked input. The two directory walks tolerate a listed child directory that disappeared before traversal. Other errors still propagate.
- [F-03](review-code.md#round-12-f-03) · Both reviewers identified the case. A real Go 1.26 build succeeded in the original module and rejected its copy as outside the workspace. TestSnapshotAbsoluteWorkspace reproduced this with a quoted path in a grouped use directive, then with a relative path through the parent directory. The Go workspace editor now redirects references to the checkout only inside the private copy. The test checks the original bytes, invalid workspace feedback and GOWORK=off.

**Verification** · All three targeted regressions passed twice, then all four affected packages passed. A macOS terminal launched with an absolute workspace reference and local link while a writer repeatedly added and removed files and subdirectories. Updating the label took 9.30 s under concurrent verification. Diagnostics and correction appeared during the writes, and the checkout's workspace file remained byte-identical.

- **Review** · [Round 13](review-code.md#round-13) · FAIL

<a id="repair-13"></a>

### Repair 13 — Duplicate workspace references

- [F-01](review-code.md#round-13-f-01) · Both reviewers identified the issue. Go 1.26 rejected duplicate entries using an absolute path, ../original, ./. or two identical absolute names. Applying the relocation flags yielded a successful private build in each case. Initial and later builds share the helper. Disabled workspaces bypass it.

**Verification** · Five duplicate-path variants failed before the change. TestSnapshotAbsoluteWorkspace now checks both orders, a cleaned dot path, the parent-relative spelling and two identical absolute references. The private workspace editor checks all use entries for this checkout before rewriting a single valid reference. Repeating the test twice passed. In a separate terminal, a duplicate produced STALE with a go.work diagnostic and kept the approval selection. Removing the duplicate restored the selected step in 10.48 s under concurrent load. The developer file remained byte-identical to the intended save. Both full suites passed for all 84 packages, together with vet, package checks, formatting, diff checks and both Windows builds.

- **Review** · [Round 14](review-code.md#round-14) · PASS

- **Review** · [Round 15](review-code.md#round-15) · FAIL

<a id="repair-15"></a>

### Repair 15 — Explicit package inputs, final publication and accurate failure messages

- [F-01](review-code.md#round-15-f-01) · The primary traced the shared startup and reload paths. A standalone Go module compiled imports from _palette, .palette and testdata/palette. All three were skipped in the source walk. TestExplicitLocalImports failed to load a chain of these packages. The scanner now follows explicit Vulpine imports into otherwise skipped package directories. Only direct files in each named package and their declared inputs are included. Unrelated data stays excluded. The live approval label reflected a change to the hidden helper after 9.16 s.
- [F-02](review-code.md#round-15-f-02) · The specialist distinguished publication from idle test-only edits. In a disposable module adoption accepted the candidate while a new Go build failed on the test package. Removing a test file before poll publication also produced a superseded error. TestPackageDeclarationAtPublication failed at startup and reload. The final publication and supervisor adoption checks now include the captured test identity, retained locally through terminal release. Healthy idle test-only saves still avoid a rebuild. TestPackageChangesDuringHandoff rejects a changed candidate.
- [F-03](review-code.md#round-15-f-03) · The specialist traced the suppression. Using two unreadable files, the next scan named b.go while all four following polls left the display at a.go. TestChangedScanFailure caught the lost second error. The watcher now suppresses only repeated identical messages. The terminal showed each unreadable path in order and then recovered.
- [F-04](review-code.md#round-15-f-04) · The specialist traced the missing diagnostic to launch. With a private compiler shim failing the first build and holding the second, the real terminal still had no STALE indication after two seconds. TestFallbackFeedback checks a bounded, sanitized diagnostic in the initial fallback message. The same probe now displayed STALE and the compiler error while the retry waited. The successful retry cleared both.

**Verification** · All affected packages, ordinary and race suites for 84 packages, vet, package checks, formatting, diff checks and Windows builds passed. At 92×28 the native PTY test measured 11.16 s from save to the new label during the project checks. Repeating it alone took 4.63 s. The same step remained selected and the process exited cleanly.

- **Review** · [Round 16](review-code.md#round-16) · FAIL

<a id="repair-16"></a>

### Repair 16 — Keep workspace path validation relative to the original checkout

- [F-01](review-code.md#round-16-f-01) · The primary identified the path alias. An ordinary build in a disposable vulpine module could not find ../src/go.mod. The same bytes and Go command in snapshot/src returned success. This is independent of duplicate reference handling.

**Verification** · TestSnapshotAbsoluteWorkspace reproduced a successful private build despite a missing ../src. The workspace resolver now checks each original use path before the private build. Unresolved paths and references outside this single-module checkout return a diagnostic. The test passed three times, including correction, aliases, duplicates and disabled workspaces. A terminal retained the selected approval with a missing-path diagnostic and restored the label 2.52 s after correction. All affected and full tests, race, vet, package checks, formatting, diff checks and cross-builds passed.

- **Review** · [Round 17](review-code.md#round-17) · PASS

- **Review** · [Round 18](review-code.md#round-18) · FAIL

<a id="repair-18"></a>

### Repair 18 — Preview the effective permission warning and reuse the run notification sink

- [F-01](review-code.md#round-18-f-01) · The primary identified the missing state. The coordinator traced snapshot.go:348 and preview_forms.go:94–104 to the footer and independent picker height check in view.go:154–180 and 1884–1898. TestConnectionWarning and TestFullAccessWarningRendersAtBottom cover the production behavior. None of the four status examples enables it.
- [M-001](review-code.md#round-18-m-001) · The preview originally created a fresh sink for each event and inferred a completed stream from the last transcript role.

**Verification** · TestPreviewFullAccess failed with a missing scene while both production warning tests passed. The new fullaccess fixture seeds effective permissions in memory and reuses the ordinary login menu and dismissal. Four status presets showed the warning. At 80×1 the production renderer returned the warning with a size error. The preview controller uses the only visible row for the replay diagnostic. At 80×6 in a disposable macOS terminal the picker reported the same constraint, recovered at 100×32 and returned to the footer after dismissal. Switching to the regular login picker showed no warning.

**Maintenance** · Verified and applied with automatic maintenance enabled. Each replay now retains a production notification sink on its own runner for the current operation. TestPreviewStreamReplacement passed before and after the change. The real terminal showed one final Markdown reply replacing the partial response. All four affected packages, the ordinary and race suites for 84 packages, vet, package checks, formatting, diff checks, both Windows builds and the ordinary dependency check passed.

- **Review** · [Round 19](review-code.md#round-19) · PASS

- **Review** · [Round 20](review-code.md#round-20) · FAIL

<a id="repair-20"></a>

### Repair 20 — Keep private builds bound to captured source and module inputs

- [F-01](review-code.md#round-20-f-01) · The specialist traced the module override on launch and reload. The coordinator reproduced it with private copies and Go 1.26. Even an absolute override pointing at the live standard go.mod read a temporary syntax error. An alternate relative dev.mod worked in the original and failed in the copy. A live overlay JSON descriptor can also change the outcome.

**Verification** · TestSnapshotInputOverrides reproduced the relative lookup failure, reads of a live alternate module and overlay, and a saved go.mod error hidden by a valid alternate file. The preview compiler now clears the two input overrides for its own build, so it uses the captured files. The initial go run still uses the developer environment. The guide explains that distinction. Build tags remain effective. The new test, workspace cases and build path check passed twice. With invalid live overrides a macOS terminal refreshed the selected approval in 5.12 s, reported an invalid saved go.mod while retaining the last frame and recovered after correction. The four affected packages, 84-package ordinary and race suites, vet, package checks, formatting, diff checks, both Windows builds and dependency checks passed.

- **Review** · [Round 21](review-code.md#round-21) · PASS

- **Review** · [Round 22](review-code.md#round-22) · PASS

## Final Verification

Terminal checks used macOS, a disposable checkout and a private tmux server or a native PTY. Timings refer to individual runs on one machine. The repair entries give the tested state for each later probe. The incremental pass at [Round 8](review-code.md#round-8) preceded the failed complete review at [Round 9](review-code.md#round-9). Final acceptance rests on the complete [Round 22](review-code.md#round-22) and the evidence below.

| Scenario | Evidence | Result and limits |
| --- | --- | --- |
| S1.1 | TestPreviewCatalog and TestPreviewPublishedInventory | Sequential replay matched direct jumps for 113 checkpoints across 26 scenes. The guide enumerates the same ordered step IDs. |
| S1.2–S1.5 | TestPreviewSurfaces, TestPreviewCursorPaint, TestPreviewFullAccess and TestPreviewStreamReplacement | Checked connection outcomes, stream and tool events, editor movement, completion, mouse selection, sidebar, persistent permission warning, decision forms and stream replacement. Inputs used inert data. |
| S1.6 | TestPreviewBlockedPicker, TestPreviewApprovalDivergence and TestPreviewParityAndDivergence | Tiny picker, wrong choice, removed step and unavailable sidebar produce a diagnostic with the actual state. |
| S2.1–S2.2 | TestMenuAndPlayback, TestEveryMenuCheckpoint and TestGroupedMenu | Menu dismissal restores the frame. Direct search, boundaries, replay, stepping, pause, restart and late tick assertions passed. |
| S2.3–S2.4 | TestAppearanceAndFeedback and TestShortMenuShowsPhysicalSizeAndSelection | Verified theme and status choices, focus and resize, safe feedback, recovery and quit. At 19×3, a failed test exposed hidden choices. Compact headers now reserve space for the selection. |
| S3.1–S3.2 | TestBuildInputs, TestFilesystemNames, TestLinkedSource, TestTransientInputs, TestBuildDirectoryActivity and TestLatestBuild | Covered additions, renames, removals, ignored files, coalescing and edits across compilation and handoff. The original tests missed the two [Round 11](review-code.md#round-11) combinations. S6.2 and S6.3 cover those cases. |
| S3.3–S3.4 | TestLatestBuild, TestRequireExecutable, TestRetryInputError, TestBrokenInputRecovery, TestVerboseDiagnostics and TestBuildCancellation | Bounded logs and correction passed. Cancelling a shell build prevented a delayed child from writing a marker. |
| S4.1–S4.2 | TestLaunchConditions, TestRejectUnexpectedArguments, TestResume, TestEditsDuringAdoption | Entry guards, paused selection after serialization, deleted steps, recovery and changed revisions passed. |
| S4.3–S4.4 | TestInstanceLifecycle, TestBuildStopsOnWorkerFailure and architecture import tests | Private directories, failed launch and cleanup passed. Both required and forbidden import directions were exercised. |
| S5.1 | TestPreviewMatchesOrdinaryModel and live terminal capture | Compared startup, provider choice, draft, command and approval frames at 81, 110 and 162 columns using equivalent fixtures. A real style save changed ANSI 35 and ❯ to ANSI 90 and ◆ at the same selected step in 4.74 s. Repeating the change after Repair 4 at 90×27 took 8.38 s. |
| S5.2 | macOS PTY, then isolated tmux split, zoom and restore | PTY resized from 120×34 to 92×28 and returned to the original screen after quit. The 162-column tmux window split into 81 and 80 columns. The picker survived zoom and restore. MEMORY appeared at 110 columns and disappeared at 109. The PTY test supplied terminal color-query replies. No GUI font comparison was performed. |
| S5.3 | Live edits under the [terminal acceptance procedure](../../../docs/tui-preview.md#terminal-acceptance-procedure) | Three consecutive saves settled on C. An invalid function preserved C and stepping. Correction restored D and cleared STALE. An altered Down handler visibly selected No and identified the blocked approval step. Restoring the handler reached the intended choice. The second instance retained its editor and defaults. After Repair 7 a native PTY refresh took 6.05 s. A two-instance run after Repair 9 settled on the third save in 10.96 s and recovered from an error in 9.32 s. The separate output and link checks after Repair 10 passed. Their combination failed in Round 11 and passed with private compilation in S6.3. |
| S5.4 | Independent ordinary window, exit, HTML regression and cross-build | The ordinary login picker remained unchanged through preview navigation and exit. Synthetic home file contents and timestamps survived, and no preview or compiler scratch directories remained. Both Windows amd64 commands compiled. The Go CLI tests include render list and self-contained HTML checks. |
| P4 | `go test ./...`, `go test -race ./...`, `go vet ./...`, `sh scripts/check-package-tests.sh`, `gofmt -l cmd internal benchmarks`, `git diff --check` | All passed after Repair 10, on the unchanged Round 11 target, after T006 and after Repairs 12, 13, 15, 16, 18 and 20. Both Windows amd64 commands also compiled. [Round 22](review-code.md#round-22) repeated the eight independent checks. The ordinary and race suites each passed for all 84 packages with package parallelism 2. The ordinary command's dependency list did not include the developer controller. |
| S6.1 | TestSnapshotContents, TestSnapshotBuildPath, TestSnapshotInputOverrides and TestSnapshotAbsoluteWorkspace | The compiler saw private source and asset contents while their live counterparts changed. It saw local module metadata, a private workspace file, test declarations and invalid entries. Personal state and unrelated data stayed outside the capture. |
| S6.2 | TestTransientInputs, TestSnapshotRevision and disposable terminal probes | In initial and reload paths, an input created only during compilation could neither change a good build nor conceal a failure. The real preview retained the previous approval and reported a missing import, matching a fresh Go build. Persisting the dependency restored the selected label. A transient invalid go.work left no stale failure. |
| S6.3 | TestBuildDirectoryActivity, TestVanishingOutputDirectories, TestSnapshotContents, TestLatestBuild and TestEditsDuringAdoption | A local source link pointed to the root. With new files created and removed every 45 ms beside it and in dist, the label changed in 6.30 s. A syntax error and recovery also appeared during continuous writes. The superseded revision and handoff checks passed. |
| S6.4 | TestSnapshotBuildPath, TestBuildStopsOnWorkerFailure, TestBuildCancellation and macOS terminal | Private compilation paths were empty between builds and after a worker failure. A native PTY refreshed in 4.87 s at 92×28. While running the project checks, three rapid edits in two previews settled on the latest label in 19.76 s. Correction took 7.46 s. Both instances retained their selections. After Repair 12 another native terminal refresh took 7.09 s with the project checks running. A forced worker exit restored the terminal modes, cursor and primary screen. No delayed compiler marker or private directory remained. At 92×28 after [Repair 15](#repair-15), a warm save took 4.63 s alone and 11.16 s during the full checks. |

### Final disposition

- **Acceptance** · [Round 16](review-code.md#round-16) verified the four cases from [Round 15](review-code.md#round-15). [Round 17](review-code.md#round-17) verified R16-O-01 after [Repair 16](#repair-16). [Round 18](review-code.md#round-18) identified one additional missing scene and one maintenance suggestion. [Round 19](review-code.md#round-19) verified both changes in [Repair 18](#repair-18). [Round 20](review-code.md#round-20) identified compiler overrides. [Round 21](review-code.md#round-21) verified [Repair 20](#repair-20). The complete review in [Round 22](review-code.md#round-22) passed on the same implementation, with no open findings or evidence gaps.

## Unresolved Matters and Historical Gaps

- **History and limits** · Eleven formal reports were available at the controlled stop. [Round 7](review-code.md#round-7) records the discarded specialist attempt and its isolated replacement. All four maintenance suggestions were applied. No scenario decisions, refutations or follow-up checks are pending. The live checks cover macOS terminal rendering. GUI font appearance was not compared. A wide ordinary approval frame showed a duplicate MEMORY heading in the production view at 118 columns. Product layout changes are outside this preview task.
