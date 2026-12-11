# Feature Specification: Reusable Fox Core and Scenario Packages

**Feature Branch**: `2026-1129-1628vy-core-library-ecosystem`  
**Created**: 2026-12-10  
**Status**: Draft — automatic review pending  
**Authority**: [Confirmed requirements](requirements.md), including the final consolidated confirmation.

## Context and Goals

Fox currently has one Go module with separated application, runtime, engine, tools and entry adapters, but the reusable implementation and its contracts are predominantly under `internal/`. It already discovers skill and command files and supports external tools through MCP. Those capabilities do not constitute a complete public core-embedding and independently installable scenario-package contract.

This feature establishes those boundaries using the existing execution core. Its goals are maintainability, external application reuse, independent scenario development and delivery, and use of installed scenarios through Fox. Existing functionality stays in the current repository. A review agent or any other named business agent is not a deliverable.

### Terms

- **Core**: The common session/run, model/tool execution and related supported capabilities used by Fox and exposed to other applications.
- **Skill**: Existing `SKILL.md` instructions and supporting resources, including the operations supported by Fox's skill pipeline. Skills are not restricted to static text.
- **Programmatic extension**: Scenario logic connected through supported registration and invocation contracts, including tool implementations and command handlers.
- **Scenario package**: An independently maintained installation/distribution unit. It may contain only skills, programmatic functionality, or both. Package contents need not all be public scenario entries.
- **Scenario entry**: A package-provided, identifiable invocation endpoint with arguments and an execution result. It may be backed by a skill or by programmatic logic.
- **Host startup**: Creation of a new Fox host execution environment that resolves its installed package selection. This does not prescribe an executable, subprocess, network protocol or public type name.
- **Standalone resource**: An existing skill or command discovered independently of the new scenario-package mechanism.

## User Scenarios and Testing

### Story 1 — Embed the common core (P1)

An application author uses Fox's public contract to create or continue a session, choose supported execution capabilities, run a task, observe progress, cancel when needed and close the session.

**Independent test**: A separate consumer module uses public contracts and deterministic model/tool substitutes without importing Fox's internal implementation or launching its chat UI.

**Acceptance scenarios**:

1. Given supported model/tool selections, when the application submits a task, it receives the execution result and progress notifications from the shared core.
2. Given an existing session, when the application continues it, session continuity follows the supported core semantics; closing releases the application's owned session resources.
3. Given a running task, when its caller requests cancellation, cancellation is propagated and the caller can distinguish cancellation from success and failure.

### Story 2 — Maintain scenario behavior independently (P1)

A scenario author maintains package resources, instructions, tools and workflows outside the core repository and delivers compatible package changes without rebuilding Fox.

**Independent test**: Install technical fixture packages maintained outside the core source tree: one skill-only package and one package combining skill and programmatic functionality. Neither represents a business-agent deliverable.

**Acceptance scenarios**:

1. A skill-only package loads without a programmatic entry module being mandatory.
2. A mixed package registers an entry and custom tool and runs a multi-stage workflow through the shared core.
3. Updating a compatible fixture package leaves the Fox executable/build unchanged.

### Story 3 — Invoke the same scenario in two ways (P1)

A user invokes a registered entry in Fox's interactive interface; a program invokes the same entry by identity and arguments without opening that interface.

**Independent test**: With deterministic dependencies, invoke the same skill-backed entry and programmatic entry through both adapters and compare their selected scenario, arguments and execution outcome, allowing presentation-specific rendering.

**Acceptance scenarios**:

1. Both adapters execute the same scenario implementation instead of maintaining two business implementations.
2. A skill-backed task executes through the skill/core pipeline and returns its execution outcome; returning only the expanded prompt does not complete the task.
3. An unknown or unavailable entry produces an identifiable failure instead of silently executing another scenario.

### Story 4 — Manage package availability (P1)

A user installs from a local directory or fixed Git revision, chooses project or current-user availability, lists installations, updates them and removes selected installations.

**Independent test**: Use local directories and test-owned Git repositories, two isolated projects and an isolated user configuration.

**Acceptance scenarios**:

1. A project package is available in that project, while a current-user package is available to that user across projects.
2. Project configuration selects the effective version when the same package also has current-user configuration.
3. Removal changes the selected installation relationship and managed artifacts, without deleting developer-owned original local source.

### Story 5 — Upgrade predictably and retain existing behavior (P2)

A user explicitly updates a package, starts a new host to use the change, and receives clear outcomes for unsuccessful or unusable candidates.

**Independent test**: Exercise successful and failed candidate updates, incompatible declarations and conflicting programmatic entries while existing Fox commands and standalone resources remain available.

**Acceptance scenarios**:

1. A running task is not switched to an installed candidate; a subsequent host startup uses a successfully installed, compatible selected version.
2. A failed managed update retains the previous successful installation. A failed first install does not invent a previous version.
3. Detected incompatible or conflicting packages are not enabled, their reasons are visible, and existing Fox functionality remains usable.
4. Existing standalone skill precedence and refresh behavior remain unchanged.

## Functional Requirements

### REQ-001: Public core reuse

Fox MUST expose supported common agent capabilities to applications outside its implementation repository through usable public contracts. An external application MUST NOT need to import `internal/` implementation packages, copy the agent loop or launch the Fox chat UI to use those capabilities. Internal decomposition can evolve without turning all internal types into public APIs.

Sources: NEED-001, NEED-004, NEED-008, DEC-003.

### REQ-002: Session and run lifecycle

The public core contract MUST support creating, continuing and closing sessions; submitting and cancelling runs; and obtaining execution outcomes and progress. Continuing a session MUST use the supported core history/lifecycle semantics. Cancellation and errors MUST be observable as execution outcomes, not reported as successful completion. Closing MUST release the session resources owned by that application under the core lifecycle contract.

Sources: NEED-004, NEED-008, DEC-003.

### REQ-003: Supported execution configuration

Applications and scenario logic MUST be able to select the core's supported models and tools through the exposed configuration contract. The configuration MUST retain the applicable core permission, capability, budget and cancellation semantics; registering a tool or invoking another workflow stage does not establish another set of runtime rules. This requirement does not demand delivery of every possible provider or storage adapter.

Sources: NEED-007, NEED-008, DEC-003.

### REQ-004: Host-loaded, independently maintained scenarios

Fox MUST discover and load installed scenario-package functionality through a general contract, without a scenario-specific dependency or source edit in the host for each compatible package. Authors MUST be able to maintain scenario behavior in independent repositories. Adding or updating a package within the installed host's supported contract MUST NOT require recompiling or republishing Fox.

Sources: NEED-002, NEED-003, NEED-005, DEC-001.

### REQ-005: Skill-only and mixed packages

The package mechanism MUST support skill resources without requiring executable extension code, programmatic capabilities, and combinations of those contents. It MUST reuse Fox's existing skill interpretation and supported execution semantics. It MUST distinguish a package's public entries from auxiliary files/resources; installing a package does not require every contained resource to become a public command.

Sources: NEED-003, NEED-006, NEED-010.

### REQ-006: Scenario instructions and parameterized entries

An author MUST be able to supply scenario instructions, supported configuration, identifiable entry points and their arguments. Invocation MUST resolve the selected entry and validate arguments according to its supported contract. Invalid arguments, missing entry identity and unavailable entries MUST produce clear execution or validation failures rather than silently selecting another entry or falling through as an unrelated ordinary prompt.

Sources: NEED-006, NEED-007, NEED-010.

### REQ-007: Custom tools and workflow logic

Authors MUST be able to provide tool definitions and implementations and organize multiple scenario stages by calling Fox's core and handling results. Fox MUST invoke registered tools through its supported execution pipeline. The feature MUST NOT require an installed extension to replace the core's agent loop, authoritative session lifecycle or recovery protocol to implement such workflows.

Sources: NEED-007, NEED-008, DEC-003.

### REQ-008: Shared interactive and programmatic invocation

Every public package-provided scenario entry MUST be usable through the interactive command adapter and a programmatic adapter that accepts its identity and arguments and returns its execution result without opening the chat interface. Both MUST resolve the same entry and share its business implementation. UI rendering can differ; scenario selection, input meaning and execution outcome semantics MUST NOT depend on duplicating the scenario for each adapter.

Sources: NEED-003, NEED-006, NEED-007.

### REQ-009: Executed results for skill-backed entries

A public skill-backed entry MUST execute the task through the reused skill/core pipeline and make its result available to the programmatic caller. Merely exposing a skill's expanded prompt is insufficient. Auxiliary skills need not all be public entries, and this requirement does not redefine the invocation surface of every existing standalone skill.

Sources: NEED-006, NEED-007, NEED-010.

### REQ-010: Local and fixed Git sources

Users MUST be able to install scenario packages from local directories and fixed Git revisions. The managed installation MUST retain enough source and revision identity to list the installed selection and perform explicit updates. Fixed Git selections MUST NOT silently track changing remote heads. This specification does not prescribe copying, linking, path references, a manifest format or a registry service.

Sources: NEED-005, NEED-009, NEED-011.

### REQ-011: Project and current-user availability

Installation configuration MUST support project and current-operating-system-user availability. A project-only installation MUST NOT become generally available in unrelated projects merely because it was installed. For the same package identity, project configuration MUST take precedence over current-user configuration; the effective selection MUST not be an accidental mixture of versions. Current-user installation does not mean installation for other operating-system users, and project configuration does not itself install for teammates.

Sources: NEED-009, NEED-011.

### REQ-012: Package management and source ownership

Users MUST be able to install, list, explicitly update and remove package installations in the supported scopes. Listing MUST distinguish the selected package/source/revision/scope and its relevant enabled, pending or rejected state so a staged update is not misrepresented as already running. Removal MUST operate on the selected installation relationship and Fox-managed artifacts; developer-owned original local source MUST remain under its owner's control.

Sources: NEED-009, NEED-011.

### REQ-013: Next-start activation without task replacement

New package installations and managed version changes MUST become effective at the next host startup, without replacing the package behavior or resources selected by an already-running task. Updates MUST be explicitly requested rather than silently selecting a newer package in the background. Package-provided skills MUST follow this package activation policy rather than bypassing it through the legacy scanner. Existing standalone resource refresh remains governed by REQ-018.

Sources: NEED-005, NEED-010, NEED-011.

### REQ-014: Declared compatibility and rejected candidates

Packages MUST declare their supported interface-version range, and the host MUST check it before enabling their capabilities. A selected package that is detected as incompatible MUST not be enabled. Fox MUST report the package and reason, leave existing Fox functionality usable, and make invocation of that unavailable entry fail clearly. This is a detectable compatibility/contract-validation guarantee, not a promise to isolate every possible extension runtime fault or support every historical package on future hosts.

Sources: NEED-009, NEED-011.

### REQ-015: Programmatic command conflicts

When a new programmatic package entry conflicts with an existing core command or another entry in its public command namespace, Fox MUST refuse to enable the conflicting package and expose the reason rather than silently overwrite the other command. Namespace representation remains design work. This rule MUST NOT replace the existing precedence semantics of standalone skill/command resources with a blanket duplicate-name rejection rule.

Sources: NEED-007, NEED-011.

### REQ-016: Retain a successful installation after managed-update failure

When a Fox-managed update fails, its failed candidate MUST NOT replace or corrupt the last successfully installed version or its installation relationship. The failure MUST be reported. This covers the managed update operation and its detectable failures; it does not promise restoration of source files edited directly by a user. A first installation without a previous success MUST fail clearly without fabricating a fallback version. At startup, an incompatible selected package remains subject to REQ-014 rather than an undocumented version substitution.

Sources: NEED-009, NEED-011.

### REQ-017: Core execution observations

Public applications and programmatic scenario callers MUST be able to receive execution progress and obtain the completed result or failure/cancellation outcome through supported contracts. Observing these facts MUST NOT depend on terminal rendering. This does not require an interception API that can rewrite each model request, tool call or session transition.

Sources: NEED-006, NEED-008, DEC-003.

### REQ-018: Preserve existing functionality and resource behavior

Existing Fox functionality MUST remain in this repository and retain its existing behavior and persisted-data compatibility except for the explicitly added core/package capabilities. In particular, existing standalone skill/command discovery precedence and refresh behavior MUST remain intact. New package validation failures MUST not make existing host functionality unusable. New entry invocation semantics MUST be implemented deliberately rather than assumed to exist because the current CLI loads skills.

Sources: NEED-001, CON-001, DEC-002, NEED-011.

## Non-Functional Requirements

### NFR-001: Maintainable public boundaries

The public core and package contracts MUST have focused responsibilities and allow scenario evolution without unnecessary core changes. Public consumers MUST be verifiable outside the implementation module boundary. The common runtime MUST remain usable without depending on a concrete TUI implementation. Public contracts MUST be documented and compatible with their declared supported versions.

Sources: NEED-001, NEED-002, NEED-004, NEED-005, NEED-011, DEC-003. Also applies: constitution section 5 and the inherited headless-core requirement.

### NFR-002: Behavior-preservation gate

Before changing production ownership or dependencies, the implementation MUST freeze an adequate hermetic characterization authority for all affected existing behavior, entry surfaces and persisted data, then demonstrate compatibility after the change. Existing constraints on permissions, capability scopes, session recovery, context lifecycle and runtime ownership remain applicable. Corrections of proven pre-existing defects MUST be separated from behavior-preserving migration according to the inherited project constraint.

Sources: NEED-001, CON-001, DEC-002. Inherited authority: `requirements.md` Constraints and `.codexspec/profile/constraints/C-2026-0808-17255q-1.md`.

### NFR-003: Deterministic, isolated verification

Required package/core acceptance tests MUST use isolated configuration, test-owned local source/Git repositories, deterministic model/tool substitutes and controlled failures. They MUST not require a real LLM, external credentials, production services, the user's existing installations or uncontrolled network state. New implementation follows the constitution's test-first requirements. Existing architecture dependency documentation and executable checks MUST remain aligned with any changed boundaries.

Sources: NEED-001, NEED-004, NEED-005, NEED-011, CON-001. Also applies: constitution sections 1, 4 and 5 and the confirmed compatibility constraints.

### NFR-004: Clear outcomes and precise terminology

Diagnostics MUST identify the failed package/entry, relevant condition and correction or availability consequence. Public descriptions MUST distinguish skills, programmatic extensions, packages, installation selection and active runtime state. Unsupported or failed actions MUST not be described as success or silently substituted with unrelated behavior.

Sources: NEED-006, NEED-009, NEED-010, NEED-011. Also applies: constitution section 8.

## Key Entities

| Entity | Relevant meaning |
| --- | --- |
| Package identity and version | The independently maintained distribution and selected installation revision |
| Source selection | Local directory or fixed Git selection, distinct from availability scope |
| Installation/configuration record | A selected package and scope with source/version and management state |
| Active package selection | The package capabilities resolved for a host startup, distinct from a pending management change |
| Scenario entry | Stable invocation identity, supported arguments, implementation and execution outcome |
| Tool | Supported definition and implementation invoked through the core execution contract |
| Session and run | Core-owned lifecycle handles and observable execution outcomes/progress |
| Compatibility declaration | The package's supported public interface-version range |

These are behavioral concepts, not prescribed public type names or storage schemas.

## Boundary and Failure Acceptance Matrix

| Case | Required observable outcome | Coverage |
| --- | --- | --- |
| Independent consumer uses only public contracts | Can manage and run a session without importing internal implementation or opening the TUI | REQ-001/002/003/017 |
| Skill-only package | Installs without executable extension code; public skill-backed entry runs through both invocation adapters | REQ-004/005/008/009 |
| Mixed package | Instructions, tool implementation and multi-stage workflow use the common runtime | REQ-005/006/007 |
| Unknown entry or invalid arguments | Clear invocation failure; no different entry or ordinary-prompt fallback | REQ-006/008 |
| Task cancelled or core operation fails | Caller observes cancellation/failure and released owned resources according to lifecycle | REQ-002/017 |
| Same package configured in both scopes | Project selection wins, with the effective scope/version visible | REQ-011/012 |
| Install/update while a task is running | Current task retains its selected package; successful change applies at the next host startup | REQ-013 |
| Managed update fails with an installed version | Previous successful installation remains intact and failure is reported | REQ-016 |
| First install fails | No false success and no invented previous version | REQ-016 |
| Direct edits to original local source | No promise of automatic source restoration; original source is not removed as an installation artifact | REQ-012/016 |
| Incompatible selected package | Package rejected with visible reason; existing host remains usable | REQ-014/018 |
| New programmatic entry conflicts | Conflicting package not enabled; existing command not silently replaced | REQ-015 |
| Existing standalone resource names or refresh | Existing precedence and refresh behavior remain unchanged | REQ-018 |
| Package-provided skill after managed update | It follows the package activation boundary despite reuse of skill execution | REQ-005/013 |

## Success Criteria

- **SC-001**: A separate consumer verifies the complete confirmed session/run/observation capability set using only public contracts and isolated deterministic dependencies.
- **SC-002**: One unchanged Fox build can install and exercise skill-only and mixed fixture packages from both supported source kinds and both availability scopes.
- **SC-003**: Both invocation adapters exercise the same public fixture entries and return compatible execution outcomes, including invalid input and cancellation cases.
- **SC-004**: All applicable update, compatibility, conflict and previous-version-retention cases in the acceptance matrix pass without altering existing standalone resource behavior.
- **SC-005**: Affected existing behavior and persisted artifacts pass the frozen compatibility authority; no existing production feature is moved to another repository and no business-agent product is required to prove the general mechanism.

## Confirmed Constraints and Decisions

- Keep existing functionality in this repository; establish external reuse and package enablement before considering future feature extraction.
- Use the existing Fox host for installed scenario functionality, with external embedding remaining a separate supported use of the same core.
- Preserve existing entry behavior and persisted data under the inherited characterization gate.
- Do not require installed packages to take over core execution or recovery responsibilities.
- Use the explicit package update and compatibility policies rather than assuming every Pi behavior has been adopted.

## Out of Scope

- Delivering a review, testing, inspection, requirements-analysis or other business agent merely because it was used as an example. Technical validation fixtures are sufficient. Sources: OUT-001.
- Moving existing Fox features to independent repositories in this feature. Sources: CON-001, DEC-002, OUT-002.
- Requiring extensions to replace the host agent loop, authoritative session lifecycle or recovery protocol. Sources: DEC-003.
- A marketplace, npm registry integration, themes, a general extension UI framework, additional language SDKs, or the complete Pi extension/interception API. They are not part of the confirmed first capability set. Sources: NEED-007/009/010 boundaries and confirmed scope exclusions.
- Automatic business triggers, schedulers, queues or a standalone daemon product. Programmatic invocation can be used by such applications but does not deliver them. Sources: NEED-006 boundary, OUT-001.
- Live replacement of new package installations/versions in running tasks. Existing standalone resource refresh is preserved. Sources: NEED-011.

## Open Questions and Assumptions

No confirmed discovery question remains unresolved: OPEN-001 through OPEN-006 are resolved in `requirements.md`. No additional product assumption is required to compile this specification.

Public package layout, interface names, loading/runtime transport, resource declaration syntax and equivalent implementation choices belong to design. If design exposes a new material product decision, it must be raised rather than guessed; this statement does not authorize scope expansion.

## Dependencies

- Confirmed `requirements.md` and constitution 2.1.0.
- Existing core, application, resource discovery/execution and capability-enforcement implementations, as verified at baseline `dd842f27a7592485212539e4fe8ba4692d4b4402`.
- A characterization authority for affected existing behavior before production ownership changes.
- Controlled, non-business fixture packages and a separate consumer for verification; no external service is required for mandatory acceptance.

## Requirements Traceability

| Confirmed entry | Specification coverage |
| --- | --- |
| NEED-001 | Context/goals; REQ-001/018; NFR-001/002/003; SC-005 |
| NEED-002 | Story 2; REQ-004/005/007; NFR-001 |
| NEED-003 | Stories 2/3; REQ-004/005/008 |
| NEED-004 | Story 1; REQ-001/002/003/017; NFR-001 |
| NEED-005 | Stories 2/4; REQ-004/010/013; SC-002 |
| NEED-006 | Story 3; REQ-006/008/009/017; SC-003 |
| NEED-007 | Story 2; REQ-003/006/007/008/009 |
| NEED-008 | Story 1; REQ-001/002/003/007/017 |
| NEED-009 | Story 4; REQ-010/011/012/014/016; entities |
| NEED-010 | Stories 2/3; REQ-005/006/009/013; NFR-004 |
| NEED-011 | Story 5; REQ-010/011/012/013/014/015/016/018; NFR-001/004 |
| CON-001 | REQ-018; NFR-002/003; constraints; SC-005; exclusions |
| DEC-001 | REQ-004/008; host-loaded scenario decision |
| DEC-002 | REQ-018; NFR-002; repository-preservation exclusion |
| DEC-003 | REQ-001/002/003/007/017; NFR-001; runtime-takeover exclusion |
| OUT-001 | Context; fixture-only acceptance approach; business-agent exclusion; SC-005 |
| OUT-002 | REQ-018; existing-feature migration exclusion; SC-005 |
