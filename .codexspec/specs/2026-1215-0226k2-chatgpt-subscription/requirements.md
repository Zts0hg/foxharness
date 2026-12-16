# ChatGPT plan usage in Fox Harness

**Feature ID**: `2026-1215-0226k2`
**Status**: Confirmed
**Last Confirmed**: 2026-12-16, Asia/Singapore

Only entries marked **confirmed** are binding. The confirmation log covers all entries. References explain the integration context and do not expand the scope.

## Needs

### NEED-001 — Use a ChatGPT plan as an ordinary model option

- **Status**: confirmed
- **Statement**: Users can sign in with ChatGPT in their browser and grant Fox permission to use their plan. They can run eligible models without an OpenAI API key or a Codex installation. Fox retains its own agent, permissions, tools and session history.
- **User Evidence**: “使用套餐额度即可。采用官方开源接入，保留 Fox 自己的 Agent 和工具。”

### NEED-002 — Support every Fox model consumer

- **Status**: confirmed
- **Statement**: Support the interactive terminal, `fox exec`, scenario extensions, Autodev, benchmarks, Feishu, AgentOps and applications using the public Go library. Existing delegated work, context compaction, memory extraction, review and other model calls follow the configuration selected for their task and may also consume the allowance.
- **User Evidence**: The user described ChatGPT as another available LLM option for every Fox use case and delegated implementation trade-offs to the Pi precedent.

### NEED-003 — Keep the full model catalog current

- **Status**: confirmed
- **Statement**: Target the breadth and freshness of Codex. Refresh the official, account-specific catalog during setup, on account change and whenever the user opens `/model`. Offer every model marked for display in service order, with its display name and actual ID. Newly listed models must become selectable without a Fox release. Preserve `/model <ID>`, `-model` and existing persistence rules. Explain differences attributable to upstream availability. Report unavailable models without substituting another model.
- **User Evidence**: “以 Codex 为对齐目标。Fox 必须完整、及时展示官方接口开放的模型，不能自行删减。上游差异要说明，不能静默换模型。”

### NEED-004 — Preserve agent behavior

- **Status**: confirmed
- **Statement**: Support multi-turn history, streamed output, tool calls and results, cancellation and reported token usage. Honor image input, reasoning effort and structured output where supported by the selected model and route. Report capability limitations clearly.

## Constraints

### CON-001 — Protect credentials and preserve existing providers

- **Status**: confirmed
- **Statement**: Use Fox's own registration through OpenAI's open-source sign-in flow and the official Responses API. Use credentials only with the designated OpenAI services. Fox must never attach its stored login credentials to arbitrary endpoints, model inputs, extensions or logs. DEC-003 defines the boundary for data supplied independently by a user or extension. Preserve existing OpenAI-compatible Chat Completions, Claude, API-key and no-auth behavior.
- **Boundary**: This extends the protocol and authentication choices in [LLM providers](../2026-0628-1441vu-llm-api-providers/requirements.md) and [configuration onboarding](../2026-0629-2045a9-llm-config-onboarding/requirements.md) for explicit subscription use only. A provider name alone cannot opt users in.

### CON-002 — Make usage and failures visible

- **Status**: confirmed
- **Statement**: Identify active plan use and provide access to [ChatGPT usage settings](https://chatgpt.com/settings/usage). Report authorization, allowance, access and catalog failures with recovery guidance. Never automatically change account, model, provider or billing method, including fallback to API keys. Plan credits remain subject to OpenAI settings. Do not claim that every eligible request is free.

## Decisions

### DEC-001 — Sign in once and reuse the authorization

- **Status**: confirmed
- **Decision**: Offer sign-in through `fox config` and interactive `/login`, with status, reauthorization and sign-out. Share the saved grant for the same local user and host. Running tasks retain their account. When authorization is required, unattended clients receive actionable instructions without opening a browser.
- **Reason**: Pi's [sign-in experience](https://docs.pi.dev/latest/subscriptions) makes the same authorization usable across interactive and automated work.

### DEC-002 — Respect existing model selection

- **Status**: confirmed
- **Decision**: Apply existing profile selection and default rules across applications. Warn before setting a subscription default that remote and automated work can consume the plan. Go hosts explicitly select an authorized subscription configuration, retaining [the public model selection contract](../2026-1129-1628vy-core-library-ecosystem/requirements.md#need-008-core-embedding-capabilities-for-application-authors).
- **Alternatives Rejected**: Restricting subscription use to foreground terminal sessions would exclude requested Fox use cases.

### DEC-003 — Keep renewable credentials separate

- **Status**: confirmed
- **Decision**: Manage account and workspace registrations independently, refresh automatically and serialize concurrent renewal. Attempt remote revocation on sign-out and remove local tokens even if remote revocation cannot be confirmed. Keep protected local credentials separate from non-sensitive settings and references. This is a subscription-only exception to the credential-file restriction in [onboarding DEC-002](../2026-0629-2045a9-llm-config-onboarding/requirements.md#dec-002-reuse-existing-persistence-location-and-shape).
- **Clarification**: Use private local files. Block Fox built-in file tools from reading credentials and protect tool output and logs. Arbitrary external programs running as the same operating system user remain trusted.
- **File boundary**: Protect Fox's private credential directory and file aliases. Block direct copies and output of the complete file from Fox's own file readers, built-in tools, shell command capture and log search. Keep login and renewal secrets out of Fox-generated logs and model requests. External programs running under the same user can read and transform local data. Recognizing external fragments, individual exported records, re-encoded text and arbitrary diagnostic formats is outside this requirement.
- **Input boundary**: Preserve normal user input and extension behavior. Remove special screening of user-supplied text, including pasted content, redirected prompts, command parameters, manual summaries, answers and permission feedback. Likewise, preserve data independently provided by trusted extensions, including arguments, tool results, notifications, failures and partial output. Even a complete file supplied this way is outside the credential guard. Fox must never supply its own credentials to these channels.
- **Log boundary**: Restore the normal [PF-AOP-007](../2026-0808-17255q-agent-architecture-decoupling/requirements.md) search behavior, including immediate stopping at the result limit, cancellation and the existing line ceiling. Do not look ahead or reconstruct records across lines. Reject aliases of the credential file and direct output of the complete file as written by Fox.
- **Reason**: Renewable credentials need protected storage and independent lifecycles. Follow [OpenAI account and session guidance](https://developers.openai.com/siwc/token-sharing-open-source/profiles-and-sessions).

## Out of Scope

### OUT-001 — External accounts and service guarantees

- **Status**: confirmed
- **Statement**: Do not read Pi or Codex credentials, call private Codex backends, guarantee models withheld by the service, promise exact remaining allowance or add a hosted service.
- **Reason**: The [official model catalog and inference route](https://developers.openai.com/siwc/token-sharing-open-source/models-and-inference) determine access. Pi's [OpenAI provider](https://github.com/earendil-works/pi/blob/786f1db83124f6be111cdb325590c5f6beaa9f8d/packages/ai/src/providers/openai.ts) illustrates the chosen path.

## Open Questions

None.

## Superseded Entries

The final DEC-003 decision supersedes the earlier AgentOps 64 KiB lookahead exception and the requirement to recognize externally produced account fragments. The two earlier confirmations below are historical. The December 16 confirmation also supersedes any interpretation requiring Fox to inspect arbitrary user or extension input for the complete file. All other decisions remain in effect.

## Confirmation Log

### 2026-12-15, Asia/Singapore

- **Summary Presented**: Official plan authorization across all Fox consumers, full live catalog with Codex as the target, normal agent behavior, Pi-style sign-in and reuse, explicit host selection, account separation, protected renewal, visible limits and no silent fallback.
- **User Confirmation**: “确认，按项目现有 auto_next 配置继续。”
- **Entries Confirmed**: NEED-001, NEED-002, NEED-003, NEED-004, CON-001, CON-002, DEC-001, DEC-002, DEC-003, OUT-001.

### 2026-12-15 — Credential boundary

The user confirmed DEC-003 for local private files and Fox-owned tools, outputs and logs. The trust boundary for external processes under the same OS identity is unchanged.

### 2026-12-15 — AgentOps bounded inspection (superseded)

The user confirmed the additional DEC-003 limit and authorized continuing implementation and review. Only suspected credential records can require extra context beyond a log match. The limit is 64 KiB. Ambiguous data stays hidden.

### 2026-12-15 — Recognizable external copies (superseded)

The user confirmed “按建议处理，保护可识别的 Fox 账号记录及残片，普通权限字段照常读取，继续修复和复审。” This clarifies DEC-003 for external data already shortened by its producer. The examples were synthetic. No normal Fox login or request path was found to write registration data into service logs.

### 2026-12-15 — Final credential boundary

The user confirmed “收回外部残片识别。保留 Fox 自己的凭据安全和完整凭据文件保护，恢复普通日志行为。” This replaces both preceding extensions to DEC-003. The decision removes generic content reconstruction from the subscription feature. The private store, its aliases, direct whole-file exposure, Fox-originated secrets and existing billing restrictions remain protected.

### 2026-12-16 — Source of credential data

The user confirmed “按建议收窄。保留 Fox 自身和内置工具的保护，去掉主动粘贴及扩展自行回传的拦截，按此范围完成验证。” This clarifies CON-001 and DEC-003. Protect the credentials that Fox manages, reads or emits through built-in tools. Do not intercept text submitted by users or independently returned by trusted extensions. Preserve the existing extension protocol and connection lifetime.
