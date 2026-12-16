# ChatGPT plan integration tasks

[Plan](plan.md) · [Design](design.md) · [Acceptance](spec.md)

For T001–T007 write tests first, confirm the expected failure, implement and run the affected packages with `go test`. Preserve existing behavior with characterization coverage. Format changed Go files with `gofmt -w`. Update package dependency documentation and executable rules alongside new production dependencies. Use controlled transports, fake identities and temporary homes.

## P1

- [x] T001 Private credential lifecycle
  - Paths: `internal/chatgpt`
  - Covers: REQ-002, NFR-001. Plan: P1. Dependencies: none.
  - **Test Scenarios**
    - T001-1 Persist two independent registrations with the same email and reuse the host ID.
    - T001-2 Reject unsafe files and preserve prior data on failure.
    - T001-3 Concurrent clients rotate once under an OS lock.
    - T001-4 Revocation failure clears local tokens with a warning and stale writes cannot restore them.

- [x] T002 Browser sign-in and safe discovery
  - Paths: `internal/chatgpt`
  - Covers: REQ-001, REQ-002, REQ-004, REQ-007, NFR-001. Plan: P1. Dependencies: T001.
  - **Test Scenarios**
    - T002-1 Complete new and returning sign-in with a signed token and verified plan scope.
    - T002-2 Reject denial, invalid state, claims, signature, scope or client and cancel the listener.
    - T002-3 Refresh an ordered visible catalog including an unknown slug without account leakage.
    - T002-4 Reject redirects, missing authorization and failed or empty catalogs with safe guidance.

## P2

- [x] T003 Resolve the authorized model
  - Paths: `internal/llmconfig`, `internal/llmresolve`, `internal/effort`, `agent/config.go`, `internal/agenthost/config.go`
  - Covers: REQ-003, REQ-006, NFR-001, NFR-002. Plan: P2. Dependencies: T001.
  - **Test Scenarios**
    - T003-1 Select saved profiles with standard precedence and temporary model override, including effort.
    - T003-2 Reject mixed credentials, custom URLs and incomplete plans while preserving existing modes.
    - T003-3 Admit explicit embedded selections without ambient configuration or secret serialization.

## P3

- [x] T004 Translate complete turns through Responses
  - Paths: `internal/provider`, `internal/modelinvoke`
  - Covers: REQ-005, REQ-006, REQ-007, NFR-001, NFR-002. Plan: P3. Dependencies: T002, T003.
  - **Test Scenarios**
    - T004-1 Build full history, supported image, effort, schema, namespaced tool and result inputs.
    - T004-2 Return streamed and aggregated final text, usage and valid calls through both factories.
    - T004-3 Reject malformed, incomplete, failed or cancelled streams without replay or partial calls.
    - T004-4 Distinguish authorization, quota, throttle, capability and transport failures without leaking server text.

## P4

- [x] T005 Manage subscription profiles
  - Paths: `internal/configcmd`, `cmd/fox/main.go`
  - Covers: REQ-001, REQ-002, REQ-003, REQ-004, REQ-007, NFR-002. Plan: P4. Dependencies: T004.
  - **Test Scenarios**
    - T005-1 Set up from a fresh home, select an account and model, offer a skippable probe and show a cost warning for each default path.
    - T005-2 Keep settings intact on cancellation or unavailable catalog, and preserve legacy choices.
    - T005-3 Inspect local account status, reauthorize and sign out without emitting tokens.

- [x] T006 Connect interactive controls
  - Paths: `internal/tui`, `cmd/fox`
  - Covers: REQ-001, REQ-002, REQ-004, REQ-007, NFR-002. Plan: P4. Dependencies: T005.
  - **Test Scenarios**
    - T006-1 Use /login, status and logout with local guidance and cancellation.
    - T006-2 Refresh /model and select by ID through the existing saved-profile path.
    - T006-3 Reject stale, failed or unavailable selections without changing the current model or legacy commands.

## P5

- [x] T007 Verify consumer coverage and enforce package boundaries
  - Paths: `internal/privatefile`, `internal/agentops/logsearch`, `cmd/fox`, `cmd/feishu`, `cmd/bench`, `cmd/agentops`, `internal/agenthost`, `internal/architecturetest`, `docs/package-dependencies.md`
  - Covers: REQ-003, REQ-005, REQ-006, REQ-007, NFR-001, NFR-002. Plan: P5. Dependencies: T006.
  - **Test Scenarios**
    - T007-1 Verify resolution and provider construction for local, scenario, automated, remote and embedded clients.
    - T007-2 Keep dependent model calls on the same registration without user effort on auxiliary calls.
    - T007-3 Missing grants fail without prompting, using a fallback credential or exposing secrets.
    - T007-4 Prevent direct credential-file access, alias access and complete store output by Fox's built-in readers and commands. Preserve normal user input and independent extension messages. Preserve ordinary log results, early stopping without extra inspection, output limits and normal treatment of external fragments.

- [x] T008 Document setup and verify release evidence
  - Paths: `README.md`, `README.zh-CN.md`, `docs/package-dependencies.md`
  - Covers: REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-006, REQ-007, NFR-001, NFR-002. Plan: P5. Dependencies: T007.
  - Verify documented commands and defaults against the CLI. Run full tests, race checks for changed behavior, vet, diff checks, platform lock build checks and complete feature review. Record limitations and check both delivery records.

## Coverage

| Plan | Task | Requirements | Scenarios |
|---|---|---|---|
| P1 | T001 | REQ-002, NFR-001 | T001-1, T001-2, T001-3, T001-4 |
| P1 | T002 | REQ-001, REQ-002, REQ-004, REQ-007, NFR-001 | T002-1, T002-2, T002-3, T002-4 |
| P2 | T003 | REQ-003, REQ-006, NFR-001, NFR-002 | T003-1, T003-2, T003-3 |
| P3 | T004 | REQ-005, REQ-006, REQ-007, NFR-001, NFR-002 | T004-1, T004-2, T004-3, T004-4 |
| P4 | T005 | REQ-001, REQ-002, REQ-003, REQ-004, REQ-007, NFR-002 | T005-1, T005-2, T005-3 |
| P4 | T006 | REQ-001, REQ-002, REQ-004, REQ-007, NFR-002 | T006-1, T006-2, T006-3 |
| P5 | T007 | REQ-003, REQ-005, REQ-006, REQ-007, NFR-001, NFR-002 | T007-1, T007-2, T007-3, T007-4 |
| P5 | T008 | REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-006, REQ-007, NFR-001, NFR-002 | Documentation and verification |

All tasks are mapped. The implementation and review records carry verification evidence.
