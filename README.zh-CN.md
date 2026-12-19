<p align="center">
  <img src="assets/banner.png" alt="vulpine" width="100%">
</p>

<p align="center">
  <a href="README.md">English</a> | <b>简体中文</b> | <a href="README.zh-TW.md">繁體中文</a> | <a href="README.ja.md">日本語</a>
</p>

<p align="center">
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.25+-00ADD8?style=for-the-badge&logo=go" alt="Go"></a>
  <a href="https://opensource.org/licenses/AGPL-3.0"><img src="https://img.shields.io/badge/License-AGPL--3.0-blue?style=for-the-badge" alt="License"></a>
</p>

vulpine 是一个基于 Go 语言的 AI 编程助手。它可在终端中运行，能够读取当前项目、调用本地工具、在多次运行中保留会话历史记录，并提供丰富的交互式终端用户界面（TUI）体验。

默认命令为 `vulpine`。

## 功能特性

- 交互式 TUI：在项目目录下运行 `vulpine` 即可进入持续对话模式。
- 单次命令行模式：使用 `vulpine exec` 或 `vulpine -p` 快速执行单个任务。
- 会话连续性：多次运行共享同一个会话和完整的消息历史记录。
- 项目指令：自动加载当前工作区中的 `AGENTS.md` 作为项目指引。
- 技能与斜杠命令：支持加载 `.vulpine/` 目录下的原生命令，也兼容 `.claude/` 目录下的 Claude Code 格式。
- 正式计划模式：在实施前显式生成、修订并审批方案，计划与执行清单仅保存在当前会话中。
- 工具执行：支持文件读写、模糊编辑、Bash 命令执行，以及委托子 Agent 任务。
- 本地追踪数据：在 `~/.vulpine` 目录下保存会话记录、性能指标、调用链追踪和运行元数据。

## 安装

### 推荐方式：一行命令安装

在 macOS 或 Linux 上，可使用以下命令安装最新版本：

```sh
curl -fsSL https://github.com/Zts0hg/vulpine/releases/latest/download/install.sh | sh
```

安装脚本会自动检测操作系统与架构、校验下载的压缩包，并在无需 `sudo` 的
情况下将 `vulpine` 安装到 `~/.local/bin/vulpine`。如有需要，它还会将该目录添加到
Shell 的 `PATH` 中。

如需安装指定版本，请在[发布页](https://github.com/Zts0hg/vulpine/releases)选择包含当前平台 `vulpine_*` 压缩包及对应 `.sha256` 校验文件的版本，将下方示例中的 `vX.Y.Z` 替换为该版本的标签。

```sh
tag=vX.Y.Z
curl -fsSL https://github.com/Zts0hg/vulpine/releases/latest/download/install.sh | sh -s -- --version "$tag"
```

安装到自定义目录：

```sh
curl -fsSL https://github.com/Zts0hg/vulpine/releases/latest/download/install.sh | sh -s -- --install-dir "$HOME/bin"
```

安装但不修改 Shell 配置文件中的 `PATH`：

```sh
curl -fsSL https://github.com/Zts0hg/vulpine/releases/latest/download/install.sh | sh -s -- --no-modify-path
```

在管道中使用环境变量时，必须将变量绑定到右侧的 `sh` 进程。把变量写在
`curl` 前只会传递给 `curl`，安装脚本无法读取：

```sh
tag=vX.Y.Z
curl -fsSL https://github.com/Zts0hg/vulpine/releases/latest/download/install.sh | VULPINE_VERSION="$tag" VULPINE_INSTALL_DIR="$HOME/bin" VULPINE_NO_MODIFY_PATH=1 sh
```

对应的环境变量为 `VULPINE_VERSION`、`VULPINE_INSTALL_DIR` 和
`VULPINE_NO_MODIFY_PATH`。命令行参数的优先级高于环境变量。

### 手工安装 Release 二进制文件

从以下地址下载适用于你平台的二进制文件：

```text
https://github.com/Zts0hg/vulpine/releases
```

macOS Apple Silicon：

```bash
curl -fL https://github.com/Zts0hg/vulpine/releases/latest/download/vulpine_darwin_arm64.tar.gz | tar xz
chmod +x vulpine
sudo mv vulpine /usr/local/bin/vulpine
```

macOS Intel：

```bash
curl -fL https://github.com/Zts0hg/vulpine/releases/latest/download/vulpine_darwin_amd64.tar.gz | tar xz
chmod +x vulpine
sudo mv vulpine /usr/local/bin/vulpine
```

Linux amd64：

```bash
curl -fL https://github.com/Zts0hg/vulpine/releases/latest/download/vulpine_linux_amd64.tar.gz | tar xz
chmod +x vulpine
sudo mv vulpine /usr/local/bin/vulpine
```

Linux arm64：

```bash
curl -fL https://github.com/Zts0hg/vulpine/releases/latest/download/vulpine_linux_arm64.tar.gz | tar xz
chmod +x vulpine
sudo mv vulpine /usr/local/bin/vulpine
```

Windows 用户可以从发布页面下载以下压缩包：

- `vulpine_windows_amd64.zip`
- `vulpine_windows_arm64.zip`

解压后将 `vulpine.exe` 所在目录添加到 `PATH` 环境变量中。

在 macOS 上，如果 Gatekeeper 阻止了下载的二进制文件运行，可以移除隔离标记：

```bash
xattr -d com.apple.quarantine /usr/local/bin/vulpine
```

### 从源码编译安装

需要 Go 1.25 或更高版本。

```bash
go install github.com/Zts0hg/vulpine/cmd/vulpine@latest
```

确保 `$GOPATH/bin` 已加入 `PATH` 环境变量。

## 配置

### 使用 ChatGPT 套餐

在本机交互终端运行 `vulpine config login`，在同一台电脑上打开登录链接，允许 Vulpine 使用套餐额度，然后选择模型和配置名称。可跳过连接测试，执行测试会发送一次真实的模型请求。如果保留建议的配置名，可以这样启动：

```bash
vulpine -llm-provider chatgpt
vulpine exec -llm-provider chatgpt "概括这个项目的结构"
```

Vulpine 使用 [OpenAI 官方开源授权](https://developers.openai.com/siwc/token-sharing-open-source)和公开的 Responses API。账号需要具备相应权限，无需 API Key 或安装 Codex。请移除与订阅配置冲突的地址、认证和密钥覆盖项。交互启动时可能自动选择其他计费来源。请求失败后不会换账号重试。请求可能消耗套餐额度或已获准使用的积分，详见 [ChatGPT 用量设置](https://chatgpt.com/settings/usage)。将它设为默认配置后，自动化、基准测试、远程任务和后台模型请求也可能使用额度。只想用于特定任务时，启动时显式选择配置即可。

- `/model` 拉取最新目录，`/model <ID>` 切换模型。可用模型由官方接口决定，可能与 Codex 不同。`-model <ID>` 只覆盖本次启动。
- 用 `vulpine config status` 查看账号 ID，`vulpine config login <账号 ID>` 重新授权，`vulpine config logout <账号 ID>` 退出。使用订阅配置的会话支持 `/login`、`/login cancel`、`/status` 和 `/logout`。使用 `/model` 可在界面内切换已连接的账号和服务商。
- Go 宿主使用 `agent.ProviderResponses` 和 `agent.AuthChatGPT`，把注册 ID 填入 `ChatGPTAccount`，将模型 ID 填入 `Model`，使用相同的 `Config.UserHome`。保持 `APIKey` 与 `BaseURL` 为空。
- 请像保护密码一样保护 `~/.vulpine/chatgpt/`，避免其他用户和不可信进程访问。设置文件只记录订阅配置及引用。Vulpine 会阻止内置文件工具直接读取凭据文件，也会在命令输出和日志搜索结果中拦截整份凭据文件。同一系统用户运行的程序仍可读取凭据。Vulpine 不检查你粘贴的文本或扩展自行提供的消息，请勿将凭据放入提示词、日志或扩展数据。若本地退出时无法确认远程撤销，请在 ChatGPT 设置中断开连接。

### 其他提供商

首次安装后直接运行 `vulpine`。输入 `/login` 连接 ChatGPT、内置服务商或自定义网关。根据提示选择模型后，即可在原会话中发送消息。未配置时尝试发送的文字可按 ↑ 找回，需自行重新发送。用 `/logout` 移除登录凭据。界面会遮蔽输入的 API Key，并将它保存在仅当前用户可访问的 `~/.vulpine/credentials/` 中。`~/.vulpine/settings.json` 只保存引用。

启动时没有显式指定连接，TUI 会依次尝试默认配置、其他可用配置、已设置密钥环境变量的内置服务商。发送前请确认界面显示的服务商和模型。只有明确选择设为全局默认，才会影响自动任务的默认选择。在另一个终端执行 `/logout` 后，下次使用该登录时需要重新选模或登录。飞书和 AgentOps 服务会在每个新任务开始前检查原登录。移除登录会阻止依赖它的新任务，进行中的任务继续使用原连接。退出 ChatGPT 登录不会中断已发出的请求。同一任务再次发起请求时，可能需要重新登录。

你也可以使用独立配置向导。

```bash
vulpine config
```

`vulpine config` 会引导你从内置预设（OpenAI、Anthropic、Zhipu、DeepSeek、
Moonshot、Qwen、MiniMax、Groq、Mistral、xAI、OpenRouter，或本地 Ollama）
中选择，或填写完全自定义的字段；它会校验 API Key 环境变量是否已设置，
可选地测试连接，并持久化 profile。用 `vulpine config list` 查看已配置的
profile，用 `vulpine config default <名称>` 切换默认 provider。

你也可以直接编辑该文件：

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

配置优先级为：CLI flags、`VULPINE_LLM_*` 环境变量、
`~/.vulpine/settings.json`，最后没有内置默认值。非交互命令缺少必要配置时会明确报错并退出。

常规使用建议通过 `api_key_env` 引用密钥，避免把密钥写入项目文件：

```bash
export OPENAI_API_KEY="your-api-key"
```

可选的重试与超时配置：

```bash
export VULPINE_LLM_MAX_ATTEMPTS=4
export VULPINE_LLM_RETRY_INITIAL_DELAY=750ms
export VULPINE_LLM_RETRY_MAX_DELAY=8s
export VULPINE_LLM_REQUEST_TIMEOUT=60s
```

### Provider Profile 与协议

使用 `-llm-provider` 在已命名的 profile 之间切换：

```bash
vulpine exec -llm-provider local "检查这个项目有没有潜在的 bug"
```

使用 `-protocol` 仅覆盖本次运行使用的 OpenAI/Claude 兼容协议：

```bash
vulpine exec -protocol claude -base-url https://api.anthropic.com -model claude-sonnet-4-20250514 -api-key-env ANTHROPIC_API_KEY "检查这个项目有没有潜在的 bug"
```

vulpine 没有 `-provider` 参数。它出现在 flag 位置时会被当作未知 flag；
请选择 `-llm-provider` 切换 provider profile，或用 `-protocol` 指定
OpenAI/Claude 兼容协议。

两种协议模式下，内部的 Agent 消息和工具调用完全相同，区别仅在于提供商适配器将消息转换为目标协议的格式：

| 方面 | OpenAI 兼容协议 | Claude 兼容协议 |
| --- | --- | --- |
| 系统提示词 | 以 `system` 角色消息的形式发送。 | 通过顶层的 `system` 字段发送。 |
| 工具调用 | 助手消息中包含 `tool_calls` 字段；工具结果以 `tool` 角色消息返回。 | 助手消息内容中包含 `tool_use` 块；工具结果以用户消息中的 `tool_result` 块返回。 |
| 工具 Schema | 函数参数嵌套在 `tools[].function.parameters` 中。 | 输入 Schema 通过 `tools[].input_schema` 字段发送。 |
| 响应内容 | 文本和工具调用分属助手消息的不同字段。 | 文本和工具调用混合在内容块中，再由框架统一转换为 vulpine 消息格式。 |

## 快速开始

进入任意项目目录，启动 TUI：

```bash
cd /path/to/your/project
vulpine
```

也可以直接指定项目路径：

```bash
vulpine -C /path/to/your/project
```

执行单次任务并输出结果：

```bash
vulpine exec "检查当前项目是否存在潜在问题"
```

也支持无交互的打印模式，方便在脚本中使用：

```bash
vulpine -p "总结一下这个项目的架构"
```

从标准输入读取任务：

```bash
echo "跑一下测试，说明哪些用例失败了" | vulpine exec -
```

## TUI 操作指南

TUI 中的快捷键与操作：

- `Enter`：发送当前消息。
- `Shift+Tab`：为下一次提交在 Default 与正式计划模式之间切换。
- `Up` / `Down`：在多行输入中上下移动光标；光标位于首行或末行时，切换浏览历史输入。
- `PgUp` / `PgDown` 或鼠标滚轮：上下滚动对话内容。
- 拖选对话文本：将选中内容复制到 macOS 剪贴板。
- `Ctrl+F`：聚焦右侧边栏，之后可用 `Tab`、`Up` / `Down`、`PgUp` / `PgDown`、`Home`、`End` 浏览边栏内容。
- `/`：弹出斜杠命令列表。
- `!<命令>`：执行本地 shell 命令并显示输出，不发送给模型。
- `Esc`：取消当前正在执行的任务。
- 两秒内连按两次 `Ctrl+C`：退出程序。

斜杠命令一览：

| 命令 | 说明 |
| --- | --- |
| `/session` | 显示当前会话的文件路径。 |
| `/clear` | 清空当前显示的对话内容。 |
| `/new` | 新建一个会话。 |
| `/plan` | 进入正式计划模式；使用 `/plan off` 返回 Default。 |
| `/cancel` | 取消当前正在执行的任务。 |
| `/help` | 显示可用命令列表。 |
| `/exit` | 退出 TUI。 |

## 命令行用法

```bash
vulpine [选项] [提示词]       # 启动交互式 TUI
vulpine exec [选项] [提示词]  # 执行单次任务并输出结果
vulpine -p [选项] [提示词]    # 执行单次任务并输出结果
vulpine config login [account-id]   # 创建 ChatGPT 配置或重新授权指定账号
vulpine config status               # 查看本地 ChatGPT 账号及 ID
vulpine config logout <account-id>  # 退出指定账号
```

常用选项：

| 选项 | 说明 |
| --- | --- |
| `-C`、`-workdir` | 工作目录，默认为当前目录（`.`）。 |
| `-llm-provider` | 从 `llm.providers` 中选择命名 provider profile。 |
| `-protocol` | 可选 `openai`、`claude` 或 `openai-responses`。使用 ChatGPT 时，先运行 `vulpine config login`，再用 `-llm-provider` 选择保存的配置。 |
| `-base-url` | API base URL 覆盖。 |
| `-model` | 模型 id 覆盖。 |
| `-auth` | 可选 `api-key`、`none` 或 `chatgpt`。使用 `chatgpt` 需要已绑定账号的 `openai-responses` 配置。 |
| `-api-key-env` | 保存 API key 的环境变量名。 |
| `-api-key` | 直接传入 API key；常规使用优先选择 `-api-key-env`。 |
| `-thinking` | 使用旧版的逐轮思考模式。 |
| `-max-turns` | Agent 最大执行轮次。默认不限制；设为正整数可限制轮次。 |
| `-c`、`-continue` | 继续上一次的 CLI 会话。 |
| `-r`、`-session` | 恢复指定 ID 的会话。 |
| `-new` | 强制创建新会话。 |
| `-p`、`-print` | 执行单次任务并输出结果，不启动 TUI。 |

示例：

```bash
vulpine exec "只检查代码，不要修改文件"
vulpine exec -continue "修复上一轮发现的问题"
vulpine exec -session 20260517-192517-a504c5 "继续这个会话，总结一下当前进展"
vulpine exec -llm-provider local "给这个项目补充测试"
vulpine exec -llm-provider primary -model gpt-4.1 "总结一下这个项目的架构"
```

## 项目指令

vulpine 会从项目根目录的以下文件中加载项目级指令：

```text
AGENTS.md
```

你可以在其中编写编码规范、测试命令、风格约束等项目相关的指导内容。

示例：

```markdown
# AGENTS.md

## Commands

- Run all tests with `go test ./...`.
- Format Go files with `gofmt -w`.

## Rules

- Do not edit files under `vendor/`.
- Prefer focused edits over whole-file rewrites.
```

## 斜杠命令与技能

vulpine 会从 vulpine 原生目录和 Claude Code 兼容目录中加载项目级与用户级的斜杠命令：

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

项目级命令优先于用户级命令。在同一级别下，`.vulpine` 中的命令优先于同名 `.claude` 命令。

在提示词中通过 `$技能名` 来引用技能：

```bash
vulpine exec "Use $go-refactor to refactor internal/session"
```

`SKILL.md` 支持在开头添加可选的 frontmatter 元数据：

```markdown
---
name: go-refactor
description: Go refactoring guidance for this project
---

Follow the existing package boundaries and preserve public APIs unless asked.
```

## 会话与数据

会话数据保存在项目目录之外：

```text
~/.vulpine/projects/<encoded-workdir>/sessions/<session-id>/
```

每个会话可以包含多次运行记录：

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

这意味着你可以先启动一个任务、查看结果，然后在同一个会话中继续对话。

正式计划模式会将最近一次提交的方案保存在当前会话的 `PLAN.md` 中。方案批准后，执行清单保存在同一会话的 `TODO.md` 中；这两个文件都不会写入项目根目录。

## 开发

在 macOS 上，进入正在编辑的源码目录，运行一次 `go run ./cmd/tui-preview`。按 `/` 搜索 `approval highlight`，回车即可查看审批的第二个选项。保存样式修改后会自动编译，回到同一步并暂停。用左右键逐步查看，空格播放或暂停，按 `q` 退出。详见[终端预览指南和场景清单](docs/tui-preview.md)。

克隆仓库：

```bash
git clone https://github.com/Zts0hg/vulpine.git
cd vulpine
```

运行测试：

```bash
go test ./...
```

格式化代码：

```bash
gofmt -w ./cmd ./internal
```

从源码直接运行：

```bash
go run ./cmd/vulpine
go run ./cmd/vulpine exec "检查一下当前项目"
```

`vulpine/` 目录存放公开的 Go 包。在仓库根目录运行以下命令，将命令行程序编译到 `bin/` 目录并启动交互会话。

```bash
mkdir -p ./bin
go build -trimpath -ldflags="-s -w" -o ./bin/vulpine ./cmd/vulpine
./bin/vulpine
```

安装开发版（`vulpinedev`）：

把当前分支编译成一个全局可用的 `vulpinedev` 二进制，与正式发布的 `vulpine` 并存，这样就能在任意项目目录中运行开发中的 vulpine 进行测试：

```bash
./scripts/install-vulpinedev.sh                  # 安装到 /usr/local/bin（可能需要 sudo）
sudo ./scripts/install-vulpinedev.sh             # 写入 /usr/local/bin，避免权限错误
PREFIX=~/go/bin ./scripts/install-vulpinedev.sh  # 免 sudo 安装（需要 ~/go/bin 在 PATH 中）
./scripts/install-vulpinedev.sh --check          # 编译前先运行 `go test ./...`
```

`vulpine` 仍是正式发布版；`vulpinedev` 跟随你最近编译的分支 —— `git switch feat/x && ./scripts/install-vulpinedev.sh` 即可刷新。启动 `vulpinedev` 后，用 `/login` 连接服务商。使用智谱预设时，也可以设置 `ZHIPU_API_KEY`。

## 许可证

vulpine 采用 GNU Affero General Public License v3.0 或更高版本（`AGPL-3.0-or-later`）授权。

允许商业使用，但如果以网络服务的形式分发或提供修改版本，必须在相同许可证下开源。

## 发布

GitHub Actions 发布工作流会为以下平台构建二进制文件：

- macOS amd64
- macOS arm64
- Linux amd64
- Linux arm64
- Windows amd64
- Windows arm64

每次发布会同时上传带版本号的压缩包（如 `vulpine_vX.Y.Z_linux_amd64.tar.gz`）和固定名称的最新版压缩包（如 `vulpine_linux_amd64.tar.gz`）。

如果要基于最新的远程 `main` 分支发布下一个补丁版本：

```bash
scripts/release-patch.sh --dry-run
scripts/release-patch.sh
```

该脚本会找到最新的 `vMAJOR.MINOR.PATCH` 标签，自动递增补丁版本号，为 `origin/main` 打上新标签并推送。推送标签后会自动触发发布工作流。

如果需要手动发布指定版本，可以创建并推送版本标签：

```bash
git tag -a vX.Y.Z -m "vX.Y.Z"
git push origin vX.Y.Z
```
