# Confirmed Requirements: core-library-ecosystem

<!--
Language: Maintain this document in the language specified in .codexspec/config.yml.
This file is the authoritative, persistent record of user-confirmed intent.
Do not copy the full conversation. Keep only confirmed decisions and short evidence
quotes needed to resolve later interpretation disputes.
-->

**Feature ID**: `2026-1129-1628vy`
**Status**: Confirmed
**Last Confirmed**: 2026-12-10 (Asia/Singapore)

## Authority Rules

- Only entries with `Status: confirmed` are binding downstream inputs.
- `open` entries MUST NOT be converted into confirmed product requirements.
- Replaced entries remain in this file with `Status: superseded` and a link to the replacement.
- AI inferences must be labeled as assumptions and require user confirmation before becoming binding.

## Working Terminology

- **Skill**: The existing `SKILL.md` resource form and its supported execution pipeline. Fox currently loads skills as prompt commands, with supported parameters, shell content, hooks and fork behavior. A skill can include scripts and supporting files and can be maintained in an independent repository.
- **Programmatic extension**: Scenario code connected through the public registration and invocation contract being established here, such as custom command handlers or tool implementations. This is distinct from loading a skill file and does not prescribe an implementation language or loading technology.
- **Scenario package**: The confirmed installation/distribution unit in NEED-009/010. A package can group skills, command resources and optional programmatic functionality. This does not prescribe a manifest format, directory layout, implementation language, or a requirement that every package contain executable extension code.
- Earlier references to installing an "extension" concern package-provided scenario functionality; they must not be interpreted as requiring every independent scenario repository to be a code plugin. Project-level and user-level describe availability, not resource type.

## Needs

The discovery starts from the user's original specify request: "那么我们需要来讨论我们的 foxharness 是否适合也按照pi agent这种方式拆分成核心库和多个独立仓库呢". Its subject is Fox's core and repository organization and reusable extension capabilities. The later examples explain that architecture; they do not establish business-agent deliverables.

### NEED-001: Maintainable shared core capabilities

- **Status**: confirmed
- **Statement**: Fox must improve maintenance by separating common agent capabilities from scenario-specific behavior, so specialized agents can reuse the common capabilities.
- **Rationale**: Specialized applications and extensions should reuse the common implementation while keeping their own scenario behavior independently maintainable.
- **User Evidence**: "改善代码维护，同时让其他应用可以直接嵌入fox核心来构建各种特定场景的agent（比如需求分析agent，测试agent，巡检agent等等）". These agents are examples; NEED-004 preserves the core-reuse goal independently of the host-extension choice.
- **Confirmed At**: Goal stated during discovery; host-extension direction adopted on 2026-12-10.

### NEED-002: Independently maintained scenario repositories

- **Status**: confirmed
- **Statement**: Scenario extensions must be developable and optimizable in independent repositories while reusing Fox's common capabilities. This is a capability of the general extension mechanism, not a commitment to deliver a particular business scenario.
- **Rationale**: Scenario development and maintenance need their own ownership boundary.
- **User Evidence**: "我希望的就是我有一个核心库，然后我遇到一个场景，比如做代码的review，然后可以有一个单独可以专门针对review场景开发和优化的独立仓库".
- **Confirmed At**: Goal stated during discovery and retained in the integration choice adopted on 2026-12-10.

### NEED-003: Invoke installed scenarios through Fox

- **Status**: confirmed
- **Statement**: Scenario packages must be installable for use by the Fox host. After installation, users must be able to invoke package-provided scenario entry points through the existing Fox, without requiring each scenario to be a separate application. Packages need not contain programmatic extension code, and no particular business command name is a required deliverable.
- **Rationale**: The selected experience adds scenario capabilities to the existing host.
- **User Evidence**: "那么我们采用跟pi-agent一样的前一种方式", referring to installed scenarios used through the original Fox. The later clarification states that review was only an example (OUT-001).
- **Confirmed At**: 2026-12-10 (Asia/Singapore).

### NEED-004: Other applications can reuse the Fox core

- **Status**: confirmed
- **Statement**: Other applications must be able to embed and reuse the Fox core to build specialized agents. The selected host-extension model does not rescind this original reuse objective.
- **Rationale**: Common agent capabilities must support scenario-specific development beyond changes inside the core repository.
- **User Evidence**: "同时让其他应用可以直接嵌入fox核心来构建各种特定场景的agent". The user subsequently requested recall of the original specify requirement.
- **Confirmed At**: Goal explicitly stated during discovery and retained in the scope recall on 2026-12-10. Concrete embedding capability coverage is confirmed in NEED-008; OPEN-003 is resolved.

### NEED-005: Install and update extensions without rebuilding Fox

- **Status**: confirmed
- **Statement**: Users must be able to install and update independent scenario packages that use the installed Fox version's supported contract without recompiling or republishing the Fox host. This applies to skill-only packages as well as packages containing programmatic functionality.
- **Rationale**: Independent repositories must support independent delivery rather than requiring another host build for each extension addition or update.
- **User Evidence**: "需要，扩展独立安装更新，Fox 无需重新编译（推荐）" in response to whether extension installation and updates require recompiling or republishing Fox.
- **Boundary**: This does not require hot reload, uninterrupted replacement of running extension instances, or compatibility with core capabilities that the installed host version does not provide.
- **Confirmed At**: 2026-12-10 (Asia/Singapore).

### NEED-006: Interactive and programmatic invocation of the same extension

- **Status**: confirmed
- **Statement**: The same installed package-provided scenario entry must be invocable through commands in the Fox interactive interface and through a programmatic entry accepting its identity and arguments and returning its result without opening the chat interface. Skill-backed entries and programmatic entries must not require separate business implementations for these invocation styles.
- **Rationale**: Scenario behavior must be reusable through both invocation styles rather than implemented separately for each.
- **User Evidence**: "两种调用方式都支持" in response to the interactive-command and programmatic-invocation choice.
- **Boundary**: The capability does not require a scheduler, queue, business agent, or a particular network or subprocess protocol. The public invocation contract must be implemented deliberately rather than assuming current CLI skill-input semantics already satisfy it.
- **Confirmed At**: 2026-12-10 (Asia/Singapore).

### NEED-007: Scenario entry points, instructions, tools, and workflow composition

- **Status**: confirmed
- **Statement**: Extensions must be able to register parameterized scenario entry points, define scenario instructions and supported configuration, provide custom tool definitions and implementations, and compose multi-stage scenario workflows by invoking Fox's core and processing results.
- **Boundary**: Tools use the core's supported execution, permission, capability, budget and cancellation semantics. This does not propose arbitrary runtime replacement, a complete extension UI framework, or interception hooks for every internal operation.
- **User Evidence**: "采纳" in response to the five-item general capability list, including scenario entry points, instructions, tools and workflow composition.
- **Confirmed At**: 2026-12-10 (Asia/Singapore).

### NEED-008: Core embedding capabilities for application authors

- **Status**: confirmed
- **Statement**: Other applications must be able to create, continue and close sessions; select supported models and tools; submit and cancel runs; and consume final results and execution-progress notifications through the public core contract.
- **Boundary**: Observing existing run facts does not automatically authorize intercepting or rewriting model requests, tool calls or session lifecycle. Closing and releasing owned resources is part of session use rather than replacement of the recovery protocol.
- **User Evidence**: "采纳" in response to the five-item general capability list, including session lifecycle, model/tool selection, task submission/cancellation, results and progress.
- **Confirmed At**: 2026-12-10 (Asia/Singapore).

### NEED-009: Extension installation sources, scopes, and management

- **Status**: confirmed
- **Statement**: Support scenario-package sources from local directories and fixed Git revisions; project-level and current-user-level availability; installation, listing, updates and removal.
- **Purpose**: Local sources support extension development; fixed Git versions support independent distribution. Project and user availability serve different reuse needs.
- **Boundary**: Sources and availability are separate dimensions. Current-user availability does not mean all operating-system users; project availability does not automatically install for teammates. Copy/link/path-reference implementation remains design work. Uninstall removes the selected installation relationship and Fox-owned installation artifacts while original developer-managed local source remains under its owner's control. Activation and compatibility policies are confirmed in NEED-011; a hot-reload system or npm registry is not required by adopting the Pi-style organization.
- **User Evidence**: "采纳" after the installation proposal was explained and compared with Pi's skill/extension/package organization and local/Git, user/project installation support.
- **Confirmed At**: 2026-12-10 (Asia/Singapore).

### NEED-010: Packages can contain skills, programmatic extensions, or both

- **Status**: confirmed
- **Statement**: The independently maintained and installable scenario package is a distribution unit, not necessarily a code plugin. It must support skill resources without a mandatory executable extension entry, programmatic extension capabilities, and combinations of these resources. Existing skill mechanisms must be reused.
- **Purpose**: A scenario can use the least additional mechanism it needs while retaining independent repository ownership and delivery.
- **Boundary**: The accepted pattern does not automatically include all Pi resources or APIs, such as themes, an extension marketplace or every lifecycle interception hook.
- **User Evidence**: "采纳" after clarification that Pi packages may provide skills only or combine skills and extensions, and that Fox should preserve existing skills and add public programmatic registration where needed.
- **Confirmed At**: 2026-12-10 (Asia/Singapore).

### NEED-011: Package activation, compatibility and managed-update behavior

- **Status**: confirmed
- **Statement**: New scenario packages use explicit manual updates and activate installation/version changes on the next host startup rather than replacing a running task. Packages declare a supported interface-version range. Detected incompatibility or new programmatic-command conflicts prevent the affected package from being enabled, with visible reasons, while existing Fox functionality remains usable. Fox-managed update failures retain the previous successful installation. Project-level configuration takes precedence over current-user configuration for the same package.
- **Boundary**: Existing standalone skill/command priority and refresh behavior remain in force. Retaining an old version applies to Fox-managed updates, not restoring user-edited original source; a first install has no prior version. Detectable validation failures are distinct from a guarantee to isolate every possible extension runtime fault. The new conflict policy concerns programmatic package entries, not a blanket replacement of existing skill precedence rules.
- **User Evidence**: "采纳" in response to the five-item update, compatibility, conflict, previous-version retention and project-precedence policy summary.
- **Confirmed At**: 2026-12-10 (Asia/Singapore).

## Constraints

### CON-001: Keep existing functionality in the current repository

- **Status**: confirmed
- **Statement**: This feature must establish a reusable core and general extension mechanism while retaining existing Fox functionality in the current repository. It must not migrate existing functionality into independent repositories as part of this work.
- **User Evidence**: "先建立可复用核心和扩展机制，现有功能保留在当前仓库（推荐）".
- **Confirmed At**: 2026-12-10 (Asia/Singapore).

Existing project constraints remain applicable. Any behavior-preserving architecture migration must freeze and verify affected behavior before changing production ownership, and preserve existing entry behavior and persisted data unless a change is separately confirmed. Sources: `.codexspec/profile/constraints/C-2026-0808-17255q-1.md` and historical requirements `2026-0808-17255q-agent-architecture-decoupling`, NEED-003/004.

The earlier single-repository, single-module choice governed that refactor (historical CON-003, DEC-001, OUT-001). This feature adds independent scenario repositories; it does not by itself decide to split the core into additional repositories or Go modules, or extract a generic TUI library.

## Decisions

### DEC-001: Use host-loaded scenario extensions

- **Status**: confirmed
- **Decision**: Adopt the Pi-style host-extension integration model: independent scenario repositories provide extensions installed and loaded by Fox, then invoked through the existing host. Fox supplies common execution capabilities through the extension contract.
- **Alternatives Rejected**: Requiring each scenario to be delivered primarily as a separate application embedding the core, as the default integration model for this feature. This is not a permanent prohibition on independent applications.
- **Reason**: The user explicitly selected this option after comparing host reuse and scenario composition with independent applications. No additional technical rationale is treated as user-confirmed.
- **User Evidence**: "那么我们采用跟pi-agent一样的前一种方式". The selected option used pi-review and `/review` to illustrate host loading and invocation, not to select a business feature.
- **Confirmed At**: 2026-12-10 (Asia/Singapore).

### DEC-002: Establish external reuse before migrating existing functionality

- **Status**: confirmed
- **Decision**: First establish the reusable-core and host-extension boundaries. Existing features remain in the current repository; potential later extraction is separate work.
- **Alternatives Rejected**: Simultaneously migrating selected existing features, such as Feishu or AgentOps, to independent repositories in this feature.
- **Reason**: After being informed that the existing entries still depend on internal core assembly and that migration expands the change, the user selected retaining them in place. No broader permanent exclusion is implied.
- **User Evidence**: "先建立可复用核心和扩展机制，现有功能保留在当前仓库（推荐）".
- **Confirmed At**: 2026-12-10 (Asia/Singapore).

### DEC-003: Reuse the core runtime instead of requiring its replacement

- **Status**: confirmed
- **Decision**: This feature need not deliver a mechanism for installed scenario extensions to replace or take over the host's agent loop, session lifecycle, authoritative-state commit rules, or recovery protocol. Extensions can define scenario logic and use the configuration and adaptation interfaces that the confirmed scope exposes.
- **Reason**: The stated goals require independent scenario development and reusable core capabilities; they do not currently establish a need for each installed extension to supply another runtime. Keeping common runtime ownership supports those goals with a smaller public contract.
- **Boundary**: This is not a permanent prohibition on future core changes, does not remove NEED-004, and does not confirm that every possible model or storage adapter must be delivered now.
- **User Evidence**: After requesting an explanation of the runtime boundary, the user replied "采纳" to the concrete general capability list, which explicitly states that the feature reuses Fox's runtime and does not require extensions to take over the core execution loop.
- **Confirmed At**: 2026-12-10 (Asia/Singapore).

## Out of Scope

### OUT-001: Illustrative agents are not business deliverables

- **Status**: confirmed
- **Statement**: This feature concerns the reusable Fox core, repository organization, and general scenario-extension mechanism. Review was an example, not a request to implement a review agent. Requirements-analysis, testing, and inspection agents mentioned as examples likewise do not become required products merely by being named.
- **Reason**: Keep the architecture and extension-capability requirement separate from possible future business projects. This is not a permanent prohibition on developing scenarios in separately requested work.
- **User Evidence**: "没明白你的意思，我举 review 只是一个列子，没说要做review"; "我说的最开始的需求是最开始调用 specify 时说的需求".
- **Confirmed At**: 2026-12-10 (Asia/Singapore).

No extension marketplace, additional language SDK, general runtime-replacement mechanism, or automatic business trigger is required by this feature. Local/Git sources and availability scopes are specified by NEED-009; next-start package activation by NEED-011. Equivalent loading/transport implementation choices remain design work rather than predetermined Pi internals.

### OUT-002: Physical migration of existing features

- **Status**: confirmed
- **Statement**: Moving existing Fox functionality to independent repositories is outside this feature. The extension mechanism must support independently maintained scenarios without making such migration a prerequisite.
- **Reason**: The user selected core and extension enablement first, with current features retained in place (CON-001, DEC-002).
- **User Evidence**: "先建立可复用核心和扩展机制，现有功能保留在当前仓库（推荐）".
- **Confirmed At**: 2026-12-10 (Asia/Singapore).

## Open Questions

### OPEN-001: Interactive and headless invocation scope

- **Status**: resolved
- **Question**: Must the first release support both interactive Fox commands and programmatic headless invocation, or only interactive invocation?
- **Resolution**: Both are required by NEED-006, explicitly confirmed by "两种调用方式都支持". This is general extension invocation, not a business-agent delivery decision.
- **Owner**: User.

### OPEN-002: Extension capabilities and validation approach

- **Status**: resolved
- **Question**: Which scenario behaviors, supported configuration/adaptation points, and core runtime control points must extensions be able to use, and how should the general contract be validated?
- **Resolution**: NEED-007 and DEC-003 are confirmed by the user's adoption of the concrete list. Validation follows the project's testing and behavior-preservation constraints; selecting technical validation fixtures does not require selecting a business-agent deliverable.
- **Why It Matters**: Scenario workflows, custom tool implementations, model selection, and contract-preserving adapters must not all be conflated with replacing the agent loop or session lifecycle. The clarified boundary and concrete list have now been adopted. Validation need not deliver a business agent, and the examples do not establish unrestricted internal access or all Pi capabilities as requirements.
- **Owner**: User / Team.

### OPEN-003: Exposed core capabilities and integration boundaries

- **Status**: resolved
- **Question**: Which core capabilities and contracts must be exposed for the confirmed external-reuse goal, and how should they relate to the selected host-extension interface?
- **Resolution**: NEED-008 confirms the session/run/observation capability set; exact package paths, method names and equivalent implementation choices remain design work. This does not infer delivery of additional language SDKs or an unrelated SDK product.
- **Why It Matters**: Core reuse is already required by NEED-004, and its capability coverage is confirmed by NEED-008. Exact API structure and packaging are design decisions; an additional complete SDK product or additional language SDK is not inferred. The reuse goal itself must not be re-opened as undecided.
- **Owner**: User.

### OPEN-004: Independent extension delivery without rebuilding Fox

- **Status**: resolved
- **Question**: Must users be able to add and update independent extensions without recompiling or republishing the Fox host?
- **Why It Matters**: Independent repository ownership does not by itself establish independent delivery. This affects extension authors' and users' workflows; the implementation technology should be selected after the required experience is clear.
- **Resolution**: Required; captured in NEED-005. The user explicitly selected independent installation and updates without recompiling Fox.
- **Owner**: User.

### OPEN-005: Independent upgrades and compatibility behavior

- **Status**: resolved
- **Question**: What compatibility commitment must support independent host/extension upgrades, how should incompatible extensions be reported and handled, and when should an installed update become active?
- **Resolution**: The user adopted the five-item policy group; NEED-011 records the confirmed behavior.
- **Why It Matters**: Stable public APIs are already required by the project constitution. The remaining issue is the supported independent-upgrade experience and incompatible-load behavior, not whether arbitrary breaking changes are acceptable. Version representation and checking implementation are design matters.
- **Owner**: User / Team.

### OPEN-006: Installation sources and availability scopes

- **Status**: resolved
- **Question**: Adopt NEED-009's local/Git sources, project/current-user availability and basic manual management, or adjust that installation scope?
- **Resolution**: The user adopted the package organization and installation range after the requested explanations. NEED-009/010 record the accepted scope; NEED-011 separately confirms update and compatibility behavior.
- **Owner**: User.

With `workflow.auto_next: true`, unresolved material user decisions above block final discovery approval; they must not be silently deferred to automatic downstream stages. Equivalent technical choices such as package paths, interface names and transport implementation remain the agent's design work.

## Superseded Entries

None in this feature. Earlier comparison documents contain proposals, not superseded confirmed decisions.

## Final Summary Status

- All substantive discovery questions OPEN-001 through OPEN-006 are resolved.
- Confirmed scope: NEED-001 through NEED-011, CON-001, DEC-001 through DEC-003, OUT-001 and OUT-002.
- No unconfirmed product assumptions are promoted to requirements. Concrete API names, public package layout, loading technology and equivalent implementation choices remain design work.
- The individual topic confirmations and consolidated final summary are explicitly confirmed. Discovery is complete; with `workflow.auto_next: true`, specification generation may begin in this feature workspace.

## Confirmation Log

### Integration choice — 2026-12-10 (Asia/Singapore)

- **Summary Presented**: Independently maintained scenarios can supply host-loaded extensions invoked through Fox, or independent applications depending on the core. The host-extension direction retains scenario-specific development outside the common core and invokes installed scenarios through the existing Fox.
- **User Confirmation**: "那么我们采用跟pi-agent一样的前一种方式".
- **Entries Confirmed**: NEED-001, NEED-002, NEED-003, DEC-001. NEED-001/002 preserve the previously explicit maintenance and independent-scenario goals; this confirmation selects their integration model.
- **Not Confirmed**: The open items above, a particular Go loading mechanism, RPC/gRPC or message encoding, a daemon/queue/scheduler, or delivery of two application entry points.
- **Next Step**: Continue discovery. This is an intermediate topic confirmation, not final discovery approval; do not generate `spec.md` or auto-advance yet.

### Original-scope clarification — 2026-12-10 (Asia/Singapore)

- **User Clarification**: "我举 review 只是一个列子，没说要做review"; "我说的最开始的需求是最开始调用 specify 时说的需求".
- **Effect**: Preserve the core-library and independent-repository objective, the maintenance and external-reuse goals, and DEC-001. Treat review and other named agents as examples only. NEED-004 makes the original reuse objective explicit; OUT-001 records the business-scope boundary. OPEN-003 now concerns concrete exposure rather than re-opening the reuse goal.
- **Entries Clarified**: NEED-001, NEED-002, NEED-003, NEED-004, DEC-001, OUT-001, OPEN-001, OPEN-002, OPEN-003.
- **Discovery State**: Still active. No specific business agent, invocation-mode answer, full SDK product, or implementation technology has been inferred.

### Existing-feature migration scope — 2026-12-10 (Asia/Singapore)

- **Summary Presented**: Existing Feishu and AgentOps entries still depend on internal core assembly. Establishing external reuse and extension support does not require migrating these features now; simultaneous migration would expand this feature's scope.
- **User Confirmation**: "先建立可复用核心和扩展机制，现有功能保留在当前仓库（推荐）".
- **Entries Confirmed**: CON-001, DEC-002, OUT-002.
- **Next Step**: Clarify the general extension capability boundary using verified implementation facts. No specific business scenario is required. Discovery and final confirmation remain incomplete.

### Independent extension delivery — 2026-12-10 (Asia/Singapore)

- **Summary Presented**: Adding or updating an extension can either require another Fox build or work independently of recompiling and republishing the host. The implementation technology will be designed to satisfy the selected experience.
- **User Confirmation**: "需要，扩展独立安装更新，Fox 无需重新编译（推荐）".
- **Entries Confirmed**: NEED-005. OPEN-004 is resolved.
- **Not Confirmed**: Hot reload or update-activation behavior. General interactive/programmatic invocation coverage is being clarified separately under OPEN-001.

### Interactive and programmatic extension invocation — 2026-12-10 (Asia/Singapore)

- **Summary Presented**: The same installed extension can be invoked through a Fox interface command or by a program supplying extension identity and parameters and receiving the result without a chat interface.
- **User Confirmation**: "两种调用方式都支持".
- **Entries Confirmed**: NEED-006. OPEN-001 is resolved.
- **Next Step**: Confirm the concrete general capability list (NEED-007/008 and DEC-003), then establish the installation/upgrade compatibility behavior. Final discovery confirmation remains outstanding.

### General capability list — 2026-12-10 (Asia/Singapore)

- **Summary Presented**: Parameterized scenario entry points; scenario instructions/configuration; custom tool implementations executed by Fox; multi-stage workflows using the core; external applications managing sessions, model/tool selection, run submission/cancellation, results and progress. These reuse Fox's runtime, do not require runtime takeover and do not deliver a business agent.
- **User Confirmation**: "采纳".
- **Entries Confirmed**: NEED-007, NEED-008, DEC-003. OPEN-002 and OPEN-003 are resolved.
- **Not Confirmed**: The subsequent installation proposal NEED-009 and update/compatibility policies. A request to explain the installation proposal is not adoption.

### Package organization and installation range — 2026-12-10 (Asia/Singapore)

- **Summary Presented**: Skills, programmatic extensions and distributable packages are distinct concepts. A package can provide skills only or combine resource and programmatic capabilities. Fox preserves existing skills while adding independent package management and supported programmatic registration. The proposed installation range covers local/Git sources, project/current-user availability and basic management, as a subset of Pi's broader system.
- **User Confirmation**: "采纳" after asking whether Pi uses the same organization and receiving a primary-source comparison.
- **Entries Confirmed**: NEED-009, NEED-010. OPEN-006 is resolved.
- **Not Confirmed**: NEED-011 update/compatibility policy, exact loading technology, or the entirety of Pi's API and package ecosystem. Final discovery confirmation remains outstanding.

### Package upgrade and compatibility policy — 2026-12-10 (Asia/Singapore)

- **Summary Presented**: Manual updates and next-start activation; declared compatible interface range with visible rejection of incompatible packages; visible rejection of new programmatic-command conflicts without changing existing skill rules; previous successful installation retained on Fox-managed update failure; project configuration takes precedence for the same package.
- **User Confirmation**: "采纳".
- **Entries Confirmed**: NEED-011. OPEN-005 is resolved.
- **Next Step**: Present the complete requirement summary for final confirmation. No further material user choices are currently known; do not treat this topic confirmation as final discovery approval.

### Final consolidated confirmation — 2026-12-10 (Asia/Singapore)

- **Summary Presented**: Reusable core and independent host-loaded scenario packages; no host rebuild for package delivery; interactive and programmatic entry invocation; confirmed scenario/core capabilities; skill-only and mixed packages; local/Git sources with project/current-user management; manual next-start updates and compatible-load/conflict/failure rules; existing functionality remains in this repository and compatible; no business-agent or core-runtime-takeover deliverable.
- **User Confirmation**: "确认" in response to the complete final scope summary and the proposal to enter `spec.md` generation.
- **Entries Confirmed**: NEED-001 through NEED-011, CON-001, DEC-001 through DEC-003, OUT-001 and OUT-002. OPEN-001 through OPEN-006 are resolved.
- **Workflow State**: Discovery complete. Invoke `codexspec:generate-spec` once for this feature under the enabled automatic-next setting. No additional product assumptions are promoted to requirements.
