# ChatGPT plan integration code review

## Current review status

**[Round 27](#round-27) passed the complete review** with zero P0–P3 findings, no outstanding checks and no pending decisions. The review covers the subscription feature and the CodexSpec update in its Git history. The implementation record maps [scenarios to tests](implementation.md#scenario-map) and describes the [final verification and limits](implementation.md#final-checks).

| Topic | Where to look |
|---|---|
| Account binding, configuration, model calls and project tools | [Initial review](#round-1) and [early fixes](implementation.md#repair-1) |
| Withdrawn checks for external diagnostics | [Historical review](#round-6) through [scope correction](implementation.md#repair-14) |
| Credential files, ordinary input and extension messages | [File format](implementation.md#repair-16) and [confirmed scope](implementation.md#repair-17) |
| Model identity, selection and cancellation | [Catalog recovery](implementation.md#repair-18) and [interrupted responses](implementation.md#repair-20) |
| Default profiles, rate limits and outages | [Existing defaults and service errors](implementation.md#repair-23) |
| Missing optional project files | [Prompt assembly and links](implementation.md#repair-25) |

The reports below preserve the target and [requirements](requirements.md) in effect at each review. The links under each report lead to the disposition of each finding, including any later change in scope.

## Review rounds

<a id="round-1"></a>
### Round 1 — Complete feature review

[Initial implementation](implementation.md#initial) · [Next review](#round-2). The primary reviewer and the authorization and filesystem specialists reviewed the default target. The original verdict and all twelve follow-up obligations are retained.

#### Formal report

##### Verdict

**FAIL** — 1 项 P1、10 项 P2、1 项 P3，未发现 P0。工具可能把用户凭据带入模型请求。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 与共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无单独提交、父提交选择或附加焦点。
- 显式功能目录 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:b5b41d28c620c6e32a33eb6d42f8f8ca47eca10c02801daf714e11df63221250，本轮 complete，decided_by=reviewer。记录位于 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-b5b41d28c620c6e32a33eb6d42f8f8ca47eca10c02801daf714e11df63221250。
- 清单 69 项，已提交 13、暂存 0、未暂存 18、未跟踪 38。采用 codexspec-process-records-v1，仅排除另行验证的 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 主审与授权、文件系统两名专项均为独立上下文。OAuth、浏览器、路径和 Git 锁触发授权、进程、文件系统、敏感信息及并发风险。配置、凭据和请求触发解析、持久化、网络、公开接口与构建兼容性检查。
- COMMON、CHANGE 和索引已核对。LOG、BUS 检查归一化、用量和账号归属，SEC、CON 检查密钥和锁，ROB、PER 检查错误、事件大小和压缩，MAI 检查可维护性。LANG-GO、LANG-PYTHON、LANG-SHELL 用于请求、索引助手和清单解析。适用检查均完成。
- 已审查 66 项，安装清单经工具验证 1 项，另行验证 2 项。账号、配置选择、终端交互、模型调用、工具和文档六组合同均已追踪。各项都完成了同类路径检查。

##### Findings

- [F-001][P1] internal/chatgpt/plain.go:6 — 内置工具可读取账号库。主目录作为工作区时，read_file 可读同用户明文文件，令牌可能进入模型、会话或工具观察记录。RC-1 涉及 internal/tools/read_file.go:71, internal/registryexec/adapter.go:58, internal/engine/target.go:574, internal/automemory/extraction.go:64, internal/autodev/composition_values.go:19。核对前台、嵌入、自动记忆和文件提示。Unix 文件权限不能隔离同用户内置工具。Windows 使用 DPAPI。
- [F-002][P2] internal/settings/settings.go:434 — 同名配置覆盖保留了失效字段。在订阅和普通配置间切换时合并函数忽略空值，保存后因地址、密钥或注册 ID 冲突而无法加载。RC-2 涉及 internal/configcmd/wizard.go:82, internal/settings/settings.go:441, internal/llmconfig/config.go:157。对比两种覆盖方向、新建与只改模型。
- [F-003][P2] internal/chatgpt/session.go:69 — 永久续期错误未清理。除 HTTP 400 invalid_grant 外的令牌失效码保留了原注册代次，过期授权仍显示有效且会反复重试。RC-3 涉及 internal/chatgpt/session.go:95, internal/chatgpt/store.go:63, internal/chatgpt/store_test.go:141。对照登录、登出、丢失 scope 和官方终止错误，目录和推理共用相同路径。
- [F-004][P2] internal/provider/responses.go:237 — 缓存输入重复计数。已包含缓存的总输入和缓存子集同时作为可相加字段返回，42 输入、10 缓存和 3 输出被计为 55，提前触发压缩。RC-4 涉及 internal/compaction/estimator.go:83, internal/runtimecompaction/adapter.go:69, cmd/fox/tui_runtime.go:1104。对照两种旧提供商、上下文估算和用量显示。
- [F-005][P2] internal/chatgpt/api.go:105 — 上下文超长信号丢失。HTTP 400 context_length_exceeded 被改写为普通错误，现有响应式压缩不会触发。RC-5 涉及 internal/provider/errors.go:12, internal/provider/images.go:19, internal/modelinvoke/invoker.go:63, internal/engine/target.go:443。对照两个工厂、HTTP、SSE、认证、图片和长度错误。输出后不得重放。
- [F-006][P2] internal/chatgpt/api.go:118 — 图片能力拒绝无法识别。明确不支持图片的 400 被改写成一般拒绝，自动模式无法提示并保留截图后继续文本任务。RC-5 涉及 internal/modelinvoke/invoker.go:67。图片自动恢复分支需要类别和状态。
- [F-007][P2] internal/provider/responses.go:145 — 工具项状态未校验。外层已完成，函数项明确为 incomplete 或 in_progress，不完整调用可能执行。RC-7 涉及 internal/provider/responses.go:219, internal/engine/target.go:489, internal/toolexec/executor.go:117。核对流式与聚合共用的完成分支。旧畸形样例在外层提前退出。
- [F-008][P2] internal/configcmd/wizard.go:334 — 默认用量告知可遗漏。用户指定带空格的 ID 或大小写不同的认证值，默认配置生效但未提示远程和自动任务成本。RC-8 涉及 internal/configcmd/wizard.go:303, internal/settings/settings.go:241, internal/llmconfig/config.go:146。比较新建、列表、直接命令和菜单路径。主审定 P3，授权专项定 P2，按可能影响计费的 P2 处理。
- [F-009][P2] .codexspec/scripts/review-context.sh:504 — 特殊文件名被当作 grep 参数。工作区根目录文件名以短横线开头，可能等待输入、误判或污染清单。RC-9 涉及 .codexspec/scripts/review-context.sh:544, .codexspec/scripts/review-context.sh:563。主审定 P3，工具专项定 P2。选项式名称能使整个解析失败，按 P2 处理。提交选择器使用临时绝对路径。
- [F-010][P3] .codexspec/scripts/commit-staged-helper.py:809 — 不支持硬链接的卷上自动提炼失败。支持排他创建及重命名的非 Windows Git 卷拒绝 link，两个辅助脚本都无法发布自动知识提交。RC-10 涉及 .claude/commands/codexspec/commit-staged-helper.py:809, .codexspec/scripts/commit-staged-helper.py:867。工具专项模拟 ENOTSUP，对比两个副本、原实现、委托入口及 Windows 重命名分支。
- [F-011][P2] internal/tui/chatgpt.go:40 — 取消退出丢失撤销提示。撤销过程中取消后终端抛弃异步结果，本地已清理但用户看不到远程断开指引。RC-11 涉及 internal/tui/chatgpt.go:87, internal/chatgpt/session.go:142。授权专项对照命令行退出和其他异步操作。
- [F-012][P2] cmd/fox/main.go:139 — 旧账号选择覆盖新账号模型。模型列表打开后其他进程重新绑定同名配置，账号 A 验证过的选择写入账号 B。RC-12 涉及 cmd/fox/chatgpt.go:39, internal/tui/chatgpt.go:108, internal/settings/settings.go:193。授权专项追踪手动输入与选择器到同一保存回调，序号只保护本地操作。

###### Maintenance Suggestions

- [M-001] cmd/agentops/chatgpt_test.go:12 — 该入口和 cmd/feishu/chatgpt_test.go:12、cmd/bench/chatgpt_test.go:13、cmd/fox/chatgpt_test.go:14 重复创建临时目录及断言。提取内部测试夹具能统一校验，保留各入口自己的组装、隔离目录和公开行为。

##### Requirements Coverage

complete。复核全部 10 条确认记录、REQ-001 至 REQ-007、两个 NFR 和历史图片及压缩合同。实现偏差见发现。早期 0519 模型选择仅有旧规格，未推定原始确认。

##### Verification Summary

主审在选定工作树只读运行 go test ./...、go vet ./...、sh scripts/check-package-tests.sh、gofmt -l cmd internal benchmarks agent、git diff --check、bash -n .codexspec/scripts/review-context.sh 和 11 包相关用例，均退出 0。首次 go test -race ./... 出现四处扩展启动超时，无竞态报告。go test -race -p 1 ./... 及默认并发复测均通过。Windows、Linux 和 Plan 9 amd64 账号包交叉编译通过。授权专项用 python3 -B -c 两次追踪数据与错误分支。工具专项通过 python -I -S -B 在内存比较两份助手及 12 个安装摘要，Bash 函数用例复现 F-009。修正模拟关闭行为后，20 个内存分支及旧版对照复现 F-010。检查前后 Git 状态及内容摘要一致。未调用真实授权，未在不支持硬链接的卷或其他系统实机运行。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-1-f-001"></a>
- [F-001 treatment](implementation.md#repair-1)
<a id="round-1-f-002"></a>
- [F-002 treatment](implementation.md#repair-1)
<a id="round-1-f-003"></a>
- [F-003 treatment](implementation.md#repair-1)
<a id="round-1-f-004"></a>
- [F-004 treatment](implementation.md#repair-1)
<a id="round-1-f-005"></a>
- [F-005 treatment](implementation.md#repair-1)
<a id="round-1-f-006"></a>
- [F-006 treatment](implementation.md#repair-1)
<a id="round-1-f-007"></a>
- [F-007 treatment](implementation.md#repair-1)
<a id="round-1-f-008"></a>
- [F-008 treatment](implementation.md#repair-1)
<a id="round-1-f-009"></a>
- [F-009 treatment](implementation.md#repair-1)
<a id="round-1-f-010"></a>
- [F-010 treatment](implementation.md#repair-1)
<a id="round-1-f-011"></a>
- [F-011 treatment](implementation.md#repair-1)
<a id="round-1-f-012"></a>
- [F-012 treatment](implementation.md#repair-1)
<a id="round-1-m-001"></a>
- [M-001 treatment](implementation.md#repair-1)

<a id="round-2"></a>
### Round 2 — Incremental feature review

[Previous review](#round-1) · [Next review](#round-3) · [Implementation](implementation.md#repair-1).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、2 项 P1、6 项 P2、1 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:2f01ee2d7620433dd19a08c33493284d099ba335b96a0e5232481480548cad4c。本轮 incremental，基于 sha256:b5b41d28c620c6e32a33eb6d42f8f8ca47eca10c02801daf714e11df63221250，差异 36 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-2f01ee2d7620433dd19a08c33493284d099ba335b96a0e5232481480548cad4c。
- 清单 82 项，已提交 13、已暂存 0、未暂存 28、未跟踪 44。逐项审查 75、工具验证 5、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任、文件路径两名隔离专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。适用项均完成。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 六组合同与分区均完成，无沿用项。授权与固定目的地、轮换和注销已追踪到文件读取和备份。 配置、任务、宿主和子进程选择已核对。 检查了默认项、重绑、模型保存和退出。 追踪了流、工具、图像、权限和压缩。 核对了 14 个工具条目、镜像、模板和锁。 核对了文档、架构与任务映射。

##### Findings

- [F-P1][P1] internal/privatefile/protection.go:21 — 自动收集提示绕过凭据保护。项目指令和技能跟随链接读取账号库，虚构授权在模型上下文出现两次。RC-P1 追踪 internal/runtime/prompt_collector.go:436,491,569, internal/runtime/context_controller.go:400, cmd/fox/tui_runtime.go:900, internal/slash/discovery.go:224。授权专项 A01 同样复现。工作记忆和审批证据也需要保护，Autodev 已检查路径。
- [F-A02][P1] internal/tools/registry.go:263 — 写入拒绝前已复制凭据。中间件先调用 TrackEdit，清除模拟授权后 Rewind 恢复旧内容。RC-A02 追踪 internal/middleware/checkpoint.go:48, internal/checkpoint/backup.go:98, internal/checkpoint/restore.go:174, cmd/fox/cli_runtime.go:311, cmd/fox/tui_runtime.go:589,998, cmd/fox/autodev_runtime.go:157。完整工具注册表探针确认 denied 后仍恢复一项。
- [F-P2][P2] internal/provider/responses.go:134 — 严格结构化输出仍有可选字段。权限审查的四个属性只要求三个，上游拒绝后会重试并转人工。RC-P2 追踪 internal/permission/reviewer.go:134,165, internal/permission/chatgpt_test.go:24。核对全部结构化请求、工厂和模拟传输。rationale 违反 [严格模式](https://developers.openai.com/api/docs/guides/structured-outputs#all-fields-must-be-required)。
- [F-P3][P2] internal/configcmd/wizard.go:92 — 同名替换忽略否定选择。新订阅替换默认项后拒绝设为默认，旧 ID 仍指向新账号并可能消费额度。RC-P3 追踪 internal/configcmd/wizard.go:75,100,106,318。检查初始化、添加、默认项、正反向替换。
- [F-P4][P2] internal/tui/chatgpt.go:82 — 主动退出丢失撤销结果。退出账号期间输入退出指令或两次中断，授权撤销未确认的提示被吞掉。RC-P4 追踪 internal/tui/model.go:135,1497,1517,2879, internal/chatgpt/session.go:153。A05 探针在撤销期间收到 tea.Quit。核对直接调用、事件循环和取消逻辑。
- [F-P5][P2] cmd/fox/main.go:574 — 过时设置覆盖新注册关系。检查和发布间换绑或在向导选项显示时换绑，重读得到旧账号。RC-P5 追踪 internal/configcmd/wizard.go:75,106,318,341, internal/settings/settings.go:156,181, internal/tui/model.go:3156, cmd/fox/main.go:563。A04 在 SetDefault 中交错替换 A 为 B 后重现。检查全部保存路径，单纯原子替换无法阻止过时写入。
- [F-P6][P2] internal/settings/settings.go:430 — 旧账号字段仅按小写检测。CHATGPT_ACCOUNT 可加载，改为 API 配置后残留，混合认证无法使用。RC-P6 追踪 internal/settings/settings.go:42,430,446, internal/llmconfig。A03 经实际覆盖确认普通配置无法加载，按 P2 归并。已追踪正反替换及解析。
- [F-P7][P3] internal/privatefile/protection.go:73 — 分散字段名被误判为私有库。普通 Go 代码包含相关字段字面量，项目源码不能读写。RC-P7 追踪 internal/tools/read_file.go:86, internal/tools/edit_file.go:122, internal/tools/registry.go:239, internal/tools/bash.go:185, internal/shellcmd/runner.go:138。扫描全部 80 项命中三个文件。A06 实际读取 protection.go 得到零字节。
- [F-TOOL-1][P2] .codexspec/scripts/commit-staged-helper.py:866 — 索引发布后锁读取错误被忽略。替换索引后首次读取锁出现 EIO，报告成功却遗留 32 字节锁并阻塞后续写入。RC-TOOL-1 追踪 .claude/commands/codexspec/commit-staged-helper.py:866, .codexspec/scripts/commit-staged-helper.py:797,860,888,924。两副本两种链接条件下四次复现，对照旧版均成功移锁。检查归属、清理和结果写入。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。M-001 已验证，四个入口共享 fixture 且保留实际构造。FU-1 unresolved F-P1、F-A02；FU-2 unresolved F-P6；FU-3 verified TestPlanGuardRefresh 覆盖永久和临时失败；FU-4 verified 缓存计入一次，已核对估算函数；FU-5 verified 400 信号可触发一次压缩；FU-6 verified 仅输出前明确拒图允许自动降级；FU-7 verified TestPlanGuardStreams 拒绝混合批次；FU-8 verified TestPlanGuardDefault 检查归一化及提示；FU-9 verified 32 种路径分类通过；FU-10 unresolved F-TOOL-1；FU-11 unresolved F-P4；FU-12 unresolved F-P5

##### Verification Summary

主审在工作树离线运行 go test ./...、go vet ./...、go test -race ./...、gofmt -l cmd internal benchmarks agent/config.go、sh scripts/check-package-tests.sh、git diff --check 5a224446a66d4200af49efe24e08fb9fa5bcfdd0 -- . ":(exclude).codexspec/specs/*"、bash -n .codexspec/scripts/review-context.sh、python3 -B scripts/test_codexspec_compat.py，均通过。CGO_ENABLED=0 GOARCH=amd64 GOOS=windows/linux/freebsd/plan9 分别 go build ./internal/chatgpt 通过。授权专项 go test -mod=readonly -count=1 -buildvcs=false -timeout=90s -run 定向检查十包通过，两次外部 go test -overlay 探针复现六项异常。工具专项 bash -n 与 python3 -IB scripts/test_codexspec_compat.py -v 通过，外部模拟检查 38 组锁、32 组文件名及 8 组故障对照。检查前后状态与内容摘要一致。使用隔离环境，未实际登录或在其他系统实机验证。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-2-f-p1"></a>
- [F-P1 treatment](implementation.md#repair-2)
<a id="round-2-f-a02"></a>
- [F-A02 treatment](implementation.md#repair-2)
<a id="round-2-f-p2"></a>
- [F-P2 treatment](implementation.md#repair-2)
<a id="round-2-f-p3"></a>
- [F-P3 treatment](implementation.md#repair-2)
<a id="round-2-f-p4"></a>
- [F-P4 treatment](implementation.md#repair-2)
<a id="round-2-f-p5"></a>
- [F-P5 treatment](implementation.md#repair-2)
<a id="round-2-f-p6"></a>
- [F-P6 treatment](implementation.md#repair-2)
<a id="round-2-f-p7"></a>
- [F-P7 treatment](implementation.md#repair-2)
<a id="round-2-f-tool-1"></a>
- [F-TOOL-1 treatment](implementation.md#repair-2)

<a id="round-3"></a>
### Round 3 — Incremental feature review

[Previous review](#round-2) · [Next review](#round-4) · [Implementation](implementation.md#repair-2).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、4 项 P1、6 项 P2、0 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:c30dd93ea4b15a28feab10d31e5f117fa29a5ad8bfff7778fea39dcc56d62cd2。本轮 incremental，基于 sha256:2f01ee2d7620433dd19a08c33493284d099ba335b96a0e5232481480548cad4c，差异 34 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-c30dd93ea4b15a28feab10d31e5f117fa29a5ad8bfff7778fea39dcc56d62cd2。
- 清单 101 项，已提交 13、已暂存 0、未暂存 41、未跟踪 50。逐项审查 99、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任、文件路径两名隔离专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。适用项均完成。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 六组合同与分区均完成，无沿用项。授权、轮换、文件读取、备份与历史已追踪。 对照了配置合并、宿主、应用与重绑。 验证目录、并发命令和进程结束行为。 检查严格输出、工具、用量、图像和错误分类。 比对双方工具的安装、锁、模板和清单。 核对九项规格、任务、架构和文档。

##### Findings

- [F-PRI1][P2] internal/settings/settings.go:352 — 大小写别名共存时丢失扩展字段。旧版保存后同时含 LLM 和 llm 或 PROVIDERS 和 providers，再保存偏好会删除旧分支的未知字段。RC-PRI1 追踪 internal/settings/settings.go:302,349,368,461, internal/configcmd/wizard.go, internal/tui/model.go。A6 和主审均确认，比较基线与两层数据合并、所有写入者及单别名用例。
- [F-PRI2][P1] internal/memory/store.go:126 — 会话状态历史在初始化后仍跟随链接。初始化后替换 PLAN 或 TODO 为指向授权的链接，快照将授权写入普通日志或回退覆盖凭据。RC-PRI2 追踪 internal/memory/state_history.go:63,101,154,174, cmd/fox/tui_runtime.go:728,1026, cmd/fox/cli_runtime.go:221, cmd/fox/autodev_runtime.go:246。与 A1 合并。检查全体状态快照、恢复、侧栏、任务工具与检查点。
- [F-PRI3][P1] internal/checkpoint/fs.go:57 — 流复制只校验路径。普通文件含账号库副本，编辑工具拒绝前中间件已启动备份，备份会保存副本并在目标缺失或大小变化时恢复。RC-PRI3 追踪 internal/middleware/checkpoint.go:45, internal/tools/edit_file.go:122, internal/checkpoint/backup.go:98, internal/checkpoint/snapshot.go:44, internal/checkpoint/restore.go:174,194。与 A3 合并。主审按凭据泄露定 P1。检查首次、后续快照、差异和恢复路径。
- [F-PRI4][P2] internal/configcmd/chatgpt.go:73 — 命令行退出未接管中断。等待远程撤销时进程接到 SIGINT 或 SIGTERM，本地授权仍可用且退出无提示。RC-PRI4 追踪 cmd/fox/main.go:336,348, internal/chatgpt/session.go:159,177。与 A4 命令行部分合并。检查信号注册、各子命令和事务边界。
- [F-PRI5][P2] internal/tui/model.go:2225 — 待选模型期间其他命令可抢先执行。模型尚未返回，感叹号命令完成并直接消费排队输入，请求会送往先前模型，其他命令也可能清空或搁置队列。RC-PRI5 追踪 internal/tui/model.go:738,745,2257,2360,2753, internal/tui/chatgpt.go:107。追踪全部队列出口及场景、新建、压缩和提示命令。
- [F-PRI6][P2] internal/tui/chatgpt.go:82 — 终端框架结束时遗失登出结果。框架在模型处理前拦截进程信号，已完成的清理或撤销警告没有交付。RC-PRI6 追踪 internal/tui/model.go:134,166,1498, bubbletea/tea.go:276,402。与 A4 交互部分合并。检查模型按键、事件循环、框架信号及后台命令等待。
- [F-PRI7][P1] internal/slash/discovery.go:225 — 命令展开结果绕过静态文件检查。嵌入命令或验证命令输出完整授权库，原始内容可进入提示词、审查、会话或报告。RC-PRI7 追踪 internal/slash/shell.go:68,100, internal/slash/executor.go:221,237,266, internal/tui/model.go:3405, internal/autodev/gate.go:55, internal/benchmark/command_validation.go:72。与 A2 合并。检查内联、子任务、钩子、验证和两种 Bash 工具。
- [F-PRI8][P2] .codexspec/scripts/commit-staged-helper.py:819 — 独占创建初始化错误位于清理范围外。无硬链接卷首次 fstat 或标记同步后关闭报 EIO，空锁或 32 字节锁阻塞后续写入。RC-PRI8 追踪 .claude/commands/codexspec/commit-staged-helper.py:831, .codexspec/scripts/commit-staged-helper.py:819,834,868。合并 F-TOOL-2。两副本关闭故障均可复现，旧版关闭后可重试。首次 fstat 故障也见于旧版独占分支。覆盖短写、替换、发布后读取失败和 Windows 重命名。
- [F-A5][P2] internal/tui/chatgpt.go:45 — 已完成授权被目录请求的取消掩盖。登录已保存，随后取消目录或目录获取失败，用户未被告知认证已生效及可能消耗额度。RC-A5 追踪 cmd/fox/chatgpt.go:25, internal/chatgpt/login.go:102, internal/tui/chatgpt.go:94, internal/configcmd/chatgpt.go:36。授权专项比较首次使用、重新授权、配置向导及终端操作。
- [F-A7][P1] internal/provider/responses.go:215 — 严格输出拒答被当作普通文本。权限拒答引用一段有效授权示例或未返回对象，可能误批或降低后续请求的约束。RC-A7 追踪 internal/permission/reviewer.go:97,110,267, internal/provider/responses.go:216, internal/modelinvoke。授权专项检查全部生成接口、解析和恢复路径。生产环境仅权限审查请求严格响应。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-1 unresolved F-PRI7；FU-2 unresolved F-PRI1；FU-10 unresolved F-PRI8；FU-11 unresolved F-PRI4、F-PRI6；FU-12 verified saveSelectedModel 核对注册关系；FU-P1 unresolved F-PRI7；FU-A02 unresolved F-PRI2、F-PRI3；FU-P2 verified 严格请求要求四属性且禁用附加属性；FU-P3 verified 拒绝默认时中止覆盖；FU-P4 unresolved F-PRI6；FU-P5 verified 锁内比较设置快照；FU-P6 unresolved F-PRI1；FU-P7 verified 普通源码和截断数据验证；FU-TOOL-1 verified 发布后首次读取失败重试，持续失败或竞争锁保留并报错

##### Verification Summary

主审在工作树隔离环境用 Go 1.26 和常规缓存离线运行 go test ./...、go vet ./...、go test -race ./...、gofmt -l cmd internal benchmarks agent、sh scripts/check-package-tests.sh、git diff --check 5a224446a66d4200af49efe24e08fb9fa5bcfdd0 -- . (excluding the two process records) 通过。对 Linux 和 Windows amd64 执行 go build ./internal/chatgpt ./internal/settings ./internal/privatefile 通过。授权专项执行 go test -mod=readonly -race -count=1 ./internal/chatgpt ./internal/privatefile、go test -mod=readonly -count=1 -race -run ^Test(ChatGPT|PlanGuard|PlanPrivate|PlanSettings|PlanAuxiliary|PlanSelection|PlanWizard|PlanNewAccount|PlanControls|PlanDeclineDefault|ExplicitChatGPTModel) ./internal/{checkpoint,permission,tui,settings,tools,runtime,configcmd,autodev,agenthost,llmresolve,provider,middleware} ./cmd/fox、go test -mod=readonly -count=1 -race -run ^TestChatGPTSelection$ ./cmd/{agentops,bench,feishu} 通过。主审及工具专项使用 python3 -B scripts/test_codexspec_compat.py、python3 -IB scripts/test_codexspec_compat.py -v、bash -n .codexspec/scripts/review-context.sh、cmp、python3 -B -，基础检查通过，临时索引复现元数据读取和关闭故障。专项修正了一次探针自身的读取故障后完成对照。所有状态与内容摘要保持一致。未用真实账号，其他系统仅交叉编译。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-3-f-pri1"></a>
- [F-PRI1 treatment](implementation.md#repair-3)
<a id="round-3-f-pri2"></a>
- [F-PRI2 treatment](implementation.md#repair-3)
<a id="round-3-f-pri3"></a>
- [F-PRI3 treatment](implementation.md#repair-3)
<a id="round-3-f-pri4"></a>
- [F-PRI4 treatment](implementation.md#repair-3)
<a id="round-3-f-pri5"></a>
- [F-PRI5 treatment](implementation.md#repair-3)
<a id="round-3-f-pri6"></a>
- [F-PRI6 treatment](implementation.md#repair-3)
<a id="round-3-f-pri7"></a>
- [F-PRI7 treatment](implementation.md#repair-3)
<a id="round-3-f-pri8"></a>
- [F-PRI8 treatment](implementation.md#repair-3)
<a id="round-3-f-a5"></a>
- [F-A5 treatment](implementation.md#repair-3)
<a id="round-3-f-a7"></a>
- [F-A7 treatment](implementation.md#repair-3)

<a id="round-4"></a>
### Round 4 — Incremental feature review

[Previous review](#round-3) · [Next review](#round-5) · [Implementation](implementation.md#repair-3). Local primary IDs F-PRI1 and F-PRI2 are qualified as F-4-PRI1 and F-4-PRI2 to distinguish the unrelated findings with those IDs in round 3.

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、1 项 P1、1 项 P2、1 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:1edd662a743f2a14260379a1ecd5c37d7c635471ee41e1557fd4947fa9e41b07。本轮 incremental，基于 sha256:c30dd93ea4b15a28feab10d31e5f117fa29a5ad8bfff7778fea39dcc56d62cd2，差异 32 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-1edd662a743f2a14260379a1ecd5c37d7c635471ee41e1557fd4947fa9e41b07。
- 清单 113 项，已提交 13、已暂存 0、未暂存 49、未跟踪 54。逐项审查 111、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任、文件路径两名隔离专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。适用项均完成。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 六组合同与分区均完成，无沿用项。授权、锁、信号、独立宿主主目录和敏感数据检查完成。 入口、混合拼写、使用账号和默认配置已跟踪。 检查终端目录呈现、排队及退出回执。 核对工具约束、严格响应、拒答和审批。 双份助手与路径解析完成故障对照。 核对需求、架构、测试和中英文说明。

##### Findings

- [F-AUTH1][P1] internal/provider/responses.go:83 — 未声明调用可以绕过严格输出校验。权限请求禁用工具，响应同时包含函数调用和夹带审批示例的文字，按响应调用数跳过校验后可能误批。RC-AUTH1 追踪 internal/provider/responses.go:261, internal/permission/reviewer.go:113,137,194, internal/permission/coordinator.go:182。授权专项追踪两个工厂、流式与聚合、全部严格输出生产调用、解析、重试和执行。拒答分支已能拦截。
- [F-4-PRI1][P3] internal/tui/chatgpt.go:207 — 窄窗口截掉模型身份。60 列终端下名称及 ID 总宽超过可用列数，用户无法区分末尾不同的 ID 或判断当前项。RC-4-PRI1 追踪 internal/tui/model.go:34, internal/tui/view.go:387,1934, internal/chatgpt/api.go:30, internal/configcmd/chatgpt.go。主审比较选择器、状态、向导和手动 ID。仅选择器的截断会掩盖身份。
- [F-4-PRI2][P2] internal/privatefile/protection.go:49 — 文件工具未核对宿主指定的独立主目录。嵌入宿主的主目录和工作区是同卷兄弟目录，工作区存在账号库硬链接，write_file 可能截断授权库。RC-4-PRI2 追踪 internal/agenthost/config.go:32, internal/agenthost/tools.go:28, internal/tools/write_file.go:78。主审追踪读写、编辑、检查点、恢复和记忆路径。读取令牌时检查链接数无法防止其他提供方的写入。

###### Maintenance Suggestions

- [M-PRI1] cmd/fox/main.go:455 — 命令行帮助及两个工厂的错误仍只列原有选项。 同步描述新协议和通过 fox config login 创建订阅配置的前提。 用户可以按实际支持的方式恢复配置。 internal/provider/factory.go:27,46 和 cmd/fox/main.go:455,457 与 internal/llmconfig/config.go:157 不一致。 保留原校验、普通配置和机器输出。

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-1 verified 文件和进程输出检查；FU-2 verified 双向替换测试；FU-10 verified 独占回退和失败恢复；FU-11 verified CLI 信号和终端回执；FU-P1 verified 提示和嵌入输出测试；FU-A02 verified 状态与内容测试；FU-P4 verified 框架退出检查；FU-P6 verified 大小写键名测试；FU-PRI1 verified TestPlanMixedSettings；FU-PRI2 verified TestPlanPrivateState；FU-PRI3 verified TestPlanCheckpointCopy；FU-PRI4 verified TestPlanInterruptCLI；FU-PRI5 verified TestPlanQueueOrdering；FU-PRI6 verified TestPlanShutdownReceipt；FU-PRI7 verified 三类 TestPlanCommandOutput；FU-PRI8 verified 两副本初始化故障及重试；FU-A5 verified TestPlanLoginCommitted；FU-A7 verified TestPlanAuxiliaryReview 拒答分支

##### Verification Summary

主审在工作树隔离环境离线运行 go test ./...、go vet ./...、gofmt -l cmd internal benchmarks agent、sh scripts/check-package-tests.sh、go build ./internal/chatgpt ./internal/settings、git diff --check 5a224446 (excluding process records) 均通过。交叉编译覆盖 Windows、Linux、Plan 9 amd64。go test -race ./... 首次 80 包通过，另外两包失败且日志截断，原因未定。同一状态 GOMAXPROCS=2 go test -race -p=1 ./... 全部 82 包通过。授权专项 go test -mod=readonly -p=1 -count=1 -race ./internal/chatgpt ./internal/privatefile 通过。工具专项 python3 -IB scripts/test_codexspec_compat.py -v、bash -n .codexspec/scripts/review-context.sh 通过，临时索引 30 种情形及 12 组名称检查通过。对照 12 项上游摘要，3 份本地脚本有差异。所有检查前后状态和内容摘要相同。未进行真实授权和其他平台实机验证。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-4-f-auth1"></a>
- [F-AUTH1 treatment](implementation.md#repair-4)
<a id="round-4-f-4-pri1"></a>
- [F-4-PRI1 treatment](implementation.md#repair-4)
<a id="round-4-f-4-pri2"></a>
- [F-4-PRI2 treatment](implementation.md#repair-4)
<a id="round-4-m-pri1"></a>
- [M-PRI1 treatment](implementation.md#repair-4)

<a id="round-5"></a>
### Round 5 — Incremental feature review

[Previous review](#round-4) · [Next review](#round-6) · [Implementation](implementation.md#repair-4).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、2 项 P1、2 项 P2、0 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:7e227e0e9c598f029e77a8a76747e734b2128d7c49dbabd5bf96c8f682042898。本轮 incremental，基于 sha256:1edd662a743f2a14260379a1ecd5c37d7c635471ee41e1557fd4947fa9e41b07，差异 18 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-7e227e0e9c598f029e77a8a76747e734b2128d7c49dbabd5bf96c8f682042898。
- 清单 116 项，已提交 13、已暂存 0、未暂存 52、未跟踪 54。逐项审查 114、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 100 项，复查合同 C-001, C-002, C-003, C-004, C-006。沿用未变的 14 项及未受影响的分区。合并覆盖完整。检查签名、会话锁、文件别名与输出边界。 核对各入口、用户主目录、配置解码和默认选择。 核对队列、取消和完整模型身份。 追踪流式及聚合终态、工具和审批。 工具分区未变，沿用第 4 轮。 检查双语说明、依赖和需求交叉引用。

##### Findings

- [F-AUTH5-1][P1] internal/provider/responses.go:257 — 未验证消息项本身的完成状态。顶层完成事件中的消息明确标为未完成但包含合法的批准 JSON，权限审核可能自动放行。RC-AUTH5-1 追踪 internal/provider/responses.go:79,234,271,281, internal/permission/chatgpt_test.go:56, internal/permission/reviewer.go:113, internal/permission/coordinator.go:182。主审和专项分别确认。流式、聚合和探测共用解码器。函数项、拒答及未声明调用有独立检查。
- [F-5-PRI2][P2] internal/settings/settings.go:60 — 解码失败的原始配置仍参与合并。旧默认 work 的 model 为数字，向导添加同名订阅并拒绝设为默认，重载后可能使用未获同意的默认订阅，异名保存也可能无法读回。RC-5-PRI2 追踪 internal/configcmd/wizard.go:83,101, internal/settings/settings.go:301,383,459。主审核对所有 Save 调用及别名、快照和合并。原有恢复测试只检查语法损坏和 null。
- [F-AUTH5-2][P2] internal/tools/registry.go:229 — AgentOps 日志在检查凭据之前已执行匹配。服务日志是账号文件的硬链接，命中与否给出不同回复，暴露私有数据的匹配结果。RC-AUTH5-2 追踪 internal/agentops/logsearch/tool.go:124,176, cmd/agentops/runtime_execution.go:231, internal/tools/registry.go:229。专项比较文件工具、任务清单、快照与日志。限制根目录不能防止同一文件的硬链接。
- [F-AUTH5-3][P1] internal/privatefile/protection.go:98 — 输出检查依赖数据库外层字段。诊断程序输出完整的独立账号记录，工具结果、历史和日志可能包含明文授权。RC-AUTH5-3 追踪 internal/tools/bash.go:185, internal/tools/registry.go:238, internal/engine/target.go:581, internal/runtime/diagnostic_logger.go:145。专项检查普通和受监督的 Bash、读取文件、快照、斜杠命令、Autodev、基准和结构化结果，发现均依赖同一判断。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。M-PRI1 已验证，CLI 帮助和两种工厂诊断一致。FU-AUTH1 verified 调用必须在当前工具列表内，混合输出测试通过；FU-4-PRI1 verified 长 ID 可换行滚动且当前标记在前；FU-4-PRI2 verified 主、子和记忆工具传递宿主目录并核对文件身份

##### Verification Summary

主审在 macOS 离线串行运行 go test ./...、go test -race ./...、go vet ./...、gofmt -l cmd internal benchmarks agent/config.go、sh scripts/check-package-tests.sh、git diff --check 5a224446 -- [scope] 全部成功。普通和竞态测试各 82 包通过，81 包使用缓存。go build ./internal/chatgpt ./internal/settings 通过 Windows、Linux、FreeBSD 和 Plan 9 amd64 交叉编译。专项包装命令最初未能解析，修正后 go test -p 1 -mod=readonly -race -count=1 -run '^(TestLogin|TestCatalog|TestConcurrentRenewal|TestSignoutStopsStaleWrites|TestPrivateStoreRejectsHardLinks|TestUnsafeStore|TestPrivateRegistrations|TestPlanGuardRefresh|TestPlanInterruptedLogout|TestPrivatePaths|TestPlanSourceCode|TestPlanHostAliases|TestPlanGuardFileTools|TestChatGPTResponses|TestPlanToolScope|TestPlanGuardStreams|TestPlanAuxiliaryReview|TestPlanMixedSettings|TestPlanSettingsConflict|TestPlanNarrowCatalog|TestPlanGuardLogout|TestPlanShutdownReceipt)$' ./internal/{chatgpt,privatefile,tools,provider,permission,settings,tui} 通过。检查前后状态和内容一致。未验证真实授权或其他平台运行。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-5-f-auth5-1"></a>
- [F-AUTH5-1 treatment](implementation.md#repair-5)
<a id="round-5-f-5-pri2"></a>
- [F-5-PRI2 treatment](implementation.md#repair-5)
<a id="round-5-f-auth5-2"></a>
- [F-AUTH5-2 treatment](implementation.md#repair-5)
<a id="round-5-f-auth5-3"></a>
- [F-AUTH5-3 treatment](implementation.md#repair-5)

<a id="round-6"></a>
### Round 6 — Incremental feature review

[Previous review](#round-5) · [Next review](#round-7) · [Implementation](implementation.md#repair-5).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、2 项 P1、0 项 P2、0 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:e288d6c3d255fb0ffaaa24f989b20f7c192abb5ce24e05b1d61ff5936722bfef。本轮 incremental，基于 sha256:7e227e0e9c598f029e77a8a76747e734b2128d7c49dbabd5bf96c8f682042898，差异 11 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-e288d6c3d255fb0ffaaa24f989b20f7c192abb5ce24e05b1d61ff5936722bfef。
- 清单 118 项，已提交 13、已暂存 0、未暂存 54、未跟踪 54。逐项审查 116、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 102 项，复查合同 C-001, C-002, C-003, C-004, C-006。沿用未变的 14 项及未受影响的分区。合并覆盖完整。核对账号生命周期、文件身份、分行和限长。 复查各入口和后台选择、冲突保存。 核对费用、覆盖、取消及目录顺序。 检查终态内容、批量失败、权限和计量。 工具分区未变，沿用原结果。 核对双语说明、架构和功能文档。

##### Findings

- [F-AUTH6-1][P1] internal/agentops/logsearch/tool.go:145 — 按行拆分后无法识别注册记录。服务日志中存在多行格式的注册信息，查询只返回匹配的一行，凭据可能进入模型和会话历史。RC-AUTH6-1 追踪 cmd/agentops/runtime_execution.go:231, internal/tools/registry.go:239, internal/toolruntime/executor.go:124, internal/privatefile/protection.go:120。主审和专项分别确认，独立的硬链接预检可以拒绝账号库本身。普通文件和命令的读取顺序也已核对。
- [F-AUTH6-2][P1] internal/shellcmd/runner.go:138 — 限长截断使输出检查缺少后续字段。输出上限落在 Access 值与 Refresh 字段之间，工具、历史和溢出报告保留了令牌。RC-AUTH6-2 追踪 internal/privatefile/protection.go:120, internal/tools/bash.go:67,185, internal/tools/read_file.go:86, internal/benchmark/command_validation.go:73, internal/autodev/gitexec.go:50, internal/slash/shell.go:90。专项逐项核对限长前后及报告入口。斜杠命令拒绝溢出，编辑和常规提示读取完整文本。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-AUTH5-1 verified TestPlanFinalOutput 和 TestPlanAuxiliaryReview 拒绝未完成项；FU-5-PRI2 verified TestPlanWizardSettingsRecovery 和 TestPlanDeclineDefault 回读正确；FU-AUTH5-2 verified TestPlanLogAlias 命中与未命中均拒绝，提前停止测试通过；FU-AUTH5-3 unresolved 完整记录可识别，按行拆分及限长截断仍能泄露

##### Verification Summary

主审在 macOS 离线串行运行 go test ./...、go test -race ./...、go vet ./...、gofmt -l cmd internal benchmarks agent、sh scripts/check-package-tests.sh、git diff --check 5a224446 -- agent cmd internal docs README.md README.zh-CN.md 成功。普通和竞态测试各 82 包通过，80 包使用缓存。go build ./internal/chatgpt ./internal/settings 通过 Linux、Windows 和 Plan 9 amd64 交叉编译。主审定向检查 go test -run "TestPlan(LogAlias|SingleRecord|RecordOutput|FinalOutput|AuxiliaryReview|DeclineDefault|WizardSettingsRecovery|SourceCode)|TestStopsAfterLimitWithoutDrainingReader|TestHonorsCanceledContextBeforeScanning" ./internal/agentops/logsearch ./internal/privatefile ./internal/tools ./internal/provider ./internal/permission ./internal/configcmd 通过，专项 go test -mod=readonly -p 1 -count=1 -run '^Test(Plan|Private|Login$|Catalog$|UnsafeStore$|ConcurrentRenewal$|SignoutStopsStaleWrites$|ChatGPTResponses$|StopsAfterLimitWithoutDrainingReader$|HonorsCanceledContextBeforeScanning$)' ./internal/chatgpt ./internal/privatefile ./internal/agentops/logsearch ./internal/tools ./internal/llmresolve ./internal/settings ./internal/configcmd ./internal/provider ./internal/permission 通过。python3 - 在内存使用真实模式和合成数据复现分行和两种截断。102 个范围条目无尾随空格。检查前后工作树状态、摘要一致。未使用真实账号，其他平台仅编译。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-6-f-auth6-1"></a>
- [F-AUTH6-1 treatment](implementation.md#repair-6)
<a id="round-6-f-auth6-2"></a>
- [F-AUTH6-2 treatment](implementation.md#repair-6)

<a id="round-7"></a>
### Round 7 — Incremental feature review

[Previous review](#round-6) · [Next review](#round-8) · [Implementation](implementation.md#repair-6).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、1 项 P1、1 项 P2、0 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:b31d7634bbb66e72e0660aa00068ee775b38a0445ef68c4b4db925c0323599a0。本轮 incremental，基于 sha256:e288d6c3d255fb0ffaaa24f989b20f7c192abb5ce24e05b1d61ff5936722bfef，差异 7 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-b31d7634bbb66e72e0660aa00068ee775b38a0445ef68c4b4db925c0323599a0。
- 清单 119 项，已提交 13、已暂存 0、未暂存 55、未跟踪 54。逐项审查 117、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 61 项，复查合同 C-001。沿用未变的 56 项及未受影响的分区。合并覆盖完整。检查授权、固定地址、续期、退出、文件身份、工具、备份与日志。 配置选择沿用第 6 轮。 目录及交互沿用第 6 轮。 模型终态沿用第 6 轮。 工具分区未变。 需求及文档沿用第 6 轮。

##### Findings

- [F-AUTH7-2][P1] internal/agentops/logsearch/tool.go:145 — 多行日志过滤仍会丢失注册上下文。注册信息在 Email 后换行，Access、Refresh 和闭括号落在最后一行，匹配该行可将两个令牌传给模型。RC-AUTH7-2 追踪 internal/tools/registry.go:239, internal/privatefile/protection.go:102,120,132, internal/toolruntime/executor.go:124。两组审查分别验证，独立处理每行时所有模式均无法匹配。完整记录可以识别，逐行输出只剩命中行。
- [F-AUTH7-1][P2] internal/privatefile/protection.go:132 — 把普通文件的内部换行当成限长截断。普通 Access 与 Refresh 示例经过缩进或放进源码，正常文件、设置、备份和日志可能被误拒，写入后不能回退。RC-AUTH7-1 追踪 internal/tools/read_file.go:90, internal/tools/edit_file.go:126, internal/checkpoint/fs.go:67, internal/middleware/checkpoint.go:52, internal/tools/write_file.go:89, internal/settings/settings.go:47, internal/runtime/prompt_collector.go:437。主审和专项分别检索完整文件、分行、限长输出各入口。原有备份失败后继续写入的策略使误判影响回退。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-AUTH5-3 unresolved 完整注册检查通过，普通源码仍有误判；FU-AUTH6-1 unresolved 单字段换行通过，混合换行可能泄露；FU-AUTH6-2 unresolved 长度边界检查通过，完整普通输出仍会误判

##### Verification Summary

主审在 macOS 离线运行 go test -p 1 -mod=readonly ./...、go vet -p 1 -mod=readonly ./...、go test -p 1 -mod=readonly -race ./...、gofmt -l cmd internal benchmarks、sh scripts/check-package-tests.sh、GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -p 1 -mod=readonly ./internal/chatgpt、GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -p 1 -mod=readonly ./internal/chatgpt、git diff --check 5a224446 -- . (excluding process records) 全部成功。普通和竞态测试各 82 包通过，81 包为缓存。专项修正检查脚本中不兼容的摘要方法后运行 go test -mod=readonly -p 1 -race -count=1 -run '^(TestPlan.*|TestLogin|TestCatalog|TestPrivate.*|TestUnsafeStore|TestConcurrentRenewal|TestSignoutStopsStaleWrites|TestStopsAfterLimitWithoutDrainingReader|TestHonorsCanceledContextBeforeScanning)$' ./internal/chatgpt ./internal/privatefile ./internal/agentops/logsearch、go test -mod=readonly -p 1 -race -count=1 -run '^TestPlan(ClippedOutput|RecordOutput|GuardFileTools|HostAliases|CommandOutput|GuardPrompt|PrivateCheckpoint|CheckpointCopy|PrivateTrack|PrivateState|PrivatePrompt)$' ./internal/tools ./internal/shellcmd ./internal/autodev ./internal/benchmark ./internal/slash ./internal/checkpoint ./internal/middleware ./internal/memory ./internal/runtime、go test -mod=readonly -p 1 -race -count=1 -run '^(TestChatGPT(Selection|Controls|ModelBeforeQueuedPrompt|ModelCatalog)|TestPlan(InterruptCLI|GuardProfileRebind|Wizard|NewAccount|Controls|GuardDefault|DeclineDefault|WizardSettingsRecovery|GuardLogout|QueueOrdering|ShutdownReceipt|LoginCommitted|NarrowCatalog))$' ./cmd/fox ./internal/configcmd ./internal/tui，15 个包通过。python3 -B -c 内存模式交叉检查复现两项反例。各命令前后状态和内容一致。未使用真实账号，跨平台仅编译。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-7-f-auth7-2"></a>
- [F-AUTH7-2 treatment](implementation.md#repair-7)
<a id="round-7-f-auth7-1"></a>
- [F-AUTH7-1 treatment](implementation.md#repair-7)

<a id="round-8"></a>
### Round 8 — Incremental feature review

[Previous review](#round-7) · [Next review](#round-9) · [Implementation](implementation.md#repair-7).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、2 项 P1、3 项 P2、1 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:d98e08b795a48f62f94ce2b98abb9e50afc4837262fa6219d6589b14032c5211。本轮 incremental，基于 sha256:b31d7634bbb66e72e0660aa00068ee775b38a0445ef68c4b4db925c0323599a0，差异 18 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-d98e08b795a48f62f94ce2b98abb9e50afc4837262fa6219d6589b14032c5211。
- 清单 121 项，已提交 13、已暂存 0、未暂存 56、未跟踪 55。逐项审查 119、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 76 项，复查合同 C-001, C-006。沿用未变的 43 项及未受影响的分区。合并覆盖完整。复核授权和日志文件、工具、快照、进程输出。 配置选择沿用原结果。 交互沿用原结果。 模型终态沿用原结果。 工具分区未变。 核对已确认的日志例外、九份功能文档、说明及架构。

##### Findings

- [F-AUTH8-1][P2] internal/agentops/logsearch/privacy.go:81 — 前一子对象的右括号被当成最外层结束。普通日志有嵌套元数据和 Access，正常查询提前中止。RC-AUTH8-1 追踪 internal/agentops/logsearch/privacy.go:40, internal/agentops/logsearch/tool.go:146, internal/tools/registry.go:239。主审与专项分别验证紧凑及缩进格式，追踪搜索和结果过滤。
- [F-AUTH8-2][P1] internal/privatefile/protection.go:174 — 独立的备份读取窗口丢失跨界字段。注册条目从第 61000 字节附近开始，访问字段超过 4096 字节，完整记录可能复制到快照。RC-AUTH8-2 追踪 internal/checkpoint/fs.go:67,75, internal/checkpoint/backup.go:98, internal/middleware/checkpoint.go:51。专项检查备份和恢复，其他单次读取完整内容的路径不受此边界影响。
- [F-AUTH8-3][P2] internal/privatefile/protection.go:153 — 对完整内容也检查截断字段。普通 YAML、源码或任务文件中出现 Access 键值示例，读取、编辑、恢复或命令输出可能被拒绝。RC-AUTH8-3 追踪 internal/memory/state_history.go:105,164,175, internal/tools/read_file.go:90, internal/tools/edit_file.go:126, internal/privatefile/protection.go:162。主审和专项检查文件、会话历史、工具、日志、限长输出。读写同一快照使用的策略有差异。
- [F-AUTH8-4][P1] internal/privatefile/protection.go:110 — 字符串内的括号被当作注册记录的边界。邮箱包含花括号，或按键排序后在该值后截断，文件、工具输出或跨行日志可能带出凭据。RC-AUTH8-4 追踪 internal/chatgpt/store.go:37, internal/agentops/logsearch/privacy.go:81,97, internal/tools/registry.go:239。专项比较声明顺序、按键排序、换行和实际限长后的数据。
- [F-AUTH8-5][P3] internal/agentops/logsearch/privacy.go:87 — 预读时遗漏非 EOF 错误。缓存内已有足够的普通对象，补充读取时发生一次性错误，未达上限的查询可能误报成功。RC-AUTH8-5 追踪 internal/agentops/logsearch/privacy.go:28, internal/agentops/logsearch/tool.go:159。主审与专项检查标准库 Peek 和其他两个预读点，确认该处清除底层错误。
- [F-8-PRI2][P2] internal/privatefile/protection.go:120 — 同一个普通字段同时充当敏感信息和身份证明。公开报表仅含 ID、Subject、Refresh，或普通 Accounts 子项含 Access，文件和工具结果被误拦。RC-8-PRI2 追踪 internal/privatefile/protection.go:105,156, internal/tools/read_file.go:90, internal/checkpoint/fs.go:67。主审沿用同一测试判定流程比较报表、用户权限配置、文件和日志入口。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-AUTH5-3 unresolved 备份窗口和含花括号的字段仍有泄露；FU-AUTH6-1 unresolved 普通换行通过，排序后带花括号的条目仍有风险；FU-AUTH6-2 unresolved 实际截断和完整文本的识别仍需区分；FU-AUTH7-2 unresolved 原始两行测试通过，含花括号的值仍会干扰识别；FU-AUTH7-1 unresolved 普通嵌套结构、报表和文本文档仍有误判

##### Verification Summary

主审在 macOS 离线运行 go test -p 1 ./...、go test -race -p 1 ./...、go vet -p 1 ./...、gofmt -l cmd internal benchmarks agent、sh scripts/check-package-tests.sh、go build -p 1 ./internal/chatgpt、git diff --check 5a224446 -- . (excluding process records) 均成功。普通和竞态测试各 82 包通过，缓存分别为 82 和 81 包。交叉编译覆盖 Linux 和 Windows amd64。专项 go test -mod=readonly -p 1 -count=1 ./internal/chatgpt ./internal/privatefile ./internal/agentops/logsearch、go test -mod=readonly -p 1 -count=1 -run '^TestPlan(PublicLogResult|CommandOutput|ClippedOutput|HostAliases|GuardPrompt|GuardFileTools|RecordOutput|PrivateCheckpoint|CheckpointCopy|PublicBackup|PrivateTrack)$' ./internal/tools ./internal/agentops ./internal/autodev ./internal/benchmark ./internal/checkpoint ./internal/slash ./internal/middleware ./internal/shellcmd 均成功。检查前后状态和内容一致。未使用真实账号，其他平台仅编译。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-8-f-auth8-1"></a>
- [F-AUTH8-1 treatment](implementation.md#repair-8)
<a id="round-8-f-auth8-2"></a>
- [F-AUTH8-2 treatment](implementation.md#repair-8)
<a id="round-8-f-auth8-3"></a>
- [F-AUTH8-3 treatment](implementation.md#repair-8)
<a id="round-8-f-auth8-4"></a>
- [F-AUTH8-4 treatment](implementation.md#repair-8)
<a id="round-8-f-auth8-5"></a>
- [F-AUTH8-5 treatment](implementation.md#repair-8)
<a id="round-8-f-8-pri2"></a>
- [F-8-PRI2 treatment](implementation.md#repair-8)

<a id="round-9"></a>
### Round 9 — Incremental feature review

[Previous review](#round-8) · [Next review](#round-10) · [Implementation](implementation.md#repair-8).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、2 项 P1、2 项 P2、0 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:60d21dd8ad31ad9cb1ba66a49166f8d94ca4f5e4f695032da989646cc30aff5d。本轮 incremental，基于 sha256:d98e08b795a48f62f94ce2b98abb9e50afc4837262fa6219d6589b14032c5211，差异 13 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-60d21dd8ad31ad9cb1ba66a49166f8d94ca4f5e4f695032da989646cc30aff5d。
- 清单 122 项，已提交 13、已暂存 0、未暂存 56、未跟踪 56。逐项审查 120、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 64 项，复查合同 C-001。沿用未变的 56 项及未受影响的分区。合并覆盖完整。检查授权、锁、身份、日志、备份和自动化导入。 配置选择沿用原结果。 交互沿用原结果。 模型终态沿用原结果。 工具分区未变。 说明及架构沿用原结果。

##### Findings

- [F-AUTH9-1][P1] internal/privatefile/content.go:155 — 诊断字符串中的内层 JSON 未独立解析。完整注册信息被序列化为外层对象的 message 字符串，凭据可能进入工具结果、命令输出和快照。RC-AUTH9-1 追踪 internal/privatefile/content.go:44,188, internal/tools/read_file.go:90, internal/tools/registry.go:239, internal/checkpoint/fs.go:67, internal/shellcmd/runner.go:138。两组审查追踪整体、截断及分块消费。两次检查都受到外层字符串边界影响。
- [F-9-PRI2][P2] internal/agentops/logsearch/privacy.go:125 — 对合法日志全文替换转义引号。公开条目中有带引号的 Access 或 Refresh 文字和普通字段，解码失败使正常搜索被拒绝。RC-9-PRI2 追踪 internal/agentops/logsearch/privacy.go:116,147, internal/agentops/logsearch/tool.go:146。主审分别检查两个字段和单行、多行解析。
- [F-AUTH9-2][P2] internal/agentops/logsearch/privacy.go:96 — 把行末的带引号单词当作对象键。普通日志以带引号的 Access 或 Refresh 结束，查询在后续匹配之前中止。RC-AUTH9-2 追踪 internal/agentops/logsearch/privacy.go:143, internal/agentops/logsearch/tool.go:146。专项检查空对象栈、两种单词和普通 JSON。
- [F-9-PRI3][P1] internal/autodev/backlog.go:28 — 待办导入只检查路径。故障描述包含注册诊断记录，原文可能被复制到历史和生成的需求文件。RC-9-PRI3 追踪 internal/autodev/orchestrator.go:107, internal/autodev/ledger.go:639, internal/autodev/stage.go:461,470,607。主审追踪原文副本，专项指出仅模型调用路径不能证明泄露。此项依据落盘副本。

###### Maintenance Suggestions

- [M-AUTH9-1] internal/tools/bash.go:64 — 两份并发输出缓冲需要同步维护过滤和截断。 在已有的 shellcmd 依赖中共享缓冲实现。 普通、只读和受监督的执行器使用相同的长度与过滤规则。 internal/tools/bash.go:31,64 和 internal/shellcmd/runner.go:102,138 各有一份。 保留自定义执行器的结果检查、字节上限、超时、状态和提示。

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-AUTH5-3 unresolved 结构化诊断和待办记录可能泄露；FU-AUTH6-1 verified TestPlanWrappedLogs 及 TestPlanLogFragments；FU-AUTH6-2 unresolved 嵌套字符串截断仍可能漏检；FU-AUTH7-2 verified TestPlanLogContext 覆盖带括号的邮箱及换行；FU-AUTH7-1 unresolved 普通带引号的文字仍被误判；FU-AUTH8-1 unresolved 前序嵌套已识别，转义单词破坏合法对象；FU-AUTH8-2 unresolved 长普通记录已识别，嵌套诊断仍需分块验证；FU-AUTH8-3 verified 完成态文档和 YAML 编辑检查通过；FU-AUTH8-4 verified TestPlanStructuralProtection 检查值内括号；FU-AUTH8-5 verified TestPlanLogContext 验证读错和提前停止；FU-8-PRI2 verified 普通报表与权限文档通过

##### Verification Summary

主审离线运行 go test -p 1 ./...、go vet -p 1 ./...、go test -p 1 -race ./...、gofmt -l agent cmd internal benchmarks、sh scripts/check-package-tests.sh、go test -p 1 -run TestPlan ./internal/privatefile ./internal/agentops/logsearch ./internal/tools ./internal/checkpoint ./internal/shellcmd ./internal/autodev ./internal/benchmark ./internal/slash ./internal/memory、go build -p 1 ./internal/chatgpt ./internal/settings、git diff --check 5a224446 -- [scope] 均成功。普通和竞态测试各 82 包通过，复跑全部命中缓存。九个定向包重新运行通过，交叉编译覆盖 Linux 和 Windows amd64。专项 go test -p 1 -mod=readonly -buildvcs=false -race -count=1 ./internal/privatefile ./internal/agentops/logsearch ./internal/chatgpt 成功。检查前后状态、模式和内容相同。未使用真实账号，其他平台仅编译。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-9-f-auth9-1"></a>
- [F-AUTH9-1 treatment](implementation.md#repair-9)
<a id="round-9-f-9-pri2"></a>
- [F-9-PRI2 treatment](implementation.md#repair-9)
<a id="round-9-f-auth9-2"></a>
- [F-AUTH9-2 treatment](implementation.md#repair-9)
<a id="round-9-f-9-pri3"></a>
- [F-9-PRI3 treatment](implementation.md#repair-9)
<a id="round-9-m-auth9-1"></a>
- [M-AUTH9-1 treatment](implementation.md#repair-9)

<a id="round-10"></a>
### Round 10 — Incremental feature review

[Previous review](#round-9) · [Next review](#round-11) · [Implementation](implementation.md#repair-9).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、2 项 P1、1 项 P2、0 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:b24a21ffaab63f06bcc60392366498460a1421c819e4fab2a507aad93046c03e。本轮 incremental，基于 sha256:60d21dd8ad31ad9cb1ba66a49166f8d94ca4f5e4f695032da989646cc30aff5d，差异 9 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-b24a21ffaab63f06bcc60392366498460a1421c819e4fab2a507aad93046c03e。
- 清单 122 项，已提交 13、已暂存 0、未暂存 56、未跟踪 56。逐项审查 120、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 64 项，复查合同 C-001。沿用未变的 56 项及未受影响的分区。合并覆盖完整。检查授权、登记和日志、命令中断、历史与文件保护。 配置选择沿用原结果。 交互沿用原结果。 模型终态沿用原结果。 工具分区未变。 说明及架构沿用原结果。

##### Findings

- [F-AUTH10-1][P1] internal/privatefile/content.go:162 — 普通引号在嵌套 JSON 诊断中掩盖记录。先在日志消息中引用注册记录再将消息编码为 JSON，完整、截断或分块记录可能进入工具、日志和快照。RC-AUTH10-1 追踪 internal/privatefile/content.go:158,171,217, internal/agentops/logsearch/privacy.go:96, internal/tools/registry.go:239, internal/autodev/backlog.go:51, internal/checkpoint/fs.go:67。主审和专项分别验证普通引号及 %q，检查全量及分块解码。
- [F-AUTH10-2][P1] internal/shellcmd/runner.go:87 — 输出中断未传达给内容检查。超时或取消发生在访问令牌之后、刷新字段之前，缓冲区尚未满，命令结果、会话及报告可能保留令牌。RC-AUTH10-2 追踪 internal/tools/bash.go:142, internal/tui/model.go:4296, internal/benchmark/command_validation.go:63, internal/autodev/gitexec.go:50。专项检查监督与只读模式、超时、取消、双输出流异常。斜杠命令丢弃中断结果。
- [F-10-PRI1][P2] internal/agentops/logsearch/privacy.go:96 — 将行末 JSON 值当成键。公开日志中 action 的值是 Access 或 Refresh，后续对象很长，发生不必要的预读并可能中断普通查询。RC-10-PRI1 追踪 internal/agentops/logsearch/privacy.go:126,145, internal/agentops/logsearch/tool.go:146。主审比较普通字符串、对象、两种字段、提前停止、超出预读上限的公开日志及注册表。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。M-AUTH9-1 已验证，共享缓冲保留命令状态与输出限制。FU-AUTH5-3 verified 完整注册的普通表示已识别；FU-AUTH6-2 unresolved 限长字节通过，取消仍需检查；FU-AUTH7-1 verified 普通完整文档可读；FU-AUTH8-1 verified 嵌套公共字段通过；FU-AUTH8-2 verified 长记录分块通过；FU-AUTH9-1 unresolved 诊断字符串本身包含引号时未解决；FU-9-PRI2 unresolved 引号文本已保留，行末 JSON 值仍会触发额外读取；FU-AUTH9-2 verified 普通日志单词测试通过；FU-9-PRI3 verified 待办文件会在进入历史前被拒绝

##### Verification Summary

主审离线运行 go test -p 1 ./...、go vet -p 1 ./...、go test -race -p 1 ./...、gofmt -l cmd internal benchmarks agent、sh scripts/check-package-tests.sh、git diff --check 5a224446 -- [scope]、go test -p 1 -count=1 ./internal/privatefile ./internal/agentops/logsearch ./internal/shellcmd ./internal/chatgpt、go build -p 1 ./internal/chatgpt ./internal/settings 全部成功。普通和竞态各 82 包通过，各 81 包缓存。Linux、Windows amd64 交叉编译通过。专项 go test -mod=readonly -p 1 -race -count=1 ./internal/chatgpt ./internal/privatefile ./internal/agentops/logsearch ./internal/shellcmd、go test -mod=readonly -p 1 -count=1 -run '^TestPlan(CommandOutput|ClippedOutput|BacklogPrivacy|CheckpointCopy|PrivateCheckpoint|PublicBackup|PrivateTrack|PrivateState|GuardFileTools|HostAliases|RecordOutput|UnclippedPublicFiles|PrivatePrompt|GuardPrompt)$' ./internal/autodev ./internal/benchmark ./internal/checkpoint ./internal/middleware ./internal/memory ./internal/slash ./internal/tools ./internal/runtime 均通过。状态和内容摘要一致，未使用真实账号，其他平台仅编译。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-10-f-auth10-1"></a>
- [F-AUTH10-1 treatment](implementation.md#repair-10)
<a id="round-10-f-auth10-2"></a>
- [F-AUTH10-2 treatment](implementation.md#repair-10)
<a id="round-10-f-10-pri1"></a>
- [F-10-PRI1 treatment](implementation.md#repair-10)

<a id="round-11"></a>
### Round 11 — Incremental feature review

[Previous review](#round-10) · [Next review](#round-12) · [Implementation](implementation.md#repair-10).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、2 项 P1、1 项 P2、0 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:5acdb7dff89c81a399a11c59ce46a1180681c379c5c7b151865cba819f298a35。本轮 incremental，基于 sha256:b24a21ffaab63f06bcc60392366498460a1421c819e4fab2a507aad93046c03e，差异 13 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-5acdb7dff89c81a399a11c59ce46a1180681c379c5c7b151865cba819f298a35。
- 清单 124 项，已提交 13、已暂存 0、未暂存 58、未跟踪 56。逐项审查 122、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 66 项，复查合同 C-001。沿用未变的 56 项及未受影响的分区。合并覆盖完整。验证授权、令牌隔离、凭据文件、续期互斥、退出、命令中断和日志上下文。 配置选择沿用原结果。 交互沿用原结果。 模型终态沿用原结果。 工具分区未变。 说明及架构沿用原结果，另有公共参考维护建议。

##### Findings

- [F-11-PRI1][P2] internal/agentops/logsearch/privacy.go:143 — 数组元素间的逗号被当成对象的字段分隔符。公开数组后续元素为行末 Access 或 Refresh，后续详情超过 64 KiB，首个普通匹配因多余预读而丢失。RC-11-PRI1 追踪 internal/agentops/logsearch/privacy.go:141, internal/agentops/logsearch/tool.go:145, internal/tools/registry.go:239。两名审查人分别追踪了对象、数组首项和后续项、跨行值、两种字段与上限。合并相同发现 F-AUTH11-1。
- [F-11-PRI2][P1] internal/agentops/logsearch/privacy.go:126 — 日志中未写完的转义记录只经过完整内容检查。结构化消息在转义的 Access 或 Refresh 值处中断，日志搜索可能将该片段返回给模型。RC-11-PRI2 追踪 internal/privatefile/content.go:147, internal/agentops/logsearch/privacy.go:120, internal/tools/registry.go:239。主审对比普通与带引号的诊断、字段顺序、完整和中断行、命令捕获、文件上限和快照分块。
- [F-AUTH11-2][P1] internal/agentops/logsearch/privacy.go:85 — 清空过长的日志前文时同时丢弃容器信息。前文超过 64 KiB 后凭据键单独占行，下一行才出现冒号及值，按值匹配时可能暴露令牌。RC-AUTH11-2 追踪 internal/agentops/logsearch/privacy.go:143, internal/agentops/logsearch/tool.go:145, internal/tools/registry.go:229。专项核对两种键、分行键值、前文溢出、首次命中和注册表检查。

###### Maintenance Suggestions

- [M-11-PRI1] README.md:321 — 登录章节和常用命令表的账号操作和标志值不一致。 在中英文参考列出账号命令及显式选择已绑定配置的前提。 读者能在同一处查到支持的命令和限制。 README.md:321 和 README.zh-CN.md:321 只列出了原有协议及认证方式。 只更新说明，维持现有命令行为。

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-AUTH6-2 unresolved 常规限长通过，日志源中断仍需覆盖；FU-AUTH9-1 unresolved 完整和分块通过，外部日志中断仍有遗漏；FU-9-PRI2 verified 常规带引号的文字和完整对象中的普通字段已核实，数组另列；FU-AUTH10-1 unresolved 完整和已标记的截断通过，未写完的日志需要保护；FU-AUTH10-2 verified 超时、取消、信号终止及另一输出流溢出已核实；FU-10-PRI1 unresolved 对象值通过，后续数组值仍可能触发额外读取

##### Verification Summary

主审离线运行 go test -mod=readonly -p 1 ./...、go vet -mod=readonly -p 1 ./...、go test -mod=readonly -race -p 1 ./...、gofmt -l cmd internal benchmarks、sh scripts/check-package-tests.sh、git diff --check 5a224446 -- [scope]、go build -mod=readonly -p 1 ./internal/chatgpt 均成功。普通和竞态各 82 包通过，各 81 包缓存。Linux、Windows、Plan 9 amd64 仅交叉编译。专项 go test -mod=readonly -p 1 -race -count=1 -run '^(Test(Login|Catalog|Private.*|UnsafeStore|ConcurrentRenewal|SignoutStopsStaleWrites|Plan.*|Stops.*|Honors.*))$' ./internal/chatgpt ./internal/privatefile ./internal/agentops/logsearch ./internal/shellcmd、go test -mod=readonly -p 1 -race -count=1 -run '^TestPlan(CommandOutput|ClippedOutput|AbortedOutput|BacklogPrivacy|GuardFileTools|HostAliases|RecordOutput|UnclippedPublicFiles|PublicLogResult)$' ./internal/autodev ./internal/benchmark ./internal/slash ./internal/tools ./internal/agentops、go test -mod=readonly -p 1 -race -count=1 -run '^Test(ChatGPT(Selection|Controls|Model.*)|Plan(InterruptCLI|GuardProfileRebind|Wizard.*|NewAccount|Controls|GuardDefault|DeclineDefault|GuardLogout|QueueOrdering|ShutdownReceipt|LoginCommitted|NarrowCatalog|GuardPrompt|Private.*|CheckpointCopy|PublicBackup))$' ./cmd/fox ./internal/configcmd ./internal/tui ./internal/autodev ./internal/checkpoint ./internal/runtime ./internal/memory ./internal/middleware . 均通过。复核前后状态和内容摘要一致。新问题来自源码追踪及合成输入分析，未连接真实账号。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-11-f-11-pri1"></a>
- [F-11-PRI1 treatment](implementation.md#repair-11)
<a id="round-11-f-11-pri2"></a>
- [F-11-PRI2 treatment](implementation.md#repair-11)
<a id="round-11-f-auth11-2"></a>
- [F-AUTH11-2 treatment](implementation.md#repair-11)
<a id="round-11-m-11-pri1"></a>
- [M-11-PRI1 treatment](implementation.md#repair-11)

<a id="round-12"></a>
### Round 12 — Incremental feature review

[Previous review](#round-11) · [Next review](#round-13) · [Implementation](implementation.md#repair-11).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、2 项 P1、0 项 P2、0 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:18de86352cb5638a152c0c20d946976259cfef47d0d20cd47c0f4b474523d63a。本轮 incremental，基于 sha256:5acdb7dff89c81a399a11c59ce46a1180681c379c5c7b151865cba819f298a35，差异 5 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-18de86352cb5638a152c0c20d946976259cfef47d0d20cd47c0f4b474523d63a。
- 清单 124 项，已提交 13、已暂存 0、未暂存 58、未跟踪 56。逐项审查 122、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 107 项，复查合同 C-001, C-002, C-003, C-006。沿用未变的 15 项及未受影响的分区。合并覆盖完整。检查登录、身份、锁、刷新、撤销、隔离和输出保护。 确认 CLI、公开库、无人值守选择和默认费用提示。 验证账号感知的模型表、切换与取消。 响应分区沿用原结果。 工具分区未变。 核对中英文参考、配置和架构。

##### Findings

- [F-12-PRI1][P1] internal/privatefile/content.go:162 — 外层日志结束符被用于闭合内部未写完的凭据对象。先截断诊断正文再序列化，例如截到第一个令牌的结束引号，工具和日志搜索可能返回该令牌。RC-12-PRI1 追踪 internal/privatefile/content.go:133,190,225, internal/agentops/logsearch/privacy.go:115, internal/agentops/logsearch/tool.go:146。两名审查人分别检查了两种凭据、两种截断顺序及带引号的消息。直接封装时在结束引号或逗号处可触发，%q 格式在结束引号前可触发。合并 F-AUTH12-1。
- [F-AUTH12-2][P1] internal/privatefile/content.go:165 — 完整读取已在源头中断的日志时未核实残缺记录。日志写入过程被打断，文件或命令结果未达到 Fox 的读取上限，相同数据在日志搜索中已受保护，仍可经文件工具、命令结果或快照传播。RC-AUTH12-2 追踪 internal/tools/read_file.go:90, internal/tools/registry.go:239, internal/shellcmd/runner.go:155, internal/benchmark/command_validation.go:75, internal/autodev/gitexec.go:50, internal/privatefile/content.go:255。专项追踪了文件、注册表、正常完成的进程、基准测试、自动化和分块复制。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。M-11-PRI1 已验证，两份参考均与 CLI 兼容。FU-AUTH6-2 verified 读取上限前的凭据片段保护已核实；FU-AUTH9-1 verified 对完整、Fox 限长及分块的完整来源已核实；FU-AUTH10-1 unresolved 正文在序列化前中断仍有遗漏；FU-10-PRI1 verified 对象值和数组值均能正常停止；FU-11-PRI1 verified 多层和后续数组元素均验证；FU-11-PRI2 unresolved 先序列化再截断的日志搜索通过，反向顺序遗漏；FU-AUTH11-2 verified 超长前文后的跨行键通过

##### Verification Summary

主审离线运行 go test -mod=readonly -p 1 ./...、go vet -mod=readonly -p 1 ./...、go test -mod=readonly -p 1 -race ./...、gofmt -l cmd internal benchmarks agent、sh scripts/check-package-tests.sh、git diff --check 5a224446 -- [scope]、go build -mod=readonly -p 1 ./internal/chatgpt ./internal/settings ./internal/permission、go test -mod=readonly -p 1 -count=1 ./internal/agentops/logsearch ./internal/privatefile -run TestPlan、go test -mod=readonly -p 1 -count=1 -race ./internal/agentops/logsearch ./internal/privatefile -run TestPlan 均成功。普通和竞态各 82 包通过，各 81 包缓存。Linux、Windows、FreeBSD amd64 仅交叉编译。专项 go test -p 1 -mod=readonly -count=1 -race ./internal/privatefile ./internal/agentops/logsearch ./internal/chatgpt 通过。前后状态和内容摘要一致。新问题依据确定性代码路径，未连接真实账号。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-12-f-12-pri1"></a>
- [F-12-PRI1 treatment](implementation.md#repair-12)
<a id="round-12-f-auth12-2"></a>
- [F-AUTH12-2 treatment](implementation.md#repair-12)

<a id="round-13"></a>
### Round 13 — Incremental feature review

[Previous review](#round-12) · [Next review](#round-14) · [Implementation](implementation.md#repair-12).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、2 项 P1、1 项 P2、0 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:ef1a9075beb5f82efb44adb868a1ec621d5434f62de784294fa9efbca7891a76。本轮 incremental，基于 sha256:18de86352cb5638a152c0c20d946976259cfef47d0d20cd47c0f4b474523d63a，差异 18 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-ef1a9075beb5f82efb44adb868a1ec621d5434f62de784294fa9efbca7891a76。
- 清单 125 项，已提交 13、已暂存 0、未暂存 58、未跟踪 57。逐项审查 123、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 80 项，复查合同 C-001, C-006。沿用未变的 43 项及未受影响的分区。合并覆盖完整。核对授权、撤销、轮换、文件、命令、日志和备份的行为。 配置分区沿用原结果。 交互沿用原结果。 响应分区沿用原结果。 工具分区未变。 检查最新范围、外部副本规则、命令及包边界。

##### Findings

- [F-13-PRI1][P1] internal/agentops/logsearch/privacy.go:150 — 跨行检查只保留最内层记录的身份。具有 Host 和 Accounts 的存储副本分成多行，令牌位于内部对象，首次匹配可能将令牌返回给模型。RC-13-PRI1 追踪 internal/agentops/logsearch/privacy.go:115, internal/agentops/logsearch/tool.go:146, internal/tools/registry.go:235, internal/privatefile/content.go:69。主审追踪两种字段、外层包装、中断来源与完整文件和备份。
- [F-AUTH13-1][P1] internal/agentops/logsearch/privacy.go:128 — 方括号使未完成的纯文本诊断被视为数组字符串。引号内的账号记录未闭合，方括号出现在本行或前文，结果行和注册表检查可能放行凭据。RC-AUTH13-1 追踪 internal/agentops/logsearch/privacy.go:128, internal/tools/registry.go:235, internal/privatefile/content.go:150, cmd/agentops/runtime_execution.go:231。专项对比两种字段、本行及前序方括号、纯文本、文件和备份检查。
- [F-AUTH13-2][P2] internal/agentops/logsearch/privacy.go:97 — 将后续普通日志引发的 JSON 语法错误认作私有记录。不带身份的外部权限片段后还有普通日志行且已读到文件末尾，中断正常日志搜索。RC-AUTH13-2 追踪 internal/agentops/logsearch/tool.go:150, internal/privatefile/content.go:153。专项比较两种字段、后续记录、实际文件末尾、预读上限及备份。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-AUTH10-1 unresolved 转义诊断通过，方括号内的纯文本仍有问题；FU-11-PRI2 verified 日志序列化后中断的样例通过；FU-12-PRI1 verified 两种封装顺序和嵌套的测试通过；FU-AUTH12-2 verified 文件、命令和检查点均验证

##### Verification Summary

主审离线运行 go test -p 1 ./...、go vet -p 1 ./...、go test -race -p 1 ./...、gofmt -l cmd internal benchmarks agent、sh scripts/check-package-tests.sh、git diff --check 5a224446 -- [scope]、go build -p 1 ./internal/chatgpt、go test -p 1 -run 'TestPlan(External|Source|Nested|Log|JSON|Wrapped|Public|Fragments|Complete)' ./internal/privatefile ./internal/tools ./internal/agentops ./internal/agentops/logsearch 均成功。普通和竞态各 82 包通过，各 81 包缓存。Linux、Windows amd64 仅交叉编译。专项 go test -mod=readonly -count=1 -p 1 -race -run '^Test(Login|Catalog|Private.*|UnsafeStore|ConcurrentRenewal|SignoutStopsStaleWrites|Plan.*|StopsAfterLimit.*|HonorsCanceledContext.*)$' ./internal/chatgpt ./internal/privatefile ./internal/agentops/logsearch、go test -mod=readonly -count=1 -p 1 -race -run '^TestPlan(SourceBoundary|PrivateCheckpoint|CheckpointCopy|PublicBackup|PublicLogResult|PublicReportSelection|UnclippedPublicFiles|HostAliases)$' ./internal/tools ./internal/checkpoint ./internal/agentops 均通过。每项前后状态和内容摘要一致。发现来自确定性代码路径，未连接真实账号。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-13-f-13-pri1"></a>
- [F-13-PRI1 treatment](implementation.md#repair-13)
<a id="round-13-f-auth13-1"></a>
- [F-AUTH13-1 treatment](implementation.md#repair-13)
<a id="round-13-f-auth13-2"></a>
- [F-AUTH13-2 treatment](implementation.md#repair-13)

<a id="round-14"></a>
### Round 14 — Incremental feature review

[Previous review](#round-13) · [Next review](#round-15) · [Implementation](implementation.md#repair-13).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、1 项 P1、0 项 P2、0 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:5a97397dfee9823f3b046f3b7414c7f7d82399c4fe3d6f454aded1be547adbab。本轮 incremental，基于 sha256:ef1a9075beb5f82efb44adb868a1ec621d5434f62de784294fa9efbca7891a76，差异 3 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-5a97397dfee9823f3b046f3b7414c7f7d82399c4fe3d6f454aded1be547adbab。
- 清单 125 项，已提交 13、已暂存 0、未暂存 58、未跟踪 57。逐项审查 123、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 67 项，复查合同 C-001。沿用未变的 56 项及未受影响的分区。合并覆盖完整。检查登录、签名、续期、退出、授权选择、命令、普通和结构化日志、私有文件及备份。 配置分区沿用原结果。 交互沿用原结果。 响应分区沿用原结果。 工具分区未变。 资料沿用原结果。

##### Findings

- [F-14-PRI1][P1] internal/privatefile/content.go:102 — 前序未闭合的花括号改变了纯文本引号的含义。普通权限片段后紧跟带引号的诊断，或 Go 结构体的花括号包围该诊断，内层账号字段可能在日志、命令、文件和备份检查时被跳过。RC-14-PRI1 追踪 internal/privatefile/content.go:105,176,220, internal/agentops/logsearch/tool.go:150, internal/tools/registry.go:235, internal/tools/read_file.go:90, internal/checkpoint/fs.go:67。合并 F-AUTH14-1。主审核对相邻两行，专项检查 Go 结构体输出。两种字段均受影响，真实转义的消息和 %q 有独立解析。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-AUTH10-1 unresolved 真实转义和分块已通过，带花括号的纯文本仍需验证；FU-13-PRI1 verified 跨行存储身份及两种顺序已验证；FU-AUTH13-1 unresolved 独立样例通过，前序未闭合对象仍会干扰；FU-AUTH13-2 verified 普通权限残片后接普通文本已核实

##### Verification Summary

主审离线运行 go test ./...、go test -race ./...、go vet ./...、gofmt -l cmd internal benchmarks agent、sh scripts/check-package-tests.sh、git diff --check 5a224446 -- agent cmd internal benchmarks docs README.md README.zh-CN.md、go build ./internal/chatgpt ./internal/settings、go test -run 'Test(Plan|Private|Login|ConcurrentRenewal|Signout|DVAOP006|Catalog|ChatGPT|Unsafe)' ./internal/privatefile ./internal/agentops/logsearch ./internal/agentops ./internal/tools ./internal/chatgpt ./internal/checkpoint ./internal/configcmd ./internal/tui ./internal/shellcmd ./internal/autodev ./internal/slash ./internal/benchmark ./internal/middleware ./internal/memory ./internal/runtime ./cmd/fox 均成功。普通和竞态各 82 包通过，各 81 包缓存。16 包专项未命中缓存。Linux、Windows amd64 仅交叉编译。专项 go test -p 1 -count=1 -race ./internal/chatgpt ./internal/privatefile ./internal/agentops/logsearch、go test -p 1 -count=1 -run '^Test(Plan(SourceBoundary|GuardFileTools|HostAliases|RecordOutput|ClippedOutput|UnclippedPublicFiles|PrivateCheckpoint|CheckpointCopy|PublicBackup|PublicLogResult|PublicReportSelection|PrivateTrack|PrivateState|PrivatePrompt|AbortedOutput|CommandOutput|BacklogPrivacy|GuardPrompt|GuardLogout|LoginCommitted|ShutdownReceipt|InterruptCLI|Controls|NewAccount|Wizard|GuardProfileRebind)|ChatGPT(Controls|Selection))$' ./internal/{tools,agentops,checkpoint,middleware,memory,runtime,shellcmd,autodev,benchmark,slash,configcmd,tui} ./cmd/fox 均通过。第二组初次命令引号错误，在执行前被拒绝，更正后通过。每项前后状态和内容摘要一致。新发现来自确定性代码路径，未连接真实账号。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-14-f-14-pri1"></a>
- [F-14-PRI1 treatment](implementation.md#repair-14)

<a id="round-15"></a>
### Round 15 — Incremental feature review

[Previous review](#round-14) · [Next review](#round-16) · [Implementation](implementation.md#repair-14).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、1 项 P1、1 项 P2、1 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:e06430a9b191721c094afae19f52e58dcbb0667319f1d665fd84bc4269d98c8f。本轮 incremental，基于 sha256:5a97397dfee9823f3b046f3b7414c7f7d82399c4fe3d6f454aded1be547adbab，差异 35 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-e06430a9b191721c094afae19f52e58dcbb0667319f1d665fd84bc4269d98c8f。
- 清单 120 项，已提交 13、已暂存 0、未暂存 55、未跟踪 55。逐项审查 118、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 108 项（其中 5 项已退出本次目标），复查合同 C-001, C-002, C-003, C-006。沿用未变的 15 项及未受影响的分区。合并覆盖完整。检查登录、签名、撤销、轮换、锁、完整凭据输出、日志及备份边界。 核对命令、宿主、自动化入口及拒绝路径。 检查模型切换、账号生命周期及排队。 模型适配分区沿用原结果。 工具分区未变。 核对最终 DEC-003 和包边界，退出目标的两项新增文件和三项恢复基线的文件均核实。

##### Findings

- [F-15-PRI1][P2] internal/privatefile/content.go:18 — 完整文件检查只识别 JSON。Windows 将凭据写成 DPAPI 密文，独立副本具有不同文件身份，可能读取或备份密文，不涉及已证实的明文泄露。RC-15-PRI1 追踪 internal/chatgpt/lock_windows.go:21, internal/chatgpt/store.go:215, internal/tools/read_file.go:90, internal/tools/registry.go:239, internal/checkpoint/fs.go:67, internal/shellcmd/runner.go:142。合并 F-AUTH15-1。两位审查人对比两个平台的实际写入格式和命令、文件及备份检查。
- [F-15-PRI2][P1] cmd/fox/main.go:550 — 完整账号文件可作为任务输入。自动化误把原始账号文件重定向到 fox exec 的标准输入，运行记录和模型请求可能包含凭据。RC-15-PRI2 追踪 internal/cli/run.go:55, internal/app/runtime_application.go:83, internal/runtime/session_lifecycle.go:244, internal/session/run.go:36, internal/runtime/context_controller.go:412, internal/provider/responses.go:131。主审追踪 CLI、TUI、Go 宿主、远程入口、现有提供方和运行持久化路径。
- [F-AUTH15-2][P3] internal/tools/registry.go:239 — 宽泛的账号映射判断可能拦截普通服务统计。两行普通日志命中后拼成带 Host 和 Accounts 计数字段的 JSON，普通匹配结果可能被注册表误判为凭据。RC-AUTH15-2 追踪 internal/privatefile/content.go:21, internal/agentops/logsearch/tool.go:146, internal/checkpoint/fs.go:67。专项核对一个或多个匹配、间隔行、字段顺序和备份。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-AUTH10-1 superseded 最终 DEC-003 撤回外部消息解析，命令和文件完整输出另查；FU-AUTH13-1 superseded 最终 DEC-003 撤回外部片段识别，普通日志提前停止测试通过；FU-14-PRI1 superseded 最终 DEC-003 撤回花括号和拼接样例，核实普通权限字段与完整凭据文件的保留要求

##### Verification Summary

主审离线运行 go test ./...、go vet ./...、go test -race ./...、gofmt -l agent cmd internal benchmarks、sh scripts/check-package-tests.sh、git diff --check 5a224446 -- [scope]、go build ./internal/chatgpt ./internal/settings 均成功。普通和竞态各 82 包通过，各 81 包缓存。Linux、Windows、FreeBSD、Plan 9 amd64 仅交叉编译。专项 go test -race -count=1 -buildvcs=false -mod=readonly -p 1 -run '^Test(PrivatePaths|PrivateRegistrations|PrivateStore.*|Login|Catalog|ConcurrentRenewal|UnsafeStore|SignoutStopsStaleWrites|Plan(GuardFileTools|RejectedRefresh|GuardRefresh|InterruptedLogout|PrivateCheckpoint|CheckpointCopy|PublicBackup|AuxiliaryReview|CommandOutput|StoreBoundary|StoreOutput|HostAliases|UnclippedPublicFiles|LogAlias|OrdinaryLogLimit|LogStore)|StopsAfterLimitWithoutDrainingReader|HonorsCanceledContextBeforeScanning)$' ./internal/{chatgpt,privatefile,agentops/logsearch,tools,checkpoint,benchmark,permission,autodev,slash} 九包通过。每项前后状态和内容摘要一致。发现来自确定性代码路径，未连接真实账号。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-15-f-15-pri1"></a>
- [F-15-PRI1 treatment](implementation.md#repair-15)
<a id="round-15-f-15-pri2"></a>
- [F-15-PRI2 treatment](implementation.md#repair-15)
<a id="round-15-f-auth15-2"></a>
- [F-AUTH15-2 treatment](implementation.md#repair-15)

<a id="round-16"></a>
### Round 16 — Incremental feature review

[Previous review](#round-15) · [Next review](#round-17) · [Implementation](implementation.md#repair-15).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、1 项 P1、1 项 P2、0 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:e9720ee9eb379983fa0121f9e97dc0e4b99cb35f5f46548a092f6250102daee4。本轮 incremental，基于 sha256:e06430a9b191721c094afae19f52e58dcbb0667319f1d665fd84bc4269d98c8f，差异 10 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-e9720ee9eb379983fa0121f9e97dc0e4b99cb35f5f46548a092f6250102daee4。
- 清单 121 项，已提交 13、已暂存 0、未暂存 56、未跟踪 55。逐项审查 119、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 76 项（其中 0 项已退出本次目标），复查合同 C-001, C-006。沿用未变的 43 项及未受影响的分区。合并覆盖完整。核对授权、签名、账号隔离、续期、锁、登出和完整文件在命令、日志、备份、扩展及运行入口的传播。 配置分区未变。 终端模型分区未变。 请求适配分区未变。 工具分区未变。 复查最终 DEC-003、文档与包依赖。

##### Findings

- [F-16-PRI1][P2] internal/privatefile/content.go:27 — 普通权限报告仍会被误判为账号文件。查询匹配两行含主机 UUID、服务名及账号读取权限的普通日志，结果在注册表重新解析后消失，紧凑的 ID 加计数也可能误中。RC-16-PRI1 追踪 internal/agentops/logsearch/tool.go:146, internal/tools/registry.go:239, internal/privatefile/content.go:16, internal/checkpoint/fs.go:67。合并 F-AUTH16-1。两位审查人追踪逐行读取、拼接、命令输出、文件和运行入口。没有额外预读。
- [F-AUTH16-2][P1] internal/runtime/session_lifecycle.go:222 — 常规运行检查未覆盖独立输入路径。将整份账号文件交给手动压缩、工作流扩展或提问表单，压缩请求或扩展收到原文，扩展输出可能回显，表单答案经 Fox 转义后可能进入下一轮模型。RC-AUTH16-2 追踪 internal/runtime/context_controller.go:162, internal/runtimecompaction/adapter.go:146, internal/scenarioexec/workflow.go:88, internal/scenarioexec/workflow.go:90, internal/tools/ask_user_question.go:361, internal/tools/registry.go:239, internal/engine/target.go:580。专项核实常规、嵌入式及自动任务使用 BeginRun，另追踪手动摘要、场景参数与输出、原始回答到工具消息。触发需要整份文件，未发现正常授权产生此类输入。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-15-PRI1 verified 实际平台写入和合成的 Windows 文件头在读取、输出与备份检查中受保护；FU-15-PRI2 unresolved 主审确认常规任务的两个输入在持久化前检查。专项发现独立手动压缩等入口仍可传入完整文件；FU-AUTH15-2 unresolved 普通数值统计通过，嵌套权限报告仍被过滤

##### Verification Summary

主审离线执行 go test -p 1 ./...、go vet -p 1 ./...、go test -race -p 1 ./...、gofmt -l cmd internal benchmarks、sh scripts/check-package-tests.sh、git diff --check 5a224446 -- [scope]、go build -p 1 ./internal/chatgpt 均成功。普通和竞态各 81 包缓存。Linux、Windows 的 amd64、arm64 仅交叉编译。专项 go test -p 1 -mod=readonly -buildvcs=false -count=1 -run '^Test(Login|Catalog|PrivateRegistrations|UnsafeStore|PrivateStoreRejectsHardLinks|PrivateStorePreservesReadableGrant|ConcurrentRenewal|PlanRejectedRefresh|SignoutStopsStaleWrites|PlanGuardRefresh|PlanInterruptedLogout|PlanWrittenStore|PrivatePaths|PlanStoreBoundary|PlanSealedStore|PlanAccountStatistics|PlanStoreAdmission|PlanStoreOutput|PlanGuardFileTools|PlanHostAliases|PlanPublicLogResult|PlanPublicReportSelection|PlanLogAlias|PlanLogStore|PlanOrdinaryLogLimit|StopsAfterLimitWithoutDrainingReader|HonorsCanceledContextBeforeScanning)$' ./internal/{chatgpt,privatefile,agentops/logsearch,agentops,tools,runtime}、go test -p 1 -mod=readonly -buildvcs=false -count=1 -run '^TestPlan(PrivateState|PrivatePrompt|PrivateTrack|PrivateCheckpoint|CheckpointCopy|PublicBackup|CommandOutput|GuardPrompt)$' ./internal/{checkpoint,memory,middleware,runtime,slash,autodev,benchmark} 均通过。状态和内容摘要前后一致。发现来自确定性代码路径，未使用真实账号。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-16-f-16-pri1"></a>
- [F-16-PRI1 treatment](implementation.md#repair-16)
<a id="round-16-f-auth16-2"></a>
- [F-AUTH16-2 treatment](implementation.md#repair-16)

<a id="round-17"></a>
### Round 17 — Incremental feature review

[Previous review](#round-16) · [Next review](#round-18) · [Implementation](implementation.md#repair-16).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、3 项 P1、1 项 P2、0 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:7db156a11081f5675c2b064b735281ff84ce8fb7b5ec5c5df698219839eb12cb。本轮 incremental，基于 sha256:e9720ee9eb379983fa0121f9e97dc0e4b99cb35f5f46548a092f6250102daee4，差异 20 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-7db156a11081f5675c2b064b735281ff84ce8fb7b5ec5c5df698219839eb12cb。
- 清单 127 项，已提交 13、已暂存 0、未暂存 61、未跟踪 56。逐项审查 125、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 82 项（其中 0 项已退出本次目标），复查合同 C-001, C-006。沿用未变的 43 项及未受影响的分区。合并覆盖完整。复查账号、登录、令牌更新和文件访问，检查直接任务、命令、权限、工作流输入与输出。 配置分区沿用。 终端模型分区沿用。 请求适配分区沿用。 工具分区沿用。 复核 DEC-003、任务、依赖约束和日志兼容性。

##### Findings

- [F-17-PRI1][P1] internal/slash/executor.go:226 — 直接粘贴的完整文件在命令解析时失去标识。用户自行将账号文件全文作为派生任务命令参数，Fox 解析时去除引号，子任务的记录和请求可能保留令牌，命令准备也可能使用这些参数。RC-17-PRI1 追踪 internal/slash/executor.go:157, internal/slash/arguments.go:33, internal/slash/executor.go:238, cmd/fox/tui_runtime.go:1248, internal/runtime/child_runner.go:289, internal/slash/shell.go:118。合并 F-AUTH17-2。两位审查人对比内联与子任务，后者没有原文作为 DisplayPrompt。
- [F-AUTH17-1][P1] internal/tools/registry.go:229 — 工具拒绝反馈在基础注册表之外生成。用户自行粘贴整个账户文件作为权限拒绝理由，回复内容可进入工具结果、观察者、会话和模型。RC-AUTH17-1 追踪 internal/tui/model.go:1424, internal/permission/coordinator.go:228, internal/permission/coordinator.go:289, internal/agenthost/tools.go:72, internal/registryexec/adapter.go:50, internal/engine/target.go:572。专项检查 TUI、Go、远程、场景权限拒绝及计划反馈。
- [F-17-PRI2][P1] internal/scenarioexec/workflow.go:96 — 扩展失败的附带结果仍保留完整文件。同用户的扩展主动返回整个账号文件，同时报告失败，公开错误链或消息可能携带相同数据。RC-17-PRI2 追踪 extension/serve.go:166, extension/peer.go:301, extension/client.go:106, internal/scenarioexec/dispatcher.go:149, internal/scenarioexec/observation.go:41, internal/tui/scenarios.go:418。主审核对成功、失败、进度、Go 调用方及显示。RPCError.Data.Output 与返回结果共享来源。
- [F-17-PRI3][P2] internal/scenarioexec/router.go:82 — 拒绝进度事件时使用了会关闭共享连接的错误类型。扩展把完整文件作为进度发送，路由器返回普通错误，正常的其他会话也可能被断开。RC-17-PRI3 追踪 extension/client.go:194, extension/peer.go:67, internal/extensionproc/invocation.go:102, internal/extensionproc/process.go:62, internal/extensionproc/worker.go:185。主审对比拒绝、忙碌和传输失败。既有 REQ-017 约定进度不控制调用完成。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-15-PRI2 unresolved 常规运行拒绝完整文件，直接粘贴为派生任务参数仍可能传入；FU-AUTH15-2 verified 普通数值统计和嵌套权限均通过；FU-16-PRI1 verified 单行和多行报告经原有扫描及注册表无误拦，整份文件受保护；FU-AUTH16-2 unresolved 压缩、问答和通常的工作流参数及输出已验证，主审发现错误链仍有副本

##### Verification Summary

主审离线执行 go test -p 1 -mod=readonly ./...、go vet -p 1 -mod=readonly ./...、go test -race -p 1 -mod=readonly ./...、gofmt -l cmd internal benchmarks agent fox extension、sh scripts/check-package-tests.sh、git diff --check 5a224446 -- [82 scope paths]、go test -c -p 1 -mod=readonly -o /dev/null ./internal/chatgpt、go test -p 1 -mod=readonly -run 'Test(Plan|ChatGPT|Login|Private|ConcurrentRenewal|StopsAfterLimit|HonorsCanceled|ClientPreserves|Workflow|Signout)' ./internal/{chatgpt,privatefile,runtime,scenarioexec,slash,tools,checkpoint,agentops,agentops/logsearch,autodev,benchmark,tui,configcmd} ./cmd/fox ./extension 均通过。普通及竞态均 82 包通过、81 包缓存。Windows、Linux、Darwin 测试二进制编译覆盖 amd64 与 arm64，FreeBSD 与 Plan 9 仅 amd64。专项 go test -mod=readonly -race -count=1 -p 1 -run '^(TestPlan|TestLogin|TestCatalog|TestPrivate|TestUnsafeStore|TestConcurrentRenewal|TestSignout|TestStopsAfterLimit|TestHonorsCanceledContext)' ./internal/{chatgpt,privatefile,agentops/logsearch,tools,runtime,scenarioexec}、go test -mod=readonly -race -count=1 -p 1 -run '^(TestPlan(PublicLogResult|PublicReportSelection|AccountStatistics|CommandOutput|PrivateCheckpoint|CheckpointCopy|PublicBackup|PrivateTrack|PrivateState|AuxiliaryReview)|TestCoreLibraryBaselineRawArguments|TestExecutor_ForkMode_CallsRunner|TestPermissionAdapterPreservesApprovalSemantics|TestDVAOP006LogSearch.*|TestTUIInteractiveTargetForkCarriesParentPermissionEvidence|TestTUIScenarioPreparationApproval|TestTUIScenarioForkGrantIncludesSkillArguments)$' ./internal/{agentops,autodev,benchmark,checkpoint,middleware,memory,slash,permission,interactionruntime} ./cmd/fox 共 16 包通过。状态和内容摘要前后一致。未使用真实账号。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-17-f-17-pri1"></a>
- [F-17-PRI1 treatment](implementation.md#repair-17)
<a id="round-17-f-auth17-1"></a>
- [F-AUTH17-1 treatment](implementation.md#repair-17)
<a id="round-17-f-17-pri2"></a>
- [F-17-PRI2 treatment](implementation.md#repair-17)
<a id="round-17-f-17-pri3"></a>
- [F-17-PRI3 treatment](implementation.md#repair-17)

<a id="round-18"></a>
### Round 18 — Incremental feature review

[Previous review](#round-17) · [Next review](#round-19) · [Implementation](implementation.md#repair-17).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、0 项 P1、0 项 P2、2 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:b86181bbebbba4b57c585baa797143c0bbb383d4911650d32bec7ef072bf8b90。本轮 incremental，基于 sha256:7db156a11081f5675c2b064b735281ff84ce8fb7b5ec5c5df698219839eb12cb，差异 24 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-b86181bbebbba4b57c585baa797143c0bbb383d4911650d32bec7ef072bf8b90。
- 清单 119 项，已提交 13、已暂存 0、未暂存 53、未跟踪 56。逐项审查 117、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 110 项（其中 8 项已退出本次目标），复查合同 C-001, C-002, C-003, C-006。沿用未变的 15 项及未受影响的分区。合并覆盖完整。核查授权、续期、退出、固定服务、文件别名、内置工具、命令与日志。 复查 CLI、宿主、任务选项及冲突处理。 复查目录显示、切换与恢复。 请求分区沿用。 工具分区沿用。 复查双语文档与 12 月 16 日的来源约定。八个退出清单的路径均与原版相同。

##### Findings

- [F-18-PRI1][P3] internal/tui/chatgpt.go:218 — 模型列表不显示已下架的当前模型。已保存的 ID 或本次 -model 指定的 ID 不在非空目录内，只看到高亮的第一个候选，无法确认实际生效的 ID。未发生自动切换。RC-18-PRI1 追踪 internal/tui/chatgpt.go:145, internal/tui/view.go:235, internal/tui/model.go:2805。主审比较目录内外、手动选择、状态、确认与取消。
- [F-18-PRI2][P3] cmd/fox/chatgpt.go:32 — 目录失败时建议在未绑定的会话使用 /model。登录成功但目录获取失败，或向导取得无效目录，未绑定的 /model 只显示原模型。首次配置尚无可用会话，部分提示无法执行。RC-18-PRI2 追踪 internal/tui/model.go:2805, internal/chatgpt/api.go:47, internal/chatgpt/api.go:55, internal/configcmd/chatgpt.go:86, internal/configcmd/chatgpt.go:124。主审对比首次配置、重新授权、已绑定和未绑定会话。非订阅会话另有有效登录建议。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-15-PRI2 superseded 12 月 16 日 DEC-003 将主动提供的输入排除在外，核对 BeginRun；FU-AUTH16-2 superseded DEC-003 对手动摘要、交互回答及可信扩展不再要求拦截；FU-17-PRI1 verified 检查了新边界，slash 原始参数沿用原有处理，命令输出仍单独检查；FU-AUTH17-1 verified 拒绝反馈按原语义传递，用户主动输入的拦截要求已撤回；FU-17-PRI2 verified 独立扩展的成功、失败和部分结果按原协议交付，拦截要求已撤回；FU-17-PRI3 verified 原进度处理保持连接，TestClientProgressRejectionKeepsPeerOpen 和 TestLateProgressAfterCancelKeepsOtherInvocationAlive 通过

##### Verification Summary

主审离线执行 go test -p 1 ./...、go vet -p 1 ./...、go test -p 1 -race ./...、gofmt -l agent cmd internal benchmarks、sh scripts/check-package-tests.sh、git diff --no-ext-diff --check 5a224446 -- [scope]、go build -p 1 ./internal/chatgpt ./internal/settings、go test -p 1 -count=1 -run 'Test(Plan|ChatGPT|Workflow|ClientProgress|HonorsCanceled|StopsAfter|Login|Catalog|Private|ConcurrentRenewal|Signout|ExplicitChatGPT)' ./extension ./internal/{scenarioexec,chatgpt,configcmd,llmresolve,agenthost,permission,provider,agentops/logsearch,privatefile,runtime,tools,slash,tui} ./cmd/fox 均通过。普通及竞态均 82 包通过、81 包缓存，定向 15 包重新运行。Linux、Windows 与 Plan 9 amd64 仅交叉编译。授权专项 go test -p 1 -mod=readonly -race -count=1 -run [authorization, consumer and interaction checks] 三组通过。状态和内容摘要无变化。专项认定五条旧拦截约定撤回，主审进一步核实命令、拒绝和失败返回按新边界运行。覆盖本地回环与独立客户端文件锁，未连接真实账号。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-18-f-18-pri1"></a>
- [F-18-PRI1 treatment](implementation.md#repair-18)
<a id="round-18-f-18-pri2"></a>
- [F-18-PRI2 treatment](implementation.md#repair-18)

<a id="round-19"></a>
### Round 19 — Incremental feature review

[Previous review](#round-18) · [Next review](#round-20) · [Implementation](implementation.md#repair-18).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、0 项 P1、0 项 P2、1 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:439d055630606d646fef913edd01dc65c76081c6ff92cce084f6856160fb356f。本轮 incremental，基于 sha256:b86181bbebbba4b57c585baa797143c0bbb383d4911650d32bec7ef072bf8b90，差异 8 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-439d055630606d646fef913edd01dc65c76081c6ff92cce084f6856160fb356f。
- 清单 119 项，已提交 13、已暂存 0、未暂存 53、未跟踪 56。逐项审查 117、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 92 项（其中 0 项已退出本次目标），复查合同 C-001, C-002, C-003, C-004。沿用未变的 25 项及未受影响的分区。合并覆盖完整。核对登录、令牌生命周期、锁与内置文件保护。 核对设置、重绑、显式宿主选择和配置缺失。 核对当前模型标识、取消、登录及目录恢复。 核对流式和聚合响应、工具、图片、计量、严格结构及取消。 工具分区沿用。 文档分区沿用。

##### Findings

- [F-19-AUTH1][P3] internal/chatgpt/api.go:42 — 目录或授权超时缺少恢复指引。直接打开模型目录时未在 20 秒内收到响应头，或浏览器登录等待超过五分钟，终端仅显示底层超时信息，缺少重试操作。RC-19-AUTH1 追踪 internal/chatgpt/session.go:63, cmd/fox/chatgpt.go:34, internal/tui/chatgpt.go:90, internal/chatgpt/login.go:74, internal/configcmd/chatgpt.go:42。授权专项追踪回调、交换、验签、目录、手动取消和退出。主审验证了向导和登录后的目录提示。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-18-PRI1 verified TestPlanUnlistedModel、TestPlanNarrowCatalog 和 TestChatGPTModelCatalog 验证当前项、顺序和取消；FU-18-PRI2 unresolved 主审验证普通目录、向导、绑定及非绑定会话的登录提示，专项发现主动取目录超时缺少建议

##### Verification Summary

主审离线执行 go test ./...、go vet ./...、go test -race ./...、gofmt -l cmd internal benchmarks agent、sh scripts/check-package-tests.sh、go build ./internal/chatgpt ./internal/settings、git diff --no-ext-diff --no-textconv --check 5a224446 -- [92 paths]、git diff --no-index --no-ext-diff --no-textconv --check /dev/null [path]、go test -run 'ChatGPT|Plan|Catalog|Models' ./internal/chatgpt ./cmd/fox ./internal/configcmd ./internal/tui，44 个未跟踪文件的 no-index 返回预期的差异码 1，无空白错误。其余均成功。常规及竞态各 82 包通过、81 包缓存，定向 4 包实际运行。Linux、Windows amd64 仅交叉编译。授权专项 go test -mod=readonly -p 1 -race -count=1 -run '^(TestLogin|TestCatalog|TestPrivate.*|TestUnsafeStore|TestConcurrentRenewal|TestSignoutStopsStaleWrites|TestPlan.*|TestStopsAfterLimitWithoutDrainingReader|TestHonorsCanceledContextBeforeScanning)$' ./internal/{chatgpt,privatefile,agentops/logsearch,tools,checkpoint}、go test -mod=readonly -p 1 -count=1 -run '^(TestChatGPT.*|TestPlan(LoginRecovery|UnlistedModel|NarrowCatalog|NewAccount|Wizard.*|Controls|GuardDefault|DeclineDefault|GuardLogout|LoginCommitted|QueueOrdering|ShutdownReceipt|GuardProfileRebind|RecoveryMessages|FailedStreamUsesErrorOnly|GuardStreams|GuardRecovery|ToolScope|FinalOutput))$' ./internal/{provider,configcmd,tui} ./cmd/fox、go test -mod=readonly -p 1 -count=1 -run '^(TestExplicitChatGPTModel|TestPlan(AuxiliaryReview|Selection|GuardReplacement|Settings.*|MixedSettings|PrivatePrompt|CommandOutput|GuardPrompt|PrivateState|PrivateTrack|PublicLogResult|PublicReportSelection|AccountStatistics))$' ./internal/{permission,settings,llmresolve,agenthost,runtime,slash,benchmark,autodev,memory,middleware,agentops} 共 20 包通过。状态与内容摘要未变。超时依据代码追踪，未连接真实账号。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-19-f-19-auth1"></a>
- [F-19-AUTH1 treatment](implementation.md#repair-19)

<a id="round-20"></a>
### Round 20 — Incremental feature review

[Previous review](#round-19) · [Next review](#round-21) · [Implementation](implementation.md#repair-19).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、0 项 P1、0 项 P2、2 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:cf8286282fdcbdf03e9c3f9d20a4ffa32782bcac0f69ad9e68d0ebb5f4c1bbfb。本轮 incremental，基于 sha256:439d055630606d646fef913edd01dc65c76081c6ff92cce084f6856160fb356f，差异 3 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-cf8286282fdcbdf03e9c3f9d20a4ffa32782bcac0f69ad9e68d0ebb5f4c1bbfb。
- 清单 119 项，已提交 13、已暂存 0、未暂存 53、未跟踪 56。逐项审查 117、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 76 项（其中 0 项已退出本次目标），复查合同 C-001, C-003, C-004。沿用未变的 41 项及未受影响的分区。合并覆盖完整。复查授权、更新锁、退出、文件和内置工具。 配置分区沿用。 核对配置、选择、队列、超时和取消。 核对聚合与流式结果、用量、工具和权限审查。 工具分区沿用。 文档分区沿用。

##### Findings

- [F-20-PRI1][P3] internal/chatgpt/session.go:89 — 响应正文解码覆盖了取消和超时。收到响应头后读取令牌、签名密钥或目录时中断，主动取消可能被显示为登录失败，超时也缺少对应恢复提示。RC-20-PRI1 追踪 internal/chatgpt/login.go:150, internal/chatgpt/api.go:49, internal/tui/chatgpt.go:115, internal/provider/responses.go:209。合并 F-20-AUTH1。核对浏览器回调、锁、响应头、正文、流读取和手动取消。
- [F-20-PRI2][P3] internal/chatgpt/api.go:146 — 推理强度拒绝提示使用不存在的命令形式。HTTP 或流式错误建议用户输入 /effort auto，终端只接受不带参数的选择器命令，照做会失败。RC-20-PRI2 追踪 internal/tui/model.go:2924, internal/provider/responses.go:209。主审对比 HTTP、SSE、目录和命令解析，历史 DEC-002 要求使用选择器。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-18-PRI2 verified 向导和绑定、未绑定会话分别提供可用的恢复操作，原选择不变；FU-19-AUTH1 unresolved 响应头前的超时可识别，读取正文阶段错误被覆盖

##### Verification Summary

主审离线执行 go test -p 1 ./...、go vet -p 1 ./...、go test -race -p 1 ./...、gofmt -l cmd internal benchmarks、sh scripts/check-package-tests.sh、git diff --no-ext-diff --check 5a224446 -- [scope]、go build -p 1 ./internal/chatgpt、go test -p 1 ./internal/chatgpt ./internal/provider ./internal/configcmd ./cmd/fox ./internal/tui -run 'Test(PlanDeadlines|Catalog|Login|PlanLoginRecovery|PlanWizard|PlanRecoveryMessages|ModelSlashCommandEffortWithArgumentDoesNotSet|ChatGPTResponses|PlanLoginCommitted)$' 均通过。常规和竞态各 82 包通过，各 81 包缓存。定向 5 包实际执行。Linux、Windows amd64 仅编译。专项 go test -p 1 -race -count=1 -mod=readonly ./internal/chatgpt ./internal/privatefile、go test -p 1 -mod=readonly -count=1 -run '^Test(Plan(LoginRecovery|Wizard|NewAccount|LoginCommitted|AuxiliaryReview|FailedStreamUsesErrorOnly|GuardStreams|GuardRecovery|RecoveryMessages|GuardLogout|QueueOrdering|ShutdownReceipt|PrivateCheckpoint|CheckpointCopy|PublicBackup|CommandOutput|PrivatePrompt|GuardFileTools|HostAliases|StoreOutput|UnclippedPublicFiles|LogAlias|OrdinaryLogLimit|LogStore)|ChatGPT(Controls|ModelCatalog|ModelBeforeQueuedPrompt)|StopsAfterLimitWithoutDrainingReader|HonorsCanceledContextBeforeScanning)$' ./cmd/fox ./internal/{configcmd,tui,permission,provider,checkpoint,autodev,benchmark,slash,runtime,tools,agentops/logsearch}、go test -p 1 -mod=readonly -count=1 -run '^Test(Plan(PublicLogResult|PublicReportSelection|AccountStatistics|PrivateState|PrivateTrack|InterruptCLI|ToolScope|FinalOutput|GuardPrompt)|ChatGPTResponses)$' ./internal/{agentops,memory,middleware,provider,autodev} ./cmd/fox 均通过。状态参数订正后各检查的状态及内容摘要前后一致。未连接真实账号。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-20-f-20-pri1"></a>
- [F-20-PRI1 treatment](implementation.md#repair-20)
<a id="round-20-f-20-pri2"></a>
- [F-20-PRI2 treatment](implementation.md#repair-20)

<a id="round-21"></a>
### Round 21 — Incremental feature review

[Previous review](#round-20) · [Next review](#round-22) · [Implementation](implementation.md#repair-20).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、0 项 P1、0 项 P2、2 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:75fc95895dccb9d5e5cc5806ee8023c9a7525a36e5ce293b47c3b37968422342。本轮 incremental，基于 sha256:cf8286282fdcbdf03e9c3f9d20a4ffa32782bcac0f69ad9e68d0ebb5f4c1bbfb，差异 4 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-75fc95895dccb9d5e5cc5806ee8023c9a7525a36e5ce293b47c3b37968422342。
- 清单 119 项，已提交 13、已暂存 0、未暂存 53、未跟踪 56。逐项审查 117、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 76 项（其中 0 项已退出本次目标），复查合同 C-001, C-003, C-004。沿用未变的 41 项及未受影响的分区。合并覆盖完整。核对授权、令牌更新、注销、内置工具与文件保护。 配置分区沿用。 核对目录、绑定、取消、选择器命令和可选测试。 核对流中断、探测、调用状态和权限审核。 工具分区沿用。 文档分区沿用。

##### Findings

- [F-21-PRI1][P3] internal/chatgpt/session.go:134 — 自动续期或连接探测仅报告底层超时。推理前更新授权或可选探测达到内部 15 秒上限，用户无法判断重试哪个操作。RC-21-PRI1 追踪 internal/provider/responses.go:75, internal/provider/responses.go:81, internal/provider/factory.go:37, internal/configcmd/wizard.go:280, internal/modelinvoke/invoker.go:119, internal/agenthost/observation_test.go:93。主审核对续期、探测、模型调用和宿主取消分类。已有宿主契约要求保留截止时间分类，不涉及改变宿主分类。
- [F-21-AUTH1][P3] internal/chatgpt/session.go:66 — 登录时底层连接失败提示与推理失败相同。登录交换或签名密钥的 TLS 握手先于请求上下文超时，用户只能看到连接失败，无法得知需重新发起登录。RC-21-AUTH1 追踪 internal/chatgpt/session.go:77, internal/chatgpt/login.go:34, internal/chatgpt/login.go:97, internal/chatgpt/login.go:139, internal/chatgpt/api.go:68, internal/configcmd/chatgpt.go:39, internal/tui/chatgpt.go:115, cmd/fox/main.go:184。授权专项核对 Go 1.26 的 net/http/transport.go 和 net/url/url.go。默认 TLS 超时为 10 秒，未实现截止时间匹配。目录和撤销有独立提示。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-19-AUTH1 unresolved 主审验证了应用自身截止时间，专项发现网络传输独立超时时仍缺登录操作说明；FU-20-PRI1 verified 令牌、签名密钥和目录响应头后的正文中断能分别保留取消和超时，设置未被覆盖；FU-20-PRI2 verified HTTP 和流式拒绝均提示打开 /effort 再选 auto，符合选择器操作

##### Verification Summary

主审离线执行 go test -p 1 ./...、go vet -p 1 ./...、go test -race -p 1 ./...、gofmt -l cmd internal benchmarks、sh scripts/check-package-tests.sh、git diff --check 5a224446 -- [scope]、go build -p 1 ./internal/chatgpt、go test -p 1 -count=1 ./internal/chatgpt -run 'Test(Login|Catalog|PlanDeadlines|CatalogBodyInterruption|EffortAdvice)$' 均通过。普通和竞态各 82 包通过，各 81 包缓存。Linux 和 Windows amd64 均为关闭 CGO 的编译检查。专项 go test -mod=readonly -p 1 -race -count=1 ./internal/chatgpt、go test -mod=readonly -p 1 -count=1 -run '^(TestPrivatePaths|TestStopsAfterLimitWithoutDrainingReader|TestHonorsCanceledContextBeforeScanning|TestChatGPTResponses|TestPlan(StoreBoundary|SealedStore|LogAlias|OrdinaryLogLimit|LogStore|Wizard|NewAccount|Controls|GuardDefault|DeclineDefault|WizardSettingsRecovery|FailedStreamUsesErrorOnly|RecoveryMessages|GuardStreams|GuardRecovery|ToolScope|FinalOutput|GuardFileTools|HostAliases|StoreOutput|UnclippedPublicFiles))$' ./internal/privatefile ./internal/agentops/logsearch ./internal/configcmd ./internal/provider ./internal/tools 均通过。各项检查前后状态和内容摘要不变。未连接真实账号。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-21-f-21-pri1"></a>
- [F-21-PRI1 treatment](implementation.md#repair-21)
<a id="round-21-f-21-auth1"></a>
- [F-21-AUTH1 treatment](implementation.md#repair-21)

<a id="round-22"></a>
### Round 22 — Incremental feature review

[Previous review](#round-21) · [Next review](#round-23) · [Implementation](implementation.md#repair-21).

#### Formal report

##### Verdict

**PASS** — 0 项 P0、0 项 P1、0 项 P2、0 项 P3。本轮检查未发现可归因缺陷。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:001b5f083ff0af56b6e57d1ed0a22985184eae72f430c0999719da8946bc601a。本轮 incremental，基于 sha256:75fc95895dccb9d5e5cc5806ee8023c9a7525a36e5ce293b47c3b37968422342，差异 6 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-001b5f083ff0af56b6e57d1ed0a22985184eae72f430c0999719da8946bc601a。
- 清单 119 项，已提交 13、已暂存 0、未暂存 53、未跟踪 56。逐项审查 117、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 92 项（其中 0 项已退出本次目标），复查合同 C-001, C-002, C-003, C-004。沿用未变的 25 项及未受影响的分区。合并覆盖完整。复查登录回调、签名、主体、授权范围、续期、注销、私有文件与内置工具。 确认配置绑定、临时覆盖、旧凭据清理及各入口选项。 核对模型目录、命令、账号切换、保留当前模型和列表加载失败。 检查流事件、权限审核和探测。订阅续期保留错误分类，探测只执行一次。 工具分区沿用。 文档分区沿用。

##### Findings

None.

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-19-AUTH1 verified 登录和目录在等待、请求、响应解码超时时均有操作指引。用户取消保留原语义和设置；FU-21-PRI1 verified TestPlanRenewalDeadline 和 TestPlanProbeDeadline 核实续期和探测超时可重试，仍按原规则识别超时，保留账号和单次探测；FU-21-AUTH1 verified TestLogin 的 token-transport、keys-transport 和 token-offline 核实连接失败时能辨认登录并重新发起，账号保留

##### Verification Summary

主审使用 Go 1.26、只读模块和串行包检查。go test ./...、go test -race ./...、go test -count=1 -run 'Test(Login|Catalog|Plan|ChatGPT|.*Responses)' ./internal/chatgpt ./internal/provider ./internal/configcmd ./internal/tui ./internal/modelinvoke ./cmd/fox、go vet ./...、gofmt -l cmd internal benchmarks agent、sh scripts/check-package-tests.sh、git --no-optional-locks diff --check 5a224446 -- [92 scope paths]、GOARCH=amd64 CGO_ENABLED=0 go build ./internal/chatgpt ./internal/settings 均通过。普通和竞态各 82 包通过，各 81 包缓存。6 个包定向无缓存复测通过。Linux、Windows、FreeBSD 和 Plan 9 仅编译。专项 go test -mod=readonly -race -p 1 -count=1 -run '^Test(Login|Catalog.*|Plan.*|Private.*|UnsafeStore|ConcurrentRenewal|SignoutStopsStaleWrites|ChatGPTResponses|EffortAdvice)$' ./internal/chatgpt ./internal/provider、go test -mod=readonly -p 1 -count=1 -run '^Test(ChatGPT.*|PrivatePaths|Plan(Guard.*|Log.*|Store.*|SealedStore|HostAliases|UnclippedPublicFiles|OrdinaryLogLimit|Settings.*|MixedSettings|Wizard.*|NewAccount|Controls|DeclineDefault|Selection|AuxiliaryReview|LoginCommitted|ShutdownReceipt|QueueOrdering)|StopsAfterLimitWithoutDrainingReader|HonorsCanceledContextBeforeScanning)$' ./internal/{privatefile,permission,agentops/logsearch,llmresolve,settings,configcmd,tools,tui} 均通过。工作树状态和内容前后一致。未用真实账号。

##### Coverage Gaps

None.

<a id="round-23"></a>
### Round 23 — Complete feature review

[Previous review](#round-22) · [Next review](#round-24) · [Implementation](implementation.md#repair-21).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、0 项 P1、0 项 P2、2 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:001b5f083ff0af56b6e57d1ed0a22985184eae72f430c0999719da8946bc601a。本轮 complete，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-001b5f083ff0af56b6e57d1ed0a22985184eae72f430c0999719da8946bc601a。
- 清单 119 项，已提交 13、已暂存 0、未暂存 53、未跟踪 56。逐项审查 117、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任、文件路径两名隔离专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。适用项均完成。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 六组合同与分区均完成，无沿用项。检查账户绑定、回调与授权、更新锁、退出、文件、命令输出、日志和检查点。 检查全部入口、默认覆盖与迁移兼容性，定位普通配置保存回归。 检查模型顺序、选择、取消和持久化。 检查请求、工具、流终止、审核、拒答和可选探测。 工具专项核对原更新与本地兼容修正、特殊文件名、索引归属和过程记录排除规则。 对照项目依赖、两份使用说明和功能文档。

##### Findings

- [F-23-PRI1][P3] internal/configcmd/wizard.go:101 — 普通默认配置的已确认覆盖被拦截。修改默认 Ollama 的模型并确认覆盖，拒绝再次设置默认，旧版保留原默认 ID 并保存修改，新条件阻止保存，违反 NFR-002 和配置向导 REQ-008。RC-23-PRI1 追踪 internal/configcmd/wizard.go:66, internal/configcmd/chatgpt.go:114, internal/settings/settings.go:239, internal/configcmd/wizard_test.go:123, internal/configcmd/chatgpt_test.go:137。主审 F-001 在本轮标为 F-23-PRI1。对照 5a224446 的预设和自定义接入、API Key、免认证、订阅、默认选择和设置写入。只有共享入口受影响。
- [F-23-AUTH1][P3] internal/chatgpt/session.go:106 — 授权服务限流或暂时不可用时错误地建议重新登录。登录交换或自动续期收到 429 或 503，或获取签名密钥时收到相同响应，限流原因和稍后重试的办法被隐藏，签名服务不可用也被说成身份验证失败。RC-23-AUTH1 追踪 internal/chatgpt/login.go:152, internal/chatgpt/session.go:140, internal/chatgpt/api.go:136, internal/configcmd/chatgpt.go:114, internal/chatgpt/store_test.go:184。专项 F-AUTH-1 在本轮标为 F-23-AUTH1。检查授权、续期、撤销、目录、推理和探测，已有临时失败测试只验证授权状态。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。

##### Verification Summary

主审在 Go 1.26 离线执行 go test ./...、go test -race ./...、go vet ./...、sh scripts/check-package-tests.sh、gofmt -l cmd internal benchmarks agent、git diff --check 5a224446 -- [retained paths]、GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false ./internal/chatgpt ./internal/settings、go test -count=1 -run 'Test(AddProfileDuplicateOverwriteConfirm|PlanDeclineDefault|PlanWizard|PlanSettingsConflict|PlanSettingsReplacement|PlanMixedSettings|PlanGuardReplacement|PlanGuardProfileRebind|ChatGPTModelCatalog|PlanGuardLogout|PlanLoginRecovery|Login|PlanRenewalDeadline|PlanProbeDeadline|PlanAuxiliaryReview|PlanOrdinaryLogLimit)$' ./internal/configcmd ./internal/settings ./internal/llmresolve ./cmd/fox ./internal/tui ./internal/chatgpt ./internal/provider ./internal/permission ./internal/agentops/logsearch 全部通过。常规和竞态除架构测试外命中缓存。Linux、Windows amd64 仅编译。授权专项 go test -race -count=2 ./internal/chatgpt ./internal/privatefile ./internal/agentops/logsearch、go test -count=2 -run '^TestPlan' ./internal/provider ./internal/configcmd ./internal/tools、go test -count=2 -run '^TestPlan' ./internal/settings ./internal/permission ./internal/llmresolve 全部通过。工具专项 /Users/xiaoming/.local/share/uv/tools/codexspec/bin/python3 -IB scripts/test_codexspec_compat.py、bash -n .codexspec/scripts/review-context.sh、cmp .codexspec/scripts/commit-staged-helper.py .claude/commands/codexspec/commit-staged-helper.py、git --no-optional-locks diff --exit-code --no-ext-diff --no-textconv 5a224446 -- .codexspec/scripts/review-context.sh、python3 -IB [installation digest and host equivalence]、python3 -IB [literal path fixture]、python3 -IB [temporary index simulation] 全部通过。两项兼容性测试及三组离线检查核对了原版 12 个受管文件、特殊路径、锁竞争、清理和硬链接不可用时的处理。状态及内容指纹均未变化。未连接真实账号。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-23-f-23-pri1"></a>
- [F-23-PRI1 treatment](implementation.md#repair-23)
<a id="round-23-f-23-auth1"></a>
- [F-23-AUTH1 treatment](implementation.md#repair-23)

<a id="round-24"></a>
### Round 24 — Incremental feature review

[Previous review](#round-23) · [Next review](#round-25) · [Implementation](implementation.md#repair-23).

#### Formal report

##### Verdict

**PASS** — 0 项 P0、0 项 P1、0 项 P2、0 项 P3。本轮检查未发现可归因缺陷。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:7aa6f04a5cd200a47124f016bdba2f2e0daf5191cab60146a92b926e025ef6af。本轮 incremental，基于 sha256:001b5f083ff0af56b6e57d1ed0a22985184eae72f430c0999719da8946bc601a，差异 6 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-7aa6f04a5cd200a47124f016bdba2f2e0daf5191cab60146a92b926e025ef6af。
- 清单 119 项，已提交 13、已暂存 0、未暂存 53、未跟踪 56。逐项审查 117、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 76 项（其中 0 项已退出本次目标），复查合同 C-001, C-003, C-004。沿用未变的 41 项及未受影响的分区。合并覆盖完整。核对授权、更新、注销、私有文件、内置工具和日志的边界。 配置分区沿用。 核对原有默认编辑、计费保护、账号选择、模型目录和取消。 检查探测、流式处理、工具、权限判断和错误传播。 工具分区沿用。 文档分区沿用。

##### Findings

None.

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-23-PRI1 verified TestLegacyDefaultOverwrite 证实普通配置保留默认标识和编辑，TestPlanDeclineDefault 证实跨计费方式仍受保护；FU-23-AUTH1 verified TestLogin 和 TestPlanGuardRefresh 证实 429 与 5xx 的操作提示、稍后重试、授权保留和错误正文隔离。探测仍为单次。

##### Verification Summary

主审使用 Go 1.26 离线执行 go test ./...、go test -race ./...、go vet ./...、gofmt -l cmd internal benchmarks、sh scripts/check-package-tests.sh、git --no-optional-locks diff --check 5a224446 -- README.md README.zh-CN.md cmd internal、CGO_ENABLED=0 GOARCH=amd64 go build ./internal/chatgpt ./internal/settings、go test -count=1 -run '^(TestLogin|TestPlanGuardRefresh|TestPlanRenewalDeadline|TestPlanDeadlines|TestPlanProbeDeadline|TestLegacyDefaultOverwrite|TestPlanDeclineDefault|TestPlanWizardSettingsRecovery|TestPlanWizard|TestPlanRecoveryMessages|TestConcurrentRenewal|TestPlanRejectedRefresh)$' ./internal/chatgpt ./internal/configcmd ./internal/provider 均通过。普通和竞态各通过 82 包，各 81 包缓存。76 个文件无行尾空白。Linux、Windows amd64 仅编译。专项 go test -mod=readonly -race -p 1 -count=1 -run '^Test(Plan.*|LegacyDefaultOverwrite|ChatGPTResponses|Login|Catalog.*|ConcurrentRenewal|SignoutStopsStaleWrites|Private.*|UnsafeStore|StopsAfterLimitWithoutDrainingReader|HonorsCanceledContextBeforeScanning|EffortAdvice)$' ./internal/chatgpt ./internal/configcmd ./internal/provider ./internal/privatefile ./internal/tools ./internal/agentops/logsearch 通过全部六包。检查前后状态和内容摘要均一致。只使用模拟授权。

##### Coverage Gaps

None.

<a id="round-25"></a>
### Round 25 — Complete feature review

[Previous review](#round-24) · [Next review](#round-26) · [Implementation](implementation.md#repair-23).

#### Formal report

##### Verdict

**FAIL** — 0 项 P0、0 项 P1、1 项 P2、0 项 P3。已识别可复现的行为偏差。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:7aa6f04a5cd200a47124f016bdba2f2e0daf5191cab60146a92b926e025ef6af。本轮 complete，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-7aa6f04a5cd200a47124f016bdba2f2e0daf5191cab60146a92b926e025ef6af。
- 清单 119 项，已提交 13、已暂存 0、未暂存 53、未跟踪 56。逐项审查 117、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任、文件路径两名隔离专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。适用项均完成。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 六组合同与分区均完成，无沿用项。授权、账号轮换、锁、注销、命令及文件边界。专项发现可选文件误判。 各消费者解析、优先级、绑定、设置和冲突。 实时模型、列表顺序、排队和恢复交互。 请求、图片、工具、严格格式、审核、用量和中断。 原始分发摘要、双端脚本、隔离规则和兼容性。 依赖文档、中英文接入说明和需求映射。

##### Findings

- [F-25-AUTH1][P2] internal/privatefile/protection.go:39 — 只读路径把失效的符号链接当作私有凭据。普通项目的可选 AGENTS.md 链接指向尚未生成的文档，旧版本按缺失文件处理，新分支直接阻止提示词组装，影响所有供应商。RC-25-AUTH1 追踪 internal/privatefile/protection.go:85, internal/runtime/prompt_collector.go:438, internal/runtime/prompt_collector.go:570, internal/runtime/context_controller.go:400, internal/tools/todo.go:41, internal/memory/state_history.go:164, internal/tui/sidebar.go:79。专项 F-AUTH-01。对比基线、Go 文件操作和全部只读入口的缺失处理。写入场景需要防止通过悬空链接创建私有文件。

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。

##### Verification Summary

主审在 Go 1.26 离线执行 go test ./...、go test -race ./...、go vet ./...、gofmt -l cmd internal benchmarks、gofmt -l agent/config.go、sh scripts/check-package-tests.sh、CGO_ENABLED=0 go build ./internal/chatgpt ./internal/settings、git diff --no-ext-diff --no-textconv --check 5a224446 -- [retained paths]、git diff --no-index --check /dev/null [untracked]、go test -run '^(TestLogin|TestCatalog|TestPlanDeadlines|TestPlanRenewalDeadline|TestPlanProbeDeadline|TestPlanGuardRefresh|TestCatalogBodyInterruption|TestPlanAuxiliaryReview|TestChatGPTResponses|TestPlanFinalOutput|TestChatGPTModelCatalog|TestPlanWizard|TestPlanLoginRecovery|TestPlanInterruptCLI)$' ./internal/chatgpt ./internal/provider ./internal/permission ./internal/tui ./internal/configcmd ./cmd/fox 通过。普通和竞态各通过 82 包，各 81 包缓存。定向六包无缓存。Linux、Windows、macOS 的 amd64 和 arm64 共六组交叉构建。检查了 54 个未跟踪的非过程文件。授权专项 go test -race -count=1 ./internal/chatgpt ./internal/privatefile、go test -race -count=1 -run '^Test(Plan|ChatGPTResponses|StopsAfterLimitWithoutDrainingReader|HonorsCanceledContextBeforeScanning|LegacyDefaultOverwrite)' ./internal/provider ./internal/permission ./internal/configcmd ./internal/settings ./internal/tools ./internal/checkpoint ./internal/middleware ./internal/slash ./internal/agentops/logsearch、go test -race -count=1 -run '^Test(ChatGPT|ExplicitChatGPT|Plan(PrivatePrompt|PrivateState|GuardPrompt|GuardReplacement|CommandOutput|Selection|GuardLogout|QueueOrdering|ShutdownReceipt|LoginCommitted|InterruptCLI|GuardProfileRebind|LoginRecovery)|DVAOP006LogSearch)' ./internal/runtime ./internal/memory ./internal/autodev ./internal/benchmark ./internal/llmresolve ./internal/agenthost ./internal/tui ./internal/agentops ./cmd/fox 通过 20 包。工具专项 /Users/xiaoming/.local/share/uv/tools/codexspec/bin/python3 -IB scripts/test_codexspec_compat.py、bash -n .codexspec/scripts/review-context.sh、cmp .codexspec/scripts/commit-staged-helper.py .claude/commands/codexspec/commit-staged-helper.py、git diff --exit-code 5a22444 -- .codexspec/scripts/review-context.sh、Bash 3.2.57 [path comparison]、Python [temporary lock simulation] 均通过。核对原版 12 项摘要、两项兼容性测试、32 个路径样例和六个模拟锁场景。状态及内容在检查前后一致。未使用真实账号。

##### Coverage Gaps

None.

#### Treatment links

<a id="round-25-f-25-auth1"></a>
- [F-25-AUTH1 treatment](implementation.md#repair-25)

<a id="round-26"></a>
### Round 26 — Incremental feature review

[Previous review](#round-25) · [Next review](#round-27) · [Implementation](implementation.md#repair-25).

#### Formal report

##### Verdict

**PASS** — 0 项 P0、0 项 P1、0 项 P2、0 项 P3。本轮检查未发现可归因缺陷。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:d9ded956f2404bea81480cd4ebb0d4af030139ff089799cce5c82d0c79273758。本轮 incremental，基于 sha256:7aa6f04a5cd200a47124f016bdba2f2e0daf5191cab60146a92b926e025ef6af，差异 3 项，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-d9ded956f2404bea81480cd4ebb0d4af030139ff089799cce5c82d0c79273758。
- 清单 119 项，已提交 13、已暂存 0、未暂存 53、未跟踪 56。逐项审查 117、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。受影响部分重新检查，工具域沿用前次结果。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 本轮审查 61 项（其中 0 项已退出本次目标），复查合同 C-001。沿用未变的 56 项及未受影响的分区。合并覆盖完整。检查授权、并发更新、注销、交互、文件别名、输出、日志和状态。 配置分区沿用。 模型交互分区沿用。 推理分区沿用。 工具分区沿用。 文档分区沿用。

##### Findings

None.

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。FU-25-AUTH1 verified TestOptionalPromptLink 与 TestMissingLinkRead 验证普通缺失、目标生成、禁止写入和私有别名拒读，核对提示词、侧栏、任务、状态、技能和设置。

##### Verification Summary

主审使用 Go 1.26 离线执行 go test ./...、go test -race ./...、go vet ./...、gofmt -l cmd internal benchmarks、sh scripts/check-package-tests.sh、git diff --check --no-ext-diff --no-textconv 5a224446 -- [retained paths]、git diff --no-index --check /dev/null [untracked in scope]、CGO_ENABLED=0 GOARCH=amd64 go build ./internal/chatgpt ./internal/settings、go test -count=1 -v [10 tests in seven packages] 均通过。普通和竞态使用默认缓存，七包定向十项实际运行。29 个新增文件无空白问题。Linux 和 Windows amd64 仅编译。专项 go test -race -count=1 -run 'Test(Login|Catalog|Private|Signout|UnsafeStore|ConcurrentRenewal|Plan(PrivatePrompt|StoreBoundary|SealedStore|RejectedRefresh|GuardRefresh|InterruptedLogout|WrittenStore|RenewalDeadline|Deadlines)|MissingLinkRead|OptionalPromptLink)' ./internal/privatefile ./internal/chatgpt ./internal/runtime、go test -race -count=1 -run '^Test(StopsAfterLimitWithoutDrainingReader|HonorsCanceledContextBeforeScanning|Plan(LogAlias|OrdinaryLogLimit|LogStore|GuardFileTools|HostAliases|StoreOutput|UnclippedPublicFiles|PrivateCheckpoint|CheckpointCopy|PublicBackup|PrivateState|PrivateTrack))$' ./internal/agentops/logsearch ./internal/tools ./internal/checkpoint ./internal/memory ./internal/middleware 均通过。第二组命令初次包装解析失败，订正后完整执行。检查前后状态和内容摘要一致。使用模拟授权。

##### Coverage Gaps

None.

<a id="round-27"></a>
### Round 27 — Complete feature review

[Previous review](#round-26) · [Final verification](implementation.md#final-checks).

#### Formal report

##### Verdict

**PASS** — 0 项 P0、0 项 P1、0 项 P2、0 项 P3。本轮检查未发现可归因缺陷。

##### Scope

- default，/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1215-0226k2-chatgpt-subscription，分支 2026-1215-0226k2-chatgpt-subscription，HEAD 66f6805f61898989f82c3a0d6748d5dd8618c382。基线 origin/main 和共同祖先均为 5a224446a66d4200af49efe24e08fb9fa5bcfdd0，无指定提交、父提交或额外焦点。
- 功能 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription，完整目标 sha256:d9ded956f2404bea81480cd4ebb0d4af030139ff089799cce5c82d0c79273758。本轮 complete，decided_by=reviewer。记录 /Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-d9ded956f2404bea81480cd4ebb0d4af030139ff089799cce5c82d0c79273758。
- 清单 119 项，已提交 13、已暂存 0、未暂存 53、未跟踪 56。逐项审查 117、工具验证 0、另行验证 2。按 codexspec-process-records-v1 仅排除 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/implementation.md 和 .codexspec/specs/2026-1215-0226k2-chatgpt-subscription/review-code.md。
- 全新隔离主审和授权信任、文件路径两名隔离专项完成五阶段检查。OAuth、进程、文件和日志涉及授权、命令执行、路径、隐私、并发。JSON、SSE、配置和公共库涉及解析、网络、持久化、外部契约与构建兼容性。
- INDEX、COMMON、CHANGE 及项目约束已核对。适用项均完成。LOG/BUS 检查账号和选择，SEC/CON 检查密钥隔离、锁与切换，ROB/PER 检查错误、限额和事件处理，MAI 检查测试结构。LANG-GO、LANG-PYTHON、LANG-SHELL 覆盖请求生命周期、索引发布和路径参数。
- 六组合同与分区均完成，无沿用项。对照 Client.Login、token、transaction 和 Logout 的注册、身份、取消、并发、临时失败与退出行为。核对私有文件及其别名、内置工具、检查点、命令输出、日志提前停止和正常输入。 核对 llmconfig、llmresolve、agenthost 和 CLI 的显式选用、账号绑定、默认配置、旧配置兼容及非交互授权缺失。 核对 Models、配置向导、TUI 实时列表顺序、选择、保存、排队和取消。 核对 Responses 事件完成、工具往返、权限审核、结构化拒答、探测次数、超时和后台请求。 逐项检查两侧命令、索引锁、路径判定和双记录隔离。 核对接入说明、测试范围、任务映射及架构检查。

##### Findings

None.

###### Maintenance Suggestions

None.

##### Requirements Coverage

complete。已核对十项确认内容、REQ-001 至 REQ-007、两项 NFR、八项任务及相关历史约束。

##### Verification Summary

主审在功能工作树以 Go 1.26、只读模块和离线缓存执行 go test ./...、go test -race ./...、go vet ./...、sh scripts/check-package-tests.sh、gofmt -l cmd internal benchmarks agent、git diff --check 5a224446 -- [retained paths]、git diff --cached --check、git diff --no-index --check /dev/null [retained untracked paths]、go build -o /dev/null ./cmd/fox、CGO_ENABLED=0 go build ./internal/chatgpt ./internal/settings、go build -o $externalTemp/fox ./cmd/fox、fox config status [empty home and lock contention] 均通过。普通和竞态测试各通过 82 包，各 81 包命中缓存。另检查了 54 份新增文件。Windows、Linux、macOS 各 amd64 和 arm64 共六组账号及设置包编译通过。macOS arm64 临时主目录的状态命令成功，第二个进程等待锁释放后成功。额外的 Windows amd64 完整 CLI 构建首次手动停止（退出 130），协调者在相同代码上执行 GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /dev/null ./cmd/fox 退出 0。未在 Windows 或 Linux 上运行。授权专项 go test -race -count=1 -run '^(TestLogin|TestPlanDeadlines|TestCatalog|TestCatalogBodyInterruption|TestPrivate.*|TestUnsafeStore|TestConcurrentRenewal|TestSignoutStopsStaleWrites|TestPlan.*|TestMissingLinkRead)$' ./internal/chatgpt ./internal/privatefile ./internal/provider、go test -count=1 -run '^(TestPlan.*|TestExplicitChatGPTModel|TestStopsAfterLimitWithoutDrainingReader|TestHonorsCanceledContextBeforeScanning|TestLegacyDefaultOverwrite)$' ./internal/agentops/logsearch ./internal/tools ./internal/checkpoint ./internal/permission ./internal/configcmd ./internal/llmresolve ./internal/settings ./internal/agenthost 通过 11 包。工具专项 bash -n .codexspec/scripts/review-context.sh、cmp .codexspec/scripts/commit-staged-helper.py .claude/commands/codexspec/commit-staged-helper.py、/Users/xiaoming/.local/share/uv/tools/codexspec/bin/python3 -IB scripts/test_codexspec_compat.py、Python -IB [release, pathname and lock checks] 均通过。核对了 12 份原版摘要、两项兼容性测试、十种文件名、临时锁发布、无关项拒绝和短写清理。工具的 Windows 分支仅作静态核对。各检查前后状态和内容一致。未使用真实账号。

##### Coverage Gaps

None.
