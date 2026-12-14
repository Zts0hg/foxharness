# Compatibility Authority Inventory

**Feature**: `2026-1129-1628vy-core-library-ecosystem`  
**Prepared**: 2026-12-10  
**Tasks recorded**: T001–T036 compatibility authority, implementation and verification  
**P0 gate**: PASS — complete before Fox production ownership/dependency changes  
**Source baseline**: `dd842f27a7592485212539e4fe8ba4692d4b4402`

## Authority and Status Rules

This inventory implements plan P0.1 and task T001. Confirmed requirements, specification, reviewed design and plan remain the behavioral authority. The source baseline identifies the current production implementation being protected; it is distinct from the older immutable fixture producer.

- **Existing; P0 rerun pending** means an actual current test/subtest has been located and mapped. It is not a new claim that the scoped command ran during T001.
- **Pending characterization; expected green** identifies a precise observable gap to fill against unchanged production code. No new function name or passing result is invented. T002/T003 must record the actual function/subtest, command, result and source revision after execution.
- A missing case that establishes a pre-existing defect follows the separate defect/TDD process. Do not change expected behavior, weaken an assertion or regenerate an old fixture to close the gate.
- New Embedded, package, worker, structured-argument, typed-observer and composite-service acceptance belongs to later new-behavior TDD. It cannot be counted as already-existing P0 authority.

Every mapping below has a stable approved task scenario ID, a source location, actual current test/subtest or an explicit pending field, a current command ID and execution status. Supplemental fixture files are needed only if T002/T003 establish a genuine payload gap. None is created or required by this inventory alone.

### Reviewed Document Snapshots

These hashes identify the approved inputs at inventory preparation; subsequent task checkboxes/evidence do not change the historical fixture authority.

| Artifact | SHA-256 at T001 preparation |
| --- | --- |
| [requirements.md](requirements.md) | `ba38cf651ed4fd7e58ce7d03fb3395468e9916a2987f86146b40874611fce5c0` |
| [spec.md](spec.md) | `0b2699be504b900c4cec5402559915f52ae7ed4890df191bc7d2f2a9ec3044a3` |
| [design.md](design.md) | `dca6eac766aa91a77eae4c3191fe54c314e41be254d88e881414543b7304b71e` |
| [plan.md](plan.md) | `3682314ccf7ca6bc2b9602fba9e168cc0d24ad90fc8204e19ea232c94b907eb6` |
| [tasks.md](tasks.md) | `0e7de11679429e3ec8f3acc3a68f9d877512c087ecb33cb021f2d20e386c7910` |

### Recorded Pre-Edit Baseline

[plan.md](plan.md) records that the owning workflow ran `go test ./...` in this selected worktree on 2026-12-10 before production changes and that all packages passed against source baseline `dd842f27a7592485212539e4fe8ba4692d4b4402`. This is the initial baseline result only. T001 did not rerun that command, and it is not T004 completion or proof that the six gaps below already have authority. No result for another execution platform is inferred.

## All Seven Existing Profiles

The common snapshot test compares each old profile's complete flat values, including tools, permission policy, session source, model/context policy and lifecycle limits. Adding a future profile may extend enumeration expectations, but must not weaken or rewrite the seven old snapshot expectations.

| Scenario ID / old profile | Existing implementation / entry | Actual current test/subtest mapping | Status | Commands |
| --- | --- | --- | --- | --- |
| T003-S01 / TUIInteractive | [cmd/fox/tui_runtime.go](../../../cmd/fox/tui_runtime.go) | [internal/runtime/profile_test.go](../../../internal/runtime/profile_test.go) — `TestProfilesResolveToConfirmedFlatSnapshots/TUIInteractive`<br>[cmd/fox/tui_runtime_test.go](../../../cmd/fox/tui_runtime_test.go) — `TestTUIInteractiveTargetCompositionPreservesMultiRunSessionAndCapabilitySurface` | Existing; P0 rerun pending | V01 |
| T003-S01 / CLIExec | [cmd/fox/cli_runtime.go](../../../cmd/fox/cli_runtime.go) | [internal/runtime/profile_test.go](../../../internal/runtime/profile_test.go) — `TestProfilesResolveToConfirmedFlatSnapshots/CLIExec`<br>[cmd/fox/cli_runtime_test.go](../../../cmd/fox/cli_runtime_test.go) — `TestCLIExecTargetCompositionPreservesProfileArtifactsAndPresentation` | Existing; P0 rerun pending | V01 |
| T003-S01 / FeishuRemote | [cmd/feishu/runtime_execution.go](../../../cmd/feishu/runtime_execution.go) | [internal/runtime/profile_test.go](../../../internal/runtime/profile_test.go) — `TestProfilesResolveToConfirmedFlatSnapshots/FeishuRemote`<br>[cmd/feishu/runtime_execution_test.go](../../../cmd/feishu/runtime_execution_test.go) — `TestFeishuTaskFactoryRunsTargetProfileWithCompatibleSessionAndArtifacts` | Existing; P0 rerun pending | V01 |
| T003-S01 / AgentOpsTask | [cmd/agentops/runtime_execution.go](../../../cmd/agentops/runtime_execution.go) | [internal/runtime/profile_test.go](../../../internal/runtime/profile_test.go) — `TestProfilesResolveToConfirmedFlatSnapshots/AgentOpsTask`<br>[cmd/agentops/runtime_execution_test.go](../../../cmd/agentops/runtime_execution_test.go) — `TestAgentOpsTaskFactoryRunsTargetProfileWithFreshSessionAndCompatibleArtifacts` | Existing; P0 rerun pending | V01 |
| T003-S01 / BenchmarkEval | [cmd/bench/main.go](../../../cmd/bench/main.go) | [internal/runtime/profile_test.go](../../../internal/runtime/profile_test.go) — `TestProfilesResolveToConfirmedFlatSnapshots/BenchmarkEval`<br>[cmd/bench/main_test.go](../../../cmd/bench/main_test.go) — `TestBuildHarnessReportsRuntimeFidelity` | Existing; P0 rerun pending | V01 |
| T003-S01 / ChildRun | [internal/childruntime/runner.go](../../../internal/childruntime/runner.go) | [internal/runtime/profile_test.go](../../../internal/runtime/profile_test.go) — `TestProfilesResolveToConfirmedFlatSnapshots/ChildRun`<br>[internal/childruntime/runner_test.go](../../../internal/childruntime/runner_test.go) — `TestRunnerExecutesThroughRuntimeChildProfile` | Existing; P0 rerun pending | V01 |
| T003-S01 / AutodevPipeline | [cmd/fox/autodev_runtime.go](../../../cmd/fox/autodev_runtime.go) | [internal/runtime/profile_test.go](../../../internal/runtime/profile_test.go) — `TestProfilesResolveToConfirmedFlatSnapshots/AutodevPipeline`<br>[cmd/fox/autodev_runtime_test.go](../../../cmd/fox/autodev_runtime_test.go) — `TestM18AutodevTargetFactoryPreservesRuntimeProfileAndEngineerQuestionPort` | Existing; P0 rerun pending | V01 |

## Affected Existing Capabilities

The named tests are current runnable authorities for the stated behavior. Their package commands also run the surrounding related regression tests; the inventory does not replace an entire capability with one shallow assertion. Later implementation must retain the mapped checks and supplement only demonstrated gaps.

| Scenario ID / case | Protected behavior and source | Actual current test/subtest mapping | Status | Commands |
| --- | --- | --- | --- | --- |
| T002-S01 | Ordinary application result projection and hooks/drain; [internal/app/runtime_application.go](../../../internal/app/runtime_application.go) | [internal/app/runtime_application_test.go](../../../internal/app/runtime_application_test.go) — `TestRuntimeApplicationMapsCommandNotificationsOutcomeAndLifecycle`<br>[internal/app/runtime_application_test.go](../../../internal/app/runtime_application_test.go) — `TestRuntimeApplicationFailureAndDrainContracts`<br>[internal/app/runtime_application_test.go](../../../internal/app/runtime_application_test.go) — `TestRuntimeApplicationHidesMetadataOnMidRunFailures` | Existing; P0 rerun pending | V02 |
| T002-S07 / tool restrictions | Legacy nil/empty allowed-tools behavior; [internal/slash/executor.go](../../../internal/slash/executor.go) | [internal/slash/executor_test.go](../../../internal/slash/executor_test.go) — `TestExecutor_InlineMode_EmptyAllowedToolsStaysUnrestricted`<br>[internal/slash/executor_test.go](../../../internal/slash/executor_test.go) — `TestExecutor_ForkMode_EmptyAllowedToolsStaysUnrestricted` | Existing; P0 rerun pending | V02 |
| T002-S07 / TUI restrictions | Legacy empty tool selection and Formal Plan assessment; [internal/tui/model.go](../../../internal/tui/model.go) | [internal/tui/slash_registry_test.go](../../../internal/tui/slash_registry_test.go) — `TestModel_ExplicitEmptyAllowedTools_UsesRegularRun`<br>[internal/tui/slash_registry_test.go](../../../internal/tui/slash_registry_test.go) — `TestModel_FormalPlanRejectsForkedPromptCommandBeforeExecution`<br>[internal/tui/slash_registry_test.go](../../../internal/tui/slash_registry_test.go) — `TestModel_FormalPlanRejectsSideEffectfulInlinePromptPreparation` | Existing; P0 rerun pending | V02 |
| T002-S07 / standalone names | Standalone source precedence, aliases and refresh; [internal/slash/registry.go](../../../internal/slash/registry.go) | [internal/slash/registry_test.go](../../../internal/slash/registry_test.go) — `TestRegistry_Precedence`<br>[internal/slash/registry_test.go](../../../internal/slash/registry_test.go) — `TestRegistry_LookupAliasHonorsPrecedence`<br>[internal/slash/registry_test.go](../../../internal/slash/registry_test.go) — `TestRegistry_LookupAliasTieBreaksDeterministically`<br>[internal/slash/registry_test.go](../../../internal/slash/registry_test.go) — `TestRegistry_Refresh_ReloadsFromDisk` | Existing; P0 rerun pending | V02 |
| T002-S07 / command presentation | Builtin/name collision, menu/completion and original input; [internal/tui/model.go](../../../internal/tui/model.go) | [internal/tui/slash_registry_test.go](../../../internal/tui/slash_registry_test.go) — `TestModel_BuiltinCommandWinsOverFileBasedNameCollision`<br>[internal/tui/slash_registry_test.go](../../../internal/tui/slash_registry_test.go) — `TestModel_FileBasedCommandWithArguments_TabCompletesToHintableInput`<br>[internal/tui/slash_registry_test.go](../../../internal/tui/slash_registry_test.go) — `TestModel_FileBasedCommand_RendersOriginalInput`<br>[internal/tui/slash_registry_test.go](../../../internal/tui/slash_registry_test.go) — `TestHandlePromptCommandReadyRetainsForkPartialOutcomeAsFailure` | Existing; P0 rerun pending | V02 |
| T002-S07 / cancellation | Preparation cancellation, stale completion and queue/interaction ownership; [internal/tui/model.go](../../../internal/tui/model.go) | [internal/tui/profile_defect_verification_test.go](../../../internal/tui/profile_defect_verification_test.go) — `TestPFTUI017CancellationStopsPromptCommandPreparation`<br>[internal/tui/profile_defect_verification_test.go](../../../internal/tui/profile_defect_verification_test.go) — `TestPFTUI017StaleCompletionCannotTerminateLaterRun`<br>[internal/tui/profile_defect_verification_test.go](../../../internal/tui/profile_defect_verification_test.go) — `TestPFTUI017CancellationClosesRunInteractionBeforeContinuingQueue`<br>[internal/tui/profile_defect_verification_test.go](../../../internal/tui/profile_defect_verification_test.go) — `TestPFTUI005QueueWaitsWhileBlockingOverlayOwnsInput` | Existing; P0 rerun pending | V02 |
| T002-S07 / hooks | Existing hook timing and non-blocking before-hook failure; [internal/slash/hooks.go](../../../internal/slash/hooks.go) | [internal/slash/executor_test.go](../../../internal/slash/executor_test.go) — `TestExecutor_InlineMode_AfterHookDeferred`<br>[internal/slash/executor_test.go](../../../internal/slash/executor_test.go) — `TestExecutor_ForkMode_AfterHookSynchronous`<br>[internal/slash/executor_test.go](../../../internal/slash/executor_test.go) — `TestExecutor_ForkRunnerError_Propagates` | Existing; P0 rerun pending | V02 |
| T002-S07 / hook failure and cleanup | Hook failure/timeout are non-blocking; cancellation owns descendants; [internal/slash/hooks.go](../../../internal/slash/hooks.go) | [internal/slash/hooks_test.go](../../../internal/slash/hooks_test.go) — `TestExecuteHooks_FailureNonBlocking`<br>[internal/slash/hooks_test.go](../../../internal/slash/hooks_test.go) — `TestExecuteHooks_Timeout`<br>[internal/slash/hooks_test.go](../../../internal/slash/hooks_test.go) — `TestExecuteHooksCancellationKillsDescendants` | Existing; P0 rerun pending | V02 |
| T003-S01 / bounds | Immutable restrictions and non-relaxable profile limits; [internal/runtime/profile.go](../../../internal/runtime/profile.go) | [internal/runtime/profile_test.go](../../../internal/runtime/profile_test.go) — `TestRunSpecResolvesImmutableNarrowedToolSnapshot`<br>[internal/runtime/profile_test.go](../../../internal/runtime/profile_test.go) — `TestRunSpecCannotRelaxBudgetThinkingOrDelegationCeilings`<br>[internal/runtime/profile_test.go](../../../internal/runtime/profile_test.go) — `TestRunSpecValidationRejectsContradictoryDynamicInput` | Existing; P0 rerun pending | V03 |
| T003-S02 / session admission | Session lifecycle, independent/serialized run admission and retryable storage failure; [internal/runtime/session_lifecycle.go](../../../internal/runtime/session_lifecycle.go) | [internal/runtime/session_lifecycle_test.go](../../../internal/runtime/session_lifecycle_test.go) — `TestRuntimeHarnessCreatesAndOpensProfileBoundSessions`<br>[internal/runtime/session_lifecycle_test.go](../../../internal/runtime/session_lifecycle_test.go) — `TestAgentSessionSerializesRunsWithContextAwareAdmission`<br>[internal/runtime/session_lifecycle_test.go](../../../internal/runtime/session_lifecycle_test.go) — `TestDistinctAgentSessionsHaveIndependentRunAdmission`<br>[internal/runtime/session_lifecycle_test.go](../../../internal/runtime/session_lifecycle_test.go) — `TestRunStorageFailuresAreRetriableAndBlockSessionProgress` | Existing; P0 rerun pending | V03 |
| T003-S02 / context | Initial-context authority, compaction, persisted continuation and rewind; [internal/runtime/context_controller.go](../../../internal/runtime/context_controller.go) | [internal/runtime/context_controller_test.go](../../../internal/runtime/context_controller_test.go) — `TestContextControllerCollectsAndCommitsInitialContextOnce`<br>[internal/runtime/context_controller_test.go](../../../internal/runtime/context_controller_test.go) — `TestContextControllerChecksBudgetOnFirstTurnAfterDurableCompaction`<br>[internal/runtime/context_controller_test.go](../../../internal/runtime/context_controller_test.go) — `TestContextControllerUsesExactPersistedRecordMetadataWhileLive`<br>[internal/runtime/context_controller_test.go](../../../internal/runtime/context_controller_test.go) — `TestContextControllerResumesFromPersistedCompactState`<br>[internal/runtime/context_controller_test.go](../../../internal/runtime/context_controller_test.go) — `TestAgentSessionRewindContextInvalidatesCoveredSummaryAndSerializesWithRuns` | Existing; P0 rerun pending | V03 |
| T003-S02 / result observations | Canonical warnings, artifacts and terminal observer/finish recovery; [internal/runtime/runtime_harness.go](../../../internal/runtime/runtime_harness.go) | [internal/runtime/runtime_harness_test.go](../../../internal/runtime/runtime_harness_test.go) — `TestRuntimeHarnessArtifactAndTelemetryFailuresAreWarnings`<br>[internal/runtime/runtime_harness_test.go](../../../internal/runtime/runtime_harness_test.go) — `TestRuntimeHarnessTerminalObserverUsesFreshBoundedContext`<br>[internal/runtime/runtime_harness_test.go](../../../internal/runtime/runtime_harness_test.go) — `TestRuntimeHarnessReturnsArtifactPathsFromCanonicalToolFacts`<br>[internal/runtime/runtime_harness_test.go](../../../internal/runtime/runtime_harness_test.go) — `TestRuntimeHarnessFinishFailureCanBeRecoveredWithoutLeakingScope` | Existing; P0 rerun pending | V03 |
| T003-S03 / child authority | Frozen lineage/tool ceilings, cancellation and permission denial; [internal/runtime/child_runner.go](../../../internal/runtime/child_runner.go) | [internal/runtime/child_runner_test.go](../../../internal/runtime/child_runner_test.go) — `TestChildRunnerFreezesLineageAndIntersectsCapabilityCeilings`<br>[internal/runtime/child_runner_test.go](../../../internal/runtime/child_runner_test.go) — `TestChildRunnerPreservesExplicitEmptyParentCapabilitySnapshot`<br>[internal/runtime/child_runner_test.go](../../../internal/runtime/child_runner_test.go) — `TestChildRunnerPreservesCancellationClassificationWhenCleanupFails`<br>[internal/runtime/child_runner_test.go](../../../internal/runtime/child_runner_test.go) — `TestChildRunnerFailsClosedWithoutRequiredParentPermission` | Existing; P0 rerun pending | V03 |
| T003-S03 / child terminal result | Cleanup failure/panic and hidden finish recovery retain canonical outcomes; [internal/runtime/child_runner.go](../../../internal/runtime/child_runner.go) | [internal/runtime/child_runner_test.go](../../../internal/runtime/child_runner_test.go) — `TestChildRunnerCleanupFailureOverridesSuccessWithoutDiscardingReport`<br>[internal/runtime/child_runner_test.go](../../../internal/runtime/child_runner_test.go) — `TestChildRunnerCleanupPanicBecomesFailureAndStillClosesSession`<br>[internal/runtime/child_runner_test.go](../../../internal/runtime/child_runner_test.go) — `TestChildRunnerRecoversHiddenFinishBeforeClosingSession` | Existing; P0 rerun pending | V03 |
| T003-S03 / current child artifacts | Existing child adapter produces persisted correlated telemetry; [internal/childruntime/runner.go](../../../internal/childruntime/runner.go) | [internal/childruntime/runner_telemetry_test.go](../../../internal/childruntime/runner_telemetry_test.go) — `TestRunnerWritesChildRunMetrics` | Existing; P0 rerun pending | V03 |
| T003-S04 / MCP ownership | Separate root clients, non-owning borrow, denied reconnect and generation staleness; [internal/mcpintegration/host.go](../../../internal/mcpintegration/host.go) | [internal/mcpintegration/host_test.go](../../../internal/mcpintegration/host_test.go) — `TestHostOwnsIsolatedSessionsBorrowersAndGeneration`<br>[internal/mcpintegration/host_test.go](../../../internal/mcpintegration/host_test.go) — `TestServerQueueCancellationDoesNotDispatchAndReconnectDrains`<br>[internal/mcpintegration/host_test.go](../../../internal/mcpintegration/host_test.go) — `TestCloseCancelsActiveCallsAndCleansAllServers` | Existing; P0 rerun pending | V04 |
| T003-S04 / MCP children | Borrowed mounting/images and child read-only/explicit-empty narrowing; [internal/mcpintegration/tools.go](../../../internal/mcpintegration/tools.go) | [internal/childruntime/mcp_test.go](../../../internal/childruntime/mcp_test.go) — `TestChildBorrowsParentBrowserAndHydratesLocalImages`<br>[internal/childruntime/mcp_test.go](../../../internal/childruntime/mcp_test.go) — `TestMCPChildReadOnlyAndExplicitEmptyCannotExecuteExternalTools` | Existing; P0 rerun pending | V04 |
| T003-S04 / external service lifetime | Create/open services, failed initialization and recovery-aware close; [internal/runtime/session_services.go](../../../internal/runtime/session_services.go) | [internal/runtime/session_services_test.go](../../../internal/runtime/session_services_test.go) — `TestOwnedServicesInitializeOnCreateAndOpenAndExtendBeforeNarrowing`<br>[internal/runtime/session_services_test.go](../../../internal/runtime/session_services_test.go) — `TestPartialServiceFailureClosesAndReleasesSessionLease`<br>[internal/runtime/session_services_test.go](../../../internal/runtime/session_services_test.go) — `TestCloseReleasesServicesEvenWhenRunFinishNeedsRecovery` | Existing; P0 rerun pending | V03 V04 |
| T003-S01 / permission assessment | Approval denial occurs before execution and constrains parallel dispatch; [internal/permission/coordinator.go](../../../internal/permission/coordinator.go) | [internal/permission/coordinator_test.go](../../../internal/permission/coordinator_test.go) — `TestRegistryDecoratorDeniesBeforeExecuteAndDisablesParallel`<br>[internal/permission/coordinator_test.go](../../../internal/permission/coordinator_test.go) — `TestCoordinatorWithSourceDoesNotReuseMainGrant` | Existing; P0 rerun pending | V04 |
| T003-S02 / old bytes | Old stored session/run/message/transcript vocabulary re-encodes exactly; [internal/session/session.go](../../../internal/session/session.go) | [internal/session/persistence_vocabulary_test.go](../../../internal/session/persistence_vocabulary_test.go) — `TestStoredVocabularyReencodesImmutableMetadataExactly` | Existing; P0 rerun pending | V05 |
| T003-S02 / fixture authority | Frozen manifest integrity, copied continuation and compact state; [internal/testsupport/entryfixture/manifest.go](../../../internal/testsupport/entryfixture/manifest.go) | [internal/testsupport/entryfixture/manifest_test.go](../../../internal/testsupport/entryfixture/manifest_test.go) — `TestCharacterizationV1AuthorityIsFrozenVerifiableAndCopyable`<br>[internal/testsupport/entryfixture/manifest_test.go](../../../internal/testsupport/entryfixture/manifest_test.go) — `TestCharacterizationV1PersistedSessionIsReadableAfterCopy`<br>[internal/testsupport/entryfixture/manifest_test.go](../../../internal/testsupport/entryfixture/manifest_test.go) — `TestCopyFixtureCreatesIndependentFile` | Existing; P0 rerun pending | V05 V06 |
| T003-S02 / source selection | Existing source filtering and no legacy project-local session discovery; [internal/session/session.go](../../../internal/session/session.go) | [internal/session/session_test.go](../../../internal/session/session_test.go) — `TestFileStoreListFiltersBySource`<br>[internal/session/session_test.go](../../../internal/session/session_test.go) — `TestFileStoreDoesNotReadLegacyProjectLocalSessions` | Existing; P0 rerun pending | V05 |
| T002-S07 / CLI latest | CLI selection errors and latest CLI-source selection; [cmd/fox/cli_runtime.go](../../../cmd/fox/cli_runtime.go) | [cmd/fox/cli_runtime_test.go](../../../cmd/fox/cli_runtime_test.go) — `TestCLIExecTargetSessionSelectionPreservesExactErrorsAndLatestCLISource` | Existing; P0 rerun pending | V01 V02 |
| T003-S01 / remote terminal behavior | Feishu drains partial failures and uses fresh terminal context; [internal/feishu/runner.go](../../../internal/feishu/runner.go) | [internal/feishu/application_runner_test.go](../../../internal/feishu/application_runner_test.go) — `TestRunnerDrainsPreparedApplicationAfterPartialFailure`<br>[internal/feishu/application_runner_test.go](../../../internal/feishu/application_runner_test.go) — `TestRunnerUsesFreshTerminalContextAfterDrainCancelsRunContext` | Existing; P0 rerun pending | V01 |
| T003-S01 / task terminal behavior | AgentOps drain failures prevent false completion; [internal/agentops/runner.go](../../../internal/agentops/runner.go) | [internal/agentops/application_runner_test.go](../../../internal/agentops/application_runner_test.go) — `TestRunnerDrainFailurePreventsCompletedTerminalOutcome`<br>[internal/agentops/application_runner_test.go](../../../internal/agentops/application_runner_test.go) — `TestRunnerUsesFreshTerminalContextAfterDrainCancelsRunContext` | Existing; P0 rerun pending | V01 |
| T003-S01 / benchmark authority | Resolved benchmark fidelity and cleanup retain real runtime evidence; [internal/benchmark/runner.go](../../../internal/benchmark/runner.go) | [internal/benchmark/runtime_cutover_test.go](../../../internal/benchmark/runtime_cutover_test.go) — `TestM14RuntimeFidelityDerivesFromResolvedBenchmarkProfile`<br>[internal/benchmark/runtime_cutover_test.go](../../../internal/benchmark/runtime_cutover_test.go) — `TestM14RuntimeCleanupFailureRetainsStartedRuntimeEvidence` | Existing; P0 rerun pending | V01 |
| T003-S01 / Autodev authority | Canonical results, partial lifecycle and frozen base specifications; [internal/autodev/runtime_core.go](../../../internal/autodev/runtime_core.go) | [internal/autodev/runtime_core_test.go](../../../internal/autodev/runtime_core_test.go) — `TestM18RuntimeCoreRunnerMapsCanonicalFactsAndCommittedOutcome`<br>[internal/autodev/runtime_core_test.go](../../../internal/autodev/runtime_core_test.go) — `TestM18RuntimeCoreRunnerPreservesTurnLimitPartialAndLifecycle`<br>[internal/autodev/runtime_core_test.go](../../../internal/autodev/runtime_core_test.go) — `TestM18RuntimeCoreRunnerFreezesCallerOwnedBaseSpec` | Existing; P0 rerun pending | V01 |

## Initial Characterization Gaps (T001 Snapshot)

These six cases were uncharacterized at T001 preparation. They concern observable existing behavior rather than the new APIs being added. This table preserves the initial discovery evidence; current concrete mappings and passing execution results are recorded below. T002/T003 resolve all six cases. The task scenario IDs stay stable.

| Scenario ID | Missing observable case / source | Test/subtest field at T001 | Required characterization observation | Status at T001 | Commands |
| --- | --- | --- | --- | --- | --- |
| T002-S02 | Application-level serialization while an ordinary Run is in flight; [internal/app/interactive_runtime_application.go](../../../internal/app/interactive_runtime_application.go) | Pending — no new test/subtest claimed. Target: [internal/app/interactive_runtime_application_test.go](../../../internal/app/interactive_runtime_application_test.go) | Hold the first Run with a barrier; a second Run and NewSession must not enter execution, close/replace the binding or clear grants before the first operation and AfterRun finish. Current TestInteractiveRuntimeApplicationOwnsRunSnapshotAndSessionSwitch is sequential; runtime admission tests do not freeze this outer application lock. | Pending characterization; expected green | V02 |
| T002-S03 | Future selections changed during an active ordinary run; [internal/app/interactive_runtime_application.go](../../../internal/app/interactive_runtime_application.go) | Pending — no new test/subtest claimed. Target: [cmd/fox/tui_runtime_test.go](../../../cmd/fox/tui_runtime_test.go) | Suspend the current run, change model/effort/collaboration and verify the current captured inputs stay fixed while the next run uses the new defaults. Current TestTUIInteractiveTargetModelAndEffortChangesAffectOnlyFutureRuns changes settings only after the first run returns. Add an app-level case in internal/app/interactive_runtime_application_test.go where useful. | Pending characterization; expected green | V02 |
| T002-S04 | Legacy raw empty-quote/literal-quote parsing; [internal/slash/arguments.go](../../../internal/slash/arguments.go) | Pending — no new test/subtest claimed. Target: [internal/slash/arguments_test.go](../../../internal/slash/arguments_test.go) | Extend TestParseArguments with exact current empty-quoted/literal-double-quote/no-escape values. The parser drops empty values and removes quote delimiters; record those old results rather than introducing the new slice contract or fixing legacy parsing. | Pending characterization; expected green | V02 |
| T002-S05 | Failure plus fork after-hook ownership; [internal/slash/executor.go](../../../internal/slash/executor.go) | Pending — no new test/subtest claimed. Target: [internal/slash/executor_test.go](../../../internal/slash/executor_test.go) | Combine a partial/error fork with its after hook and assert unchanged partial/error plus exactly one synchronous hook and no returned deferred hook. Existing TestExecutor_ForkRunnerError_Propagates and TestExecutor_ForkMode_AfterHookSynchronous test these separately. Retain the non-blocking after-hook-failure return policy when filling T002-S07 hook gaps. | Pending characterization; expected green | V02 |
| T002-S06 | Actual Fox fork failure projection; [cmd/fox/cli_runtime.go](../../../cmd/fox/cli_runtime.go) | Pending — no new test/subtest claimed. Target: [cmd/fox/cli_runtime_test.go](../../../cmd/fox/cli_runtime_test.go) | Exercise runtimeForkRunner directly with a controlled failed/cancelled subagent result, retaining its real failure text and typed subagent.OutcomeError/outcome. The existing TUI partial-failure test supplies a preformatted string and does not validate this adapter. | Pending characterization; expected green | V02 |
| T003-S05 | Unknown services rejected before MCP registry mutation; [internal/mcpintegration/tools.go](../../../internal/mcpintegration/tools.go) | Pending — no new test/subtest claimed. Target: [internal/mcpintegration/host_test.go](../../../internal/mcpintegration/host_test.go) | Pass an unsupported SessionServices implementation to Mount; assert the current rejection and unchanged registry. Existing owner/borrowed and child-positive tests do not exercise the default rejection branch. New composite/provider support belongs to later TDD, not to this old assertion. | Pending characterization; expected green | V04 |

For T002-S01, ordinary failure filtering already has direct authority. For T003-S03, the complete child result/outer error is frozen at `runtime.ChildRunner`, before current string adaptation; the new observation port is not required to exist during P0. T003-S04's existing owner/borrowed/child tests can be reused directly. T002-S07 also reuses the current standalone discovery, registry, formal-plan, completion and cancellation tests above rather than replacing their semantics with new-package behavior.

## Immutable Historical Payload Authority

The historical trace is [.codexspec/specs/2026-0808-17255q-agent-architecture-decoupling/characterization-trace.md](../../../.codexspec/specs/2026-0808-17255q-agent-architecture-decoupling/characterization-trace.md). It remains a source of scenario rationale and frozen provenance; any deleted adapter paths or obsolete commands in that historical document are not current execution instructions. Use the command register below.

- Manifest: [testdata/characterization/v1/manifest.json](../../../testdata/characterization/v1/manifest.json)
- Version/status: `v1`, `frozen`.
- Historical producer/baseline commit: `9d5f010e64920adc72ec262c1031d3956d883156`.
- Manifest SHA-256: `4c646b675a61c696bb12bd3a9f2c41f7bd0fd5b8dc34b3e8952492aade70b5e0`.
- Payloads: 22. T001 read each listed payload, verified its declared SHA-256 and verified the common source commit. This was a read-only hash inspection, not a test-suite execution.
- Copy fixtures into test-owned temporary roots before mutation. Never rewrite the historical manifest/source hashes to the current production revision. Any necessary new supplemental authority belongs under `testdata/characterization/core-library-ecosystem/v1/`, with its own provenance and hashes.

The payload set protects old CLI success/failure presentation, benchmark output, session/run metadata, raw messages and compact state, transcripts, metrics/traces, working memory, plan/TODO state, rewind/checkpoint history and file backups.

| Immutable payload | Manifest SHA-256 | T001 byte inspection |
| --- | --- | --- |
| [testdata/characterization/v1/outputs/benchmark-result-v1.golden.json](../../../testdata/characterization/v1/outputs/benchmark-result-v1.golden.json) | `3742b89671e8b3e66c79ab7e355a2ae68e15ffd290c5a1260d264c6229b0f854` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/outputs/cli-runtime-failure.stderr](../../../testdata/characterization/v1/outputs/cli-runtime-failure.stderr) | `dad2f6cfd263ec3197a339bfc92e30b9321d518822ea98b6bd9904927fc55769` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/outputs/cli-runtime-failure.stdout](../../../testdata/characterization/v1/outputs/cli-runtime-failure.stdout) | `e0deeae74260f1e28ec37790894fc628265ddbd52a53a0bf234ed7ed5cc6f852` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/outputs/cli-success.stderr](../../../testdata/characterization/v1/outputs/cli-success.stderr) | `cf10b6a56ea6f01461188563173cd816dde90422f7abc6e3646d8a05bd233a1d` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/outputs/cli-success.stdout](../../../testdata/characterization/v1/outputs/cli-success.stdout) | `01d3e367db3dd0a15e8dd9e94b1fc5cf0d38980bd2edbbdacc6c2fbd4c86bb0f` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/PLAN.md](../../../testdata/characterization/v1/sessions/context-lifecycle/PLAN.md) | `a6b0277ebd4fd09fa4fe4149453a6ca361f245921476c9effc39e5c9bafd0ec7` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/TODO.md](../../../testdata/characterization/v1/sessions/context-lifecycle/TODO.md) | `ab6716cae99a00925d79ef2547e6f614783d3d66a05c1eb7fa6262658f246c8e` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/checkpoints.jsonl](../../../testdata/characterization/v1/sessions/context-lifecycle/checkpoints.jsonl) | `3aea82f8e979bb14279737287d03092f777bff921a7619d21f9fc03d1eb9b62c` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/checkpoints/000001-main.go](../../../testdata/characterization/v1/sessions/context-lifecycle/checkpoints/000001-main.go) | `55a60bb97151b2b4b680462447ce60ec34511b14fa10d77440c97b9777101566` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/checkpoints/000002-main.go](../../../testdata/characterization/v1/sessions/context-lifecycle/checkpoints/000002-main.go) | `74c54f515ba90fd3e50a48c1035de17c9ff815cf2fb733aae18a603350c06740` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/compact_state.json](../../../testdata/characterization/v1/sessions/context-lifecycle/compact_state.json) | `c7682ee900b5313950a38b5ebfd21e426fb5a7a8ac1845367451efe17943d925` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/messages.jsonl](../../../testdata/characterization/v1/sessions/context-lifecycle/messages.jsonl) | `25624c9f22d2e03e61677246b77e2c30842c881908a05039dc1a6bee70d2c7fb` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/runs/run-baseline-0001/metrics.jsonl](../../../testdata/characterization/v1/sessions/context-lifecycle/runs/run-baseline-0001/metrics.jsonl) | `09f56be133689146e5c036d64273779c95b4713149d81242351682e81b19971a` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/runs/run-baseline-0001/run.json](../../../testdata/characterization/v1/sessions/context-lifecycle/runs/run-baseline-0001/run.json) | `a44716f5051f47d47746fd1f85239a277c6a8fb4ed57c4e93806b0d6dd6e21a8` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/runs/run-baseline-0001/trace.jsonl](../../../testdata/characterization/v1/sessions/context-lifecycle/runs/run-baseline-0001/trace.jsonl) | `1f4a88e4f7d1ac86261510a9f397e5dd46287967e47dfa47d5dcf7aa6d8741ac` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/runs/run-baseline-0002/metrics.jsonl](../../../testdata/characterization/v1/sessions/context-lifecycle/runs/run-baseline-0002/metrics.jsonl) | `a9db7ea5b379a01931fb042b2d3d8ca38eb87224ee3d9a041c51c10734e73fc0` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/runs/run-baseline-0002/run.json](../../../testdata/characterization/v1/sessions/context-lifecycle/runs/run-baseline-0002/run.json) | `f55d98faf6b3f28b6b8e6eb30c45d081c0c9db46ec0fa2035e1fc91566e8870d` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/runs/run-baseline-0002/trace.jsonl](../../../testdata/characterization/v1/sessions/context-lifecycle/runs/run-baseline-0002/trace.jsonl) | `5371518a251aa688e02cf94635f666997624247ba03e165c766e50fbd9391691` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/session.json](../../../testdata/characterization/v1/sessions/context-lifecycle/session.json) | `46a987dbb31128b24121f0052e0ccab43714cee9850be406bda1bdea11daf73d` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/state_history.jsonl](../../../testdata/characterization/v1/sessions/context-lifecycle/state_history.jsonl) | `e0e26f1f50c9bc0f3dda1463ea820b71ebbbb19f1fb357bfbbc17950c52ec629` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/transcript.jsonl](../../../testdata/characterization/v1/sessions/context-lifecycle/transcript.jsonl) | `d96b0e25bd2e6a5684ed4068234cf5c9892ebf2efdd9a001351786627c1c364c` | Matches manifest on T001 inspection |
| [testdata/characterization/v1/sessions/context-lifecycle/working_memory.md](../../../testdata/characterization/v1/sessions/context-lifecycle/working_memory.md) | `18c3582c37196b5b248994dcfab0859d7a1523a4472d8bb3992b1e19a9c3e613` | Matches manifest on T001 inspection |

## Current Runnable Command Register

Run these commands from `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1129-1628vy-core-library-ecosystem`. Package paths were resolved during T001. These are current package commands, not copied historical adapter commands. They are pending scoped execution for this P0 gate; V07's separately recorded initial pre-edit pass remains the baseline evidence described above.

| ID | Current command | Authority exercised | T001 execution status |
| --- | --- | --- | --- |
| V01 | `go test ./internal/runtime ./cmd/fox ./cmd/feishu ./cmd/agentops ./cmd/bench ./internal/childruntime ./internal/autodev ./internal/benchmark ./internal/feishu ./internal/agentops` | Seven-profile entry/composition and control-client regressions | Not run by T001; P0 execution pending |
| V02 | `go test ./internal/app ./internal/slash ./internal/tui ./cmd/fox` | Ordinary application, skills, TUI and composition behavior | Not run by T001; P0 execution pending |
| V03 | `go test ./internal/runtime ./internal/session ./internal/childruntime` | Admission, context, recovery, child outcomes and service lifetime | Not run by T001; P0 execution pending |
| V04 | `go test ./internal/mcpintegration ./internal/childruntime ./internal/permission ./cmd/fox ./cmd/feishu ./cmd/agentops` | MCP ownership/mounting, permission narrowing and affected composition | Not run by T001; P0 execution pending |
| V05 | `go test ./internal/session ./internal/testsupport/entryfixture` | Old storage bytes and copied immutable fixture readability | Not run by T001; P0 execution pending |
| V06 | `go test ./internal/architecturetest ./internal/testsupport/entryfixture` | Exact dependency boundaries and frozen fixture/hash gate | Not run by T001; P0 execution pending |
| V07 | `go test ./...` | Full pre-change and final required regression gate | Not run by T001; P0 execution pending |

When T002/T003 execute a case, append its concrete test/subtest and actual command/result/source revision to the corresponding mapping or an execution record here. Where a command is narrowed with `-run`, record the exact selected test names; do not treat an empty selection, missing environment, skipped required test or unexecuted platform as a pass. T004 closes P0 only after every affected case has adequate authority, the six pending gaps are resolved and the mapped required checks pass.

## T001 Completion Evidence and Remaining Gate

T001 performed document-only validation: current production/test references and exact named functions resolve; the seven old profile subtests and their entry owners are mapped; all 22 old payload bytes match the immutable manifest; current command package paths exist; the six missing legacy cases are explicit. No production/test file or historical payload was written, and no task checkbox was changed by the inventory author.

T001–T004 have completed through the owning workflow. The T004 evidence below closes the pre-change gate; the earlier build alone did not authorize production migration.

## T002 Execution Evidence

All added characterization was green against unchanged production code. No legacy parser, hook, adapter, application or runtime implementation was edited. The following concrete tests supplement the existing mapped authorities; the broad V02 command also reruns the original tests for T002-S01/S07.

| Scenario | Actual assertion mapping | Result |
| --- | --- | --- |
| T002-S01 | `internal/app/runtime_application_test.go` — `TestRuntimeApplicationHidesMetadataOnMidRunFailures` and existing result/lifecycle cases | PASS in V02 |
| T002-S02 | `internal/app/core_library_characterization_test.go` — `TestCoreLibraryBaselineInteractiveRunAdmissionIncludesAfterRun/run` and `/new_session` | PASS, including targeted race |
| T002-S03 | `internal/app/core_library_characterization_test.go` — `TestCoreLibraryBaselineInteractiveFutureSelectionsStayFrozenDuringRun`; `cmd/fox/core_library_baseline_test.go` — `TestCoreLibraryBaselineTUIInFlightModelAndEffort` | PASS, including targeted race; app covers collaboration and command composition covers actual provider/effort across turns |
| T002-S04 | `internal/slash/core_library_baseline_test.go` — `TestCoreLibraryBaselineRawArguments`, six exact quote/empty/backslash subtests | PASS |
| T002-S05 | `internal/slash/core_library_baseline_test.go` — `TestCoreLibraryBaselineForkFailureAfterHook/successful_after_hook` and `/failing_after_hook` | PASS; original partial/error and one synchronous hook retained |
| T002-S06 | `cmd/fox/core_library_baseline_test.go` — `TestCoreLibraryBaselineRuntimeForkRunnerFailureProjection/failed`, `/cancelled`, `/failure_without_outcome` | PASS; exact text, typed outcome and request correlation retained |
| T002-S07 | Existing standalone/queue/cancel/formal-plan tests mapped above, plus the failing-after-hook case in T002-S05 | PASS in V02 |

| Actual command | Result on the selected worktree |
| --- | --- |
| `go test ./internal/app -run TestCoreLibraryBaseline -count=1` | Exit 0 |
| `go test -race ./internal/app -run TestCoreLibraryBaseline -count=1` | Exit 0 |
| `go test ./internal/slash -run '^TestCoreLibraryBaseline' -count=1` | Exit 0 |
| `go test ./cmd/fox -run '^TestCoreLibraryBaseline' -count=1` | Exit 0 |
| `go test -race ./cmd/fox -run '^TestCoreLibraryBaselineTUIInFlightModelAndEffort$' -count=1` | Exit 0 |
| V02: `go test ./internal/app ./internal/slash ./internal/tui ./cmd/fox` | Exit 0, all four packages passed |

The three supplemental test files are part of the pre-change authority. Their SHA-256 values at T002 completion are:

| File | SHA-256 |
| --- | --- |
| `internal/app/core_library_characterization_test.go` | `2a37c9d43800386260838cb27b201de9be7e805d5b821798365d883379290f01` |
| `internal/slash/core_library_baseline_test.go` | `212043f7fcb7d0e352e2d9cef8cae4c07d5ad7bb97556dc30ef9d04770a4cd20` |
| `cmd/fox/core_library_baseline_test.go` | `3a46c6f480b9b56f2810b65ba59460cb0b8820d8acd4b901189648099984083a` |

Production/dependency inspection at completion found no tracked Go/go.mod/go.sum changes and only these three untracked Go test files. Production source remains baseline `dd842f27a7592485212539e4fe8ba4692d4b4402`. No staging, commit or fixture regeneration occurred.

## T003 Execution Evidence

T003 reuses the adequate runtime, seven-profile, child terminalization, permission and immutable stored-data tests mapped above. The only new case is the previously uncovered unknown-service MCP rejection, added against unchanged production code and green on its first execution.

| Scenario | Actual assertion mapping | Result |
| --- | --- | --- |
| T003-S01 | All seven `TestProfilesResolveToConfirmedFlatSnapshots` subtests and mapped CLI/TUI/Feishu/AgentOps/benchmark/child/Autodev entry tests | PASS in the combined mapped check below |
| T003-S02 | Mapped runtime/session lifecycle, context/recovery, vocabulary and entryfixture integrity/readability tests | PASS in the combined mapped check below |
| T003-S03 | Mapped `runtime.ChildRunner` canonical result, outer cleanup/panic/recovery and child telemetry tests | PASS in the combined mapped check below |
| T003-S04 | Mapped MCP owner/borrowed/child/permission and session-service lifecycle tests | PASS in the combined mapped check below |
| T003-S05 | `internal/mcpintegration/core_library_baseline_test.go` — `TestCoreLibraryBaselineMountRejectsUnknownServicesWithoutRegistryChanges` | PASS; exact error, definitions and existing executable tool retained |

Actual commands, both exit 0:

```text
go test ./internal/mcpintegration -run TestCoreLibraryBaseline -count=1
go test ./internal/runtime ./internal/session ./internal/childruntime ./internal/mcpintegration ./internal/permission ./internal/testsupport/entryfixture ./cmd/fox ./cmd/feishu ./cmd/agentops ./cmd/bench ./internal/autodev ./internal/benchmark ./internal/feishu ./internal/agentops
```

The second command covers the union of V01, V03, V04 and V05. Go reported a pass for every package, reusing valid cached results where applicable. The MCP test also asserts that the original tool remains executable after the rejected mount, rather than checking only the error. All four supplemental Go files are tests; no Fox production source, dependency or historical fixture had been changed before this gate.

## T004 Pre-Change Gate — PASS

The complete affected-behavior inventory has current assertion mappings. All six identified gaps are characterized, all seven old profiles and their entry owners are mapped, and old payload bytes retain their frozen authority. The following checks ran after the supplemental tests were added and before production changes:

| Check | Actual result |
| --- | --- |
| V02 and combined V01/V03/V04/V05 | Exit 0, as recorded under T002/T003 |
| V06: `go test ./internal/architecturetest ./internal/testsupport/entryfixture` | Exit 0; exact dependency rules and immutable fixture authority passed |
| V07: `go test ./...` | Exit 0; every package passed, with valid cached results where reported |
| Targeted app and actual TUI-composition race checks | Exit 0, exact commands recorded under T002 |
| `gofmt -l` on the four supplemental test files | Exit 0, empty output |
| Pre-change source/dependency audit | No tracked Go/go.mod/go.sum edits; exactly the four new test files below; HEAD remained `dd842f27a7592485212539e4fe8ba4692d4b4402` |
| Historical authority audit | Manifest SHA-256 unchanged at `4c646b675a61c696bb12bd3a9f2c41f7bd0fd5b8dc34b3e8952492aade70b5e0`; V06 validated its frozen payloads; architecture violation ledger remained empty |

The additional MCP baseline file has SHA-256 `9174d62495590d483c3a13c72045a73b107ff4f71347868deb523a8f07f17151`. The three T002 file hashes above were rechecked unchanged. These four source tests and the committed historical payloads form the protected pre-change evidence; do not weaken them to accommodate the new implementation.

No unresolved characterization gap or failing required check remains. T005 may begin under the approved plan. This gate reports the current runner's checks only; it makes no claim that another operating-system implementation was executed, and no staging, commit, merge or fixture regeneration occurred.

## T036 Final Verification Evidence

The P0 supplemental test hashes above remain unchanged. The historical manifest still has SHA-256 `4c646b675a61c696bb12bd3a9f2c41f7bd0fd5b8dc34b3e8952492aade70b5e0`; the current architecture violation ledger is empty. The final full suite includes the exact dependency, public visibility and immutable entryfixture checks.

Requirements/spec/design/plan hashes remain:

| Artifact | SHA-256 |
| --- | --- |
| requirements.md | `ba38cf651ed4fd7e58ce7d03fb3395468e9916a2987f86146b40874611fce5c0` |
| spec.md | `0b2699be504b900c4cec5402559915f52ae7ed4890df191bc7d2f2a9ec3044a3` |
| design.md | `dca6eac766aa91a77eae4c3191fe54c314e41be254d88e881414543b7304b71e` |
| plan.md | `3682314ccf7ca6bc2b9602fba9e168cc0d24ad90fc8204e19ea232c94b907eb6` |

All 127 enumerated task scenarios have actual-test mappings in this file and `implementation-evidence.md`; all 277 explicitly named mapped tests resolve to source declarations. Public declaration documentation and 230 exported field/constant comments were checked. The 195 changed/new Go files were gofmt-clean, and focused guide/research links resolve.

`go vet ./...` and `git diff --check` exited 0. The combined current race command passed agent, extension, the external public consumer, extensionproc, packageconfig/install/loader, scenarioexec, agenthost, app, slash/skilltool and cmd/fox. It failed an unchanged TUI Shell cancellation timing assertion; the full TUI race follow-up passed (38.450s). These are distinct outcomes, not a claim that the combined command passed. The exact command was:

```text
go test -race ./agent ./extension ./fox ./internal/extensionproc ./internal/packageconfig ./internal/packageinstall ./internal/packageloader ./internal/scenarioexec ./internal/agenthost ./internal/app ./internal/slash/... ./internal/tui ./cmd/fox -count=1 -timeout=180s
```

The whole-suite run before the acceptance deadline correction failed only the independent consumer's shared build/execution timeout. The post-correction `go test ./... -count=1 -timeout=180s` exited 0: cmd/fox 100.762s, public consumer 80.239s, packageloader 57.781s, TUI 18.990s, architecture 13.931s, and all remaining packages passed. The independent review gate remains pending. `issues.md` retains failure history and current limitations. Runtime/platform execution evidence is limited to Go 1.26.0 on darwin/arm64.

## Verification after final-gate regression repairs

The current implementation passes the complete suite with package scheduling limited to one package at a time: go test -p 1 ./... (exit 0). The preceding uncached go test -p 1 ./... -count=1 also passed; the final run additionally includes the no-managed-content startup regression. No test was excluded, and Go's normal test timeout and production worker deadlines were retained.

The targeted full race check passed extension, extensionproc, packageconfig, packageinstall, packageloader, scenarioexec, agenthost, app, runtime, permission, schema, TUI and cmd/fox with -p 1. After the marker synchronization change, ordinary/child/nested cancellation checks passed 20 race repetitions. After the absent-cache guard, complete packageconfig and packageloader race suites passed again. go vet ./..., the repository package-test script and git diff --check passed.

The frozen requirements/spec/design/plan, four behavioral authority tests and historical fixture manifest retain their recorded hashes. All 127 task scenarios remain mapped; 207 changed/new Go files are formatted. The failed parallel aggregate run, partial log capture and earlier intermittent timing observations remain distinct in issues.md; these passing runs do not claim a root-cause correction to those timing observations. Fresh incremental and complete independent review are still required before terminal acceptance.

## Child-history and resolver regression verification

The three real child-history regressions in `cmd/fox/scenario_child_trust_test.go` failed because generated tasks appeared in trusted permission evidence after reopening. The same checks now pass together with the inline/worker provenance checks (13.392s). The complete race suites for runtime, childruntime, permission, schema and cmd/fox pass with `go test -mod=readonly -race -p 1 ... -count=1`; cmd/fox completed in 66.638s. The old authority hashes above remain unchanged.

The CodexSpec resolver was exercised against isolated Git fixtures with ordinary, leading-dash, literal-dash and binary filenames. Default and uncommitted resolution failed before the correction; all four selectors now return the expected inventory, while unreadable content still fails explicitly. These focused checks establish the repairs; terminal completion still depends on the current full-suite baseline and fresh independent review.

## Child-resource, approval and stage-output verification

The next focused regressions reproduce and correct three distinct boundaries: unadopted child service cleanup, approval correlation with the actual executing child, and separation of partially streamed stage output. Their scenarios and red-green evidence are recorded in `implementation-evidence.md`. The complete race suites pass for runtime, childruntime, agenthost, TUI, mcpintegration and packageloader using `go test -mod=readonly -race -p 1 ... -count=1`; TUI completed in 21.869s and packageloader in 26.643s. Ordinary-run presentation remains covered by the frozen authority and current full-suite gate. The independent re-review remains separate from these implementation checks.

## MCP close-error and interleaved-progress verification

The real MCP/runtime/package regression now passes for connection cleanup errors and cleanup timeout, with truthful first-close errors and subsequent package generation release. Interleaved scenario progress passes for final notifications, canonical fallback, failure and cancellation without duplicate assistant fragments. Existing child-start failure, active-call/child ownership, public close/recovery and ordinary presentation checks pass alongside these regressions.

The complete race command `go test -mod=readonly -race -p 1 ./internal/runtime ./internal/childruntime ./internal/agenthost ./internal/tui ./internal/mcpintegration ./internal/packageloader -count=1` exited 0; TUI completed in 13.497s and mcpintegration in 7.055s. Frozen authority hashes remain unchanged. Full-suite and independent-review verdicts remain separately recorded against their exact target; focused repair checks alone do not establish final acceptance.

## Multi-turn terminal presentation verification

The latest scenario presentation regression covers a completed model response whose conversation commit fails before its message notification. The TUI retains this canonical text even after an earlier assistant turn, with and without streamed deltas. Companion controls preserve newer genuine partial text when the canonical response is older and avoid duplicating already-presented responses. Allowed UI insertion, stage boundaries and ordinary presentation remain covered. Focused checks and the complete TUI race suite pass; the required whole-suite and independent-review gates remain separate target-bound evidence.

## Prior incremental T036 checkpoint

At this prior checkpoint, completed task verification preserved the approved requirement/design authority, four protected characterization files and 22 historical fixture payloads. All 127 task scenarios have actual-assertion mappings; 307 explicitly named test declarations resolve. Current architecture checks enforce the documented public/internal package boundaries without adding historical allowances.

Complete-suite, vet, package-test presence, diff and 212-file formatting checks pass. Relevant race checks cover public consumers, runtime/child ownership, acquisition/loading, worker transport, permission provenance and UI behavior. Controlled user/global and system Git configuration checks also pass. That incremental review verified its incoming corrections with no unresolved follow-up or pending maintenance. A subsequent complete review reopened T036; the conditional-skill and tool-attribution regressions and their current verification are recorded in implementation-evidence.md.

Terminal acceptance requires a fresh complete-feature review of the resulting code and artifact state; the target-bound result is maintained outside the repository. Execution evidence remains Go 1.26.0 darwin/arm64. Other-platform paths have source-review evidence only. [Implementation issues](issues.md) retains the historical startup/cancellation timing observations and unavailable earlier CLI assertion; current passing checks do not claim those observations were fixed.

## Prior complete-review input

The 36 implementation and verification task records are complete, all 127 enumerated scenarios remain mapped to actual assertions, and 309 explicitly named tests resolve to declarations. The original requirement/design hashes, four characterization files and 22 historical fixture payloads remain unchanged.

Conditional skill precedence and activation now have focused public-host and registry regression coverage. Direct-fork tool callbacks have public-host and actual TUI worker correlation coverage. The affected-package race suites and required whole-suite, vet, package-test presence, diff and 212-file formatting checks pass. Fresh incremental review verified every incoming correction without open follow-up, findings, coverage gaps or maintenance suggestions.

The final complete-feature verdict is maintained in the external target-bound review report. Execution evidence remains limited to Go 1.26.0 on darwin/arm64; historical timing observations remain recorded in [issues.md](issues.md).

## Prior complete-review input: session ownership

All 36 task records are implemented and verified, with 127 enumerated scenario mappings and 310 named test declarations. The frozen requirement/design and compatibility authority is unchanged. The close/reopen ownership regression covers idle replacements, active host cancellation and old cleanup retry; focused lifecycle checks and complete agenthost/runtime/childruntime/packageloader race suites pass.

The required current whole-suite, vet, package-test presence, diff and formatting checks pass. Fresh incremental review verified the remaining session-ownership obligation without findings, unresolved follow-up, coverage gaps or maintenance suggestions. The subsequent complete-feature report is the terminal acceptance authority. Runtime execution evidence remains Go 1.26.0 darwin/arm64; historical limitations remain in [issues.md](issues.md).

## Prior complete-review input: terminal observations

All 36 implementation and verification task records are complete. All 127 enumerated scenarios retain their actual-assertion mappings, and 314 named test declarations resolve. The original requirements, specification, design, plan, four characterization files and 22 historical fixture payloads remain unchanged.

Terminal observations retain the canonical process-local error across bounded cleanup delivery, the application projection and public/scenario adapters. Focused red/green and five-package uncached race verification cover internal timeout, explicit cancellation, wrapped causes, ordinary errors with identical text, successful completion, attribution and serialization exclusion. Fresh incremental review independently verified the remaining obligation without findings, unresolved follow-up, gaps or maintenance suggestions.

The required whole-suite, vet, package-test presence, diff and 215-file formatting checks passed. The subsequent complete-feature report is the terminal acceptance authority. Execution evidence remains limited to Go 1.26.0 darwin/arm64; historical limitations remain in [issues.md](issues.md).

## Final complete-review input

All 36 implementation and verification task records are complete. All 127 enumerated scenarios retain their actual-assertion mappings, and 315 named test declarations resolve. Requirements, specification, design, plan, four characterization files and 22 historical fixture payloads retain their frozen hashes.

The CLI delivery fixture uses an explicit environment for its local Git commands. Eight real-Git regression cases preserve the entire controlled caller while committing the intended source. Actual project/user delivery passes with and without inherited GIT_DIR, with caller/worktree/index/refs/object metadata unchanged. The latest correction changes test code only; production Go bytes are unchanged from the preceding complete-review input.

The required whole-suite, vet, package-test presence, diff and 215-file formatting checks passed. Fresh incremental review verified the remaining fixture obligation without findings, unresolved follow-up, gaps or maintenance suggestions. Terminal acceptance requires the subsequent complete-feature report. Execution evidence remains Go 1.26.0 darwin/arm64; historical limitations remain in [issues.md](issues.md).
