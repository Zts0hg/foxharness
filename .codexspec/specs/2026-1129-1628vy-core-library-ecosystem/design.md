# Design Document: Reusable Fox Core and Scenario Packages

**Related Spec**: [spec.md](spec.md)  
**Confirmed Requirements**: [requirements.md](requirements.md)  
**Created**: 2026-12-10  
**Status**: Proposed architecture, subject to automatic design review  
**Repository evidence baseline**: `dd842f27a7592485212539e4fe8ba4692d4b4402`

## Context

Fox gains a supported public Go core and an independently installable scenario-package contract. Existing features remain in this repository. A scenario package can contain skills, executable scenario logic, or both; no business agent is delivered by this feature.

The existing `internal/runtime` already owns sessions, run admission, context lifecycle and recovery. Its `AgentSession.Run` assembles the shared engine through injected model, tool, context and observation capabilities. `internal/app` supplies UI-neutral contracts, while `cmd/fox` owns concrete TUI composition. These boundaries remain the foundation; a second agent loop is unnecessary.

Three missing boundaries are added: public contracts for external applications, a managed installation/catalog boundary for independently delivered resources, and a shared scenario dispatcher used by interactive and programmatic adapters. Public Go embedding runs in process. Executable installed extensions run in host-owned child processes and call the same core through a versioned interface. A child process supplies scenario logic and tool implementations, not another authoritative Fox runtime.

All paths described as **new** below are proposed destinations, not claims about existing implementation. Existing implementation evidence is listed separately. The document defines architecture and behavior; implementation order belongs to `plan.md`.

## Architecture & Components

### Public contracts and construction

- **Responsibility**: External Go applications use the current module, `github.com/Zts0hg/foxharness`, through three focused public packages. New `agent` contains documented value types and interfaces for hosts, sessions, runs, scenarios, tools and observations, with no internal implementation imports. New `fox` constructs the default host. New `extension` supplies the worker-side Go helper and wire contracts; it depends only on `agent` and the standard library.
- **Interface**: `fox.New(ctx, agent.Config) (agent.Host, error)`. `agent.Host` creates/opens sessions and exposes its startup package catalog; `agent.Session` runs tasks, invokes scenarios, cancels the active operation and closes owned resources. Public types are owned DTOs, not aliases of `internal/runtime`, `schema`, provider or Bubble Tea types.
- **Dependency rule**: `fox → internal/agenthost → internal/scenarioexec → internal/extensionproc → extension → agent`. The public `agent` package is a leaf with standard-library dependencies only. `internal/scenarioexec` also uses `agent` contracts and the existing skill implementation. Neither `agent` nor `extension` imports the default host implementation. This graph has no import cycle.
- **Covers**: REQ-001, REQ-002, REQ-003, REQ-008, REQ-017, NFR-001, NFR-004.

### Default core assembly

- **Responsibility**: New `internal/agenthost` is an explicit composition root for public embedding. It implements public interfaces using the existing runtime, session store, providers, tool execution, permissions, prompt/context assembly and compaction. It owns host workers and live public sessions. It does not replace the existing composition roots for TUI, CLI, Feishu, AgentOps, benchmark, child runs or Autodev.
- **Interface**: Public values map to runtime-owned inputs; canonical runtime results/events map back to public values. Providers and compactors are selected together for each frozen run model. Each run has its own journals and observation adapters. The assembly must not reuse CLI's one-run journal singleton or its drain-and-close operation for a reusable session.
- **Lifecycle**: A new core-owned `Embedded` runtime profile defines the supported public session behavior. Existing seven profile snapshots and behavior remain unchanged. Workers are host-owned; individual sessions borrow capabilities and release their own references. Host shutdown closes sessions before terminating workers and releasing package-generation leases.
- **Covers**: REQ-001, REQ-002, REQ-003, REQ-007, REQ-017, REQ-018, NFR-001, NFR-002.

### Package manifest and validation

- **Responsibility**: New `internal/packageconfig` owns the manifest model, strict contract validation, version comparison and scope records. A package has one identity, a release version, a declared host-interface range, resource declarations and optional executable declarations. Public scenario entries are explicit; discovery of a resource does not automatically publish an entry.
- **Interface**: A validated manifest is input to installation and startup loading. Argument/tool schemas use the already pinned `github.com/google/jsonschema-go v0.4.3`, promoted to a direct dependency without upgrading it. Draft 2020-12, local references and the library's documented validation semantics are the v1 contract. Remote schema loading is disabled; schema defaults do not silently rewrite invocation arguments. `format` and content annotations are not asserted. Unsupported drafts, required vocabularies and unresolved references fail validation rather than being advertised as enforced.
- **Covers**: REQ-004, REQ-005, REQ-006, REQ-007, REQ-010, REQ-014, REQ-015, NFR-001, NFR-003, NFR-004.

### Scope records and managed installation

- **Responsibility**: New `internal/packageinstall` prepares source snapshots and publishes immutable managed generations. `internal/packageconfig` owns scope paths, exclusive configuration mutation and generation-use leases. Original developer-owned sources are never installation destinations or removal targets.
- **Interface**: Install, list, update and remove operate on explicit project or user scope. Local sources are copied into a managed generation. Git sources are checked out at a resolved fixed commit. A successful candidate is published before one atomic configuration replacement selects it. Failure before selection leaves the old record and generation usable.
- **Ownership**: Generation content is immutable by the management contract. Host startup acquires use leases under the same scope synchronization used by removal/cleanup. Cleanup never deletes a leased generation. Locks used as leases are released by process termination; cleanup does not infer safety from an unverified PID file. Platform-specific OS locking follows the repository's existing Unix/Windows locking patterns and pinned `x/sys` dependency.
- **Covers**: REQ-004, REQ-010, REQ-011, REQ-012, REQ-013, REQ-016, NFR-003, NFR-004.

### Startup package loader and active catalog

- **Responsibility**: New `internal/packageloader` resolves the startup selection, validates compatibility/resources and constructs an immutable catalog. It loads user configuration, then replaces whole package selections with project configuration of the same identity. It never merges one package's worker with another generation's skills.
- **Interface**: The catalog contains enabled packages, rejected selections with reasons, public entries, model-visible auxiliary skills and custom-tool registrations. Programmatic workers complete initialization before their package becomes enabled. A failed package is omitted from execution capabilities while remaining visible in diagnostics. Skills-only packages launch no worker.
- **Activation**: The startup catalog and its resource generations remain fixed for that host. Management changes select the next startup, not an update to an existing catalog. Package skills are loaded from this catalog, outside the legacy standalone scanner and its refresh cache. Standalone discovery and refresh continue independently.
- **Covers**: REQ-004, REQ-005, REQ-008, REQ-010, REQ-011, REQ-012, REQ-013, REQ-014, REQ-015, REQ-018, NFR-001, NFR-004.

### Shared scenario dispatcher

- **Responsibility**: New `internal/scenarioexec` resolves an explicit package-entry identity, validates arguments and executes either a skill-backed task or worker workflow. It owns the invocation context, stage results, package skill hooks and terminal scenario outcome. It receives a bound core-stage runner and policy capabilities from the composition root rather than constructing a runtime.
- **Interface**: Invocation has an immutable selected package generation, session binding, entry/configuration and parent capability ceiling. A worker can request sequential core stages and process their results. Each stage uses the host's existing runtime pipeline. A tool callback cannot recursively start a run on its own active parent session.
- **Skill integration**: Reuse skill planning, permission assessment, shell preparation, argument expansion, inline/fork behavior and hook execution. Add slice-based planning and prepared-plan execution for package arguments; legacy raw-string entry points keep their parser and delegate to the same internal mechanisms. Preserve restrictions before helpers that collapse empty lists. An inline skill invokes the core and runs its after hook once. A forked skill returns the already-executed child outcome; it is not submitted to the model again. Invocation-local child and hook observers retain structured evidence before existing adapters reduce it to text/logs.
- **Covers**: REQ-003, REQ-005, REQ-006, REQ-007, REQ-008, REQ-009, REQ-017, REQ-018, NFR-001, NFR-002, NFR-004.

### Worker transport and author helper

- **Responsibility**: New `internal/extensionproc` owns executable startup, bidirectional JSON-RPC 2.0 over newline-delimited JSON, correlated requests, cancellation and bounded process-tree cleanup. The public `extension` package provides registration and serving helpers for independently built Go workers.
- **Interface**: Host-to-worker operations initialize the worker, invoke a declared scenario entry, execute a declared tool and cancel an invocation. Worker-to-host operations submit a bound core stage and publish scenario progress. The host does not expose arbitrary runtime internals or session mutation over this connection.
- **Execution boundary**: One worker process per enabled programmatic package per host may serve multiple session/invocation IDs. Transport readers dispatch requests without blocking response processing; writes are serialized. Author handlers must support the nested tool request that can arrive while their workflow awaits a core-stage response. The helper implements that request dispatch. This is necessary for `scenario.invoke → core.run → tool.execute`, not an optional concurrency optimization.
- **Covers**: REQ-004, REQ-006, REQ-007, REQ-008, REQ-014, REQ-017, NFR-001, NFR-003, NFR-004.

### Fox application and presentation adapters

- **Responsibility**: `internal/app` owns a new `ScenarioApplication` port and app-owned scenario DTOs. `cmd/fox` injects an adapter to the shared dispatcher. `internal/tui` depends on that application port, not public default assembly, worker transport or runtime mechanisms. Package management uses `fox package ...` commands composed in `cmd/fox`, with parsing against an app-owned management port, following the existing MCP command boundary.
- **Admission**: `InteractiveRuntimeApplication.InvokeScenario` acquires the existing application run admission once and freezes the session binding and configuration. A private bound stage function executes the current run body without reacquiring that outer lock. It preserves `BeforeRun`, `AfterRun`, permissions and core admission. It does not call the externally locked `a.Run` recursively. Scenario stages obtain complete canonical outcomes even when the legacy ordinary-run presentation would omit partial metadata.
- **Presentation**: The command completion/menu carries an explicit scenario action identity through selection, argument entry and submission. It directly calls the scenario port rather than converting selection to a legacy command name. A `/scenario <package:entry> ...` convenience launcher is offered only when it does not shadow an existing command or alias; the explicit menu action remains reachable if that spelling is occupied. No package-specific slash aliases are generated in v1. New programmatic entry conflicts are checked independently against core and effective legacy command names/aliases and other package entries before enabling the package.
- **Busy behavior**: New scenario submission fails clearly when another operation is running. While a scenario is active, commands that could start another operation or replace its session cannot overwrite its cancel/operation state. Stage completion does not finish the outer TUI operation or drain queued prompts. The scenario has one terminal presentation and one cancellation owner. Ordinary standalone-only behavior remains unchanged.
- **Covers**: REQ-006, REQ-008, REQ-009, REQ-012, REQ-015, REQ-017, REQ-018, NFR-001, NFR-002, NFR-004.

### Dependency and ownership overview

```mermaid
flowchart TD
    External[External Go application] --> Fox[Public fox constructor]
    Fox --> Host[Private agenthost composition]
    External --> API[Public agent contracts]
    UI[Fox TUI] --> App[Application-owned scenario port]
    App --> Adapter[cmd/fox adapter]
    Adapter --> Dispatch[Shared scenario dispatcher]
    Host --> Dispatch
    Host --> Core[Existing runtime and engine]
    Adapter --> Core
    Dispatch --> Skill[Existing skill pipeline]
    Dispatch --> Transport[Worker transport]
    Transport --> Worker[Independent package worker]
    Worker -. bound core-stage request .-> Dispatch
    Load[Startup loader and leased generations] --> Dispatch
    Manage[Package management] --> Records[Scoped records and managed generations]
    Records --> Load
```

The diagram shows runtime collaborations; the callback arrow is not a Go import. Runtime and engine do not import package management or worker implementations. `internal/app` retains its existing project dependency ceiling of runtime only, defining its own DTOs/ports. New implementation dependencies are confined to focused new packages and explicit composition roots. `docs/package-dependencies.md` and architecture tests change together; the completed historical migration allowlist is not reopened or broadened.

**Covers**: REQ-001, REQ-004, REQ-007, REQ-008, REQ-018, NFR-001, NFR-002, NFR-003.

## Key Design Decisions

### Decision 1: One core repository/module, public packages, independent scenario repositories

- **Context**: The runtime is already internally separated. External consumers cannot import most of it, but further physical repository extraction is unnecessary to establish public reuse.
- **Decision**: Keep the current single Go module and existing features in place. Expose focused contracts and default assembly through public packages. A separate scenario repository depends on the declared host contract; a Go worker can import the public helper when built independently. It does not become a source dependency compiled into Fox. Other Go applications import the core's public packages directly.
- **Alternatives**: Multiple core repositories/modules now would add version/release coordination without a confirmed extraction requirement. Leaving all code internal would not satisfy external reuse. Publishing aliases for every internal type would make internal decomposition part of the compatibility contract.
- **Trade-offs**: Core package releases share the module version initially. The interface compatibility version is documented separately from the Fox executable version, module release, manifest version and package version. Additional language SDK products and physical migration of existing features remain outside this feature.
- **Covers**: REQ-001, REQ-004, REQ-018, NFR-001.

### Decision 2: In-process core embedding and process-based installed programmatic extensions

- **Context**: Compatible extensions must update without recompiling Fox, while external Go applications must embed the core.
- **Decision**: Use ordinary Go imports for embedding and host-owned workers for executable packages. JSON-RPC over stdio needs no listener, daemon or generated schema/compiler. Author-delivered executable/interpreter prerequisites are validated; Fox does not run arbitrary installation/build hooks or install language runtimes.
- **Alternatives**: Static registration needs a host rebuild. Go `plugin.Open` has platform, toolchain/dependency-matching and unload limitations documented by the [Go project](https://pkg.go.dev/plugin). An embedded JavaScript or WebAssembly runtime would add another execution/ABI surface. gRPC would add a different transport/toolchain without a requirement for a network service.
- **Trade-offs**: Worker calls serialize data and can fail with process/protocol errors. Workers run with the operating-system user's ordinary process privileges; a separate process is not a sandbox or universal fault-isolation guarantee. Text/JSON tool content and the supported core-stage operations are versioned; arbitrary internal object access is unavailable.
- **Covers**: REQ-001, REQ-004, REQ-007, REQ-014, NFR-001, NFR-004.

### Decision 3: Explicit public entries and whole-package validation

- **Context**: A package can contain auxiliary skills/scripts and optional code. It must not accidentally publish every file or silently replace existing commands.
- **Decision**: A manifest explicitly lists public entries and tools. Stable entry identity is `package:entry`. Worker registration must match the manifest's declared entry/tool identities and schema digests. Unsupported compatibility, invalid declaration, detectable startup failure or programmatic-entry conflict rejects the affected package as a unit, with a reason. Colliding new packages are all rejected rather than selecting an order-dependent winner. Project-over-user selection happens before validation/conflict comparison.
- **Alternatives**: Publishing every skill conflates resources with entries. Dynamic unchecked registration makes startup identity/conflict behavior nondeterministic. Applying duplicate rejection to the standalone registry would change existing precedence.
- **Trade-offs**: Authors maintain a small manifest. Explicit interactive action identity avoids relying on a textual launcher that a legacy skill could already own. The convenience launcher's absence does not remove interactive reachability. A selected invalid project package does not silently fall back to its user-level version.
- **Covers**: REQ-005, REQ-006, REQ-008, REQ-011, REQ-014, REQ-015, REQ-018, NFR-004.

### Decision 4: Managed snapshots and next-start selection

- **Context**: Local/Git sources, previous-install retention, removal ownership and active-task stability need the same content boundary.
- **Decision**: Install into content-addressed immutable managed generations; local source updates require explicit resnapshotting. Scope records select generations. A host leases its startup generations until its resources are closed. Successful updates/removals modify future selection, while leased old content remains available.
- **Alternatives**: Directly loading a mutable local directory allows out-of-band edits or removal to change an active invocation. Replacing files in place breaks old tasks and makes failed-update retention unreliable. Hot reload is unnecessary for the confirmed activation policy.
- **Trade-offs**: Local development uses update-and-restart rather than live editing. Some disk content remains until leases are released. User edits outside Fox management are not rolled back, and malicious same-user modification of managed files is not prevented by this contract.
- **Covers**: REQ-010, REQ-012, REQ-013, REQ-016, NFR-003.

### Decision 5: Existing runtime authority and adapter-specific profiles remain intact

- **Context**: CLI composition is single-run, drains/closes resources and captures some dependencies differently from TUI. Simply exporting it does not create a reusable core session.
- **Decision**: Add the `Embedded` profile and focused default composition. Existing profiles remain unchanged. Session/run admissions, permission narrowing, context commit and recovery are still runtime-owned. Scenario dispatch receives a bound runner appropriate to the host profile; TUI scenarios use TUI's current session and permission ports, not a separately permissive embedded session.
- **Alternatives**: Copying an agent loop duplicates authority. Exporting a session-store/provider replacement interface now is not required by supported model/tool selection. Using a new embedded session behind TUI commands would lose current session continuity and restrictions.
- **Trade-offs**: Not every internal capability becomes a public extension point. Public model configuration covers supported existing provider protocols. Test-owned compatible HTTP model servers and public tool callbacks provide deterministic external-consumer verification without a new arbitrary-provider API.
- **Covers**: REQ-001, REQ-002, REQ-003, REQ-007, REQ-008, REQ-017, REQ-018, NFR-001, NFR-002, NFR-003.

### Decision 6: Reuse existing schema validation and bound parsing

- **Context**: Parameterized entries/tools require consistent validation before effects. The module already pins a JSON Schema implementation indirectly.
- **Decision**: Reuse that exact dependency and its documented [v0.4.3 API](https://pkg.go.dev/github.com/google/jsonschema-go@v0.4.3/jsonschema), with explicit Draft 2020-12, no external loader, no automatic argument defaults and bounded documents. The protocol documentation states annotation and regular-expression semantics. Release compatibility ranges use a defined closed/open interval of three-integer release versions rather than introducing an npm-style dependency resolver.
- **Alternatives**: A handwritten partial validator risks silently unenforced fields. A second schema library is unnecessary. A full package manager/range-expression grammar is beyond local/fixed-Git installation needs.
- **Trade-offs**: Schemas use the supported draft and Go regular expressions; annotation keywords do not enforce formats/content. Compatibility ranges do not accept `^`, `~`, unions or prerelease selectors in v1. Packages ship their executable dependencies rather than asking Fox to solve them.
- **Covers**: REQ-006, REQ-007, REQ-010, REQ-014, NFR-001, NFR-003, NFR-004.

## Data Models / Key Entities

### Manifest v1

The following is a technical fixture shape, not a business-agent specification:

```json
{
  "manifestVersion": 1,
  "name": "sample",
  "version": "1.2.0",
  "hostApi": {"minInclusive": "1.0.0", "maxExclusive": "2.0.0"},
  "skills": ["skills"],
  "entries": [
    {"name": "explain", "kind": "skill", "path": "skills/explain/SKILL.md"},
    {
      "name": "compose",
      "kind": "worker",
      "argumentsSchema": {"type": "object", "properties": {}, "additionalProperties": false},
      "instructions": "prompts/context.md"
    }
  ],
  "tools": [
    {"name": "echo", "description": "Return fixture input", "inputSchema": {"type": "object"}}
  ],
  "worker": {"command": ["./sample-worker"]}
}
```

`name` uses lowercase ASCII letters/digits/hyphens, starts with a letter and has at most 24 characters. Entry/tool names use the same characters, at most 32 characters, without `:`. Names are case-sensitive; reserved core package identities are rejected. The public entry ID is `name:entry`. Worker tool execution names are `fxp_<package>__<tool>`, bounded below provider name limits; collisions with existing tools are rejected rather than replacing tools. The registry advertises the exact execution names callers may select.

`manifestVersion` is an integer format version. The host API version and package version are independent `major.minor.patch` release triples; the host API initially is `1.0.0`. Compatibility holds when `minInclusive ≤ hostApi < maxExclusive`; malformed/empty ranges fail. A Git commit is source identity, not a compatibility version. Worker wire version 1 is negotiated independently during initialization and must match.

Skills-only packages omit `worker` and `tools`; programmatic-only packages omit `skills`. A tool-only worker is permitted without a public workflow entry. Entries require unique names. Skill entries refer to existing declared skill files and accept the skill pipeline's string argument list. Worker entries have object argument schemas. Auxiliary skills respect existing model/user-invocation frontmatter but are not promoted to package public entries automatically. Relative resource paths are normalized and confined to the selected generation. Unsupported manifest fields that could affect execution fail validation; no installation scripts are executed.

Optional entry configuration supplies instructions and supported default model/tool/effort selections. Defaults never enlarge the host/caller capability ceiling. Tool schemas describe inputs; returned tool content uses supported text/structured JSON results, including explicit tool failures. Package metadata cannot classify its tools as trusted read-only or parallel-safe: both default conservatively, with any relaxation owned by host policy.

**Covers**: REQ-003, REQ-004, REQ-005, REQ-006, REQ-007, REQ-009, REQ-014, REQ-015, NFR-004.

### Persistent selection and active state

| Entity | Fields and constraints | Covers |
| --- | --- | --- |
| Scope configuration | `<user-home>/.foxharness/packages.json` or `<project-root>/.foxharness/packages.json`. When both roots identify the same directory, project storage uses `.foxharness/project-packages/`. Focused mutations preserve unrelated and unknown record metadata. | REQ-011, REQ-012, REQ-016 |
| Project installation receipt | The current user's `.foxharness/package-receipts/` binds the canonical project path, package, generation and source record to an explicit local installation. Shared checkout contents alone cannot activate a project package. | REQ-011, REQ-016 |
| Source selection | Local absolute source root, or Git URL/requested revision/resolved full commit; identity/version/generation; no credentials copied into user-facing diagnostics | REQ-010, REQ-012, NFR-004 |
| Managed generation | `<scope-root>/.foxharness/package-cache/<name>/<digest>/`; manifest/resources/executable snapshot, published only after validation | REQ-010, REQ-013, REQ-016 |
| Generation-use lease | Scope-owned lease metadata/OS lock outside content; acquired before startup can race cleanup; shared while host owns resources, exclusive/nonblocking before deletion | REQ-012, REQ-013, REQ-016 |
| Startup catalog | Effective selections, rejected selections/reasons, leases, entries, skills and worker/tool registrations; never changed by management/legacy refresh | REQ-005, REQ-011, REQ-013, REQ-014 |
| Session | Runtime-owned ID/history/lease plus public operation state, fixed work directory, frozen host policy and borrowed capabilities | REQ-002, REQ-003, REQ-007 |
| Invocation | ID, entry/generation/session, validated arguments, context/cancellation, stage results, ordered progress and terminal status | REQ-006, REQ-008, REQ-009, REQ-017 |

For new package configuration, project root is the nearest ancestor containing the Git worktree marker; outside Git it is the host's selected working directory. An explicit project root can be supplied to the embedding constructor/management composition. This resolution does not alter legacy `slash.DiscoverCommands` traversal. `UserHome` means the operating-system home root, not its `.foxharness` child; the existing file session store keeps its current path encoding and payload formats.

Host startup snapshots both scopes with synchronization in a fixed user-then-project order and acquires selected-generation leases before releasing locks. Same-identity project selection wholly shadows user selection even when invalid; invalid selection yields rejection, not user-version fallback. Config and generation paths are distinct from legacy skill directories, so refresh cannot activate a candidate prematurely.

Local snapshots preserve required regular-file content and executable modes, exclude source-control metadata, reject special files and reject links escaping the source/generation root. All mutation/removal is rooted in owned storage, checks regular-file/link ownership, and never follows a record path to delete original source. Generation cleanup coordinates with its leases and configuration lock. A failed configuration commit can leave an unreferenced generation for later cleanup without changing selection.

**Covers**: REQ-002, REQ-010, REQ-011, REQ-012, REQ-013, REQ-016, REQ-018, NFR-002, NFR-003.

## API / Interface Contracts

### Public core and scenario operations

The following signatures define responsibilities; all referenced values are public `agent` types with complete documentation and no internal aliases:

```go
// Package agent: contracts only.
type Host interface {
    CreateSession(context.Context, SessionOptions) (Session, error)
    OpenSession(context.Context, string, SessionOptions) (Session, error)
    Catalog() Catalog
    Close(context.Context) error
}

type Session interface {
    Info() SessionInfo
    Run(context.Context, RunRequest, Observer) (RunResult, error)
    InvokeScenario(context.Context, ScenarioRequest, Observer) (ScenarioResult, error)
    Cancel()
    Close(context.Context) error
}

type ScenarioRequest struct {
    EntryID string
    Arguments json.RawMessage
    Options RunOptions
}

type ScenarioResult struct {
    InvocationID string
    EntryID string
    Status Status
    Output json.RawMessage
    Runs []RunResult
    Warnings []Warning
    Failure *Failure
}
```

`Config` selects a fixed work/project directory and user-home root, supported model definitions/default selection, host tool registrations and permission-response capability. A supported model definition names an existing provider protocol, model ID and its endpoint/credential configuration; credentials stay out of package descriptors and wire requests. `RunRequest` supplies prompt/display prompt and supported run options. `RunOptions` can narrow tools, select a configured model/effort and set supported turn/timeout bounds. `nil` tool selection inherits the applicable ceiling; a present empty list means no tools. JSON representation retains this distinction by field presence, not `omitempty` alone. Validation finishes before model/tool effects.

The new `Embedded` profile uses explicit create/open, multi-run serial sessions, fixed workspace, per-run model selection, model-matched context/compaction, session-only memory, automatic compaction and no automatic-memory extraction. Its common builtin catalog is bounded by host registration/configuration; it can include existing delegation under the depth-one child rule. Defaults are 20 turns and a five-minute task timeout; an application may configure supported positive bounds up to the profile's 200-turn ceiling. The permission boundary uses existing core assessment; absent required user-response capability produces denial/unavailability, not implicit approval. Checkpoint/rewind management, arbitrary profile registration and arbitrary storage/provider replacement APIs are not part of this public v1 surface. A distinct new embedded session source avoids contaminating existing CLI latest-session selection; existing persisted encodings remain valid.

`RunResult` includes known session/run IDs, status, canonical finish reason, final/committed text, usage, partial/error details, artifact references and nonterminal warnings. It is returned with an error where applicable; an error does not erase a known run ID or partial evidence. `ScenarioResult.Runs` includes all executed stages, including failed/cancelled stages. A skill-backed entry returns its actual inline run or fork child outcome in this structure. A worker's JSON output supplements these core results and cannot redefine their success status. A cancelled/failed stage makes the scenario non-successful unless the supported core result explicitly represents a recoverable tool-level failure within a successful run; catching a transport/run failure in worker code cannot relabel it as successful execution.

For fork entries, an additive invocation-local observation port on the child-runtime adapter captures the complete `runtime.ChildRunResult` and final outer error immediately after `child.Run` completes, before `childruntime.adaptResult` discards the runtime payload. A correlated observer is forwarded through the existing `ChildRunRequest.Observer` for live child facts. The package-specific fork adapter retains this evidence while returning the same string report/error to `slash.ForkRunner`; legacy slash/subagent signatures and output stay unchanged. The adapter uses the invocation's frozen session/model/permission binding rather than rereading future-run defaults. Mapping retains the canonical child run in `Runs` and also considers child status and outer cleanup/recovery errors when deriving scenario failure. A successful model run followed by failed child cleanup must not become a successful fork invocation. A rejected child with no run ID remains an attributed child failure without an invented run.

`ScenarioResult.Warnings` carries invocation-level nonterminal diagnostics, including hook failures that precede a run or occur after its result. The package path observes the original hook phase/error at the underlying hook-execution boundary, rather than inspecting helpers that always return nil. The optional observer is scoped to one executor/invocation, not a global log interceptor. Existing logging, helper return values and non-blocking hook failure policy stay unchanged; hook diagnostics alone do not convert a successful core run into a failed run.

`Observer` receives ordered execution facts with invocation/session/run identity and sequence. The runtime remains the source of run fact order; the adapter serializes scenario/stage boundary observations around those facts. Observation does not rewrite requests or state. Synchronous observers must return promptly. Same-session public `Run`/`InvokeScenario` attempts while busy return `session_busy`, including calls made from observers or tool callbacks. `Cancel` is nonblocking and remains callable from callbacks.

Closing first stops new admissions and signals cancellation. If an operation is still active, `Close` returns a retryable `session_busy`/closing result without waiting for that operation, avoiding callback deadlock and without claiming resources were released. The owner waits for its operation result and retries `Close`. An idle close drains owned work, retries supported runtime finish recovery and releases session resources. A recovery failure returns `recovery_required` and retains the lease/state needed for retry. Host close follows the same rule across sessions; workers and generation leases are not released while an owned session still uses them. Successful close is idempotent. Per-run completion never closes a reusable session.

**Covers**: REQ-001, REQ-002, REQ-003, REQ-006, REQ-007, REQ-008, REQ-009, REQ-017, NFR-001, NFR-004.

### Worker wire contract

Each line is one bounded JSON-RPC 2.0 object. Requests use distinct host/worker ID prefixes, have exactly one response, and use a single synchronized writer per direction. Logs go to stderr. Invalid framing/version/registration causes an attributable package failure and bounded process cleanup; it does not fall through to ordinary prompts. Startup and cleanup have five-second bounds, independent of the invocation's core task context. Frame size is limited to 4 MiB; manifests, schemas and invocation arguments each have a 1 MiB bound. Limits are documented contract validation, not a sandbox.

| Direction/method | Contract | Covers |
| --- | --- | --- |
| Host → worker `initialize` | Wire version, host API version, package identity/generation, package root and nonsecret host context; response confirms exactly the declared entry/tool registration and schemas | REQ-004, REQ-007, REQ-014 |
| Host → worker `scenario.invoke` | Invocation ID, declared entry, validated args/configuration and a session-bound capability token; returns JSON scenario output | REQ-006, REQ-007, REQ-008 |
| Worker → host `core.run` | Token, stage request and supported narrowing options; resolves only the originating host-bound session; returns full core result | REQ-003, REQ-007, REQ-017 |
| Host → worker `tool.execute` | Session/run/tool-call execution IDs, optional scenario invocation ID, declared tool identity and validated arguments; returns supported tool result/failure | REQ-003, REQ-007 |
| Worker → host `scenario.progress` | Notification attributed to an active invocation; host orders it with stage boundaries, without giving it terminal-state authority | REQ-017 |
| Host → worker `invocation.cancel` | Cancel notification plus host cancellation of core/preparation work; rejects subsequent stage requests for that invocation | REQ-002, REQ-007, REQ-017 |
| Host → worker `execution.cancel` | Cancel a pending tool execution by its execution/request ID when its owning ordinary, child or scenario run is cancelled; the worker helper cancels that handler's context | REQ-002, REQ-003, REQ-007, REQ-017 |

Tokens are opaque lifetime-bound references, not arbitrary user-supplied session IDs. The host rejects unknown/expired tokens, requests from a tool execution to start another parent run, concurrent stage requests on one invocation and attempts to enlarge inherited model/tool/budget capabilities. Workflow handlers may call successive stages after prior stages finish. Worker readers continue servicing responses and nested tool requests while a stage runs; neither process waits synchronously inside its transport read loop.

Every worker tool request is owned by its existing session/run/tool-call context even when no scenario exists. Ordinary public/TUI runs and child runs can therefore use a tool-only package without creating a scenario token. Their cancellation cancels the corresponding transport wait, sends `execution.cancel` and retains attributable failure/cancellation evidence; an expired response cannot complete a later request. Scenario cancellation additionally cancels all executions owned by that invocation. Tool execution contexts never grant the workflow capability to call parent `core.run`, regardless of whether their optional invocation ID is present.

Workers start via an argument array without a shell using `internal/processtree.Start`. Their working directory is the immutable package root; project/session locations are supplied as context. Core tools still execute with the host-bound working directory. Executable relative paths are confined to the generation; named interpreters may resolve through the host's configured executable search. There are no install-time shell hooks or automatic dependency downloads. Package authors provide a runnable artifact and document prerequisites. Workers treat package content as read-only and write outputs to supplied artifact/temporary locations. Provider secrets are not injected into RPC payloads; workers still have ordinary process access to their user's environment/files.

Unexpected exit fails the package's pending calls with known stage outcomes retained; later invocations report it unavailable. No invisible in-place worker restart changes the startup instance. Other packages and ordinary Fox operations remain usable. Normal host close cancels calls, closes pipes, terminates/reaps the process tree with bounded cleanup, then releases owned generation leases. A cleanup failure remains visible.

**Covers**: REQ-002, REQ-003, REQ-004, REQ-006, REQ-007, REQ-008, REQ-014, REQ-017, NFR-001, NFR-003, NFR-004.

### Installation commands and state reporting

```text
fox package install --scope project|user --local PATH
fox package install --scope project|user --git URL --rev REVISION
fox package list
fox package update NAME --scope project|user [--rev REVISION]
fox package remove NAME --scope project|user
```

Mutations require explicit scope; install rejects an existing same-scope identity and directs the user to update. Updating a local source resnapshots it. Updating a fixed Git source without a new revision uses its saved resolved commit; moving tags/branches are not silently re-resolved. Supplying a new revision is the explicit selection change; it is resolved and stored as a full commit. Neither operation follows a remote head in the background. Candidate identity must match the record being updated.

Install/update validates source, paths, manifest, schemas, compatibility, known registration conflicts and executable prerequisites before selecting the candidate. Worker initialization is probed in candidate mode without permitting core execution, with bounded cleanup; failed probing is an update failure. Startup repeats checks because the host/runtime environment may have changed. Rejection at later startup does not silently select another old/user-level version.

Management reports selected source/revision/version/scope and activation pending next startup. A running host's catalog reports its active generation and rejection/unavailable reason; when it also displays current installation records, selected/active generations are separate fields. A standalone `list` process can show effective selection and static validation but cannot claim to know another process's active catalog. Shadowed user records remain visible. Failures name the package/entry, condition and correction or consequence.

Removal deletes the selected scope record atomically. Managed content is then cleaned only when unreferenced and unleased. A cleanup failure is reported distinctly from selection removal; it does not cause deletion of local source or make the command claim full cleanup. Removing a project record can expose a user record only at the next host startup. Failed installation with no previous version reports failure without fallback.

**Covers**: REQ-010, REQ-011, REQ-012, REQ-013, REQ-014, REQ-015, REQ-016, NFR-003, NFR-004.

## Sequence & Data Flow

### Candidate update and host activation

1. The installer locks the selected scope, reads its current record and prepares a private staging directory. Source acquisition uses a local copy or fixed Git checkout; source ownership never transfers.
2. Manifest/resource/schema/compatibility checks and the restricted worker probe complete. The candidate generation is atomically published; only then is an atomic configuration replacement attempted.
3. A failed step leaves the original selection and content intact. A committed new selection is reported pending next startup. An old host retains its leased generation and worker; resource refresh cannot swap them.
4. A new host snapshots the two scopes, applies whole-package project precedence, acquires leases and validates the effective selection. It starts compatible workers, checks conflicts and publishes the fixed catalog with visible per-package rejections.
5. Cleanup may remove unselected generations only after no host lease remains. Startup failure releases any newly acquired resources without disturbing other enabled packages.

**Covers**: REQ-004, REQ-010, REQ-011, REQ-012, REQ-013, REQ-014, REQ-015, REQ-016.

### Skill-backed entry

1. The interactive action or public API selects the same catalog entry. The dispatcher validates its identity and string-array arguments, freezes original frontmatter/caller tool restrictions and acquires one outer operation admission. Both new adapters submit the same structured argument slice, including empty values, whitespace and literal quotes; neither joins it into a raw string for legacy reparsing.
2. An additive slice-based planning entry point produces the side-effect-free plan, retaining the argument values and frozen execution metadata. Prepared-plan execution consumes that exact assessed plan. Legacy raw `Plan`/`Execute` continue using the existing `ParseArguments` semantics and share the underlying plan/execution mechanisms after parsing; no legacy quoting/empty-argument correction is included. The host's existing policy assesses preparation, shell/hook execution, fork capability and applicable collaboration restrictions before effects. Formal Plan restrictions remain effective; a package is not another route around them.
3. Preparation executes under the invocation cancellation context. Preparation failure/cancellation stops the invocation before a model run. The dispatcher does not treat a shell error embedded in prompt text as permission to continue after cancellation.
4. Inline execution calls the bound core runner with the frozen intersection of host, caller, entry and skill restrictions. An explicit empty selection stays empty even though a legacy slash helper can collapse an empty slice to nil. The legacy helper itself is not changed by this feature.
5. After an inline execution attempt, the dispatcher owns the existing after-hook semantics and invokes its hook at most once, under the supported invocation context. An invocation-local observer at the underlying `runHook` error site captures phase/error as nonterminal scenario warnings, preserving current logging and ignored-error return policy for legacy callers. A fork result is already executed and its hook already owned by the fork pipeline, so neither another model run nor another hook is issued. The typed child observation port captures the actual fork outcome and final outer error before legacy string adaptation.
6. Both adapters receive the same executed outcome. UI formatting is separate; returning the expanded prompt alone is not a completed scenario.

**Covers**: REQ-003, REQ-005, REQ-006, REQ-008, REQ-009, REQ-018, NFR-002.

### Worker workflow and custom tool

```mermaid
sequenceDiagram
    participant Caller as Interactive or programmatic adapter
    participant D as Shared dispatcher
    participant W as Package worker
    participant R as Bound core runner
    Caller->>D: invoke entry and arguments
    D->>W: scenario.invoke(invocation token)
    W->>D: core.run(token, stage 1)
    D->>R: run with inherited restrictions
    R->>W: tool.execute(declared tool)
    W-->>R: tool result
    R-->>D: canonical run result
    D-->>W: stage 1 result
    W->>D: core.run(token, stage 2)
    D->>R: run with inherited restrictions
    R-->>D: canonical run result
    D-->>W: stage 2 result
    W-->>D: scenario JSON output
    D-->>Caller: scenario outcome and stage results
```

The host maps manifest instructions into supplemental task context for each stage; they cannot replace global runtime/policy instructions. Custom tools are registered before permission decorators and the frozen run tool snapshot. Advertised definitions, allowed names and the actual executor are built from the same selection. New tools default to write-capable/untrusted for read-only classification and not parallel-safe; manifest claims do not enlarge a child/read-only ceiling.

MCP service composition retains the actual MCP host/borrowed service when calling existing `mcpintegration.Mount`, whose supported implementations are concrete. The composite session-services owner implements both the ordinary `runtime.SessionServices` methods and the existing additional `Borrow() runtime.SessionServices` contract required by `ChildRunner`. Its borrowed view retains the appropriate capability snapshot, worker references and actual MCP borrowed handle. Closing that view releases only its references; it cannot reconnect or close the parent's MCP connection or host worker. The parent remains the resource owner, and child permission/read-only/depth ceilings still apply.

The composite and its borrowed view expose the retained MCP handle through a narrow internal provider port consumed by MCP mounting. The mounting adapter unwraps that handle before the existing concrete host/borrowed mounting branch; direct existing callers retain their current path. It does not pass an unsupported composite to the old type switch or expose concrete MCP types through runtime/public contracts. Package tools are mounted separately, and the combined catalog is built before permissions and caller narrowing. This bridge also applies inside child composition, so adding package services cannot make existing fork/delegation fail with `external services do not support borrowing`.

**Covers**: REQ-003, REQ-007, REQ-008, REQ-017, REQ-018, NFR-001, NFR-002.

## Cross-Cutting Design

### Behavioral authority and compatibility

Existing tests, immutable architecture-refactor fixtures and relevant later feature requirements are authority for affected behavior. Before production ownership/dependency edits, characterization covers every affected existing entry and state transition: app ordinary-run filtering; TUI command/completion/busy/cancel/hook behavior; supported model/tool snapshots; session create/open/close/recovery; persisted transcripts/session payloads; permission/read-only/delegation limits; MCP composition; and unchanged seven-profile behavior across CLI/TUI/remote/benchmark/Autodev. Existing unrelated feature suites remain required regression checks. New package behavior has separate acceptance fixtures, so new assertions do not silently redefine old behavior.

New embedded session metadata uses an additive source identity and existing storage encoding. Old readers/entry selection must retain their established behavior; fixtures verify supported old records still load. No automatic migration of existing features, standalone resources or user configuration into package records occurs. Proven pre-existing defects discovered while freezing authority are handled as separate TDD fixes rather than folded into migration.

Architecture documentation and executable import rules explicitly name the new composition root and permitted public-contract consumers. Runtime/engine/app dependency ceilings remain effective, and the historical zero-violation migration ledger remains empty. Public external-consumer tests import only public packages from a separate test module using a local module replacement.

**Covers**: REQ-001, REQ-003, REQ-018, NFR-001, NFR-002, NFR-003.

### Deterministic verification boundary

Acceptance uses technical fixture packages, temporary user/project roots, local Git repositories and controlled process workers. Public model configuration points to a test-owned compatible HTTP server; public/custom worker tools provide deterministic callbacks and controlled failures. No real LLM, credentials, external Git host, user installation or uncontrolled network is required. Test package workers are built independently of the Fox host; updating their resources/artifacts changes no Fox binary/build hash. A skill-only fixture proves no executable is required. A mixed fixture proves a skill, a custom tool and a two-stage workflow share the supported core.

Verification includes cross-adapter identity/argument/outcome parity, executed skill results, nested worker/core/tool responses without deadlock, cancellation at preparation/stage/tool boundaries, busy callback rejection, close/recovery retry, model/compactor synchronization, nil/empty restrictions, failed candidate publication/configuration/handshake, lease-protected active generations, startup rejection, scope override/removal and legacy precedence/refresh. Required checks include `go test ./...`, appropriate race coverage for transport/ownership, architecture rules and formatting. Tests are written to fail before new implementation under the constitution's TDD rule.

**Covers**: REQ-001 through REQ-018, NFR-001, NFR-002, NFR-003, NFR-004.

## Risks & Trade-offs

| Risk | Impact and treatment | Covers |
| --- | --- | --- |
| Nested callbacks and session admission | A synchronous reader or recursively acquired application lock deadlocks. Independent transport dispatch, bound stage runners and explicit active-stage/busy rejection prevent self-waiting. | REQ-002, REQ-007, REQ-008, NFR-001 |
| Legacy skill semantics differ from a simple prompt API | Hooks/fork/permissions could be skipped or duplicated. Reuse plan/assessment/execution, preserve original restrictions and give dispatcher explicit hook ownership. | REQ-003, REQ-005, REQ-009, REQ-018 |
| Managed storage races | Update/removal could delete active resources. Atomic selection, startup lease acquisition under scope synchronization and lease-aware cleanup retain active content. | REQ-012, REQ-013, REQ-016 |
| Process failure or arbitrary extension effects | Invocation can fail or worker code can act with user privileges. Report attributable outcomes and reap owned trees; do not claim a sandbox or universal fault isolation. | REQ-014, REQ-017, NFR-004 |
| Public contract expansion | Internal types could become compatibility obligations. Own focused DTOs/interfaces, publish v1 semantics and verify a separate consumer. | REQ-001, REQ-004, NFR-001 |
| Worker prerequisites vary by platform | Missing executable/interpreter prevents activation. Probe/report prerequisites and document runnable package distribution; no hidden build/install hooks. | REQ-004, REQ-014, NFR-003, NFR-004 |

No unresolved product decision is required for planning. Exact unexported helper names and platform lock implementations may follow repository conventions without changing these contracts.

## Requirements Coverage

| Spec Requirement | Design Coverage |
| --- | --- |
| REQ-001 | Public contracts/construction; default core assembly; Decisions 1, 2 and 5; external-consumer verification |
| REQ-002 | Public lifecycle contract; Embedded profile; worker cancellation; busy/close/recovery ownership |
| REQ-003 | Frozen supported configuration; shared dispatcher; tool/permission/MCP composition; Decision 5 |
| REQ-004 | Manifest, managed installation, loader and workers; Decisions 1–4; independent binary verification |
| REQ-005 | Explicit skill/resource catalog; skills-only startup; shared skill pipeline; Decision 3 |
| REQ-006 | Manifest schemas, explicit entry identity, shared validation and typed failure; worker/public contracts |
| REQ-007 | Bound core-stage API, custom tools, bidirectional transport, existing runtime ownership; worker flow |
| REQ-008 | Shared dispatcher, explicit interactive action and public InvokeScenario; cross-adapter parity |
| REQ-009 | Skill-backed sequence, full executed outcomes, fork/after-hook ownership |
| REQ-010 | Scoped source records; local snapshots/fixed commits; explicit update commands; Decisions 4 and 6 |
| REQ-011 | Whole-record project precedence, root resolution and isolated scope records |
| REQ-012 | Management commands, selected versus active state, ownership-safe removal and leases |
| REQ-013 | Immutable generations/startup catalog, fixed worker instance, lease-aware removal and separate legacy refresh |
| REQ-014 | Manifest API interval, restricted candidate probe, startup validation, per-package rejection and diagnostics |
| REQ-015 | Explicit programmatic-entry collision validation; whole-package rejection; independent legacy registry |
| REQ-016 | Staging/publish/configuration transaction, old-selection retention, failure/cleanup reporting |
| REQ-017 | Canonical run-result mapping, ordered observations, scenario/stage outcomes and cancellation |
| REQ-018 | Existing profiles/composition/resources retained; behavioral authority; source/data compatibility; Decisions 1, 3 and 5 |
| NFR-001 | Acyclic public/private graph, focused components, consumer-owned app ports and default assembly |
| NFR-002 | Behavioral authority before migration, unchanged old presentation/profiles/data, separate defect correction |
| NFR-003 | Hermetic consumer/package/process fixtures, local Git/fake HTTP, TDD and aligned architecture gates |
| NFR-004 | Definitions, explicit statuses/errors, source/active ownership distinctions and documented compatibility semantics |

## Verified Repository References

- `internal/runtime/runtime_harness.go`: injected run assembly and ordered runtime observation.
- `internal/runtime/profile.go` and `profile_catalog.go`: seven existing core-owned profiles and tool narrowing.
- `internal/runtime/session_lifecycle.go`: session leases, admission, finish recovery and close semantics.
- `internal/runtime/session_services.go`: external capabilities and service lifetime.
- `internal/app/contracts.go`, `runtime_application.go` and `interactive_runtime_application.go`: UI-neutral ports, legacy outcome projection, per-run hooks and application admission.
- `internal/slash/discovery.go`, `registry.go`, `executor.go` and `skilltool/tool.go`: standalone precedence/refresh, resource parsing, plan/execute/hook/fork semantics and policy assessment.
- `internal/tui/model.go`: completion identity currently reduced to text, slash submission during running, prompt execution and terminal presentation.
- `cmd/fox/cli_runtime.go` and `tui_runtime.go`: one-run versus reusable assembly, journal ownership and model/compactor selection.
- `internal/mcpconfig/mutate.go`, `internal/mcpintegration` and `internal/processtree/tree.go`: rooted atomic configuration, concrete MCP mounting and process-tree ownership.
- `docs/package-dependencies.md` and `internal/architecturetest`: enforced ownership/import boundaries.

These references support the design choices above; they do not replace the confirmed requirements or authorize unrelated refactoring.
