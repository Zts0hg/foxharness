# ChatGPT plan usage in Fox Harness

Feature `2026-1215-0226k2` · [Confirmed requirements](requirements.md)

## Context and goals

A developer who already pays for ChatGPT can choose an eligible model to run Fox. A **registration** binds one ChatGPT identity and workspace to Fox. A **profile** selects a registration and a model through Fox's existing provider configuration. The upstream service decides which models and usage it permits. Fox remains responsible for the conversation and for executing tools.

## User scenarios and acceptance criteria

1. **First connection.** On a machine without an API key, a user launches `fox config`, chooses ChatGPT, grants plan access in a browser, chooses a listed model and saves the profile. Starting Fox with that profile can complete a two-turn task with a local tool. Rejecting access leaves existing settings and active authorizations intact.
2. **New model.** A newly listed model appears on the next `/model` request in the same terminal session, even with an older Fox build. Selecting it changes subsequent use and persists to the selected saved profile. A temporary CLI override leaves the saved choice intact.
3. **Automation.** A signed-in user selects the same option for unattended work and for a Go application. Neither needs to handle raw credentials. After sign-out a fresh request fails with a login instruction, even if an API key is available.
4. **Two accounts.** Switching from a personal to a workspace registration with the same email displays only the second catalog. A running task cannot be transferred to that account by this operation. Signing one out does not invalidate the other.

## Functional requirements

### REQ-001 — Connect and grant access
Sources: NEED-001, DEC-001, CON-001

Offer ChatGPT alongside existing configuration choices and through interactive `/login`. Identify Fox in the official browser authorization. A user can create a registration or select a saved one to authorize again. Activate only after verifying the returned identity and permission to use the plan. Reject mismatched, expired, denied or incomplete results. Cancel or time out cleanly. Allow a user to open the sign-in link manually if browser launch is unavailable. Configuration offers the existing optional connection probe, with notice that a probe uses the plan.

### REQ-002 — Manage local authorization
Sources: DEC-001, DEC-003, CON-002

Distinguish registrations even for matching email addresses. Show the selected registration and sign-in state in the local account controls. Reuse the host identity and the registration on subsequent sign-ins. Renew expiring grants automatically, including across simultaneous clients. Never reuse a rotated token after another client has replaced it. Sign-out stops further authorized requests for that registration, attempts remote revocation and clears local tokens. Report unconfirmed remote revocation and how to disconnect. Preserve registration identity for later sign-in. A sign-out or rejected renewal cannot be undone by a stale writer.

### REQ-003 — Resolve the selected profile everywhere
Sources: NEED-002, DEC-002, CON-001

Apply the existing provider priority (CLI, environment, settings) to interactive Fox, `fox exec`, scenarios, Autodev, benchmarks, Feishu and AgentOps. Before making the plan the default, explain that unattended and remote work can use its allowance. Public Go hosts explicitly select a saved authorization and model without implicit provider discovery. Pin each task and its dependent calls to their selected registration. An attempt to mix incompatible credentials or a custom destination into the plan route fails before transmitting credentials. Unattended consumers never prompt for authorization.

### REQ-004 — Discover and select models
Sources: NEED-003, DEC-002, CON-002

Fetch the current registration's official list during setup, on account changes and on opening `/model`. Show exactly the displayable models, preserving server order, display names and model IDs. Do not filter against a compiled catalog. Identify the active model. A picker selection and `/model <ID>` use the same model-change and saved-profile behavior. `-model` remains a temporary override. Reject an unavailable selection with guidance and preserve the prior choice. An empty, failed or stale response must not masquerade as a current list or change the selected profile. Explain that access can differ from Codex. Fox need not query Codex to compare lists.

### REQ-005 — Complete model turns
Sources: NEED-001, NEED-004, CON-001

Send context through the official Responses API. Preserve message order, developer instructions, prior assistant turns, tool identities, arguments, results and supported images. Deliver text as it arrives to streaming callers and a single normalized result to all callers including those expecting a completed response. Execute complete tool requests under Fox permissions and return results to the same task. Report upstream usage when supplied. A failed, interrupted or cancelled stream cannot complete successfully or execute a partial tool call. Do not replay emitted work on a fallback path.

### REQ-006 — Carry supported options and background work
Sources: NEED-002, NEED-004

Honor supported image inputs, reasoning effort and schema-constrained output on the calls that request them. Keep user effort out of auxiliary requests such as probe, permission review, compaction and memory extraction. Use the same selected provider for these calls, delegated work and scenario stages under existing task rules. Surface unsupported capabilities without silently dropping requested content, weakening a schema or granting a permission.

### REQ-007 — Communicate usage and recovery
Sources: CON-002, DEC-001, DEC-003

Explain plan use on first authorization. Show plan use in local status and configuration and link to [ChatGPT usage settings](https://chatgpt.com/settings/usage). For unavailable credentials, missing permission, expired authorization, denied models, account or workspace limits, rate limits, transport failures and catalog errors, provide a safe reason and relevant action such as sign in, select another available model explicitly, retry later or review usage. A user must be able to distinguish a failed sign-in from a model request failure. Machine-oriented output retains its existing format.

## Non-functional requirements

### NFR-001 — Credential isolation
Sources: CON-001, DEC-003

Protect credentials independently of settings. Persist only non-sensitive references and profile configuration in settings. Only the intended user may read renewable credentials. Updates are atomic. Account records, requests, outputs, logs, transcripts, process arguments, extension payloads and diagnostics must not leak tokens to unintended recipients. Only designated official services receive the credentials needed for their respective operations.

Block access to the private credential file and its aliases through built-in tools. Prevent direct copies and output of the complete file by Fox file readers, command capture and log search. Fox must not inject its own credentials into requests or extensions. Preserve ordinary handling of user-supplied inputs and trusted extensions' own messages, even when they supply a complete file. No subscription-specific filtering applies to those messages. Keep normal AgentOps search behavior, including immediate early stopping and no additional reads for credential detection. Do not classify external fragments, isolated registration fields or rewritten diagnostics. This scope follows the final DEC-003 decision.

### NFR-002 — Compatibility and cost control
Sources: CON-001, CON-002, OUT-001

Preserve existing API-key and unauthenticated configurations and their endpoints, defaults, overrides, commands and saved data. Never infer subscription use from a name, missing key or ambient login. Never change provider, model, account or billing path automatically. Credits follow upstream settings.

## Decisions and exclusions

The official open-source flow, local authorization reuse and existing selection rules implement DEC-001 through DEC-003. [OpenAI's documented limitations](https://developers.openai.com/siwc/token-sharing-open-source/preview-limitations) apply. Local tools stay under Fox control.

### Out of scope

OUT-001 excludes reading Pi or Codex credentials, using private Codex endpoints, promising upstream model parity or exact remaining allowance, and providing a hosted service.

## Verification and open questions

Run the scenarios with controlled identity, catalog and event-stream fixtures. Exercise every listed consumer and negative path without real account access. Live verification requires a consenting account holder and is distinct from offline acceptance. No blocking questions remain.

## Requirements traceability

| Confirmed entry | Coverage |
|---|---|
| NEED-001 | REQ-001, REQ-005 |
| NEED-002 | REQ-003, REQ-006 |
| NEED-003 | REQ-004 |
| NEED-004 | REQ-005, REQ-006 |
| CON-001 | REQ-001, NFR-001, NFR-002 |
| CON-002 | REQ-007, NFR-002 |
| DEC-001 | REQ-001, REQ-002, REQ-007 |
| DEC-002 | REQ-003, REQ-004 |
| DEC-003 | REQ-002, NFR-001 |
| OUT-001 | Out of scope, REQ-004, NFR-002 |
