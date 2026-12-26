<p align="center">
  <img src="assets/xingshu-logo.png" width="96" height="96" alt="星枢标志">
</p>

<h1 align="center">XINGSHU Core（星枢公开核心）</h1>

XINGSHU Core 是 XINGSHU 2.0 的 Open Source Core（开源核心），用于承载平台无关、实例无关且可公开复用的治理原则、稳定契约与基础结构。

## XINGSHU Core 1.0.0 正式版 · Mac 本地版

[**下载 Apple 芯片 Mac 安装包**](https://github.com/Johnny-us/XINGSHU-Core/releases/download/v1.0.0/XINGSHU-Core-1.0.0-mac-arm64.zip)　·　[**中文开箱手册**](local-kit/docs/使用说明.md)　·　[发行说明](https://github.com/Johnny-us/XINGSHU-Core/releases/tag/v1.0.0)　·　[校验值](https://github.com/Johnny-us/XINGSHU-Core/releases/download/v1.0.0/SHA256SUMS.txt)　·　[源码与构建](local-kit/BUILD.md)

让助手记住你确认的习惯，在下一次对话中读出并使用。记录放在你选的本地文件夹。你可以查版本、撤回一条记录，也可以撤销助手的访问许可。

1. **先核对来源。** 按手册第 1 节对照压缩包的 SHA-256（文件校验值）。本包未做 Apple 开发者身份签名和公证。遇到系统拦截请停下，保留系统保护。
2. **先用虚构资料试跑。** 完整解压，打开「使用说明.html」。双击「一键演示.command」可离线试用。日常管理请打开「启动星枢.command」。
3. **接入 Codex。** 在能执行本机命令的 Codex 中打开整个解压文件夹，说「我要接入星枢」。确认位置和许可后再保存。另开空白会话，核对是否能读出刚保存的内容。用过星枢请先找回原来的资料夹。

本版只在 Apple 芯片 Mac 上实测了 Codex 命令行。ChatGPT 本机接入与新电脑首次安装仍待验证。入口会提醒助手复查可见且获准的内容，写后另读并逐项告知。没有后台监听，助手也可能漏掉提醒。助手服务可能处理对话和工具结果。

1.0.0 是本地版的发行版本。下方的 Python 验证器、协作组件与换窗技能各有版本。下载不会改变公共规则的候选状态，也不会自动更新已有私人实例。

## 项目简介

XINGSHU 致力于建立一套以用户主权、最小权限、隐私保护、可验证运行和长期可迁移性为基础的 AI Governance（人工智能治理）框架。Core 关注能够服务不同 System Owner（系统所有者）的公共能力，不绑定特定个人、设备、账号、路径或私人项目。

## 开源核心定位

本仓库用于维护：

- 平台无关的公共治理原则；
- Core、Schema 与 Adapter Contract（适配器契约）的稳定语义；
- 可公开复用的模板、文档和基础实现；
- 有助于安全集成不同 AI、工具与服务的开放接口。

本仓库不存放个人身份、设备档案、账号状态、认证材料、私人画像、项目数据或运行记录。

## Core 与 Personal Instance

- Core（公开核心）：公开、通用、可复用，不包含实例绑定数据。
- Personal Instance（私人实例）：由每位 System Owner 独立维护，承载其身份、设备、账号、项目、偏好和运行状态。
- Backup（备份）：只用于恢复与审计，不与 Core 或 Personal Instance 竞争 Source of Truth（唯一正式来源）。

详细边界参见 [CORE_PERSONAL_BOUNDARY.md](CORE_PERSONAL_BOUNDARY.md)。

## 验证器与公共规则的当前阶段

本分支包含 XINGSHU-Core v0.4 Runnable Core / Validator CLI Candidate（可运行核心 / 验证器命令行候选）。它在完整保留 v0.2 State Separation（状态分离）、Evidence Lifecycle（证据生命周期）、Evidence-Proportional Adoption Policy Candidate（证据比例采用策略候选）与 Pre-Execution Assessment Contract（执行前评估契约），以及 v0.3 Knowledge / Memory（知识 / 记忆）候选能力的基础上，新增只读运行时验证层：

- Memory Distillation（记忆提炼）与事件触发复审；
- Knowledge Object Model（知识对象模型）的 `main / appendix / provenance` 角色；
- Migration Provenance（迁移溯源）以及迁移完成与运行验证分离；
- 三个 v0.3 JSON Schema、可复制模板、合成失败夹具和匿名迁移案例。
- 使用现有 `schemas/v0.3/` 的严格 Schema Registry、RFC 3339 `date-time` FormatChecker、语义验证器和 `xingshu` CLI；该层只读取输入，不写回、不联网、不执行外部动作。

所有 v0.2、v0.3 与 v0.4 能力仍为 `candidate`、默认关闭，`governance_effect: none`、`activation_state: not_active`。文件存在、测试通过、Commit、Pull Request、Tag 或 Release 都不会自动使其生效，也不会使任何 Personal Instance（私人实例）自动采用。v0.1 语义与恢复基线保持不变。

## Personal Instance Validation Status（私人实例验证状态）

公开状态同步日期：2026-10-01。验证里程碑：`M3C-B2 Retry = PASS`。

一个独立维护的私人 Personal Instance 已基于现有 Public Core / P5 Contracts（契约），完成 Desktop Codex（桌面 AI 客户端）经本地 MCP（模型上下文协议）桥接恢复真实长期上下文的有边界验证。已观察到确定性元数据路由、精确条目解析、显式一次性授权、固定内容验证、一次最终披露、消费与撤销、后续访问拒绝，以及多 MCP 实例交接。

```mermaid
flowchart TD
    U[用户任务意图] --> A[Desktop AI 客户端]
    A --> B[本地 MCP / 客户端桥]
    B --> R[私人上下文注册表：仅路由元数据]
    R --> P[显式、有时限的一次性授权]
    P --> C[现有 XINGSHU Core / P5 精确条目契约与运行时]
    C --> K[获授权的个人知识来源]
    K --> D[返回一次上下文]
    D --> X[消费授权、撤销、后续访问拒绝]
```

Registry（注册表）只帮助定位来源，不存放正文，不产生权限。私人客户端桥、注册表与一次性权限控制由该实例独立维护，**不属于 Public Core 随附的完整 Daily Context（日用上下文）产品**。公共仓库测试继续使用合成、非私人夹具；本次只同步公开说明，不变更核心合同、代码、版本或默认关闭状态。

`production_ready=false`。ChatGPT Web shared-context path（网页端共享上下文路径）、Multi-Source runtime（多来源运行）、跨设备验收、持续／后台运行、长期免确认访问、OpenWiki 集成和 P6 均未完成。单次真实验收不建立持续访问权限或通用部署保证。

验证范围与实现分工见 [Personal Instance Daily Context Validation（私人实例日用上下文验证说明）](docs/PERSONAL_INSTANCE_DAILY_CONTEXT_VALIDATION.md)。

## Quick Start（快速开始）

**首次使用 1.0.0 本地版**请从[中文开箱手册](local-kit/docs/使用说明.md)开始。下面介绍其他独立组件和手工建立私人实例的路径。

主动协作组件 v0.1.0 已完成限定范围的源码、安装与前台真实闭环验收：由 Codex 主持送审，Web GPT 复核，再由 Codex 从原入口读取结果。安装入口见 [Collaboration Install（对话协作安装）](docs/COLLABORATION_INSTALL.md)，具体范围见 [Collaboration Scope（协作范围）](docs/COLLABORATION_SCOPE.md)。每台机器仍需检查客户端工具、登录和自己的两端绑定；自动换窗与普通 Web 直接调用 Codex 尚未完成，下载不使私人实例自动采用。

只想安装换窗接续技能，可使用独立的 [`xingshu-switch-chat` 技能包](docs/SWITCH_CHAT_SKILL_INSTALL.md)，无须安装整套 Core。支持从 GitHub 选定技能路径安装或下载单独 ZIP；本包是主动流程预发布，实际双端建窗取决于宿主工具，完整双端真实验收尚未完成。

如果要手工建立私人实例，请依次完成以下步骤。

1. 阅读 [Getting Started（开始使用）](docs/GETTING_STARTED.md)；
2. 选择明确的 Core 版本并确认其治理状态；
3. 建立 Explicitly Adopted Core Baseline（明确采用的核心基线）；
4. 在 Public Core 之外创建物理隔离的 Personal Instance；
5. 使用公共模板配置 Personal Overlay，并在验证后激活 Agent Entry。

候选文件、模板复制或较新的 Core 版本都不会自动激活 Personal Instance。

## Documentation Map（文档导航）

| 文档 | 职责 |
|---|---|
| [Global Governance](Global/00_GLOBAL_GOVERNANCE.md) | Public Core 最高公共治理候选 |
| [Core / Personal Boundary](CORE_PERSONAL_BOUNDARY.md) | Core、Personal Instance 与 Backup 的规范边界 |
| [Getting Started](docs/GETTING_STARTED.md) | 首次建立 Personal Instance 的使用路径 |
| [Personal Instance Model](docs/PERSONAL_INSTANCE_MODEL.md) | 私人实例、覆盖层、备份和信息流说明 |
| [Governance Versioning](docs/GOVERNANCE_VERSIONING.md) | 治理状态、版本、审查、Tag 与回滚规则 |
| [Glossary](docs/GLOSSARY.md) | 公共术语解释，不创建新规则 |
| [v0.1 → v0.2 Migration](docs/V0_1_TO_V0_2_MIGRATION.md) | 增量兼容、默认关闭与回退路径 |
| [v0.2 Change Notes](docs/V0_2_CHANGE_NOTES.md) | v0.2 候选范围、状态与不包含项 |
| [v0.3 Change Notes](docs/V0_3_CHANGE_NOTES.md) | v0.3 知识 / 记忆候选范围与兼容边界 |
| [v0.4 Change Notes](docs/V0_4_CHANGE_NOTES.md) | v0.4 只读运行时验证候选范围与兼容边界 |
| [Validator CLI](docs/CLI.md) | v0.4 只读验证器安装、命令、决定与退出码 |
| [Local Read-Only Context Runtime](docs/LOCAL_READ_ONLY_CONTEXT_RUNTIME.md) | 本地只读上下文运行时 v0.1 候选；默认关闭、独立入口、所有者控制的宿主边界 |
| [Obsidian Context Bridge](docs/OBSIDIAN_CONTEXT_BRIDGE.md) | 本地只读 Obsidian 桥接 v0.1 候选；公共测试使用合成 Vault，私人实例真实验证单独说明 |
| [Personal Instance Daily Context Validation](docs/PERSONAL_INSTANCE_DAILY_CONTEXT_VALIDATION.md) | 非规范性验证里程碑；私人实例已完成有边界真实验证，公共核心未打包日用上下文产品 |
| [Context Metadata Lookup](docs/CONTEXT_METADATA_LOOKUP_BOUNDARY.md) | 上下文元数据查找契约候选；查找不产生正文读取权或客户端认证 |
| [Project Conversation Continuity](docs/PROJECT_CONVERSATION_CONTINUITY.md) | 非规范性对话接续说明候选；进度保留、身份核验、结果返回及接线与导航分段 |
| [Collaboration Install](docs/COLLABORATION_INSTALL.md) | 主动协作 v0.1.0 安装；本机绑定、官方工具桥接与可恢复卸载 |
| [Collaboration Scope](docs/COLLABORATION_SCOPE.md) | 前台协作的验收范围、首次使用条件与自动换窗后续门槛 |
| [Switch Chat Skill Install](docs/SWITCH_CHAT_SKILL_INSTALL.md) | 独立换窗接续技能；GitHub 与 ZIP 安装、主动调用及可恢复卸载 |
| [Knowledge Object Model](Global/KNOWLEDGE_OBJECT_MODEL.md) | 主笔记、附录、溯源与派生视图边界 |
| [Migration Provenance](Global/MIGRATION_PROVENANCE.md) | 多来源迁移的映射、遗漏、冲突与状态分离 |
| [Schema Registry](schemas/README.md) | v0.2 与 v0.3 机器 Schema 的唯一导航入口 |
| [Test Registry](tests/README.md) | Conformance（符合性）、Compatibility（兼容性）与合成 fixtures 入口 |
| [Security Policy](SECURITY.md) | 安全报告与敏感信息边界 |
| [Contributing](CONTRIBUTING.md) | 公共贡献范围与审查流程 |

## 实验性本地示例

[本地运行器开发示例](docs/LOCAL_RUNNER_DEVELOPMENT_EXAMPLES.md)包含macOS测试资料运行器及公开口令校验。两者均为experimental / synthetic-only（实验性／仅合成测试数据），不提供真实资料授权、消息发送或正式安装，不改变Core默认行为。

## Templates（模板）

- [XINGSHU_ROOT.template.md](templates/XINGSHU_ROOT.template.md)：Personal Instance 根标识候选；
- [AGENTS.template.md](templates/AGENTS.template.md)：Provider-neutral（能力提供方中立）的 Agent 接入候选。
- [KNOWLEDGE_ENTRY.template.md](templates/KNOWLEDGE_ENTRY.template.md)：知识对象候选；
- [MEMORY_ENTRY.template.md](templates/MEMORY_ENTRY.template.md)：记忆候选与晋升审查；
- [MIGRATION_PROVENANCE.template.md](templates/MIGRATION_PROVENANCE.template.md)：迁移映射与来源保护记录。

模板必须单向复制到独立 Personal Instance 后再完成私人配置；不得在 Public Core 模板中填写身份、设备、账号、项目或运行状态。

## Security（安全）

报告安全问题前，请阅读 [SECURITY.md](SECURITY.md)。请勿在 Issue、Pull Request、Discussion 或 Commit 中提交任何 Secret（秘密值）或私人数据。

## License（许可证）

本项目采用 [Apache License 2.0](LICENSE)。
