<p align="center">
  <img src="assets/banner.png" alt="vulpine" width="100%">
</p>

<p align="center">
  <b>English</b> | <a href="README.zh-CN.md">简体中文</a> | <a href="README.zh-TW.md">繁體中文</a> | <a href="README.ja.md">日本語</a>
</p>

<p align="center">
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.25+-00ADD8?style=for-the-badge&logo=go" alt="Go"></a>
  <a href="https://opensource.org/licenses/AGPL-3.0"><img src="https://img.shields.io/badge/License-AGPL--3.0-blue?style=for-the-badge" alt="License"></a>
</p>

vulpine is a Go-based AI coding agent. It runs in your terminal, reads the current project, calls local tools, keeps session history across multiple runs, and provides a rich interactive terminal UI (TUI) experience.

The default binary command is `vulpine`.

## Features

- Interactive TUI by default: run `vulpine` inside a project and chat continuously.
- One-shot CLI mode: run a single task with `vulpine exec` or `vulpine -p`.
- Session continuity: multiple runs can share one session and one raw message history.
- Project instructions: automatically loads `AGENTS.md` from the current workspace.
- Skills and slash commands: loads vulpine files under `.vulpine/` and Claude Code-compatible files under `.claude/`.
- Reusable Go core: [embed sessions, tools and scenarios](docs/embedding-core.md) through public `agent` and `vulpine` packages.
- Independent scenario packages: [install skills or executable workers](docs/scenario-packages.md) without rebuilding Vulpine; updates activate on the next startup.
- Formal Plan mode: explicitly plan, revise, and approve a proposal before implementation; plan and checklist artifacts stay session-local.
- Tool execution: file reading, file writing, fuzzy edit, bash, and delegated subagent tasks.
- Local trace data: stores transcripts, metrics, traces, and run metadata under `~/.vulpine`.

## Install

### Recommended: one-line installer

On macOS or Linux, install the latest release with:

```sh
curl -fsSL https://github.com/Zts0hg/vulpine/releases/latest/download/install.sh | sh
```

The installer detects your OS and architecture, verifies the downloaded archive,
and installs `vulpine` to `~/.local/bin/vulpine` without `sudo`. If needed, it also adds
that directory to your shell `PATH`.

To install a specific version, choose a tag from [Releases](https://github.com/Zts0hg/vulpine/releases) that provides the `vulpine_*` archive and `.sha256` file for your platform. Replace `vX.Y.Z` in the examples below with that tag.

```sh
tag=vX.Y.Z
curl -fsSL https://github.com/Zts0hg/vulpine/releases/latest/download/install.sh | sh -s -- --version "$tag"
```

Install to a custom directory:

```sh
curl -fsSL https://github.com/Zts0hg/vulpine/releases/latest/download/install.sh | sh -s -- --install-dir "$HOME/bin"
```

Install without modifying shell profile files:

```sh
curl -fsSL https://github.com/Zts0hg/vulpine/releases/latest/download/install.sh | sh -s -- --no-modify-path
```

When using environment variables in a pipeline, attach them to the right-hand
`sh` process. Assigning them before `curl` only makes them available to `curl`,
not to the installer:

```sh
tag=vX.Y.Z
curl -fsSL https://github.com/Zts0hg/vulpine/releases/latest/download/install.sh | VULPINE_VERSION="$tag" VULPINE_INSTALL_DIR="$HOME/bin" VULPINE_NO_MODIFY_PATH=1 sh
```

The corresponding environment variables are `VULPINE_VERSION`,
`VULPINE_INSTALL_DIR`, and `VULPINE_NO_MODIFY_PATH`. Command-line options take
precedence over environment variables.

### Manual Release installation

Download the binary for your platform from:

```text
https://github.com/Zts0hg/vulpine/releases
```

macOS Apple Silicon:

```bash
curl -fL https://github.com/Zts0hg/vulpine/releases/latest/download/vulpine_darwin_arm64.tar.gz | tar xz
chmod +x vulpine
sudo mv vulpine /usr/local/bin/vulpine
```

macOS Intel:

```bash
curl -fL https://github.com/Zts0hg/vulpine/releases/latest/download/vulpine_darwin_amd64.tar.gz | tar xz
chmod +x vulpine
sudo mv vulpine /usr/local/bin/vulpine
```

Linux amd64:

```bash
curl -fL https://github.com/Zts0hg/vulpine/releases/latest/download/vulpine_linux_amd64.tar.gz | tar xz
chmod +x vulpine
sudo mv vulpine /usr/local/bin/vulpine
```

Linux arm64:

```bash
curl -fL https://github.com/Zts0hg/vulpine/releases/latest/download/vulpine_linux_arm64.tar.gz | tar xz
chmod +x vulpine
sudo mv vulpine /usr/local/bin/vulpine
```

Windows users can download one of these archives from the release page:

- `vulpine_windows_amd64.zip`
- `vulpine_windows_arm64.zip`

Unzip it and add the directory containing `vulpine.exe` to your `PATH`.

On macOS, if Gatekeeper blocks the downloaded binary, remove the quarantine flag:

```bash
xattr -d com.apple.quarantine /usr/local/bin/vulpine
```

### Install from source

This requires Go 1.25 or newer.

```bash
go install github.com/Zts0hg/vulpine/cmd/vulpine@latest
```

Make sure `$GOPATH/bin` is in your `PATH`.

## Configure

### Use a ChatGPT plan

Run `vulpine config login` in a local interactive terminal. Open the sign-in link on the same machine, authorize Vulpine to use your plan and select a model and profile name. The optional connection test makes a real model request. If you keep the suggested name, try:

```bash
vulpine -llm-provider chatgpt
vulpine exec -llm-provider chatgpt "Summarize this repository"
```

This uses [Sign in with ChatGPT](https://developers.openai.com/siwc/token-sharing-open-source) and the public Responses API. You need an eligible account and plan permission. No OpenAI API key or Codex installation is required. Remove conflicting endpoint, authentication or key overrides. Interactive startup can select another configured billing source. A failed request never switches accounts automatically. Usage may consume included allowance or credits under your [ChatGPT settings](https://chatgpt.com/settings/usage). A default profile also applies to automation, benchmarks, remote tasks and auxiliary model calls. Choose the profile explicitly to keep other workloads on their current default.

- Use `/model` to fetch the latest list, or `/model <ID>` to switch. The official list can differ from Codex. Use `-model <ID>` for one launch.
- Use `vulpine config status` to find account IDs. Use `vulpine config login <account-id>` to renew and `vulpine config logout <account-id>` to sign out. Inside a plan session use `/login`, `/login cancel`, `/status` and `/logout`. Use `/model` to switch between connected providers and accounts.
- Go hosts select `agent.ProviderResponses` and `agent.AuthChatGPT` with `ChatGPTAccount` set to the registration ID and `Model` set to the selected slug. Use the same `Config.UserHome`. Leave `APIKey` and `BaseURL` empty.
- Protect `~/.vulpine/chatgpt/` like a password. Do not share it with other users or untrusted processes. Only profile metadata is stored in settings. Vulpine blocks direct access through built-in file tools and suppresses whole account file dumps from captured commands and log search. Programs running as your OS user can still read your credentials. Vulpine does not screen text you paste or messages supplied by extensions. Keep credentials out of prompts, logs and extension data. If local sign-out cannot confirm revocation, disconnect the app in ChatGPT settings.

### Other providers

Run `vulpine` in a terminal even if you have no model configured. Use `/login` to connect ChatGPT, a preset or a custom endpoint. Select a model if prompted. Your conversation stays open. Use ↑ to recall a blocked message and send it yourself. `/logout` removes a stored login. API keys entered here are masked and stored under `~/.vulpine/credentials/` with only references in `~/.vulpine/settings.json`.

Unless you explicitly specify a connection, the TUI tries your default, other usable profiles and then built-in providers with API key environment variables. Check the displayed provider before sending. Only an explicit global default changes the selection for unattended work. If you use `/logout` in another terminal, the next task on that login requires a new selection. Running Feishu and AgentOps services check their original login before each task. Removing it blocks new tasks using that login. Work already underway keeps its current connection. Signing out of ChatGPT does not interrupt a request in progress. A later request in the same task may require you to sign in again.

You can also use the standalone wizard.

```bash
vulpine config
```

`vulpine config` walks you through choosing a built-in provider preset (OpenAI,
Anthropic, Zhipu, DeepSeek, Moonshot, Qwen, MiniMax, Groq, Mistral, xAI,
OpenRouter, or a local Ollama endpoint) or entering fully custom fields. It
verifies your API key environment variable is set, optionally tests the
connection, and persists the profile. Use `vulpine config list` to show configured
profiles and `vulpine config default <name>` to switch the default.

You can also manage profiles by editing the file directly:

```json
{
  "llm": {
    "default_provider": "primary",
    "providers": {
      "primary": {
        "protocol": "openai",
        "base_url": "https://api.openai.com/v1",
        "model": "gpt-4.1",
        "auth": "api-key",
        "api_key_env": "OPENAI_API_KEY"
      },
      "local": {
        "protocol": "openai",
        "base_url": "http://127.0.0.1:11434/v1",
        "model": "qwen2.5-coder",
        "auth": "none"
      },
      "zhipu": {
        "protocol": "openai",
        "base_url": "https://open.bigmodel.cn/api/coding/paas/v4",
        "model": "glm-4.5-air",
        "auth": "api-key",
        "api_key_env": "ZHIPU_API_KEY"
      }
    }
  }
}
```

Unattended commands resolve CLI flags, `VULPINE_LLM_*`
environment variables, `~/.vulpine/settings.json`, then no default. Missing
required LLM configuration fails with a clear error.

Use `api_key_env` for routine credentials so secrets stay in your shell or
secret manager:

```bash
export OPENAI_API_KEY="your-api-key"
```

Optional retry and timeout settings:

```bash
export VULPINE_LLM_MAX_ATTEMPTS=4
export VULPINE_LLM_RETRY_INITIAL_DELAY=750ms
export VULPINE_LLM_RETRY_MAX_DELAY=8s
export VULPINE_LLM_REQUEST_TIMEOUT=60s
```

### Provider Profiles and Protocols

Use `-llm-provider` to switch among named profiles:

```bash
vulpine exec -llm-provider local "Inspect this project for potential bugs"
```

Use `-protocol` only to override the compatibility adapter for a run:

```bash
vulpine exec -protocol claude -base-url https://api.anthropic.com -model claude-sonnet-4-20250514 -api-key-env ANTHROPIC_API_KEY "Inspect this project for potential bugs"
```

There is no `-provider` flag. In flag position it is reported as an unknown
flag; use `-llm-provider` for profile selection and `-protocol` for
OpenAI/Claude compatibility.

Both modes use the same internal agent messages and tools. The provider adapter translates them into the target protocol:

| Area | OpenAI-compatible protocol | Claude-compatible protocol |
| --- | --- | --- |
| System prompt | Sent as a `system` role message. | Sent through the top-level `system` field. |
| Tool calls | Assistant message includes `tool_calls`; tool results use `tool` role messages. | Assistant content includes `tool_use` blocks; tool results are user messages with `tool_result` blocks. |
| Tool schema | Function parameters are nested under `tools[].function.parameters`. | Input schema is sent as `tools[].input_schema`. |
| Response content | Text and tool calls are separate fields on the assistant message. | Text and tool calls are mixed content blocks and normalized back into vulpine messages. |

## Quick Start

Open any project directory and start the TUI:

```bash
cd /path/to/your/project
vulpine
```

Or specify the project directory explicitly:

```bash
vulpine -C /path/to/your/project
```

Run a one-shot task and print the answer:

```bash
vulpine exec "Inspect the current project for potential bugs"
```

A non-interactive print mode is also available for scripting:

```bash
vulpine -p "Summarize this project's architecture"
```

Read the task from stdin:

```bash
echo "Run the tests and explain any failures" | vulpine exec -
```

## TUI Usage

Inside the TUI:

- `Enter`: send the current message.
- `Shift+Tab`: switch between Default and Formal Plan mode for the next submission.
- `Up` / `Down`: navigate within multiline input; at the beginning or end, switch through input history.
- `PgUp` / `PgDown` or mouse wheel: scroll the conversation.
- Drag over transcript text: copy the selection to the macOS clipboard.
- `Ctrl+F`: focus the right sidebar, then use `Tab`, `Up` / `Down`, `PgUp` / `PgDown`, `Home`, and `End` to browse its boxes.
- `/`: open slash command suggestions.
- `!<command>`: run a local shell command and show the output without sending it to the model.
- `Esc`: cancel the active run.
- `Ctrl+C` twice within two seconds: quit.

Slash commands:

| Command | Description |
| --- | --- |
| `/session` | Show current session paths. |
| `/clear` | Clear the visible transcript. |
| `/new` | Start a fresh session. |
| `/plan` | Enter Formal Plan mode; use `/plan off` to return to Default. |
| `/cancel` | Cancel the active run. |
| `/help` | Show available commands. |
| `/exit` | Quit the TUI. |

## CLI Usage

```bash
vulpine [options] [prompt]       # start the interactive TUI
vulpine exec [options] [prompt]  # run once and print the result
vulpine -p [options] [prompt]    # run once and print the result
vulpine autodev [backlog-path]   # drain the backlog autonomously (SDD pipeline per item)
vulpine config [add|list|default [name]]  # interactively add/list/set-default an LLM provider
vulpine config login [account-id]   # set up a ChatGPT profile or renew an account
vulpine config status               # list local ChatGPT accounts and IDs
vulpine config logout <account-id>  # sign out of one account
vulpine render [options]         # render a built-in TUI scene to a self-contained HTML snapshot
```

Common options:

| Option | Description |
| --- | --- |
| `-C`, `-workdir` | Working directory. Defaults to `.`. |
| `-llm-provider` | Named provider profile from `llm.providers`. |
| `-protocol` | Choose `openai`, `claude` or `openai-responses`. For ChatGPT, run `vulpine config login` and select the saved profile with `-llm-provider`. |
| `-base-url` | API base URL override. |
| `-model` | Model id override. |
| `-auth` | Choose `api-key`, `none` or `chatgpt`. The last requires an account-bound `openai-responses` profile. |
| `-api-key-env` | Environment variable containing the API key. |
| `-api-key` | Direct API key value; prefer `-api-key-env`. |
| `-thinking` | Enable legacy per-turn thinking mode. |
| `-max-turns` | Maximum agent turns. Defaults to unlimited; use a positive value to cap turns. |
| `-c`, `-continue` | Resume the latest CLI session. |
| `-r`, `-session` | Resume a specific session ID. |
| `-new` | Force creation of a new session. |
| `-p`, `-print` | Run once and print the result without TUI. |

Examples:

```bash
vulpine exec "Inspect the code only; do not modify files"
vulpine exec -continue "Fix the bugs found in the previous run"
vulpine exec -session 20260517-192517-a504c5 "Continue this session and summarize the current progress"
vulpine exec -llm-provider local "Add tests for this project"
vulpine exec -llm-provider primary -model gpt-4.1 "Summarize the architecture of this project"
```

### TUI Render Snapshots

`vulpine render` renders a built-in TUI scene to a **self-contained HTML file** so the
rendered layout, colors, and styling can be inspected offline — useful when
changing TUI rendering code. Open the file in any browser: it reproduces the
frame faithfully, including CJK, box-drawing, and symbol glyphs, because the
document embeds the theme palette and the Sarasa Mono SC font. Scenes are
deterministic (fixed size, clock, and spinner).

```bash
vulpine render -list                                    # list available scenes
vulpine render -scene transcript -out transcript.html   # render one built-in scene
vulpine render -scene permission-form -width 100 -height 30 -out perm.html
vulpine render -session 20260807-215427-7b01c4 -out session.html   # replay a real session
vulpine render -session ~/.vulpine/.../sessions/<id> -out session.html
```

| Option | Description |
| --- | --- |
| `-scene` | Built-in scene to render (see `-list`). Defaults to `transcript`. |
| `-session` | Render a real session instead of a scene: a session id, its directory, or a `messages.jsonl` path. |
| `-workdir`, `-C` | Working directory used to resolve a `-session` id. Defaults to `.`. |
| `-out` | Output HTML path. Defaults to `<scene|session>.html`. |
| `-width`, `-height` | Terminal size in cells. Defaults to `120x34`. |
| `-list` | Print available scenes and exit. |

The HTML is fully self-contained (no external fonts or assets), so a browser —
or a headless screenshot tool — renders it exactly, with no dependency on the
host's terminal font. The embedded font is [Sarasa Mono SC](https://github.com/be5invis/Sarasa-Gothic)
(SIL OFL 1.1).

### Autodev (Backlog Autopilot)

`vulpine autodev` (or `/autodev` inside the TUI) autonomously drains a backlog
of requirements: each pending item runs the CodexSpec SDD pipeline in its
own branch + worktree, passes a build/test/gofmt gate, then is committed,
pushed, and turned into a linked GitHub issue + PR — strictly one item at a
time, resumable via a durable state ledger.

#### Quickstart

1. Install the `vulpine` binary (see [Install](#install)) and set your API key
   (see [Configure](#configure)).

2. Autodev publishes its work through your existing git and GitHub CLI
   credentials. Make sure the target project is a git repository and `gh`
   is authenticated:

   ```bash
   gh auth status   # run `gh auth login` first if it fails
   ```

3. Create a `BACKLOG.md` at the repository root. One `##` heading per
   requirement:

   ```markdown
   # Backlog

   ## [feature] Short, action-oriented title

   **Priority**: high
   **Status**: pending
   **Description**: Free-text requirement. Autodev treats this backlog
   item as confirmed input and materializes it into CodexSpec
   requirements.md, so spell out scope, constraints, and what is out of
   scope.
   ```

   `Priority` is `high` / `medium` / `low`; items are processed in
   priority order.

4. Run autodev:

   ```bash
   vulpine autodev                  # uses backlog_file from .vulpine/autodev.yml (default BACKLOG.md)
   vulpine autodev WORK.md          # override the backlog path
   vulpine autodev -C /path/repo    # run against another repository
   ```

For every pending item, autodev creates an `auto/<slug>` branch in an
isolated worktree, drives requirements → spec → plan → tasks →
implementation with CodexSpec review gates, runs the `go build` /
`go test` / `gofmt` gate, then commits, pushes, and opens a linked GitHub
issue + PR (`Closes #N`). Progress is recorded in
`.vulpine/autodev-state.json`: re-running skips `done` items and resumes
interrupted ones from their recorded stage. PRs are never auto-merged —
review stays with you.

Exit codes:

| Code | Meaning |
| --- | --- |
| `0` | Backlog drained. |
| `2` | Precondition failure: not a git repository, or `gh` missing/unauthenticated. |
| `1` | Unexpected error. |

Configuration is optional — every key in `.vulpine/autodev.yml` has a
sensible default. See [docs/autodev.md](docs/autodev.md) for the full
guide and the configuration reference.

## Project Instructions

vulpine loads project-level instructions from:

```text
AGENTS.md
```

Put coding rules, test commands, style constraints, and project-specific guidance there.

Example:

```markdown
# AGENTS.md

## Commands

- Run all tests with `go test ./...`.
- Format Go files with `gofmt -w`.

## Rules

- Do not edit files under `vendor/`.
- Prefer focused edits over whole-file rewrites.
```

## Slash Commands and Skills

vulpine loads project and user slash commands from both native vulpine
directories and Claude Code-compatible directories:

```text
.vulpine/commands/<command>.md
.vulpine/skills/<skill-name>/SKILL.md
.claude/commands/<command>.md
.claude/skills/<skill-name>/SKILL.md
~/.vulpine/commands/<command>.md
~/.vulpine/skills/<skill-name>/SKILL.md
~/.claude/commands/<command>.md
~/.claude/skills/<skill-name>/SKILL.md
```

Project-level commands override user-level commands. At the same level,
`.vulpine` commands override `.claude` commands with the same name.

Reference a skill in your prompt with `$skill-name`:

```bash
vulpine exec "Use $go-refactor to refactor internal/session"
```

`SKILL.md` can include optional frontmatter:

```markdown
---
name: go-refactor
description: Go refactoring guidance for this project
---

Follow the existing package boundaries and preserve public APIs unless asked.
```

## Sessions and Data

Session data is stored outside your project directory:

```text
~/.vulpine/projects/<encoded-workdir>/sessions/<session-id>/
```

Each session can contain multiple runs:

```text
messages.jsonl
session.json
transcript.jsonl
working_memory.md
PLAN.md
TODO.md
runs/<run-id>/run.json
runs/<run-id>/metrics.jsonl
runs/<run-id>/trace.jsonl
```

This means a user can start a task, inspect the answer, and then continue with a follow-up message in the same session.

Formal Plan mode stores the latest submitted proposal in the session's
`PLAN.md`. After approval, the execution checklist is stored in the same
session's `TODO.md`; neither artifact is written to the project root.

## Development

On macOS, run `go run ./cmd/tui-preview` in the checkout you are editing. Press `/`, search for `approval highlight`, and press Enter. Save a style change to rebuild automatically and return to that step. See the [terminal preview guide](docs/tui-preview.md) for controls and the scene inventory.

Clone the repository:

```bash
git clone https://github.com/Zts0hg/vulpine.git
cd vulpine
```

Run tests:

```bash
go test ./...
```

Format Go files:

```bash
gofmt -w ./cmd ./internal
```

Run from source:

```bash
go run ./cmd/vulpine
go run ./cmd/vulpine exec "Inspect the current project"
```

The `vulpine/` directory contains the public Go package. From the repository root, build the CLI in `bin/` and start an interactive session.

```bash
mkdir -p ./bin
go build -trimpath -ldflags="-s -w" -o ./bin/vulpine ./cmd/vulpine
./bin/vulpine
```

Install a dev build (`vulpinedev`):

Build the current branch into a global `vulpinedev` binary that lives alongside the
released `vulpine`, so you can exercise in-development vulpine in any project
directory:

```bash
./scripts/install-vulpinedev.sh                  # installs to /usr/local/bin (may need sudo)
sudo ./scripts/install-vulpinedev.sh             # write to /usr/local/bin without a permission error
PREFIX=~/go/bin ./scripts/install-vulpinedev.sh  # install without sudo (needs ~/go/bin on PATH)
./scripts/install-vulpinedev.sh --check          # run `go test ./...` before building
```

`vulpine` stays the released version; `vulpinedev` tracks the branch you last built —
`git switch feat/x && ./scripts/install-vulpinedev.sh` refreshes it. Start `vulpinedev` and use `/login` to
connect a provider. For the Zhipu preset, you can also set `ZHIPU_API_KEY`.

## License

vulpine is licensed under the GNU Affero General Public License v3.0 or later (`AGPL-3.0-or-later`).

Commercial use is allowed, but modified versions distributed or offered as a network service must remain open source under the same license.

## Release

The GitHub Actions release workflow builds binaries for:

- macOS amd64
- macOS arm64
- Linux amd64
- Linux arm64
- Windows amd64
- Windows arm64

Each release uploads both versioned archives, such as `vulpine_vX.Y.Z_linux_amd64.tar.gz`, and stable latest-download archives, such as `vulpine_linux_amd64.tar.gz`.

To publish the next patch release from the latest remote `main`, run:

```bash
scripts/release-patch.sh --dry-run
scripts/release-patch.sh
```

The script finds the latest `vMAJOR.MINOR.PATCH` tag, increments the patch number, tags `origin/main`, and pushes the new tag. Pushing the tag triggers the release workflow.

To publish a specific version manually, create and push a version tag:

```bash
git tag -a vX.Y.Z -m "vX.Y.Z"
git push origin vX.Y.Z
```

### MCP 接入

支持 Playwright 等 MCP 工具、截图模型输入和用户/项目配置。参见 [MCP 配置与使用](docs/mcp.md)。
