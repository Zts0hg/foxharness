# Implementation Issues

## Intermittent Independent Worker Startup Timeout

- **Task**: T036 final verification; affects acceptance coverage for T013/T015/T022/T024/T027.
- **Error**: Some concurrent full-suite runs fail worker initialization at the specified five-second bound. Observed cases include `TestLoaderRejectsEveryCollidingNewPackage` and `TestWorkflowUsesIndependentWorkerAndNestedTool`. Other focused repetitions, concurrent race checks and earlier full-suite runs pass.
- **Attempted**: Repeated affected packages; checked process lifetime and startup timing; temporarily instrumented worker main-entry/host initialization, then restored the original files exactly. Instrumented runs did not reproduce the timeout. No protocol or timeout change was made. The latest T027 combined race run passed, but this is not proof of a root-cause correction.
- **Current evidence**: The completed implementation passed a full uncached suite and a later combined race run passed all worker/loader/host packages. No five-second startup limit was changed. These passes do not establish a correction to the intermittent startup behavior.
- **Status**: Root cause remains unestablished; retain this verification limitation for independent review. Do not describe it as fixed.

## Consumer Acceptance Shared Build and Execution Deadline

- **Task**: T036 final verification.
- **Error**: A full-suite run terminated `TestIndependentPublicConsumer` after 90.30s with `external consumer: signal: killed`. One 90-second context covered worker compilation, installation, consumer race compilation and execution, although consumer execution already had its own 60-second test timeout.
- **Correction**: Build the consumer test executable separately under the enclosing test lifetime, then give installation and actual execution the existing 90-second context. The consumer retains its 60-second execution timeout; production worker startup/cleanup bounds are unchanged.
- **Verification**: The reproducing full-suite failure preceded this test-harness correction. Focused independent acceptance passed in 10.972s afterward; `go vet ./...` passed. The post-correction `go test ./... -count=1 -timeout=180s` passed, including independent acceptance in 80.239s.
- **Status**: Resolved for the shared build/execution deadline. This does not resolve the separate intermittent startup or Shell timing observations.

## Intermittent Legacy Shell Cancellation Timing

- **Task**: T036 race verification.
- **Error**: A combined race run failed the unchanged `TestModelEscCancelsRunningBangCommand` 500ms assertion. Thirty focused repetitions then had three failures; a subsequent complete TUI race check passed in 38.450s.
- **Comparison**: The same 30-case check against baseline `dd842f27`, extracted into a separate temporary directory, passed in 5.640s. The test, shell runner and process-tree implementation have no selected changes; scenario state is absent in this legacy path. This comparison does not prove why intermittent scheduling differed.
- **Status**: No verified feature defect or root-cause correction established. The original test and timing assertion remain unchanged. Preserve the failed command and the passing follow-up separately.

## Cancellation Test Marker Publication

- **Task**: T036 final verification.
- **Error**: The parallel full suite observed an empty correlation marker in TestScenarioCancellationCancelsNestedTool. The test reader treated creation of a file as completion of os.WriteFile, which creates the file before writing its payload.
- **Reproduction**: TestToolMarkerWaitsForContent deterministically separates creation and content publication and failed with an empty marker before the reader correction.
- **Correction**: The test synchronization helper waits for nonempty correlation content; runtime transport and cancellation semantics are unchanged by this test-only repair.
- **Verification**: The marker and ordinary/child/nested cancellation tests passed 20 repetitions under the race detector.
- **Status**: Resolved.

## Parallel Full-Suite CLI Failure Capture

- **Task**: T036 final verification.
- **Error**: A post-repair go test ./... -count=1 run failed cmd/fox after 187.317s and the marker test above. The tool truncated the CLI output before its specific failing assertion could be recovered. Its cause cannot be inferred from aggregate failure or attributed to the previously observed startup timeout.
- **Follow-up**: Complete cmd/fox testing passed independently in 31.904s and under the race detector in 42.116s. Subsequent full-suite execution uses -p 1 and a complete external log so build-heavy acceptance packages run in sequence. No test is excluded and no production timeout is increased.
- **Status**: Preserve the failed aggregate run separately from later checks; the missing original CLI assertion is an evidence limitation, not a claimed correction.
