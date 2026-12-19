# Confirmed requirements for the Vulpine TUI development preview

**Feature ID** `2026-1219-0920s0`
**Status** Confirmed
**Last confirmed** 2026-12-19 (Asia/Singapore)

Only confirmed entries authorize downstream scope. The confirmation log records the decision that binds all ten entries.

## Needs

### NEED-001 — One launch for the editing session

- **Status**: confirmed
- **Statement**: Run `go run ./cmd/tui-preview` once from the Vulpine source workspace being edited. Saving source changes automatically updates the same preview without manual packaging, installation, relaunch or repeating navigation.
- **User Evidence**: “我不希望每次调整一个地方就打包重启来看效果” and the selection of the independent Go command.

### NEED-002 — Faithful terminal output and interactions

- **Status**: confirmed
- **Statement**: Run the actual Vulpine TUI in the developer's terminal, sharing the shipped rendering and interaction code. Supply example data and simulate external outcomes. Compare layout, wrapping, color, focus and interaction changes with ordinary use under equivalent terminal conditions, data, dimensions and theme. Never implement a second interface to approximate the result.
- **User Evidence**: “实际渲染效果要尽可能跟实施代码之后tui真实效果保持一致。”

### NEED-003 — Coverage by visually distinct state

- **Status**: confirmed
- **Statement**: Provide a discoverable inventory of the current TUI's main screens and visibly distinct states. Identify replayable entries. Cover start and model connections, conversation and Markdown, streaming, tool calls, editor and completion, selections, sidebar, bottom status, permissions and approvals, plans, questions, effort level and rewind. Include representative selection, waiting, failure and cancellation states where applicable.
- **User Evidence**: “覆盖现有 TUI 全部主要界面和有明显视觉差异的状态。按界面列清单，标出哪些能回放，不穷举所有参数组合”。

### NEED-004 — Direct access and replay

- **Status**: confirmed
- **Statement**: Jump directly to a selected preset state. Use the real interaction logic to reach and replay steps. Allow automatic play, pause, forward, backward and restart so a developer can inspect transitions without manually performing each action.
- **User Evidence**: “至于是否是我手动操作让状态显示的并不重要” and explicit selection of direct access and stepwise or automatic replay.

### NEED-005 — Inspect without changing the available space

- **Status**: confirmed
- **Statement**: Open a temporary searchable menu by shortcut. Show the current terminal dimensions in it. Hide the menu after selection, leaving all available rows and columns to Vulpine. Follow the actual terminal or pane dimensions when they change. Start with product defaults and support temporary changes to built-in themes and status line examples.
- **User Evidence**: “跟随真实分屏，临时菜单里显示当前尺寸” and “默认用产品初始设置，可以临时切换内置主题和状态栏示例，不读取个人配置”。

## Constraints

### CON-001 — Isolated instances

- **Status**: confirmed
- **Statement**: Isolate preview instances from each other, installed commands, normal application windows and actual user work. Do not read personal application settings, credentials, accounts or sessions. Do not log in, make billable requests, run real business tools or modify the user's tmux layout. Keep generated data and simulated operations isolated.
- **User Evidence**: Concern about normal windows and explicit confirmation of instance isolation.

### CON-002 — macOS first

- **Status**: confirmed
- **Statement**: Support macOS terminals for this release of the developer tool. Exercise split, zoom, restore and resize in tmux as acceptance examples. The developer can use the preview without tmux.
- **User Evidence**: “先只支持 macOS 终端，tmux 用作常见分屏验收例子”。

## Decisions

### DEC-001 — Independent development command

- **Status**: confirmed
- **Decision**: Use `go run ./cmd/tui-preview` and share the actual TUI. Keep preview controls out of the released CLI. Preserve existing `vulpine`, `vulpinedev` and `vulpine render` behavior.
- **Reason**: Developers can work from source without maintaining a second rendering implementation or installing a development binary.
- **User Evidence**: “确定，使用独立的 go run ./cmd/tui-preview”。

### DEC-002 — Save, refresh and recover

- **Status**: confirmed
- **Decision**: Allow background compilation and replacement of the preview process. The latest save wins. Restore the chosen scene, step and appearance, paused for inspection. On build failure keep the last usable display, report the failure and recover automatically after correction. If replay can no longer reach a step, show where and why it stopped and preserve the actual result.
- **User Evidence**: Explicit confirmation of DEC-002 in the final summary.
- **Confirmed build strategy**: For preview-owned builds, compile a private snapshot of the checkout's source, module inputs and embedded resources. Recheck the relevant inputs before displaying a result. Accept the cost of extra temporary storage and copying. Measure warm refresh again. This supplements the original save and recovery decision.

## Out of scope

### OUT-001 — Developer preview boundaries

- **Status**: confirmed
- **Statement**: Exclude the product redesign itself, unrestricted manual TUI interaction, virtual terminal dimensions, exhaustive parameter combinations, and live replacement in real work sessions. The first release does not target Linux or Windows preview.
- **User Evidence**: The confirmed summary and the decision to inspect representative states through replay.

## Prior decisions and applicability

- [TUI compatibility](../2026-0709-2113sj-tui-interaction-compatibility/requirements.md) establishes existing themes, status line, Markdown and selection behavior. These remain the reference for presentation.
- [Snapshot rendering](../2026-0807-175737-tui-render-snapshot/requirements.md) DEC-007 through DEC-010 establish fixed-palette, embedded-font HTML exports and optional session rendering. The development preview uses the actual terminal and example data. The export command remains available separately.
- [TUI onboarding](../2026-1218-012745-tui-llm-onboarding/requirements.md) supplies the existing model setup, draft recovery and account-selection states. Simulate their external effects.
- [Package boundaries](../../profile/decisions/D-2026-0808-17255q-1.md) and [application entry points](../../profile/decisions/D-2026-0808-17255q-4.md) inform the choice to reuse the presentation layer and keep the developer command independent.

## Open questions

None. No open IDs block specification generation.

## Superseded entries

None. The proposed CLI flags were discarded during discovery before confirmation.

## Confirmation log

### 2026-12-19 10:12 +08:00

- **Summary presented**: Source-only launch, real terminal fidelity, state coverage and replay, hidden controls, actual dimensions, temporary preferences, isolation, macOS scope, automatic recovery and explicit exclusions.
- **User confirmation**: “确认全部内容，按项目的自动流程继续推进”。
- **Entries confirmed**: NEED-001, NEED-002, NEED-003, NEED-004, NEED-005, CON-001, CON-002, DEC-001, DEC-002, OUT-001.

### 2026-12-19 13:54 +08:00

- **Summary presented**: A transient package file or workspace descriptor can change a live build. Unrelated directory traffic can also invalidate every attempt with a linked input. A per-build source snapshot isolates the compiler from both changes, at a cost in temporary storage and copy time.
- **User confirmation**: “同意改为从独立源码快照编译，按新方案继续实现并重新验收”。
- **Entry supplemented**: DEC-002. All other entries retain their original meaning.
