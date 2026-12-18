# Confirmed Requirements — In-terminal model setup for Vulpine

**Feature ID** `2026-1218-012745`  
**Status** Confirmed  
**Last confirmed** 2026-12-18 09:13 +0800

Only confirmed entries authorize downstream work. A profile is a named connection with a protocol, model and credential source. A locally usable profile has enough information to construct the provider. This does not establish remote availability. “Default” means the shared default used by Vulpine applications unless explicitly described as a preset's recommended model.

## Needs

### NEED-001 — Open the interactive terminal without a model

- **Status**: confirmed
- **Statement**: Open the ordinary terminal user interface (TUI) when no provider has been set up or a saved selection is incomplete, references a missing profile or lacks credentials. If no usable model can be found, show the reason and a short `/login` hint. Keep the editor available. Never force a setup dialog on launch.
- **User Evidence**: “允许未配置 LLM 的用户进入 TUI” and “用户可以先探索界面，也只需记住一个入口。”

### NEED-002 — Complete setup through /login

- **Status**: confirmed
- **Statement**: Offer ChatGPT authorization or reuse of a saved account, a short flow for built-in API providers and a final Custom entry. Support compatible protocols, base URL, model ID and key or explicitly unauthenticated access for custom endpoints. Keep ChatGPT's full live account catalog and usage disclosures.
- **User Evidence**: “/login 列表末尾加一个‘自定义’，让用户填地址、密钥和模型名。常用服务商仍走简短流程。”

### NEED-003 — Start using the selected model immediately

- **Status**: confirmed
- **Statement**: With no current model, activate a clear provider default on login or guide the user to `/model` to choose one. Apply the selection to the open session without exiting, restarting, losing input or losing conversation history. Cancellation or failure returns control to the same interface with a retry path. Distinguish saved authorization from successful model selection. Adding another login leaves a usable current selection in place.
- **User Evidence**: “在界面内完成配置，无需退出重启。” The user confirmed that additional logins leave the active model alone.

### NEED-004 — Manage providers in the same interface

- **Status**: confirmed
- **Statement**: Use the unified commands even after setup. Support adding and renewing logins, searching and switching models across configured providers with `/model`, and entering a model ID directly. Let `/logout` remove a chosen stored login, leaving environment variables and legacy inline keys intact. Return to selection or login when the active credential is removed, without restarting. This includes a login removed in another terminal before the next task.
- **User Evidence**: “/model 可跨已配置服务商选用，/logout 可移除已保存的登录凭据。”

## Constraints

### CON-001 — Honor explicit inputs and preserve files

- **Status**: confirmed
- **Statement**: Retain CLI over explicit environment over user settings precedence. Preserve complete inline launches. Explicitly invalid overrides, unreadable or malformed settings and unrelated launch errors must remain visible failures. Missing settings are normal. Never overwrite a damaged file or silently discard a conflicting choice.
- **User Evidence**: “显式传错的启动参数、环境覆盖和损坏的配置文件仍直接报错。”

### CON-002 — Keep unattended execution deterministic

- **Status**: confirmed
- **Statement**: Keep `exec`, `-p`, `-print`, command-line `autodev` and other unattended consumers on explicit or configured resolution. Missing required configuration must produce actionable errors and a nonzero command exit. No login, browser, interactive discovery or automatic substitution in these paths. Preserve commands that do not require a model. Before starting each new task, running Feishu and AgentOps services must check the local login they use. If it was removed, fail that task clearly. Never switch to a different credential or interrupt a task already running. Unrelated logins are unaffected.
- **User Evidence**: “同时保持非交互命令的明确失败行为。” The user subsequently confirmed “下一个任务开始前也检查这份本地凭据。若已删除，让新任务明确失败，不换账号，不打断在途任务。只涉及受影响的登录。”

### CON-003 — Keep selection local and runs consistent

- **Status**: confirmed
- **Statement**: Do not make a paid request to test availability during startup. Apply changes to future tasks only. Preserve session identity, restored history and in-flight work. Keep model-dependent capabilities and controls consistent with the selection that starts each task.
- **User Evidence**: The user confirmed local readiness checks and future-task-only changes.
- **Project evidence**: [Session ownership](../../profile/decisions/D-2026-0808-17255q-2.md), [shared runtime and separate presentations](../../profile/decisions/D-2026-0808-17255q-4.md) and the [run configuration convention](../../profile/conventions/Con-2026-0808-17255q-4.md) (candidate).

## Decisions

### DEC-001 — Discover available models at interactive startup

- **Status**: confirmed
- **Decision**: Subject to CON-001, prefer a usable saved default, then other usable saved configurations, then built-in providers with their documented key environment variables. Show the actual provider and model. Selection may change the billing source. Never assume an unconfigured keyless endpoint. Never retry a failed request using another account, model or provider.
- **Alternatives rejected**: Requiring manual selection on every missing default, or limiting discovery to saved profiles.
- **User Evidence**: “完全跟随 Pi，自动选用其他可用配置并显示当前模型。接受这会改变原有的计费保护规则。” The user also explicitly included built-in key variables.

### DEC-002 — Separate new credentials from settings

- **Status**: confirmed
- **Decision**: Mask API keys entered through `/login` and keep them in an owner-only credential file. Persist only references in settings. Maintain existing environment and legacy credential support. Keep secrets out of chat, input history and logs. Preserve protections for private credentials.
- **Alternatives rejected**: Writing new TUI keys inline or keeping them only until exit.
- **User Evidence**: “掩码输入，存到仅当前用户可读写的独立凭据文件，设置只引用凭据。”

### DEC-003 — Distinguish the current choice from a global default

- **Status**: confirmed
- **Decision**: Keep new connections available for reuse. Discovery and session changes leave shared defaults unchanged. Offer an explicit action to set a global default with a warning about remote and automated charges. Only the user's deliberate choice may change this default.
- **User Evidence**: “未选时，后续 TUI 仍能自动发现，非交互命令仍需有效默认或显式指定。”

### DEC-004 — Preserve work without sending it automatically

- **Status**: confirmed
- **Decision**: Keep local actions, history, theme controls, help and exit available. Retain initial prompt prefill. A submission needing a missing model shows setup guidance, remains retrievable in input history and creates no queued or automatically retried request. The user submits again after setup.
- **User Evidence**: The user approved explicit resubmission and continuing local interaction before login.

## Out of Scope

### OUT-001 — Keep the existing product and protocol scope

- **Status**: confirmed
- **Statement**: Retain `vulpine config`. Exclude new authentication vendors, general online API model discovery and unrelated Pi features.
- **User Evidence**: The final summary expressly excluded these extensions.

## Related decisions and applicability

- The [provider rules](../2026-0628-1441vu-llm-api-providers/requirements.md) and [configuration wizard](../2026-0629-2045a9-llm-config-onboarding/requirements.md) remain in effect for explicit selection and the external command. NEED-001 replaces the launch-time exit for interactive users. DEC-001 adds interactive discovery. DEC-002 changes storage for newly entered TUI keys only.
- DEC-001 narrows the [ChatGPT billing rule](../2026-1215-0226k2-chatgpt-subscription/requirements.md) only during interactive startup. NEED-004 and DEC-003 revise model selection and persistence for the TUI. Live account catalogs, private storage, usage disclosures and the ban on switching after a request failure remain in effect.
- The [Vulpine name and paths](../2026-1217-1642mv-rename-project-vulpine/requirements.md) and [session and adapter contracts](../2026-0808-17255q-agent-architecture-decoupling/requirements.md) still apply.

## Open Questions

None. No remaining assumption blocks specification, design or implementation.

## Superseded Entries

None within this feature.

## Confirmation Log

### 2026-12-18 02:07 +0800

- **Summary presented**: Model-independent entry, Pi-style login, custom endpoints, immediate use, ongoing account and model management, automatic interactive selection and billing implications, private credentials, explicit global defaults, preserved local work and unattended errors.
- **User confirmation**: “确认全部内容，按项目的 auto_next 流程继续。”
- **Entries confirmed**: NEED-001, NEED-002, NEED-003, NEED-004, CON-001, CON-002, CON-003, DEC-001, DEC-002, DEC-003, DEC-004, OUT-001.

### 2026-12-18 09:13 +0800

- **Clarification of CON-002 and CON-003**: The user selected local credential checks for subsequent tasks in existing Feishu and AgentOps processes. The alternative of requiring a service restart was rejected. The check uses the login that supplied the original selection. It must not rediscover a different provider. NEED-004 applies when the same saved login is removed by another terminal.
