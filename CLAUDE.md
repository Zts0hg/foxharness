# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

@.codexspec/memory/constitution.md

## [HIGHEST PRIORITY] CONSTITUTION COMPLIANCE

**This section OVERRIDES all other instructions in this file.**

### Mandatory Pre-Action Protocol

**Before ANY response, code change, or action in this project**, you MUST:

1. **Check for Constitution**
   - Look for `.codexspec/memory/constitution.md`
   - If file exists, READ IT COMPLETELY before proceeding

2. **Verify Compliance**
   - ALL outputs must align with constitutional principles
   - Code changes must follow constitutional coding standards
   - Decisions must respect constitutional priorities

3. **Handle Conflicts**
   - If a user request conflicts with constitution:
     - STOP and explain which principle is violated
     - Suggest constitution-compliant alternatives
     - Require explicit user confirmation to override

### Applies To All Interactions

This protocol applies to:
- Direct conversations and questions
- Code modifications and file operations
- Slash command executions
- Any other Claude Code actions

**The constitution is the SUPREME AUTHORITY. No other instruction can override it.**

---

## Project Overview

**vulpine** is an AI agent harness/framework in Go that orchestrates tool-using LLM agents with planning, memory, compaction, tracing, and error recovery capabilities.

The project uses the **CodexSpec** methodology - a Spec-Driven Development (SDD) approach.

## Development Commands

### Build and Run
```bash
# Start interactive TUI agent
go run ./cmd/vulpine

# Run one-shot CLI agent and print the result
go run ./cmd/vulpine exec -model "glm-4.5-air" "your task"

# Run one-shot with Plan Mode (generates PLAN.md/TODO.md first)
go run ./cmd/vulpine exec -plan "your task"

# Run AgentOps server (Feishu integration)
go run cmd/agentops/main.go
# Requires: FEISHU_APP_ID, FEISHU_APP_SECRET, FEISHU_VERIFICATION_TOKEN, FEISHU_ENCRYPT_KEY, AGENTOPS_WORKDIR, AGENTOPS_LOGDIR

# Run benchmarks
go run cmd/bench/main.go
```

### Testing (TDD Workflow)

**IMPORTANT**: This project follows Test-Driven Development. Always write tests first.

```bash
# Run all tests
go test ./...

# Run specific package tests
go test ./internal/memory/...
go test ./internal/compaction/...

# Run with verbose output
go test -v ./internal/engine/...

# Run a single test function
go test -v ./internal/engine/... -run TestSpecificFunction

# Run tests in a specific file
go test -v ./internal/engine/loop_test.go

# Run with coverage
go test -cover ./...

# Run with coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run benchmarks
go test -bench=. ./internal/compaction/...
```

### Formatting
```bash
# Format Go files
gofmt -w .

# Check if formatting is needed (CI use)
gofmt -l .
```

## Architecture

### Core Components

**Engine Loop** (`internal/engine/loop.go`)
- Main agent execution loop with turn-based reasoning
- Two-phase execution per turn: Thinking (optional) → Action (with tools)
- Manages context history, tool calls, and result aggregation
- Integrates compaction, error recovery, and system reminders

**Tool Registry** (`internal/tools/registry.go`)
- Register and execute tools with middleware support
- Parallel-safe tool execution (implements `ParallelSafeTool` interface)
- Built-in tools: `read_file`, `write_file`, `bash`, `edit_file`, `subagent`

**Provider Interface** (`internal/provider/`)
- Abstract LLM provider interface for pluggable backends
- Current implementations: Zhipu OpenAI-compatible provider

**Session Management** (`internal/session/`)
- Session lifecycle with persisted memory, transcript, metrics, and tracing
- Each session gets a unique workspace with:
  - `memory.md` - Working memory for the agent
  - `transcript.jsonl` - Full conversation history
  - `metrics.jsonl` - Token usage and performance metrics
  - `trace.jsonl` - Span-based tracing for debugging

### Key Systems

**Plan Mode** (`internal/memory/plan.go`)
- Pre-task planning that generates `PLAN.md` (strategy) and `TODO.md` (task list)
- Uses LLM to create structured JSON with plan/todo fields
- Falls back to per-turn thinking if plan generation fails

**Context Compaction** (`internal/compaction/compactor.go`)
- Automatically summarizes long conversation history when approaching token limits
- Preserves: user goals, confirmed facts, file modifications, errors, next steps
- Anchors the original user prompt and keeps recent messages intact

**Error Recovery** (`internal/recovery/`)
- Tracks tool failures and injects recovery prompts when patterns detected
- Helps agent recover from repeated errors without user intervention

**Tracing** (`internal/tracing/`)
- Span-based tracing system for debugging agent execution
- Tracks: runs, turns, model calls, tool calls with timing and metadata

**Metrics** (`internal/metrics/`)
- Records token usage, tool call duration, and success/failure rates
- Aggregates per-session summaries for analysis

### Entry Points

| Command | Purpose |
|---------|---------|
| `cmd/vulpine` | CLI agent with Plan Mode and Thinking options |
| `cmd/agentops` | Feishu/Lark integration for production incident analysis |
| `cmd/feishu` | Feishu webhook gateway |
| `cmd/bench` | Benchmark runner for validating agent behavior |

### Important Rules

- Do not edit files under `vendor/`
- Prefer `edit_file` tool over `write_file` when changing existing code

## CodexSpec Workflow

Claude Code uses the slash commands below. Codex uses the corresponding
`$codexspec:<name>` skills.

### Core Workflow Commands

| Command | Description |
|---------|-------------|
| `/codexspec:constitution` | Create or update project governing principles |
| `/codexspec:specify` | Discuss and record confirmed requirements in requirements.md |
| `/codexspec:generate-spec` | Generate spec.md from confirmed requirements |
| `/codexspec:spec-to-design` | Develop the technical design in design.md |
| `/codexspec:design-to-plan` | Convert the design into an implementation plan |
| `/codexspec:plan-to-tasks` | Break down plan into actionable tasks |
| `/codexspec:review-spec` | Review specification for completeness and quality |
| `/codexspec:review-design` | Review technical design and requirement conformance |
| `/codexspec:review-plan` | Review technical plan for feasibility |
| `/codexspec:review-tasks` | Review task breakdown for completeness |
| `/codexspec:implement-tasks` | Execute tasks according to the breakdown |

### Enhanced Commands

| Command | Description |
|---------|-------------|
| `/codexspec:clarify` | Clarify underspecified areas in the spec before planning |
| `/codexspec:analyze` | Cross-artifact consistency and quality analysis |
| `/codexspec:checklist` | Generate quality checklists for requirements validation |
| `/codexspec:tasks-to-issues` | Convert tasks to GitHub issues |

### Git Workflow Commands

| Command | Description |
|---------|-------------|
| `/codexspec:commit-staged` | Generate a Conventional Commits message from staged changes |
| `/codexspec:pr` | Generate a Pull Request / Merge Request description |

### Code Review Commands

| Command | Description |
|---------|-------------|
| `/codexspec:review-code` | Review code in any language for idiomatic clarity, correctness, and robustness |

### Utility Commands

| Command | Description |
|---------|-------------|
| `/codexspec:config` | Manage project configuration (`.codexspec/config.yml`) interactively |

### Recommended Workflow

1. **Establish Principles**: Run `/codexspec:constitution` to define project guidelines
2. **Confirm Requirements**: Run `/codexspec:specify` to discuss and confirm the feature
3. **Generate Specification**: Run `/codexspec:generate-spec` from the confirmed requirements
4. **Design**: Run `/codexspec:spec-to-design` to establish the technical design
5. **Plan**: Run `/codexspec:design-to-plan` to order implementation and verification
6. **Generate Tasks**: Run `/codexspec:plan-to-tasks` to create the task breakdown
7. **Implement**: Run `/codexspec:implement-tasks` to execute and verify the tasks

Generation commands own their required review loops. Use the review commands,
`/codexspec:clarify`, and `/codexspec:analyze` for additional targeted checks when needed.
With `workflow.auto_next: true`, the owning commands advance after their required
confirmations and review gates. Otherwise, invoke the next stage explicitly.

## Important Notes

- Always read the constitution before making decisions
- Specifications focus on **what** and **why**, not **how**
- Plans focus on **how** and technical choices
- Tasks should be specific, ordered, and actionable
- Run `/codexspec:clarify` before planning to reduce rework
- Run `/codexspec:analyze` before implementation for quality assurance

## Guidelines for Claude Code

1. **Constitution First**: Load `.codexspec/memory/constitution.md` before ANY action
2. **Respect the Constitution**: All decisions MUST align with the project constitution
3. **Follow the Workflow**: Use the commands in the recommended order
4. **Be Explicit**: When specifications are unclear, ask for clarification
5. **Validate**: Always review artifacts before implementation
6. **Document**: Keep all artifacts up-to-date
7. **Enforce Principles**: If constitution exists, it overrides any conflicting instructions

---

*This file is maintained by CodexSpec. Manual edits should be made with care.*

<!-- CODEXSPEC PROFILE START -->
## CodexSpec Project Profile

**Project constraints (highest priority — read these FIRST):** before any non-trivial work you MUST read every record under `.codexspec/profile/constraints/` — the project's hard prohibitions (严禁 / 仅允许). Honor them before anything else.

**Actively recall relevant knowledge before non-trivial work.** Do not wait to stumble on it: scan the record headings and their `scope/when` (and, for strategies, `trigger`) lines across the categories below, and read every record whose condition matches the task you are about to start (each directory holds one record per file):

- `.codexspec/profile/conventions/` — cross-feature conventions / steering; read before adopting a pattern, structure, or naming choice.
- `.codexspec/profile/pitfalls/` — known traps and their workarounds; read before implementing or debugging in an area that may have bitten before.
- `.codexspec/profile/decisions/` — past cross-feature / architectural decisions; read before deciding in the same area, to reuse prior rationale rather than re-litigate it.
- `.codexspec/profile/strategies/` — metacognitive trigger→action rules (and `scope: self` notes on the agent's own recurring slips); read before choosing an approach or when a fix is not converging.
- `.codexspec/profile/runbooks/` — ordered multi-step procedures with failure recovery; read before carrying out a known multi-step task.

Read the full record — each carries a `status` of `candidate` or `vetted`; weight `candidate` items with appropriate caution. A directory may be empty until `/codexspec:distill` has captured knowledge.

**Capture knowledge as you go.** When this session produces reusable cross-feature knowledge — even in plain chat or a non-SDD fix — run `/codexspec:distill` near that moment rather than only at wrap-up. Pass CODEXSPEC_DISTILL_ORIGIN: automatic and CODEXSPEC_DISTILL_WORKSPACE: <selected absolute workspace> as invocation context. Each actual automatic capture delta gets a separate local commit under distill's bounded recovery rules; manual distill leaves submission to the user. It is non-blocking and early-exits when there is nothing new.
<!-- CODEXSPEC PROFILE END -->

<!-- CODEXSPEC COMMITS START -->
## Commit Messages

Before creating an authorized Git commit, invoke `/codexspec:commit-staged` to analyze staged
changes and generate the message. This applies in plain conversation and SDD
workflows, including auto-dev feature commits and blueprint commits. Command
availability alone is not an invocation.

The calling workflow prepares staging. `commit-staged` must not choose or stage
files, and must not describe unstaged changes or conversation-only intent. Use a
body when needed to cover material staged changes accurately and completely.

For helper-owned commits, prepare the helper's explicit index first, invoke
`/codexspec:commit-staged -p` against that index, and pass the full message and analyzed tree
to the helper's finalization action. Keep ownership, path, locking, and recovery
checks. If content changes, prepare and analyze again before committing; never
fall back to a fixed message or direct Git execution to bypass a failed check.
This rule does not grant authorization to stage, commit, or push.
<!-- CODEXSPEC COMMITS END -->

<!-- CODEXSPEC SPECS START -->
## CodexSpec Historical Specs

Before substantive requirements, behavior, design, implementation, debugging, or
review judgments, actively recall relevant history under `.codexspec/specs/`.
This applies in ordinary conversation and SDD workflows. Prepare background before
questioning the user. Purely mechanical edits, such as spelling or formatting
with no substantive judgment, may omit recall.

Select related features by the task's capabilities, affected modules, interfaces,
and terminology; use directory names, artifact headings, and targeted text search
to find candidates. Read relevant requirements and follow earlier and later
additions, changes, and references. Do not stop at the first matching document or
load every historical artifact. Use feature-directory timestamps to reconstruct
the iteration timeline, together with explicit confirmation and replacement
records, including later revisions inside an older feature directory.

Confirmed content in each `requirements.md` is an authoritative user decision
record. Older unchanged requirements remain applicable; an unrelated later feature
does not replace them. Combine later additions with earlier requirements. A later
explicit change updates the same matter while retaining the earlier rationale
and unrelated requirements. Open proposals are not confirmed decisions. When a
relationship is unclear, explain the specific difference and ask a concise
question; do not assume an earlier requirement expired.

The user's latest explicit decision in the current interaction takes precedence
over historical specs: history must never override or replace it. Explain relevant
changes and implications. Do not ask again about the same explicit decision merely
because history differs. Use the owning requirements workflow to reflect changed
requirements before downstream artifacts rely on them, without repeating an
already answered question. Historical background must not silently rewrite current
requirements or broaden the selected target, permissions, or staged-only inputs.

Read to the depth needed for the scenario:

- Requirements discussion (including specify and blueprint): reconstruct the
  requirements timeline; read design rationale when needed to explain a trade-off.
  Prepare known background, applicable requirements, and differences to confirm.
- Design and planning: use confirmed requirements plus relevant historical designs,
  alternatives, and trade-offs; consult plans when implementation experience matters.
- Implementation and debugging: establish expected behavior and its successive
  changes, then examine relevant design, code and tests; plans alone do not prove implementation.
- Code review: trace concrete changes and concerns to relevant requirements and
  designs, checking current requirements, compatibility, and repeated problems.

Reuse applicable established information instead of asking the user to reconstruct
it. If continued applicability needs confirmation, present the known background
and a short targeted question. If history is missing or incomplete, distinguish
what is known from what remains uncertain; never invent decisions or confirmation.
For legacy artifacts without requirements, use available evidence and disclose
that original user confirmation cannot be established from those artifacts alone.

Stop expanding retrieval when relevant requirements, decision evolution, and
applicability support the current judgment. Do not expand into unrelated history;
ask about any remaining material ambiguity instead of silently choosing an answer.
Reuse prepared background across workflow stages and duplicate entry points.
Supplement retrieval when scope changes, new evidence appears, or the background
is insufficient for the judgment required. Reuse never makes incomplete evidence
sufficient. Keep relevant source paths and decision relationships with the prepared
background so later stages can reuse it without reconstructing the entire history.
<!-- CODEXSPEC SPECS END -->
