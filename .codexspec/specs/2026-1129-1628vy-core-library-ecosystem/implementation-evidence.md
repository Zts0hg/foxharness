# Implementation Evidence: Reusable Fox Core and Scenario Packages

**Feature**: `2026-1129-1628vy-core-library-ecosystem`  
**Started**: 2026-12-10  
**Status**: T001–T036 implemented and verified; final complete-feature acceptance is recorded externally  
**Authority**: [requirements.md](requirements.md), [spec.md](spec.md), [design.md](design.md), [plan.md](plan.md), [tasks.md](tasks.md)

## Evidence Rules

Each implemented task records its actual test/subtest mapping and executed checks. New behavior uses observed red before implementation, then green; documentation-only corrections use deterministic checks. A passing focused task does not replace final full-suite, scenario self-check and independent code review. Pending tasks and scenarios remain pending.

The frozen pre-change authority and T001–T004 mappings/results are recorded separately in [compatibility.md](compatibility.md). Those four supplemental baseline test files and the committed historical payloads remain protected. This file records new-feature evidence rather than rewriting the legacy authority.

## T005 — Public Contract Leaf

The `agent` package defines owned host/session/run/scenario/tool/permission/observation/catalog values and interfaces. It has no concrete host or replacement runtime. Actual imports are only `context`, `encoding/json` and `time`. `ModelDefinition.ID` selects a configured model independently of the remote `Model`; authentication explicitly uses the existing `api-key`/`none` modes. Callbacks, credentials and host tool trust classification are excluded from JSON.

| Scenario | Actual tests | Verified behavior |
| --- | --- | --- |
| T005-S01 | `agent/contracts_test.go` — `TestPublicContractsCanBeUsedByAnOutsidePackage`; compile-time bidirectional `Host`/`Session` shape assertions | External-package access to the complete public interfaces, callback values and catalog; no concrete host stub |
| T005-S02 | `TestRunOptionsJSONPreservesInheritedAndEmptyTools`; `TestScenarioArgumentsAndOutcomeEvidenceSurviveJSON`; `TestConfigJSONOmitsCredentialsAndHostCapabilities`; `TestFailureRetainsTypedCauseWithoutSerializingIt` in `agent/contracts_test.go` | Nil/inherited versus explicit empty/narrow tools survives options/session/config JSON; raw string arguments and full known result evidence survive; secrets/callbacks/trust remain local; typed cancellation/error cause survives locally without serialization |
| T005-S03 | `internal/architecturetest/public_agent_boundary_test.go` — `TestPublicAgentRejectsProjectDependencies`, `TestPublicAgentUsesOnlyStandardLibrary`, `TestPublicAgentImportScan` | Project/internal aliases and nonstandard imports are rejected, actual public production imports are standard only, test-only dependencies are excluded, and an empty scan cannot pass |

Observed red before implementation:

- `go test ./agent -count=1` exited 1 while contracts were absent. With only package documentation present, the output explicitly reported undefined public `SessionOptions`, `Session`, `Catalog`, `RunRequest`, `Observer` and related contract values.
- `go test ./internal/architecturetest -run '^TestPublicAgentRejectsProjectDependencies$' -count=1` exited 1 for all seven project dependency cases before the public-leaf rule existed.

Observed green after implementation:

| Actual command/check | Result |
| --- | --- |
| `go test ./agent -count=1` | Exit 0 |
| `go test ./agent ./internal/architecturetest -count=1` | Exit 0; parent verification reported agent 0.608s and architecture 1.889s |
| `go list -f '{{join .Imports "\n"}}' ./agent` | Only `context`, `encoding/json`, `time` |
| `gofmt -l agent internal/architecturetest/public_agent_boundary_test.go internal/architecturetest/imports_test.go` | Exit 0, empty output after the final mechanical block-comment normalization |
| `git diff --check -- internal/architecturetest/imports_test.go docs/package-dependencies.md` | Exit 0 |
| `go doc ./agent` and selected public types | Complete readable paragraphs after correcting comment-only indentation; no API, JSON or function-body token change |

The dependency document and exact agent project-edge rule changed together. The standard-library scanner uses `go/build` with `FindOnly|IgnoreVendor`; the installed Go source was checked to verify that `IgnoreVendor` disables its module-aware `go list` fallback. The scanner therefore does not fetch fixture imports. No historical allowlist or frozen baseline was changed.

The final architecture-comment normalization only converted the new comments to the constitution-required block form. It made no semantic edit. Default host assembly, installed packages and executable extensions remain pending; T005 alone does not provide a working embedded host.

## T006 — Manifest and Resource Validation

`internal/packageconfig` validates manifest identity, explicit entry/tool declarations, independent package and host API versions, supported entry defaults and rooted resources before source acquisition or executable lookup. Worker arguments require JSON strings, including arguments after the executable. Schema documents are retained as raw JSON; complete schema compilation is the separate T007 boundary.

| Scenario | Actual tests | Verified behavior |
| --- | --- | --- |
| T006-S01 | `TestManifestSupportedForms`; `TestManifestEntryOptions` | Skills-only, worker-only, mixed and tool-only packages; explicit entry identities; provider-safe tool names; configured defaults and nil/empty tool selections survive serialization |
| T006-S02 | `TestManifestVersionCompatibility`; `TestManifestInvalidDeclarations/unknown_execution_field`; `TestManifestInvalidDeclarations/unknown_option` | Closed/open host API boundaries; independent package release; malformed, empty, reversed and unsupported selectors rejected; unsupported execution fields rejected |
| T006-S03 | `TestManifestInvalidDeclarations`; `TestValidateResourcesUsesOpenedRoot`; `TestValidateResourcesRejectsMissingAndNonregularFiles`; `TestValidateResourcesRejectsEscapingLinks`; `TestValidateResourcesRejectsFIFOWithoutBlocking` | Names, duplicates, declarations, required workers and declared resource containment; missing/nonregular resources and escaping links rejected; resource validation neither executes workers nor resolves interpreters |
| T006-S04 | `TestManifestBoundaries` | Exact 1 MiB manifest and maximum identity lengths accepted, excess rejected; maximum derived tool name is 62 bytes |

Observed red before implementation:

- `go test ./internal/packageconfig -count=1` exited 1 because the new manifest API was undefined.
- `go test ./internal/architecturetest -run '^TestPackageConfigDependencyBoundary$' -count=1` exited 1 because the forbidden packageconfig-to-runtime edge was not rejected.
- `go test ./internal/packageconfig -run '^TestManifestInvalidDeclarations/null_command_argument$' -count=1` exited 1 because JSON null was silently converted to an empty command argument. Strict string-array decoding then corrected that new behavior.

Observed green after implementation:

| Actual command/check | Result |
| --- | --- |
| `go test ./internal/packageconfig ./internal/architecturetest ./agent -count=1` | Exit 0; parent verification reported 0.704s / 2.048s / 1.304s |
| `go vet ./internal/packageconfig` | Exit 0 |
| `gofmt -l internal/packageconfig internal/architecturetest/packageconfig_boundary_test.go` | Empty output |
| `git diff --check -- go.mod docs/package-dependencies.md internal/architecturetest` | Empty output |
| SHA-256 of all four supplemental frozen baseline test files | Unchanged from the P0 authority |

The new package permits only the public `agent` project dependency; the rule and dependency document changed together. `jsonschema-go` remains pinned at v0.4.3 and was promoted from indirect to direct dependency without modifying go.sum. The full future package graph remains T008 work. No installation or worker execution is implemented by this task.

## T007 — Bounded Schema Compilation and Argument Validation

`CompileSchema` returns an immutable `CompiledSchema` for repeated argument validation. Manifest parsing and direct validation compile worker/tool schemas before enabling their declarations. Raw schema and argument bytes remain caller-owned and unchanged. Validation uses the pinned library's float64 JSON number representation and Go regular expressions; defaults and format/content annotations do not rewrite or assert input.

The pinned resolver does not completely validate schema keyword shapes, and typed decoding alone can conflate null with a boolean schema. The implementation therefore first validates decoded raw schema values against eight offline Draft 2020-12 meta-schemas copied unchanged from the pinned dependency. Its trusted initialization loader accepts only the exact embedded identities. User compilation uses a separate resolver with no external loader. Dialect/vocabulary checks walk schema positions while leaving example/default/const/enum values as data. Source notices, licenses and SHA-256 hashes accompany the copied assets.

| Scenario | Actual tests | Verified behavior |
| --- | --- | --- |
| T007-S01 | `TestCompileSchemaLocalReferences`; `TestCompileSchemaBooleanAndRootShape`; `TestCompileSchemaRejectsMalformedKeywords`; `TestCompiledSchemaConcurrentValidation`; `TestManifestCompilesSchemaDeclarations` | Local pointer/anchor references, numeric types, required fields, valid/invalid instances, root/keyword shape, immutable reuse and attributed validation at the manifest boundary |
| T007-S02 | `TestCompileSchemaDraftAndVocabulary`; `TestCompileSchemaChecksOnlySchemaPositions`; `TestCompileSchemaCannotLoadExternalReferences` | Unsupported dialects/required vocabularies and unresolved references fail; annotation data is not mistaken for schemas; an HTTP observer receives zero requests; user references to trusted meta-schema URLs cannot access the initialization loader |
| T007-S03 | `TestCompiledSchemaBoundsAndAnnotations`; raw-byte comparisons in `TestCompileSchemaLocalReferences` and `TestCompileSchemaDraftAndVocabulary` | Exact 1 MiB schema/argument boundaries include whitespace; excess and malformed input fail; defaults and format/content annotations remain nonasserting and nonrewriting |

Observed red before implementation:

- `TestManifestCompilesSchemaDeclarations` failed against T006: unknown type, old draft, negative minimum length, nested null and zero multiple declarations were incorrectly accepted.
- The new compilation tests then failed to build because `CompileSchema` and `CompiledSchema` did not yet exist.

Observed green after implementation:

| Actual command/check | Result |
| --- | --- |
| `go test ./internal/packageconfig -run '^(TestCompile\|TestCompiled\|TestManifestCompilesSchemaDeclarations)' -count=1` | Exit 0, 1.537s |
| `go test ./internal/packageconfig -count=1` | Exit 0, 1.301s |
| `go test ./internal/packageconfig ./internal/architecturetest ./agent -count=1` | Exit 0; parent verification reported 1.036s / 7.730s / 1.744s |
| `go test -race ./internal/packageconfig -run '^(TestCompile\|TestCompiled\|TestManifestCompilesSchemaDeclarations)' -count=1` | Exit 0, 3.175s |
| `go vet ./internal/packageconfig` | Exit 0 |
| `gofmt -l internal/packageconfig` | Empty output |
| Embedded asset comparison with the pinned module cache | All eight JSON files match byte-for-byte and by SHA-256; parent independently verified every file |

The compilation result keeps the dependency's resolved schema private. No library version, legacy parser, frozen baseline or historical allowlist changed. Installed-package activation and execution remain later tasks.

## T008 — Executable Dependency Boundaries

The reviewed new package graph is enforced with exact project-edge rules and documented in `docs/package-dependencies.md`. The public import scanner permits only the standard library plus the specific public/assembly edges. A separate syntax-based check follows local aliases and reachable method signatures without confusing constructor bodies with public API types. Existing runtime/engine/app ceilings, the exact existing runtime-client inventory, sole engine assembler and empty historical ledger remain intact.

| Scenario | Actual tests | Verified behavior |
| --- | --- | --- |
| T008-S01 | `TestCoreLibraryDependencyRules`; `TestPublicPackageImportPolicies`; `TestPublicAgentUsesOnlyStandardLibrary`; `TestForthcomingPublicPackageImports` | Exact reviewed edges and import provenance; helper allows agent but rejects host/third-party imports; constructor allows only agent/default assembly; actual forthcoming package scans activate when files exist |
| T008-S02 | `TestCoreLibraryBackEdgesRemainForbidden`; `TestCoreLibraryKeepsHistoricalLedgerEmpty`; `TestPublicAPITypeBoundary`; `TestPublicPackagesDoNotExposeInternalTypes`; existing production architecture and entryfixture tests | Presentation/inner-core back-edges rejected; no reopened allowance; public internal signatures/alias chains rejected while private construction remains valid; frozen payloads intact |

Observed red before implementation: the new dependency/back-edge tests failed against the old defaults. API fixtures then exposed missing private-alias, cross-file-alias and reachable-method checks before those checks were implemented. After recovery from a server interruption, `go test ./internal/architecturetest ./internal/testsupport/entryfixture ./internal/packageconfig ./agent -count=1` reproduced the still-incomplete public import policy: extension-to-agent and fox-to-agent/agenthost were rejected. Exact allowed import sets corrected that boundary without broadening other imports.

Final executed command: `go test ./internal/architecturetest ./internal/testsupport/entryfixture ./internal/packageconfig ./agent -count=1` exited 0 (1.742s / 0.992s / 1.665s / 1.174s). `gofmt -w` formatted the six touched architecture files, and the scoped `git diff --check` passed. The documentation distinguishes the reviewed future graph from implemented components. Actual extension/fox scans are explicitly skipped while those directories are absent; this is not evidence of a working host/helper. No legacy profile, engine assembly or historical allowance changed.

## T009 — Scoped Records and Generation Leases

Selections use atomic rename under a stable scope lock. Startup takes user then project locks, applies whole-package precedence, and acquires shared generation leases before releasing selection locks. Cleanup takes a nonblocking exclusive generation lease and refuses selected content. OS locks release on process exit; their stable files are not unlinked. Invalid project selections do not fall back. Mutation preserves unknown document, record and source fields.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T009-S01 | `TestStoresScopePrecedenceAndMetadata`; `TestStoresSameAuthorityAndAbsentScope`; `TestConcurrentStoreMutationsPreserveRecords` | Scope identity, unknown metadata, whole-record override, absent read-only scopes, identical physical roots and serialization |
| T009-S02 | `TestProjectRootResolution` | Nearest Git directory/worktree file, outside-Git working directory and explicit root |
| T009-S03 | `TestInvalidProjectSelectionNeverFallsBack`; `TestStoreMutationFailureRetainsSelection`; `TestRecordCommitFailureBoundaries`; `TestStoreLockWaitCancellation` | Invalid shadows, malformed documents, callback/temporary-file/rename failure and lock cancellation preserve selection; post-rename sync failure reports the committed state |
| T009-S04 | `TestGenerationLeasePreventsCleanup`; `TestGenerationLeaseReleasedByProcessExit`; `TestSnapshotCancellationReleasesScopeLocks`; `TestCancelledGenerationCleanupKeepsContent` | Active content survives cleanup; actual subprocess exit releases its lease; cancelled snapshots release scope locks; cancellation does not begin content deletion |
| T009-S05 | `TestStoresRejectSymlinkAuthorities`; `TestStoreOpenedObjectReplacement`; `TestStoreRejectsSpecialOpenedObjects`; `TestRecordCommitFailureBoundaries` | Rooted scope/record/lock/content/lease confinement, replacement rejection, pre/post-open FIFO rejection and failed temporary writes/rename |

Observed red: the initial storage tests failed on missing APIs. Fault-injection tests then failed on missing write operations. Concurrent first creation exposed macOS `openat` returning ENOENT; an isolated two-opener reproducer failed repeatedly before exclusive creation with EEXIST handling passed 20 repetitions. A cancelled lease wait incorrectly returned a successful rejected selection; its regression failed before returning the context error and closing acquired resources. A cancelled cleanup deleted unselected content; its regression failed before transaction-context checks prevented new deletion.

Final checks: `go test ./internal/packageconfig ./internal/architecturetest ./internal/testsupport/entryfixture ./agent -count=1` exited 0 (1.591s / 1.693s / 0.360s / 0.952s). `go test -race ./internal/packageconfig -count=1 -timeout=60s` exited 0 (3.601s). `go vet ./internal/packageconfig` exited 0. All package Go files were formatted. Windows/amd64 and Linux/amd64 `go test -c` succeeded with binaries confined to a temporary directory; execution was verified on darwin/arm64 only. No source directories are deleted and no legacy profile or payload fixture changed.

## T010 — Immutable Local and Fixed-Git Acquisition

The candidate manifest filename is `fox-package.json`. Acquisition receives an empty owned staging root; it never changes developer source. Relative internal links remain links, escapes/special files fail, VCS administrative directories are excluded, and regular files are checked after opening. A bounded consumer-owned probe is mandatory for any worker declaration; mutation during probing invalidates the candidate. Git uses a saved full commit unless the caller explicitly clears it to request a new revision. Secret-bearing URLs and executable remote helpers are rejected before commands.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T010-S01 | `TestAcquireLocalSnapshot`; `TestAcquirePreservesConfinedLinks` | Deterministic generations, executable modes, excluded VCS internals, unchanged original and stable snapshots after source edits |
| T010-S02 | `TestAcquireGitPinsCommit` | Local Git repository, stored full commit, moved branch ignored on fixed update, explicit revision change accepted |
| T010-S03 | `TestAcquireRejectsInvalidSourceAndResources`; `TestSnapshotRejectsReplacedFile`; `TestAcquireRejectsSpecialFiles`; `TestAcquireRejectsCredentialURLs` | Missing source/resource, malformed manifest, escaping links, replaced identity, FIFO and unsafe provenance rejected |
| T010-S04 | `TestAcquireWorkerRequiresProbe`; `TestAcquireCancellationStopsProbe`; `TestAcquireRejectsProbeContentMutation` | Skills-only needs no probe; missing/rejected/timed-out probes cannot return candidates; observed content changes fail |
| T010-S05 | `TestCommandBoundsIndependentStreams`; `TestCommandCancellationAndDescendantCleanup`; `TestAcquireCancelledGitStartsNoNextCommand` | Independently bounded stdout/stderr, cancellation, inherited-output descendant detection, TERM/KILL/Wait cleanup, stable post-cleanup heartbeat and no retry after cancellation |

Observed red: acquisition tests initially failed on undefined Acquirer/Candidate. Probe mutation returned a successful stale manifest until before/after digest comparison rejected it. Credential-bearing URL fixtures reached the command port before explicit address validation rejected them.

Final executed checks: `go test ./internal/packageinstall ./internal/packageconfig ./internal/architecturetest ./internal/testsupport/entryfixture -count=1` exited 0 (1.332s / 1.261s / 1.700s / 1.270s); `go test -race ./internal/packageinstall -count=1 -timeout=60s` exited 0 (4.997s); `go vet ./internal/packageinstall` exited 0. Go files were formatted. Actual worker transport binding remains T015; no test here claims real extension initialization. Process errors retain cleanup evidence; callers must not delete staging if ownership cleanup is unresolved.

## T011 — Atomic Publication, Selection and Managed Removal

Management holds the explicit scope lock across preparation and selection. Staging is exclusive and rooted; publication uses rename and never overwrites an existing generation. Reused content must match the validated digest. A selection commit is reported independently from subsequent cleanup. Active old generations remain leased; cleanup can be retried after release. Unresolved process cleanup retains staging and attributable cancellation/cleanup errors. When the source contains the selected host's storage, its actual directory identity is excluded from snapshots, preventing recursive cache copying while preserving other source content.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T011-S01 | `TestManagerInstallUpdateRemove`; `TestManagerUpdateFailureRetainsSelection/different-name`; `TestManagerRequiresExplicitScope` | First install, same-scope duplicate refusal, required explicit scope and matching update identity |
| T011-S02 | `TestManagerUpdateFailureRetainsSelection`; `TestManagerProbeFailureAndFirstInstall`; `TestManagerDoesNotReplaceExistingCorruptGeneration`; T009 atomic-write fault tests | Resource/probe/publication/selection failure preserves the old record; failed first install creates no selection; invalid existing content is never overwritten |
| T011-S03 | `TestManagerInstallUpdateRemove`; `TestManagerRemoveReportsCleanupFailure`; `TestStagingRejectsReplacement` | Selection removal, active-generation retention, later cleanup, separate cleanup failure and unchanged developer source |
| T011-S04 | `TestManagerGitUpdateRevisionAndCancellation`; `TestManagerCanInstallItsProjectRoot`; `TestStagingPublicationIsSeparateFromSelection` | Saved Git commit, explicit revision change, deterministic local resnapshot, publication without fabricated selection and self-hosted source exclusion |
| T011-S05 | `TestManagerGitUpdateRevisionAndCancellation`; `TestManagerRetainsStagingWhenProcessOwnershipUnresolved`; T010 real-process cleanup tests | Cancellation stops acquisition without selecting/retrying; safe staging is removed; unresolved process ownership retains staging and old selection |

Observed red: management/staging tests failed on missing Manager/Stage/publication APIs. A source equal to the project root then recursively copied its live staging until path length failure; excluding the selected storage's actual directory identity made both initial installation and repeat update pass without content drift.

Final checks: `go test ./internal/packageinstall ./internal/packageconfig ./internal/architecturetest ./internal/testsupport/entryfixture -count=1 -timeout=90s` exited 0 (3.316s / 1.860s / 7.221s / 3.037s); `go test -race ./internal/packageinstall ./internal/packageconfig -count=1 -timeout=90s` exited 0 (10.950s / 8.682s); `go vet ./internal/packageinstall ./internal/packageconfig` exited 0. Go sources were formatted. Known host registrations and the real worker probe are bound by T015; these tests do not claim that integration is complete.

## T012 — Public Worker Author Helper

The public `extension` package provides typed registrations, exact manifest-derived initialization identities, workflow Core.Run/progress capabilities, run-owned tools and cancellation. The framed reader dispatches independently from handlers, writes are serialized, and error.data retains typed partial results without emitting both result and error. Schema digests sort object keys and preserve number lexemes; this is an identity convention, not RFC 8785 or schema enforcement. Known cancelled responses have a bounded 4096-ID retirement window; unknown/duplicate or evicted late responses fail the protocol. A write still blocked 100ms after cancellation closes the transport; completed writes preserve the connection and retire the cancelled wait.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T012-S01 | `TestWorkerInitializationAndNestedStage`; `TestIndependentWorkerBuildAndInitialize`; `TestSchemaIdentityIsDeterministic` | Exact identities, independent executable build/handshake, stable schema identity |
| T012-S02 | `TestWorkerRejectsRegistrations` | Invalid/duplicate/unimplemented registrations, unsupported wire version and mismatched schema identity fail |
| T012-S03 | `TestWorkerInitializationAndNestedStage`; `TestWorkerToolCancellation`; `TestWorkerInvocationCancellationRetiresStage`; `TestPeerCancellationInterruptsBlockedWrite` | Workflow waiting for a stage still serves a nested tool; ordinary tool cancellation retains partial result; invocation cancellation retires a late stage response; stalled writes terminate boundedly |

Observed red: helper tests failed on missing contracts/Serve. The independent fixture test failed before its worker entry point existed. A deterministic blocked writer remained stuck after cancellation. Its first correction exposed a repeatable completed-write/cancellation race (12 failures in 20 invocation-cancellation runs). A bounded write-completion grace period plus cancellation retirement corrected both cases; 20 repetitions passed together.

Final checks: `go test ./extension ./internal/testsupport/scenariofixture ./internal/architecturetest ./internal/testsupport/entryfixture -count=1 -timeout=60s` exited 0 (0.790s / 2.480s / 2.348s / 1.589s); `go test -race ./extension -count=1 -timeout=30s` exited 0 (2.665s); `go vet ./extension ./internal/testsupport/scenariofixture/...` and `git diff --check` exited 0. The actual public extension import/type checks now execute instead of skipping; only the not-yet-created fox constructor still skips. Real host process ownership remains T013.

## T013 — Typed Host Protocol and Worker Process Ownership

The typed extension client preserves partial core/tool/workflow evidence across RPC errors and serializes concurrent calls with distinct ordered identities. `internal/extensionproc` binds a worker command to its opened generation, verifies registration, independently bounds startup and stderr, monitors protocol/exit/overflow, and closes the entire process tree with a fresh five-second cleanup deadline. Its immediate child is waited once. Candidate mode forbids execution and discards core callbacks. Cleanup failure remains a typed error for staging/lease ownership decisions; failed instances never restart automatically.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T013-S01 | `TestClientConcurrentToolCallsAndCancellation`; `TestWorkerStartsInvokesAndCloses`; `TestClientPreservesCorePartialOutcome` | Concurrent correlation, real-process workflow/tool calls and typed partial results |
| T013-S02 | `TestWorkerRejectsProtocolAndStartupFailures`; T012 cancellation/late-response tests | Invalid JSON, oversized framing, unknown response and mismatched registration fail; known retired responses cannot finish a later call |
| T013-S03 | `TestWorkerRejectsProtocolAndStartupFailures`; `TestProbeRejectsExecutionWithoutCallingCore`; `TestWorkerRemainsUnavailableAfterUnexpectedExit` | Missing executable, parent deadline, startup exit, active-call exit and probe isolation |
| T013-S04 | `TestWorkerStartsInvokesAndCloses`; `TestWorkerCleanupFailureRetainsTypedEvidence`; `TestWorkerRemainsUnavailableAfterUnexpectedExit` | Idempotent bounded cleanup, separate typed ownership failure and no hidden restart |
| T013-S05 | `TestWorkerRejectsProtocolAndStartupFailures`; `TestWorkerReapsDescendantAfterLeaderExit` | Independent protocol/stderr limits and stable heartbeat after leader/descendant cleanup |

Observed red: typed client tests failed on missing NewClient/HostCallbacks; after implementation, nested core failure dropped supplemental workflow output before merging the outer partial outcome. Process tests failed on missing Config/Start; then an explicit diagnostic test showed that the public unavailable error hid protocol rejection details before the message retained its attributable reason.

Final checks: `go test ./extension ./internal/extensionproc ./internal/architecturetest ./internal/testsupport/scenariofixture ./internal/testsupport/entryfixture -count=1 -timeout=60s` exited 0 (0.719s / 2.254s / 6.768s / 5.335s / 2.426s); `go test -race ./extension ./internal/extensionproc -count=1 -timeout=60s` exited 0 (1.714s / 5.087s); `go vet ./extension ./internal/extensionproc` exited 0. Go sources were formatted. Invocation token/stage admission and nested run cancellation proofs remain T014/T022.

## T014 — Nested Calls, Bound Stages and Run-Owned Cancellation

A worker instance admits core requests only for the exact active invocation/token pair and only one stage at a time. Stage cancellation follows the owning invocation and protocol lifetime. Invocation return revokes the token, cancels any remaining stage and waits for its admitted host callback to finish before releasing outer ownership. Tools receive no stage token; ordinary and child tool calls retain their independent run contexts. Caller-issued invocation IDs/tokens must be unique; the concrete dispatcher generates them at T022.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T014-S01 | `TestNestedStageCallsSameWorkerTool`; `TestWorkerInitializationAndNestedStage` | Real-process and independent raw-host workflow → core stage → same-worker tool → stage/workflow response |
| T014-S02 | `TestOrdinaryAndChildToolCancellation`; `TestNestedStageCallsSameWorkerTool` | Ordinary/child session/run/call identities without scenario tokens; optional scenario attribution does not provide Core to tool handlers |
| T014-S03 | `TestInvocationCancellationReachesHostStage`; `TestOrdinaryAndChildToolCancellation`; `TestScenarioCancellationCancelsNestedTool` | Owning cancellation reaches host stages, ordinary/child handlers and nested scenario tools; a later ordinary execution remains usable |
| T014-S04 | `TestStageCapabilitiesRejectUnknownConcurrentAndExpired`; `TestWorkerInvocationCancellationRetiresStage` | Unknown/expired tokens and concurrent attempts at an executing parent never reach the injected core; retired responses cannot complete a later execution |

Observed red: authority tests failed on the missing runStage admission boundary. The implemented binding now surrounds protocol invocation and admitted callbacks; no runtime loop or alternate session mechanism was introduced.

Final checks: `go test ./internal/extensionproc ./extension ./internal/testsupport/scenariofixture ./internal/architecturetest -count=1 -timeout=60s` exited 0 (2.081s / 0.431s / 2.374s / 1.726s); `go test -race ./internal/extensionproc ./extension -count=1 -timeout=60s` exited 0 (4.753s / 2.715s); `go vet ./internal/extensionproc ./extension` exited 0. Go files were formatted. Concrete session/capability narrowing and canonical scenario result aggregation remain T022.

## T015 — Validated Startup Catalog and Real Candidate Probe

Installation and startup share rooted manifest reading and deterministic content identity. Startup validates whole effective selections before starting workers or exposing capabilities; project selection remains authoritative even when rejected. Explicit entries, auxiliary skills, resource bytes and workers remain tied to the startup generation. Catalog/entry metadata is returned as owned copies. A structural cleanup-error port lets installation retain unresolved probe resources without importing the process implementation.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T015-S01 | `TestLoaderActivatesSupportedPackageForms` | Skills-only starts no process; worker, mixed and tool-only packages initialize exact registrations |
| T015-S02 | `TestLoaderProjectPrecedenceAndFixedGeneration` | Whole project override; corrupt project generation remains visibly rejected without user fallback |
| T015-S03 | `TestLoaderRejectsConflictsAndIncompatibility`; `TestLoaderRejectsEveryCollidingNewPackage`; `TestLoaderRechecksStartupAndReleasesRejectedLease` | Reserved command/tool names, API incompatibility, cross-package skill aliases, registration/prerequisite/resource failure reject whole packages |
| T015-S04 | `TestLoaderReturnsOwnedMetadataAndProtectsLeases`; `TestLoaderActiveWorkerRemainsBoundAcrossUpdate`; `TestSnapshotCanReleaseRejectedSelection` | Owned metadata, active worker/generation remains fixed, next startup activates update, rejected leases release independently |
| T015-S05 | `TestRealProbeFailureRetainsSuccessfulSelection`; `TestManagerRetainsExternalProbeCleanupFailure` | Real restricted worker receives permission_denied for core execution; probe mismatch cannot replace success; unresolved external cleanup retains staging |

Observed red: loader tests failed on missing startup/probe APIs. New colliding packages initially activated, a fixture attempting a core request was not yet implemented, and external cleanup errors initially removed staging; targeted tests demonstrated each missing behavior before correction. Shared generation and per-selection release tests likewise failed on missing APIs before extraction/addition.

Executed checks: `go test ./internal/packageloader ./internal/packageinstall ./internal/extensionproc ./internal/architecturetest -count=1 -timeout=60s` exited 0. `go test -race ./agent ./extension ./internal/packageconfig ./internal/packageinstall ./internal/extensionproc ./internal/packageloader ./internal/slash ./internal/architecturetest -count=1 -timeout=90s` exited 0 for every package. `go vet ./agent ./extension ./internal/packageconfig ./internal/packageinstall ./internal/extensionproc ./internal/packageloader` exited 0. Changed Go files were formatted. Session capability borrowing, permission-bounded mounting and presentation wiring follow in T016/T017 and later adapter tasks.

## T016 — Composite Session Services and Concrete MCP Mounting

The composite retains session-owned MCP services and references to host-owned package workers. Borrowing produces a separate MCP borrowed handle and capability reference. Closing a borrower releases its reference without closing or reconnecting the parent connection or worker. Parent services refuse closure/reconnect while children remain active; the package host refuses closure while session references remain. Mounting consumes a narrow MCPServices provider before the existing concrete type switch. Runtime and public contracts do not expose concrete MCP or package implementation types.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T016-S01 | `TestCompositeServicesBorrowWithoutTransferringOwnership`; `TestChildCompositeServicesPreserveMCPAndCeilings` | Combined MCP/package/host capability declarations; real child runs borrow correctly |
| T016-S02 | `TestCompositeServicesBorrowWithoutTransferringOwnership` | Owner/child close ordering, idempotent release, forbidden borrowed reconnect and workers remaining host-owned |
| T016-S03 | `TestMountUnwrapsCompositeOwnerAndBorrower`; `TestChildCompositeServicesPreserveMCPAndCeilings`; existing MCP baseline | Owner, borrowed and absent MCP handles mount through the provider; errors are preserved; child image calls reuse the parent's one live connection |
| T016-S04 | `TestChildCompositeServicesPreserveMCPAndCeilings`; `TestCoreLibraryDependencyRules`; `TestOnlyAuthorizedRuntimeClientsHaveProductionImports` | Read-only/explicit-empty/depth restrictions remain effective; only the exact loader → runtime capability-port edge is added |

Observed red: composite tests failed on missing NewServices, real mounting rejected the composite as an unknown external service, and the new exact dependency expectation was refused before the rule/document change.

Executed checks: `go test -race ./internal/packageloader ./internal/mcpintegration ./internal/childruntime ./internal/runtime ./internal/architecturetest -count=1 -timeout=120s` exited 0 (15.438s / 2.476s / 2.079s / 2.702s / 11.716s). `go vet ./internal/packageloader ./internal/mcpintegration ./internal/childruntime` exited 0. Changed Go files were formatted. Concrete package/host tool execution mounting remains T017.

## T017 — Permission-Bounded Tool Mounting

Package and host callbacks share the existing tool registry, permission decorator, frozen selection and executor. All names, including existing aliases, are checked before mounting any addition. Package callbacks remain untrusted and non-parallel; only host-owned registrations can assert read-only/parallel policy. Input schemas validate before dispatch, exact text and partial structured failures survive registry adaptation, and cancelled/closed/excluded callers cannot execute. A child-specific mounting seam binds new callbacks to the actual child assembly while preserving old tool contexts.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T017-S01 | `TestPackageToolsUseOneAdvertisedExecutionSelection`; `TestBoundMountUsesOwningRunIdentity`; `TestChildPackageToolsRespectPermissionsAndReadOnlyCeilings`; `TestFoxMountsExternalToolsBeforePermissionsAndSelection` | Advertised/executable/selected names match, real worker calls retain structured output and run correlation, child identity overrides stale parent context, permission rejection prevents callbacks |
| T017-S02 | `TestPackageToolsUseOneAdvertisedExecutionSelection`; `TestChildPackageToolsRespectPermissionsAndReadOnlyCeilings`; `TestMountRejectsAllCollisionsBeforeRegistryMutation`; `TestHostToolValidationCancellationAndExactContent` | Conservative package trust/parallelism, explicit host classification, read-only/empty/denied child ceilings, alias collision rejection before mutation, schema/cancellation/exact-text checks |
| T017-S03 | `TestWorkerFailureLeavesOtherCapabilitiesUsable` | Actual process exit makes later calls unavailable without restart; another package worker and ordinary capabilities remain usable; catalog attributes the failure |
| T017-S04 | `TestToolCallsKeepServiceAndGenerationOwnership`; T015/T016 ownership tests | Active callback blocks service closure; borrowed/session references retain removed generations and workers until orderly release, then managed cleanup succeeds |

Observed red: mounting/context helpers were absent, the child composition did not advertise callbacks, a second named worker fixture failed registration, and tool adaptation stripped text whitespace. Child correlation then exposed that the existing child path does not inject WithRunContext (unlike CLI/TUI/Autodev). Binding only the new callback adapters to the child assembly corrected the missing identities without altering legacy contexts. Permission-denial assertions use the correlated denial message: the existing engine intentionally does not set the model message's IsError for text-only tool results, so that baseline remains unchanged.

Executed checks: `go test -race ./internal/packageloader ./internal/childruntime ./cmd/fox ./internal/mcpintegration ./internal/architecturetest ./internal/testsupport/scenariofixture -count=1 -timeout=120s` exited 0 (33.175s / 2.836s / 8.965s / 3.716s / 27.219s / 4.882s). `go vet ./internal/packageloader ./internal/childruntime ./cmd/fox` exited 0. Changed Go files were formatted. Public default host construction and scenario admission remain later tasks.

## T018 — Structured Skill Plans and Prepared Execution

PlanArguments accepts a string slice directly and freezes skill metadata, hook commands, variables and fork agent selection. ExecutePrepared consumes that plan without reparsing command arguments or rereading mutable command metadata. ParseStructuredFrontmatter preserves explicitly empty tool arrays; omitted/null selections inherit. Legacy Plan/Execute retain ParseArguments and their historical empty-list behavior through the shared implementation.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T018-S01 | `TestStructuredArgumentsPreserveValuesThroughPreparedExecution` | Empty values, spaces and literal quotes remain distinct through planning and execution; later caller mutation does not alter the plan |
| T018-S02 | `TestPreparedExecutionUsesAssessedMetadataAndPreservesEmptyTools`; `TestStructuredForkIntersectsParentCapabilities`; `TestStructuredFrontmatterRetainsExplicitEmptySelection` | Frozen hooks/agent/effort/content and exact nil-versus-empty restrictions; inline/fork deny-all and parent intersections |
| T018-S03 | `TestCoreLibraryBaselineRawArguments`; `TestCoreLibraryBaselineForkFailureAfterHook`; existing executor/skilltool tests | Legacy parser, permission-visible plans, hooks and inline/fork outcomes remain unchanged |

Observed red: the structured/prepared/parser APIs were absent. Executed checks: `go test ./internal/slash/... ./internal/architecturetest -count=1 -timeout=60s` exited 0; `go test -race ./internal/slash/... ./internal/subagent ./internal/childruntime ./cmd/fox ./internal/architecturetest -count=1 -timeout=120s` exited 0 (4.711s / 2.659s / 1.784s / 1.963s / 4.308s / 18.550s). `go vet ./internal/slash/...` and `git diff --check` exited 0. Changed Go files were formatted. SHA-256 values of all four P0 compatibility test files still match the frozen authority.

## T019 — Invocation-Local Hook Diagnostics

WithHookObserver attaches a synchronous failure observer to one invocation context. The raw hook boundary reports the original before/after execution error before retaining legacy logging and nil wrapper returns. Deferred inline after-hooks retain the originating observer even when supplied a fresh completion context; shared executors do not share observers.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T019-S01 | `TestHookObserverRetainsRawErrorsWithoutChangingExecution` | Original exit errors and before/after phase retained exactly once in inline and fork paths, including deferred completion |
| T019-S02 | `TestHookObserversRemainInvocationLocal` | Concurrent invocation observers receive only their own errors; successful hooks emit no diagnostic |
| T019-S03 | `TestHookObserverRetainsRawErrorsWithoutChangingExecution`; existing hook and frozen fork baseline tests | Legacy wrappers remain nonblocking; one fork and unchanged hook counts/order |

Observed red: HookDiagnostic/WithHookObserver were absent. Executed checks: `go test ./internal/slash/... ./internal/subagent ./internal/childruntime ./cmd/fox -count=1 -timeout=90s` exited 0. The corresponding `go test -race` command exited 0 (5.226s / 1.967s / 2.752s / 5.037s / 17.741s); `go vet ./internal/slash/...` exited 0. Changed Go files were formatted. Hook warnings remain nonterminal evidence for the dispatcher.

## T020 — Canonical Fork Outcomes and Child Observations

Invocation-local observations forward live runtime facts and capture the complete child result plus its final outer error immediately after the child runtime returns. The frozen fork adapter retains parent identity and configuration, enters the existing child runner once and preserves legacy report adaptation. Failed cleanup after successful model completion remains an outer failure; an early rejected child never receives a fabricated run ID.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T020-S01 | `TestChildObservationRetainsCanonicalOutcomeAndLiveFacts`; `TestChildObservationCopiesArtifactAndWarningEvidence` | Canonical IDs, text, usage and ordered live facts; optional artifact/warning evidence is retained and copied |
| T020-S02 | `TestChildObservationRetainsFailuresAfterModelCompletion` | Model failure, cancellation and injected post-model cleanup failure retain their actual partial/canonical evidence |
| T020-S03 | `TestChildObservationsAreLocalAndDoNotInventRejectedRuns` | Concurrent observations remain local; a rejected depth-two child has no invented run |
| T020-S04 | `TestObservedForkUsesFrozenBindingAndRunsOnce`; T017 child permission tests | Frozen parent/configuration, one actual child and one after-hook; existing capability and permission ceilings remain authoritative |

Observed red: the child observation and frozen fork adapter APIs were absent. Normal text-only runtime results do not promise artifact paths; tests separately verify preservation of actual optional artifacts instead of inventing them.

Executed checks: `go test -race ./internal/childruntime ./internal/runtime ./internal/slash/... ./internal/subagent ./cmd/fox ./internal/architecturetest -count=1 -timeout=120s` exited 0 (2.810s / 2.180s / 3.710s / 1.794s / 2.812s / 5.160s / 11.431s). `go vet ./internal/childruntime ./internal/slash/...` exited 0. Changed Go files were formatted. The dispatcher and composition roots will map these internal observations to the public result contracts in subsequent tasks.

## T021 — Shared Skill Entry Dispatcher

The dispatcher resolves an explicit startup entry, validates strict string-array arguments and uses structured skill planning plus the original frontmatter bytes. Host/caller/entry/frontmatter tools intersect without collapsing deny-all. Existing preparation and fork mechanisms receive one frozen plan after injected policy and option validation; Formal Plan rejects shell/hooks/fork before effects. Inline entries execute the bound core, while fork entries retain canonical child evidence without a second model run. Hook errors become attributable nonterminal warnings.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T021-S01 | `TestSkillDispatcherExecutesBoundCoreWithExactArguments` | Supplemental task instructions, configured model/effort, exact empty/whitespace/quote values, actual run/usage and ordered observations |
| T021-S02 | `TestSkillDispatcherRejectsInvalidSelectionBeforeEffects`; `TestSkillDispatcherRejectsUnavailableExecutionBeforeEffects` | Missing/unknown/unavailable identity, malformed/non-string/null arguments and absent execution ports cannot start preparation or core work |
| T021-S03 | `TestSkillDispatcherFreezesIntersectionsAndAssessedPlan`; `TestSkillDispatcherRejectsPolicyAndFormalPlanBeforePreparation` | Four tool ceilings including every empty-list position, immutable assessed metadata, denied/missing policy, Formal Plan and invalid options before shell effects |
| T021-S04 | `TestSkillDispatcherStopsAfterPreparationCancellation`; unavailable-resource/port and invalid-option cases above | Actual in-flight shell cancellation cannot continue through its embedded error text into a model run |
| T021-S05 | `TestSkillDispatcherOwnsHooksAndRetainsForkFailures`; `TestSkillDispatcherDoesNotInventRejectedChildRun`; `TestSkillDispatcherSeparatesConcurrentInvocations` | Once-only inline/fork execution and after hook, before/after warnings, outer cleanup failure retains canonical child success, no fabricated rejected run, independent concurrent invocation evidence |

Observed red: dispatcher and binding APIs were absent. An additional regression demonstrated that missing execution ports must be rejected before preparation; the validation now precedes shell/hooks. Test expectations follow established zero-based skill placeholders, canonical read_file aliases and fallback ARGUMENTS text; the legacy substitution rules were not changed.

Executed checks: `go test -race ./internal/scenarioexec ./internal/slash/... ./internal/childruntime ./internal/architecturetest -count=1 -timeout=90s` exited 0 (3.487s / 4.654s / 3.952s / 5.818s / 12.842s). `go vet ./internal/scenarioexec ./internal/slash/...` exited 0. Changed Go files were formatted. Composition roots supply actual configured-model validation, permission assessment and runtime execution in later tasks.

## T022 — Lifetime-Bound Sequential Worker Stages

A host-owned callback router maps fresh invocation IDs and capability tokens to one frozen session binding. Worker object arguments validate against the compiled schema before effects. Each core request inherits the selected model/effort and can only narrow tools, turns and timeout. One stage runs at a time. Invocation retirement revokes admission, cancels owned work and waits for admitted callbacks before returning their results. Runtime errors and every executed run remain authoritative even when worker JSON claims success.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T022-S01 | `TestWorkflowUsesSequentialFrozenStagesAndSupplementalOutput`; `TestWorkflowUsesIndependentWorkerAndNestedTool` | Two ordered stages, frozen session/defaults, narrow empty tools, supplemental instructions/JSON and actual same-worker nested tool response |
| T022-S02 | `TestWorkflowRejectsEnlargementBeforeCoreAdmission`; `TestWorkflowRejectsConcurrentReentrantAndUnknownStages`; `TestWorkflowRejectsCoreReentryFromProgressObserver`; `TestWorkflowRejectsInvalidArgumentsBeforeWorkerEffects` | Model/effort/tool/budget bounds, concurrent/reentrant/unknown/expired rejection, strict schema and no extra core admission |
| T022-S03 | `TestWorkflowCannotHideStageFailures`; successful tool-level-failure observation in `TestWorkflowUsesSequentialFrozenStagesAndSupplementalOutput` | Failed/cancelled/transport/outer-cleanup failure retains all known runs, partial output and artifacts; successful canonical tool-error handling stays successful |
| T022-S04 | `TestWorkflowUsesSequentialFrozenStagesAndSupplementalOutput`; `TestWorkflowCancellationAndEarlyReturnWaitForOwnedStage`; existing transport cancellation tests | Ordered correlated facts/progress, cancellation rejects later stages, early worker return waits for cancelled owned work, expired progress is rejected |

Observed red: workflow/router APIs and the exact scenarioexec → extension dependency rule were absent. The independent fixture initially executed one stage; an additive two-stage mode now exercises both. A targeted progress-observer reentry test timed out because a recursive stage awaited the same observation lock; admission now returns session_busy while synchronous observation is active. Runtime execution remains injected rather than imported.

Executed checks: `go test -race ./internal/scenarioexec ./internal/extensionproc ./extension ./internal/testsupport/scenariofixture ./internal/architecturetest -count=1 -timeout=120s` exited 0 (3.161s / 3.500s / 1.917s / 2.809s / 14.893s). `go vet ./internal/scenarioexec ./internal/testsupport/scenariofixture/...` exited 0. Changed Go files were formatted. The exact dependency rule, executable expectation and dependency document were updated together.

## T023 — Embedded Profile and Session Source

The additive Embedded profile supports explicit reusable sessions, configured per-run models, a fixed workspace, session-only memory and automatic compaction. Its defaults are 20 turns and five minutes, with a 200-turn ceiling and inherited permission enforcement for depth-one children. Existing profile snapshots and source encodings remain unchanged.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T023-S01 | `TestEmbeddedProfileResolvesExplicitReusableDefaults`; `TestEmbeddedRuntimeSupportsExplicitMultiRunAndOpen` | Exact defaults, explicit create/open, two runs in one session and configured model selection |
| T023-S02 | `TestEmbeddedProfileValidatesPositiveBoundsAndToolNarrowing`; `TestEmbeddedChildRequiresPermissionAndInheritsFrozenCeilings` | Positive limits, 200-turn ceiling, nil versus empty tools and rejection of absent child permission capability |
| T023-S03 | Existing seven cases in `TestProfilesResolveToConfirmedFlatSnapshots`; `TestEmbeddedSourceDoesNotChangeCLILatestOrStoredEncoding` | Old snapshots remain unchanged; separate stored Embedded source does not enter CLI latest selection |
| T023-S04 | `TestEmbeddedChildRequiresPermissionAndInheritsFrozenCeilings` | Permission capability, explicit inherited turn/tool limits and depth-two rejection |

Observed red: Embedded profile and source constants were absent. The child test passes the parent's turn bound explicitly, matching the existing child adapter contract. No implicit child-default change was introduced.

Executed checks: `go test -race ./internal/runtime ./internal/session ./internal/childruntime ./cmd/fox ./internal/architecturetest -count=1 -timeout=120s` and `go vet ./internal/runtime ./internal/session` exited 0. The final uninstrumented `go test ./... -count=1` exited 0. Earlier full-suite runs intermittently hit the existing five-second independent worker initialization bound; focused repetitions and subsequent full runs passed, and the cause was not established. Temporary diagnostics were removed and no timeout or protocol change was made. Changed Go files were formatted.

## T024 — Reusable Embedded Composition

The private composition validates explicit provider configurations, owns the fixed startup package catalog, and creates session-owned MCP/package services, approval state and standalone skill discovery. Each run carries one private provider/compactor/journal bundle; local model IDs remain distinct even when endpoints use the same remote model name. Existing model transport, core admission, constrained tool execution, permission classification, memory/context, compaction and TODO policy remain authoritative. All eight supported builtin tools and host/package/MCP capabilities mount before permission decoration and the frozen execution snapshot. Prompt guidance follows the same effective tools.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T024-S01 | `TestCompositionMatchesConfiguredProviderAndCompactor` | Three actual HTTP selections, including two endpoints with the same remote model name; immutable observations keyed by direct input; matching 128000/200000-token compactor windows |
| T024-S02 | `TestCompositionKeepsConcurrentSessionsAndSuccessiveJournalsIndependent`; model-selection test above | Six distinct journals across three concurrent reusable sessions and successive runs; session services remain usable after completion |
| T024-S03 | `TestCompositionMountsHostToolsBeforePermissionAndFreezing`; `TestCompositionMountsActualPackageAndMCPTools`; `TestCompositionIncludesExistingSkillContext`; `TestCompositionRetainsCapabilityScopedTODOCompletion` | Actual callbacks, independent worker and HTTP MCP execution; advertised names and execution ceilings, explicit-empty denial, approval correlation, skill context and existing TODO completion behavior |
| T024-S04 | `TestCompositionRejectsInvalidConfigurationAndRunOptionsBeforeEffects`; permission cases above; architecture suite | Invalid protocol/default/duplicate model/endpoint/auth/registration and runtime options rejected before model/tool effects; absent approval denies external calls; exact dependency rules and runtime client list updated with their document |

Observed red: composition APIs were absent; host capabilities were not mounted; invalid registrations were accepted; skill context and capability-scoped memory guidance were missing; TODO reminder was not bound. Tests use the existing permission rule that read-only external classification alone does not grant workspace-scoped fast approval, and the existing TODO policy fails completion after an ignored reminder. Neither existing policy changed.

Executed checks: the final uninstrumented `go test -race ./internal/agenthost ./internal/packageloader ./internal/runtime ./internal/childruntime ./internal/architecturetest -count=1 -timeout=120s` exited 0 (5.548s / 32.832s / 3.641s / 3.047s / 16.312s). `go vet ./internal/agenthost ./internal/packageloader` exited 0. An earlier concurrent race run again hit a five-second independent worker initialization timeout; temporary startup diagnostics did not reproduce it and were removed with exact original-content verification. No root cause or timeout fix is claimed. Public lifecycle/admission interfaces follow in T025/T026; managed auxiliary-skill refresh integration remains part of T034.

## T025 — Public Session Execution and Results

Public sessions use nonblocking outer admission around the existing core. Structured inline, fork and worker entries share the dispatcher and retain complete canonical stage outcomes. Scenario defaults are resolved before worker callbacks, including the Embedded turn/time ceiling. Prepared skill approval uses the exact frozen argument/command plan without reparsing a command string.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T025-S01 | `TestPublicSessionCreatesRunsAgainAndOpensHistory`; `TestPublicResultMappingRetainsCompleteCanonicalEvidence` | Two runs and open/continue preserve history; known IDs, usage/cache counts, finish reason, committed/partial text, artifacts, warnings and original error identity |
| T025-S02 | `TestPublicCoreFailureAndCancelledScenarioRetainExecutedRuns`; canonical mapping test above | Actual provider failure and cancelled skill/worker stages retain known run IDs and cancellation/error evidence |
| T025-S03 | `TestPublicSessionRejectsConcurrentAndObserverReentryAndCancelsNonblockingly`; `TestPublicToolCallbackCannotReenterItsSession` | Concurrent, observer and actual worker-stage tool callbacks reject recursive run/invocation; cancellation does not wait |
| T025-S04 | `TestPublicScenarioRunsInlineForkAndWorkerThroughBoundCore`; public history and callback tests above | Ordered invocation/run facts, exact structured arguments, separate child session for fork, two sequential worker stages on the caller session, and full invocation/session/run/call correlation |

Observed red: public host/result implementations, prepared-plan assessment and resolved scenario defaults were absent. The test provider now honors both streaming Embedded requests and the existing non-streaming child profile. Its repeated-stage script resets only on explicit task text, preventing image-bearing synthetic user messages from erasing prior tool results. The finite fixture fails visibly if its request script is exhausted instead of blocking.

Executed checks: `go test -race ./internal/agenthost ./internal/scenarioexec ./internal/slash/... ./internal/architecturetest -count=1 -timeout=120s` exited 0 (18.202s / 7.832s / 5.141s / 4.499s / 52.282s). Lifecycle close/recovery stress and public construction remain T026/T027.

## T026 — Close Admission and Recovery

Close cancels before returning busy, stops further session/host admission and retries supported core terminal persistence before releasing resources. A host-wide closing check also applies while another close owns cleanup. Runtime remains the durable finish authority.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T026-S01 | `TestPublicCloseCancelsBeforeBusyAndRejectsAdmissions`; `TestPublicHostCloseStopsSessionAdmissionEvenWhenCleanupIsBusy` | Callback close returns retryable busy after cancellation; no new operation enters a closing session/host |
| T026-S02 | `TestPublicIdleCloseUsesFreshBoundedContext`; callback test above | Cancelled caller context does not cancel bounded cleanup; resources close once; retained run cancellation and no cleanup-triggered model effects |
| T026-S03 | `TestPublicCloseRetainsRecoveryAndGenerationUntilRetry` | Real store with terminal-write fault, retained core open-session lease, retryable recovery error, successful fourth finish attempt without replay |
| T026-S04 | Recovery and callback tests above | Shared package references reject premature owner close; actual removed package generation stays leased through busy/recovery and becomes collectible only after successful host close |

Observed red: while host cleanup was already busy, an existing idle session still accepted a model run. Session admission now checks the host closing flag under the same host/session admission lock order. The initial lifecycle skeleton was required by the T025 public interfaces; T026 adds these recovery and cleanup fault checks.

Executed checks: `go test -race ./internal/agenthost -run 'TestPublic.*Close|TestPublicSessionRejects' -count=1 -timeout=60s` exited 0; `go vet ./internal/agenthost ./internal/scenarioexec ./internal/slash/skilltool` exited 0. The later combined T027 race check below also passed. A full-suite attempt remained red on intermittent independent-worker startup deadlines; it is not a green final baseline.

## T027 — Separate Public Consumer

`fox.New` exposes default construction through public contracts. The acceptance harness creates a separate Go module, copies pinned dependency checksums, disables network module resolution, builds an independent worker using `agent`/`extension`, installs it through the actual candidate probe, and runs a consumer importing only `agent`/`fox`. Its HTTP providers and storage belong to the test.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T027-S01 | `fox.TestIndependentPublicConsumer` → external `consumer.TestPublicEmbeddingContract` | Create, run twice, close, explicitly reopen/continue and close through public interfaces with preserved history |
| T027-S02 | Same external test | Selected endpoint/remote model, explicit-empty tools, ordered correlated facts, full successful results, cancellation with known run ID |
| T027-S03 | Same external test and `verifyModelMatchedCompaction` | Actual host callbacks, callback reentry rejection, retained controlled tool failure, independent worker tools and nested two-stage workflow; changing 200K to 128K model triggers observed compaction using the selected HTTP provider |
| T027-S04 | Same external test | Invalid default/model and unknown entry fail before provider effects; terminated worker produces unavailable catalog/entry diagnostics; no real credentials or user state |

Observed red: the separate module could not import `fox` because the public constructor package did not exist. The completed separate consumer passed without modifying core behavior or introducing test-only provider configuration into the public API.

Executed checks: `go test ./fox -run TestIndependentPublicConsumer -count=1 -timeout=120s` exited 0 (11.805s). `go test -race ./fox ./internal/agenthost ./internal/scenarioexec ./internal/architecturetest -count=1 -timeout=120s` exited 0 (17.283s / 12.278s / 6.226s / 30.447s); the generated external consumer itself also runs with the race detector.

## T028–T029 — Existing Application Stages and Frozen Invocation Admission

The application owns scenario and management DTOs. `RuntimeApplication.RunComplete` uses the ordinary run body and hooks while retaining all canonical outcomes; ordinary `Run` keeps its frozen filtered presentation. Interactive invocation admits one outer operation, freezes the current session/defaults, and injects a bound stage callback that does not recursively enter `Run`. The TUI composition adds the fixed package owner alongside the actual MCP owner and maps shared dispatcher results back into application DTOs.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T028-S01 | `internal/app/scenario_stage_test.go`; `TestTUIScenariosUseCurrentSessionCompleteStagesAndFrozenFutureSelections` | Full failed/successful stage results, original errors, before/after hook order, skill and independent worker stages in the current session |
| T028-S02 | Existing protected application characterization; new stage tests | Ordinary failure filtering and hook behavior remain unchanged |
| T028-S03 | `internal/architecturetest/application_contracts_test.go` and dependency suite | App contracts use owned types and standard-library value imports; runtime-only implementation dependency ceiling preserved |
| T029-S01 | `TestInteractiveScenarioFreezesBindingAndRejectsConflictingOperations`; actual TUI scenario test above | Two serial bound stages under one outer admission, no recursive application entry |
| T029-S02 | Same application admission test | Run, scenario, new session, compact, rewind and restore cannot replace active operation state |
| T029-S03 | `TestInteractiveScenarioCancellationReachesPreparationAndReleasesAdmission`; TUI scenario tests; `TestTUIScenarioPreparationRetainsFrozenPermissionAndFormalPlanRestrictions`; permission frozen coordinator tests | Cancellation during preparation, future model/effort/collaboration defaults isolated, live shared grants but frozen permission mode/reviewer, Formal Plan rejection before shell/model effects |

Observed reds included absent ports/helper/admission, missing startup entries, and explicit-empty tools under Formal Plan reaching a model before rejecting required lifecycle capabilities. Restriction validation now finishes before effects. A regression test also exposed MCP status querying a temporary probe instead of the retained owner through composite services; management now unwraps the same narrow MCP handle as mounting and propagates ownership errors.

Executed check: `go test -race ./internal/app ./internal/permission ./cmd/fox ./internal/mcpintegration ./internal/architecturetest -count=1 -timeout=120s` exited 0 (1.435s / 1.682s / 14.593s / 1.677s / 18.600s). This includes existing MCP reconnect/new-session ownership and the preserved ordinary entry tests. TUI presentation and package CLI delivery are verified separately in subsequent tasks.

## T030–T031 — Typed Interactive Actions and One Terminal Owner

The existing completion menu adds explicit scenario actions carrying entry metadata independently of labels. Selection opens a JSON argument editor; submission calls the application scenario port directly. `/scenario` is available only when the spelling is unoccupied. Skills use string arrays and workflows use objects, with the shared dispatcher retaining schema authority. Stage observations never finish the outer UI operation; one final message retains full results, presents missing partial output, releases cancellation and advances queued prompts.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T030-S01 | `TestScenarioMenuRetainsIdentityAndStructuredArguments`; actual TUI composition argument tests | Same entry DTO, preserved empty/space/quote/backslash values, no ordinary prompt fallback |
| T030-S02 | `TestScenarioLauncherDoesNotShadowLegacyNameOrAlias` | Legacy name/alias and core command conflicts hide only the launcher; explicit menu actions remain callable |
| T030-S03 | `TestScenarioInvalidOrUnavailableSelectionNeverFallsThrough` | Invalid JSON/type/size, unknown identity and stale unavailable selection retain selected identity/reason without effects |
| T031-S01 | `TestScenarioBusyCommandsCannotReplaceCancelOrOperation` | Scenario, session mutation, compact, rewind, Autodev and legacy slash submission cannot replace the operation/cancel owner |
| T031-S02 | `TestScenarioStageCompletionKeepsQueueUntilOneOuterTerminal` | Stage boundaries leave the scenario running; queued prompt waits for the outer result; duplicate terminal delivery is ignored |
| T031-S03 | Same terminal test; `TestTUIScenarioInlineAndForkKeepCanonicalOutcomeAndOneHook` | Full cancelled evidence, one actual inline/child execution, known child IDs/progress, one after hook, no lost partial output or duplicate terminal rendering |

Observed reds: typed selection and terminal ownership were absent; integration exposed missing fork delegation identity. Existing reporter snapshots also rejected adding run identity to ordinary presentation messages. Run identity is now opt-in for the scenario presenter, preserving ordinary messages exactly. Fork lineage uses the scenario invocation while legacy tool-derived lineage remains unchanged.

Executed check: `go test -race ./internal/packagecmd ./internal/packageconfig ./internal/packageinstall ./internal/packageloader ./internal/slash/... ./internal/tui ./cmd/fox ./internal/agenthost ./internal/architecturetest -count=1 -timeout=180s` exited 0. TUI completed in 27.055s, cmd in 39.274s and architecture in 29.482s, including frozen reporter and standalone interaction tests.

## T032 — Scoped Management Before Credential Resolution

The parser owns only application DTOs. The composition uses the actual installer and restricted executable probe. List leases both scope records, retains shadowed user rows, reuses static startup resource validation, and reports pending activation without claiming another process's live state. Mutation output preserves the selection/removal commit result separately from cleanup errors.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T032-S01 | `TestParseRequiresExplicitScopeAndUnambiguousSource`; `TestPackageCommandsManageScopesAndRetainFailedUpdate`; `TestPackageCLIIndependentDelivery` | Explicit scopes, exact local/Git source selection, fixed revision update, duplicate install and malformed/conflicting flags |
| T032-S02 | `TestFormatDistinguishesSelectionActivationAndCleanup`; `TestAllSelectionsRetainShadowedAndInvalidScopes`; `TestPackageListReportsStaticRejectionWithoutActivatingOrFallingBack`; binary delivery test | Selected source/version/revision/scope, shadowing, static rejection, pending state, and independent old/new host active generations |
| T032-S03 | Command retention and binary delivery tests; installer ownership/fault suite | Failed update leaves selection bytes unchanged, first failure selects nothing, removal preserves original sources, cleanup remains distinct from committed selection |
| T032-S04 | `TestPackageCLIIndependentDelivery` plus existing cmd suite | One actual Fox binary runs every management action with an isolated environment containing no LLM configuration or credentials; existing parsing remains green |

Observed red: parser/formatter/management entry points and all-scope snapshot were absent. The standalone binary acceptance exercised local and fixed-Git sources in both scopes without recompilation; old hosts continued to use removed generations. The later auxiliary-resource assertions first failed on both host compositions and passed after attaching the fixed skill layer.

Executed checks: `go test ./cmd/fox -run '^TestPackage' -count=1 -timeout=180s` exited 0 (29.358s). The combined race check recorded above also exited 0; package command/config/install/loader completed in 1.445s / 4.961s / 14.902s / 38.033s. Subsequent cross-adapter acceptance and final whole-suite verification remain separate gates.

## T033–T034 — Independent Delivery and Shared Execution Acceptance

The separate-module consumer and worker use public imports only. Actual TUI composition and public construction exercise skills-only, mixed and tool-only packages. The CLI acceptance builds Fox once, records its executable digest, and runs local/Git delivery in both scopes without model credentials.

| Scenario | Actual tests | Evidence |
| --- | --- | --- |
| T033-S01 | `TestIndependentPublicConsumer` / external `TestPublicEmbeddingContract`, `TestPublicScenarioSkillContract`; `TestTUIActualWorkerToolsInOrdinaryWorkflowAndFork`; `TestTUIScenariosUseCurrentSessionCompleteStagesAndFrozenFutureSelections` | Independently built worker, actual provider tool calls, skill instructions, and serial host-owned stages through public and interactive compositions |
| T033-S02 | External `TestPublicScenarioSkillContract`; `TestTUIScenarioInlineAndForkKeepCanonicalOutcomeAndOneHook`; `TestScenarioMenuRetainsIdentityAndStructuredArguments`; canonical mapping tests | Inline/fork success and cancellation retain exact empty/quoted/spaced arguments, actual child identities, ordered observations, complete results and raw before/after hook warnings |
| T033-S03 | External `TestPublicEmbeddingContract`; `TestScenarioInvalidOrUnavailableSelectionNeverFallsThrough`; `TestTUIScenarioPreparationRetainsFrozenPermissionAndFormalPlanRestrictions`; `TestEmbeddedPackageSkillsAndLegacyConflictUseStartupCatalog`; shared `TestSkillDispatcherRejectsInvalidSelectionBeforeEffects`, `TestSkillDispatcherStopsAfterPreparationCancellation`, `TestWorkflowCancellationAndEarlyReturnWaitForOwnedStage`, `TestWorkerFailureLeavesOtherCapabilitiesUsable` | Public and UI admission reject unknown/stale identities without prompt fallback. Shared dispatcher/transport tests cover preparation/stage cancellation and worker failure; actual public worker failure invalidates its entry. Tool-error observation mapping tests preserve known call/run IDs in both compositions. Shared boundary coverage is reused rather than represented as a duplicated end-to-end case in each adapter. |
| T033-S04 | `TestTUIActualWorkerToolsInOrdinaryWorkflowAndFork`; external `TestPublicEmbeddingContract`; `TestPackageToolsUseOneAdvertisedExecutionSelection`, `TestBoundMountUsesOwningRunIdentity`, `TestToolCallsKeepServiceAndGenerationOwnership`, `TestHostToolValidationCancellationAndExactContent`; extension process cancellation tests | Ordinary and actual fork child calls execute worker tools without workflow tokens; permissions, exact ceilings, call identity, owned cancellation and service/generation lifetime are asserted |
| T034-S01 | `TestPackageCLIIndependentDelivery` | One built Fox executable, independently built worker, local and pinned local Git sources × project and user scopes, unchanged executable SHA-256 after all management operations |
| T034-S02 | Same binary test; `TestLoaderActiveWorkerRemainsBoundAcrossUpdate`; `TestFixedSkillsRemainSeparateFromStandaloneRefresh`; `TestAuxiliarySkillsMountWithoutPublishingAdditionalEntries` | Old catalog/worker/skill contents stay fixed, a new host activates the updated selection, standalone refresh remains separate, auxiliary skill flags/conditional activation and existing precedence remain effective |
| T034-S03 | Same binary test; `TestToolCallsKeepServiceAndGenerationOwnership`; `TestPublicCloseRetainsRecoveryAndGenerationUntilRetry`; manager/config lease tests | Removed generations remain usable while leased, child references do not transfer ownership, recovery retains resources, cleanup never removes original source directories |
| T034-S04 | `TestManagerUpdateFailureRetainsSelection`, `TestManagerProbeFailureAndFirstInstall`, `TestManagerDoesNotReplaceExistingCorruptGeneration`, `TestRealProbeFailureRetainsSuccessfulSelection`, `TestLoaderRechecksStartupAndReleasesRejectedLease`, `TestPackageListReportsStaticRejectionWithoutActivatingOrFallingBack` | Acquisition/probe/publication/configuration failures preserve last successful selection; first failure selects nothing; invalid project selection remains rejected and user scope shadowed |

Acceptance exposed three defects before correction: auxiliary package skills were not attached to host discovery; scenario fork lineage omitted its delegation identity; tool-error observations omitted public failure attribution. New assertions first failed, then passed after the fixed startup resource layer, invocation-derived fork lineage and owned diagnostic mapping were added. Existing legacy authority was unchanged.

Executed checks: focused public acceptance exited 0 (7.774s), actual TUI tool/formal-plan acceptance exited 0 (2.381s), extended unchanged-binary acceptance exited 0 (14.651s), and `go test ./... -count=1 -timeout=180s` exited 0 (cmd/fox 53.030s, fox 22.212s, agenthost 15.858s, packageloader 33.337s). Final documentation, current race verification and independent review are separate T035/T036 gates.

## T035 — Public Use and Authoring Documentation

`docs/embedding-core.md` documents public construction, provider selection, nil/empty capabilities, full outcomes, observations, nonblocking admission/cancellation and retryable cleanup/recovery. `docs/scenario-packages.md` documents skill/worker/tool forms, structured entries, manifests, schemas, process ownership, explicit scopes, fixed revisions, next-start activation, rejection and version boundaries. README links both; dependency documentation and executable architecture rules describe the same ownership.

The public constructor and worker examples compile with public imports only. `go test ./fox ./extension -run '^Example' -count=1` exited 0; these compile-only examples have no Output directive and were not executed. Actual controlled provider/worker execution is covered by the separate-module acceptance above. Public declaration/block-comment inspection and deterministic local-link checks passed. All 195 changed/new Go files were gofmt-clean before the final documentation-only comment additions; the final gate rechecks them.

The research directory `/Users/xiaoming/code/000 blogs/pi-agent-ecosystem-research/` now links documents 17 (implementation/API/fixture navigation) and 18 (observed macOS concurrent rooted creation behavior). The latter explicitly separates the verified file-creation correction from unresolved startup timing observations. Documentation does not claim released availability or unexecuted platform support.

## Final-gate regression checks

The initial independent findings have dedicated reproductions and fixes. This section records implementation verification; the subsequent independent review remains a separate requirement.

| Behavior | Reproducing check and result | Current implementation |
| --- | --- | --- |
| Project packages from repository subdirectories | CLI/TUI/public-host root tests failed before the composition change and passed afterward, including Git-directory and worktree-file markers, outside-Git fallback and explicit host override | All three entry compositions use the existing root resolver without changing task working directories |
| Every production package has tests | The repository package-test script failed for the independent fixture worker; dedicated stage/error/correlation tests and the script now pass | The actual worker handlers have direct package-level tests |
| Generated scenario input cannot authorize effects | Real TUI skill/worker and public-host persistence tests first exposed trusted generated content; the focused permission/runtime/cmd checks pass | An additive omitted-when-false message flag preserves generated-input provenance through storage and permission evidence; legacy direct-user input retains its behavior |
| A local worker stage cancellation reaches Fox | The real bidirectional protocol test failed while the enclosing workflow stayed alive; extension, process and shared-dispatcher suites pass after correction | Request-ID-scoped cancellation reaches the host context; late cancellation does not target a different stage and the dispatcher retains canonical cancellation |
| Deferred generation cleanup completes through production ownership | Two-host update/remove tests in both scopes and interrupted-cleanup startup test failed before implementation; packageconfig/install/loader/agenthost suites pass afterward | Last-lease release retries the unselected generation; startup scans managed generations under scope locks, retaining selections, active leases and original sources |

Additional tests: TestPackageCommandsShareRepositorySelection, TestTUIStartupLoadsRepositoryPackagesFromNestedWorkdir, TestPublicHostResolvesProjectScopeWithoutChangingWorkdir, TestFixtureStagesPreserveCanonicalIdentity, TestFixtureEchoPreservesCallEvidence, TestScenarioGeneratedPromptsNeverAuthorizeLaterTUIActions, TestEmbeddedScenarioPersistsUntrustedProvenance, TestUntrustedUserProvenanceSurvivesPersistence, TestWorkerLocalStageCancellationReachesCore, TestCoreCancellationUsesRequestIdentity, TestLastHostReleaseCleansUnselectedGenerations, and TestStartupRetriesUnselectedGenerationCleanup.

The architecture guide now describes the implemented public host, worker protocol and existing-Fox integration consistently. This documentation correction changes no dependency rule. The author guides document project-root selection, generated-input provenance, per-request cancellation and cleanup retry behavior.

## Persisted child-task provenance and resolver filename checks

`TestTUIForkScenarioPersistsUntrustedChildTask`, `TestEmbeddedForkScenarioPersistsUntrustedChildTask` and `TestWorkerScenarioDelegationPersistsUntrustedChildTask` each reproduced generated child tasks being classified as trusted after a supported TUI reopen. The shared child runner now marks its generated initial prompt as untrusted before persistence. All three checks pass alongside the existing inline/worker persistence tests. Each checks active child evidence, reopens the actual saved child through TUI startup, executes a fresh direct user prompt and verifies both labels. Ordinary direct user messages remain trusted. This is an additive provenance correction; it does not reinterpret old saved histories.

The updated CodexSpec Bash resolver was also checked in temporary Git repositories containing text files named `--foo` and `-`, a binary file named `--binary`, and an ordinary text file. Default and uncommitted selectors reproduced a fatal classification error before correction. Relative filenames now receive an explicit `./` prefix before grep, with an option terminator. All four selectors (default, uncommitted, commit and committed) return the correct inventory; missing content still returns the explicit failure. The installed-version metadata remains the updater's original record, so this local script correction is distinguishable from the installed asset.

## Child lifecycle, approval identity and stage presentation regressions

- `TestChildStartFailureReleasesBorrowedServices` reproduces cancellation before and immediately after borrowing, initializer error and initializer panic. Each failed with an unreleased reference before the correction. The child runner now closes a borrowed handle with an independent bounded cleanup context whenever session creation has not adopted it. Each release is observed exactly once; the real parent services and package owner then close successfully. Existing successful child/MCP ownership tests also pass.
- `TestPublicApprovalIdentityMatchesExecutingRun` exercises ordinary execution, a package fork and ordinary delegation through the real public host, provider and host tool. Fork approvals initially lacked session/run IDs; delegation approvals carried parent IDs. The shared child registry now binds the executing child's run context before concrete tool execution. Approvals and tool callbacks agree on session, run and call IDs; ordinary root approval retains its own identity.
- `TestScenarioStageStreamsRemainDistinct` covers failed, cancelled and successful stages followed by streamed or non-streamed completion. Failed/cancelled progress initially disappeared. Stage boundaries now settle the reporter's streaming state, and transient transcript entries retain their owning run identity. `TestScenarioTerminalResultReconcilesSealedStream` verifies canonical completion can replace its own earlier partial entry without overwriting a later stage or changing transcript order. The existing one-operation, queued-prompt and duplicate-terminal checks remain green.

The focused runtime/childruntime/package-owner checks, public scenario/approval/registry checks and TUI scenario/profile/characterization checks pass. A selected MCP command in the approval check matched no tests; actual MCP child ownership was exercised by the childruntime composite tests, and complete package validation remains a separate gate.

## MCP terminal cleanup and interleaved scenario progress

`TestSessionMCPFailureReleasesPackageOwnership` uses the real MCP host, runtime session and package manager. Both a connection-close error and the runtime's existing five-second cleanup timeout reproduced a retained package reference after the session reported closed. Composite service cleanup now returns the original MCP error while discharging its independent package reference after the existing active-call and child guards pass. The test verifies one MCP close, an empty closed MCP catalog, successful package-owner close, deletion of an unselected leased generation and preservation of the original source. Runtime session close semantics are unchanged. An initial test fixture omitted its skill-resource declaration and had an incorrectly ordered blocking teardown; that fixture was corrected before production edits and is not counted as defect evidence.

`TestScenarioStreamSurvivesInterleavedProgress` first failed for final-notification, terminal-canonical, failed and cancelled outcomes: inserting two progress records split one message into several fragments and left duplicate or live-stream entries. Scenario deltas now find their active message by its run ownership and partial state across transcript insertions. The test verifies exact retained text, separate later-stage text and both progress records. Completed messages and stage boundaries retain their existing distinct entries; ordinary runs continue through the existing presentation path.

Both focused regression groups pass. Complete race suites also pass for runtime, childruntime, agenthost, TUI, mcpintegration and packageloader with `go test -mod=readonly -race -p 1 ... -count=1`. Raw red, corrected-fixture red, green and race logs are retained separately in the external implementation review store. These checks do not replace the final complete-feature review.

## Later canonical responses within one scenario run

An external real-engine check confirms that a second model response becomes `RunOutcome.FinalMessage` before its conversation append can fail, leaving only the earlier assistant message in the observation stream. `TestScenarioLaterCanonicalMessageSurvivesEarlierTurn` reproduced missing complete text in all six streamed/non-streamed and failed/cancelled/succeeded cases. The TUI now records each run's latest observed complete text and reconciles a different terminal response with that run's pending stream or a new entry. A previous message's presence alone no longer suppresses the latest canonical response.

`TestScenarioPartialTurnKeepsEarlierCanonicalMessage` covers the complementary boundary: an older canonical response cannot replace a later unfinished stream, and an already-presented later response is not duplicated. It also exercises allowed `/help` output between deltas. Both controls pass alongside the six corrected cases, prior stage/progress regressions and ordinary presentation checks. The full TUI race suite passes (`go test -mod=readonly -race -p 1 ./internal/tui -count=1`, 13.242s). Core engine behavior and the frozen authority remain unchanged.

## T036 — Compatibility and independent-review verification

All 36 task records are implemented and verified. Every one of the 127 enumerated scenarios remains mapped to actual assertions; 315 explicitly named test declarations resolve after excluding command-selection prefixes and prose. Requirements, specification, design, plan, the four supplemental behavioral authority tests and the historical fixture authority retain their recorded hashes. The historical architecture allowance remains unchanged and the current forbidden-edge ledger is empty.

The complete suite passes with `go test -mod=readonly -p 1 ./...`; `go vet -mod=readonly ./...`, `sh scripts/check-package-tests.sh` and `git diff --check` also exit 0. All 215 selected Go files are gofmt-clean. This full-suite command uses normal Go caching. Independent targeted race checks cover public consumers, runtime/child ownership, package acquisition/loading, worker transport, permission provenance and application/TUI/slash behavior. The final fixture correction also passes with controlled global and system Git policies. Commands, outcomes and before/after source checks are retained in the external review store.

Fresh incremental reviews independently verified the runtime, presentation, Git acquisition and test-configuration corrections documented here. Fresh incremental reviews independently verified terminal cancellation classification and CLI Git fixture isolation. The latest review reports no findings, unresolved follow-up, coverage gaps or maintenance suggestions. The active workflow guide names supported requirement/specification/design/plan/task stages; all 20 documented commands have both Claude command and Codex skill entry assets.

Terminal acceptance requires the owning workflow's fresh complete-feature PASS against the resulting code and artifact state. Its target-bound report and loop ledger are maintained outside the repository. Functional changes remain uncommitted; no merge or worktree removal is part of this task. Platform execution evidence is limited to Go 1.26.0 on darwin/arm64. Historical timing observations and the incomplete historical CLI failure capture remain documented in [issues.md](issues.md); current passing checks do not establish their root-cause correction.

## Git environment and inline hook timeout regression verification

Real local Git acquisition reproduced caller-repository mutation through inherited repository, index, object-store and common-directory variables. `TestAcquireGitIgnoresCallerRepositoryEnvironment` now snapshots an unrelated caller repository, including Git metadata, and verifies both preservation and the exact acquired source commit across those configurations. Its inline-configuration case is a passing control. `TestCommandClearsRepositoryLocalGitEnvironment` independently reads Git's repository-local variable list and checks that the child receives none of those variables or indexed per-command configuration entries, while selected SSH, credential-helper, global configuration and ordinary environment values remain available. The child receives a filtered copy; the process-wide environment is unchanged.

`TestSkillDispatcherAfterHookTimeoutKeepsCanonicalRun` first failed for an inline skill whose successful core stage was followed by an after hook exhausting the invocation timeout. Its fork control already passed. Both paths now return cancellation identifiable by `errors.Is(err, context.DeadlineExceeded)`, retain the succeeded canonical stage and full text, report one hook warning and one correlated terminal event, and execute the hook once. Independent hook failure remains a warning, and existing core-run errors retain their precedence.

The new regressions were observed red before production edits. Complete focused package tests passed with `-count=1`. The race command `go test -mod=readonly -race -p 1 ./internal/packageinstall ./internal/scenarioexec ./internal/slash/... ./internal/agenthost ./internal/tui ./cmd/fox -count=1` exited 0. The review store retains separate red, green and race logs under `repair-verification/round9-*`. These checks establish the repair evidence; current full-suite verification and fresh incremental/complete review remain required.

## Hermetic Git acquisition test configuration

Three real-acquisition tests reproduced a separate fixture defect when a controlled global or system Git configuration disabled local file transport: `TestAcquireGitPinsCommit`, `TestAcquireGitIgnoresCallerRepositoryEnvironment` and `TestManagerGitUpdateRevisionAndCancellation`. Fixture repository setup was isolated, but calls through the production acquisition runner still used ambient configuration.

The three tests now share `isolateGitConfiguration`, using test-scoped environment overrides to disable system configuration and select the platform null device for global configuration. Test cleanup restores the caller's environment. The repository-local variables injected by the caller-preservation test still reach the production runner, so its isolation assertions remain effective. No production environment behavior, timeout, assertion or expected outcome changed.

Both controlled global-policy and system-policy executions passed after failing before the fixture edit. The complete packageinstall race suite also passed with both restrictive policies present in its parent environment. The separate CLI delivery fixture already supplies controlled configuration to its subprocesses. Raw commands, environments and outcomes remain in the external review store under `repair-verification/round10-*`; complete-feature acceptance still requires the current baseline and fresh review.

## Conditional skill activation and scenario tool attribution

Three reproducible integration gaps have focused red-green coverage. `TestFixedConditionalActivationUsesEffectiveSkill` covers both active and newly matched package skills against same-name standalone skills: only the effective merged selection is announced, same-scope standalone precedence remains intact, and repeat path matches do not duplicate activation.

`TestEmbeddedConditionalSkillsActivateAfterSuccessfulFileTools` exercises actual model requests through the public host. Successful read, write and edit operations activate matching package skills, deliver one model notice and allow the skill tool to load the instructions. Missing files, nonmatching paths and denied writes do not activate a skill. A model-disabled skill remains unavailable to the model; explicit scenario invocation remains usable. Activation is isolated by session, and transient notices are not repeated in later runs.

`TestPublicApprovalIdentityMatchesExecutingRun` checks ordinary, inline, direct fork, ordinary delegation and scenario delegation paths. `TestTUIActualWorkerToolsInOrdinaryWorkflowAndFork` checks actual worker tool calls in ordinary, inline, workflow and direct-fork runs. Scenario calls retain their invocation identity together with the actual executing session/run/call identities; ordinary calls omit invocation identity. Existing approval and child-lineage assertions remain in force.

The focused assertions failed before the respective production changes and passed afterward. The independently built worker fixture exposes its received tool-call fields only when the test requests correlation evidence; its existing default output is preserved. Full-suite, race and independent-review completion remain separate gates.

The complete affected-package race command passed for slash/skilltool, agenthost, childruntime, packageloader, the independent worker fixture and cmd/fox with -count=1. The current full-suite, vet, package-test presence, diff and formatting checks also pass. Fresh incremental review independently verified all three incoming obligations with no findings, unresolved follow-up, coverage gaps or maintenance suggestions. Final acceptance remains the separate complete-feature review of this resulting code and artifact state.

## Session ownership during close and reopen

`TestPublicClosePreservesReopenedSessionOwnership` reproduces a close/reopen handoff using real host and runtime sessions with controlled terminal-service delay. The idle, active and cleanup-error retry cases failed before the correction: an old view removed the new view's registration under the same durable identity, so host cleanup could neither cancel an active replacement nor release its capability references.

Session close now removes its registration only when that entry still points to the closing view. It preserves core lease release, service cleanup, recovery and host admission behavior. The three regressions pass, including host cancellation before model execution and successful replacement cleanup; existing close/busy/recovery and bounded-cleanup checks also pass. The complete race suites for agenthost, runtime, childruntime and packageloader pass with `-mod=readonly -race -p 1 -count=1`. Current whole-suite and fresh independent reviews remain separate acceptance gates.

The session handoff correction passed the current full-suite, vet, package-test presence, diff and formatting checks. Fresh incremental primary and runtime reviews verified the incoming ownership obligation with no findings, unresolved follow-up, gaps or maintenance suggestions. Terminal acceptance is the subsequent complete-feature review of the resulting code and artifact state.


## Terminal observation cancellation classification

The actual public host regression in `TestPublicRunFailureObservationsPreserveCancellation` reproduced an internal run timeout whose final result was cancelled but whose terminal observation was execution_failed. The strengthened `TestTUIScenarioInlineAndForkKeepCanonicalOutcomeAndOneHook` independently reproduced the same classification loss in both interactive scenario paths.

Runtime terminal facts now retain the canonical process-local error across bounded cleanup delivery. The application projection and public/scenario adapters preserve that error chain and classify it consistently with final results. The cause is excluded from JSON; observations remain non-authoritative and do not alter run status, cleanup, durable recovery or tool permissions.

`TestRuntimeTerminalFactsRetainCanonicalCause`, `TestPublicObservationUsesCanonicalCause` and `TestScenarioObservationPreservesRuntimeCause` cover wrapped deadline errors, explicit cancellation, ordinary errors with identical diagnostic text, a later outer cancellation after an ordinary failure, successful terminal delivery, identity retention and serialization exclusion. These boundary assertions failed before propagation and pass afterward. Existing recoverable tool-error observations retain their attribution.

The focused regression command passed for runtime, agenthost and cmd/fox. The uncached race command `go test -mod=readonly -race -count=1 -p 1 ./internal/runtime ./internal/app ./internal/agenthost ./internal/childruntime ./cmd/fox` also passed. Required whole-suite, vet, package-test presence, formatting and diff checks also passed. Fresh incremental primary and runtime review verified the terminal classification obligation with no findings; the filesystem specialist verified the unchanged persistence boundary. Terminal acceptance remains the subsequent complete-feature review of the final code and artifact state, recorded outside the repository.


## CLI Git fixture environment isolation

The unchanged-binary delivery acceptance test used a local Git helper that inherited the caller's repository-local environment. Independent controlled runs of `TestPackageCLIIndependentDelivery/git/project` passed without injection, then failed after inheriting a temporary caller's `GIT_DIR`; the caller's index, objects and HEAD were changed while the actual source and original worktrees remained byte-stable.

The same real fixture commands now use `packageDeliveryGit`, with an explicit temporary HOME/TMPDIR, tool PATH and isolated Git configuration. Production acquisition, worker transport and public contracts are unchanged. The analogous production acquisition helper and existing `hermetic.LocalGitRepository` already isolate their repository environment.

`TestPackageDeliveryGitPreservesCallerRepository` snapshots the entire test caller, including worktree files and Git metadata, then executes fixture init/add/commit and checks the committed source. Before the environment correction, directory, worktree, index, object-store and common-directory cases failed; clean, alternate-object and indexed-configuration controls passed. All eight cases pass after correction. The actual project/user delivery acceptance passed both without injection and with inherited GIT_DIR; the complete controlled caller, original repository and selected worktree stayed unchanged. Full-suite, vet, package-test presence, formatting and diff checks passed. Fresh incremental primary and filesystem review independently verified the fixture isolation obligation with no findings or unfinished follow-up. The subsequent complete-feature review remains the terminal acceptance authority; all execution and review records are bound to their exact targets outside the repository.
