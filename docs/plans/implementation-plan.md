# ec-framework Post-MVP 实施计划

> **状态：历史基线（2026-04-29）**。本文描述的所有阶段（Phase 1.5-4）已全部完成。本文保留为历史参考，不作为当前活跃执行指导。
> 如需查看最新项目状态，请参考 `docs/plans/mvp-progress.md` 与 `docs/plans/post-mvp-roadmap.md`。

## 一、计划定位

本文是当前阶段的**执行计划**，负责回答“在 MVP 范围已完成之后，下一步先做什么、按什么顺序做、做到什么算收口”。

它不再承担“如何从零实施 MVP”的主叙事职责；MVP 的阶段定义与架构边界继续以 `design/08-mvp-planning.md`、`design/09-implementation-plan.md` 与 `Agent联邦架构文档总领.md` 为准。

当前执行重点已经从”继续做 MVP”切换为”Post-MVP Stabilization and Review Closure”，并已推进至 Phase 3 Full Control Plane 完成。其作用是把既有文档中已经确认的架构边界、已完成里程碑与代码评审结论，转化为当前可直接执行的收口计划。

本计划默认读者已经具备以下前置认知：

- 已理解标准层与产品层的分工。
- 已接受 Hermes 不是平台本体，而是被接入的高能力节点。
- 已接受 Dashboard / Control Plane 不是 MVP 前提。
- 已接受 MVP 的首要任务是打通真实链路，而不是先做完整管理界面。
- 已接受当前 MVP 讨论的重点已经从“能力是否存在”转向“是否完成稳定化与审查收口”。

换言之，这不是“如何继续从零做 MVP”的路线图，而是“在 MVP scope complete 的前提下，现在具体先做什么、按什么顺序做、做到什么算收口”的实施计划。

## 二、当前目标

当前计划的总目标不是继续定义 MVP 能力边界，而是完成 **Post-MVP Stabilization and Review Closure**，让已经落地的 MVP 从“功能范围完成”推进到“工程收口清晰、合并判断有据、后续阶段可稳定衔接”。

本阶段的具体目标如下：

- 统一文档口径，明确当前状态为 `MVP scope complete`。
- 明确当前仍存在 `review remediation pending`，尤其是 `code-review-findings.md` 中的 CRITICAL/HIGH 问题。
- 将执行主线从”继续做 MVP”切换到”先稳定化、再进入 Phase 2”。
- 为后续最小 Control Plane / Governance Phase 保留清晰的进入条件。
- Phase 2（最小控制面）与 Phase 3（完整控制面）已全部完成。

在验收意义上，本计划要求至少证明以下四件事成立：

- 当前文档体系能清晰区分架构定义、执行计划与状态快照。
- `MVP 已完成` 不再被误读为 `可直接合并/发布`。
- 当前开放问题被明确归类到稳定化与审查收口阶段。
- 后续工作顺序已经明确收敛为“先收口，再扩展”。

## 三、不做什么

为了保证 MVP 不失控，本计划明确排除以下内容，不将其作为当前实施阶段的前置交付：

- 完整 Dashboard。
- Marketplace 产品化。
- 高级控制面。
- 完整 Proposal / Approval 平台。
- 面向多公司生态的大范围 rollout。

进一步解释如下：

- 不做完整 Dashboard，意味着当前只需要提供查询接口、CLI、日志视图或最小 API，不需要先做重前端可视化平台。
- 不做 Marketplace 产品化，意味着当前 Department Package 只需要完成安装基线，不需要同时完成市场、评分、分发、商业化等能力。
- 不做高级控制面，意味着治理只实现必要钩子、基础 ACL 与高风险动作拦截接口，不追求完整编排控制台。
- 不做完整提案审批平台，意味着可以保留治理扩展点，但不把复杂审批流作为 MVP 阻塞项。
- 不做大范围生态 rollout，意味着先证明单工作区、有限节点集合、有限资产接入是成立的，再谈多组织运营扩展。

## 四、前置依赖

### 4.1 必读文档

实施前建议至少完成以下文档阅读：

- `Agent联邦架构文档总领.md`
- `standards/00-overview.md`
- `standards/01-core-model.md`
- `standards/02-entry-interaction.md`
- `standards/03-organization-runtime.md`
- `standards/04-communication-task.md`
- `standards/05-orchestration-governance.md`
- `standards/06-lifecycle-health.md`
- `standards/07-capabilities-install.md`
- `standards/08-observability-security.md`
- `design/00-overview.md`
- `design/01-architecture.md`
- `design/02-entry-layer.md`
- `design/03-runtime-core.md`
- `design/04-adapter-layer.md`
- `design/05-package-install.md`
- `design/06-collaboration-flow.md`
- `design/07-control-plane.md`
- `design/08-mvp-planning.md`
- `design/09-implementation-plan.md`

### 4.2 当前真实资产

本计划不是从零抽象设计开始，而是建立在现有现实资产之上。当前可直接纳入实施上下文的真实资产包括：

- Hermes
- OpenClaw nodes
- Hermes Bridge
- Tailscale
- 当前已有的项目与工作区上下文

这些资产在本计划中的角色定义应保持一致：

- Hermes：高能力真实节点，是被适配接入的平台对象，不是平台本身。
- OpenClaw nodes：真实业务节点集合，是联邦协作链的重要目标接入对象。
- Hermes Bridge：桥接资产，应纳入 Adapter 能力而非上升为 Runtime Core 本体。
- Tailscale：底层网络可达性基础设施，不等于联邦协议，也不应侵入平台核心语义模型。
- 现有项目上下文：包括现有仓库、脚本、文档、部署环境、测试环境与协作方式，应优先复用，而不是为了抽象纯度重做一切。

## 五、实施前硬门槛

在进入代码仓骨架初始化、模块开发与联调前，先冻结五份硬约束，不再把它们当作“实现中边做边想”的内容：

1. `design/03-runtime-core.md` 中的 runtime canonical object model
2. `design/04-adapter-layer.md` 中的最小 Adapter Contract
3. 本文中的高风险动作治理矩阵
4. `constraints/01-tech-stack.md`
5. `constraints/02-deployment-constraints.md`

原因很直接：

- 没有 canonical object model，后续 `Task`、`Node`、`Handoff`、`Install` 相关对象会在实现中各写各的
- 没有最小 Adapter Contract，Hermes / OpenClaw / Bridge 的私有语义会反向塑造 Runtime
- 没有高风险动作治理矩阵，install、replace、isolate、rollback 一类动作会先实现、后补治理，审计边界必然漂移
- 没有实现形态冻结，Runtime、Entry、Adapter、CLI、HTTP API、bridge 的边界会在实现中反复摇摆
- 没有非功能与部署约束冻结，Docker、扩容、多节点与对外服务需求会在中途倒逼返工

### 5.1 高风险动作治理矩阵

| 动作 | 风险级别 | Proposal | Approval | Execution | Audit |
|------|----------|----------|----------|-----------|-------|
| Department Package install | medium | 必须 | 必须，可为策略自动批准 | 必须记录执行结果 | 必须 |
| Department Package rollback | high | 必须 | 必须 | 必须记录回滚范围与结果 | 必须 |
| Node isolate | high | 必须 | 必须 | 必须记录触发原因与影响节点 | 必须 |
| Node replace | high | 必须 | 必须 | 必须记录替换前后责任转移 | 必须 |
| Force leave / force remove | high | 必须 | 必须 | 必须记录未完成任务影响 | 必须 |
| Cross-company privileged handoff | high | 必须 | 必须 | 必须记录权限依据与目标 | 必须 |
| Adapter credential rotate | medium | 必须 | 可按策略批准 | 必须记录变更窗口 | 必须 |
| Health-based auto reroute | medium | 必须预定义策略 | 可由策略预批准 | 必须记录路由决策 | 必须 |

### 5.2 治理矩阵执行规则

- Proposal / Approval / Execution 必须分离
- 自动执行不等于免审批，而是表示审批被前置为策略
- 高风险动作必须经过治理钩子，不允许 adapter 私下绕过
- 所有动作必须能通过 `task_id`、`node_id`、`install_id` 或等价键回查审计记录

## 六、代码目录骨架冻结稿

为进入详细开发，建议先冻结最小代码目录骨架。该骨架服务于模块边界清晰，而不是为了技术栈炫技。

### 6.1 建议模块树

```text
ec_framework/
  contracts/
    ingress/
    runtime/
    handoff/
    install/
    events/
  entry/
    gateway/
    adapters/
    identity/
    normalization/
    dispatch/
  runtime/
    registry/
    discovery/
    lifecycle/
    health/
    tasks/
    handoff/
    resolver/
    governance/
    events/
    store/
  adapters/
    hermes/
    openclaw/
    hermes_bridge/
    shared/
  packages/
    registry/
    resolver/
    validator/
    planner/
    executor/
    rollback/
    audit/
  observability/
    logging/
    tracing/
    queries/
  governance/
    acl/
    approvals/
    risk/
    audit/
```

### 6.2 目录冻结规则

- `contracts/` 只放 canonical objects 与 schema，不放具体节点逻辑
- `entry/` 不得直接实现具体节点私有协议
- `runtime/` 不得直接读取 Hermes / OpenClaw 私有字段
- `adapters/` 负责吸收异构差异，不得改写平台状态机
- `packages/` 负责安装与回滚，不得承担长期运行时编排
- `observability/` 先建查询面与追踪面，再考虑 UI
- `governance/` 先建钩子与策略边界，再考虑复杂审批产品化

## 七、实施拆解

以下实施拆解按“必须可执行的阶段”组织。每个阶段均包含目标、输出、依赖、风险与验证方式，以便直接用于排期与验收。

### Stage 0：项目骨架与契约冻结

#### 目标

- 建立 `ec-framework` 的代码仓骨架或模块骨架。
- 冻结内部模型边界，明确 Entry、Runtime、Adapter、Package、Observability、Governance 的职责分工。
- 冻结 canonical object model 命名，避免开发过程中出现同义多名、边界漂移。
- 明确内部契约优先级，确保后续实现不被某个具体节点实现反向绑架。

#### 输出

- 仓库或主模块目录结构。
- `contracts` / `schemas` / `models` 基础模块。
- 统一对象命名清单，包括但不限于 `IngressRequest`、`RuntimeTask`、`HandoffPackage`、`NodeRecord`、`NodeLifecycleState`、`NodeHealthState`、`TaskRecord`、`TaskEvent`、`InstallPlan`。
- Adapter Contract 初版。
- Runtime Core 内部服务接口初版。

#### 依赖

- `standards/01-08`
- `design/01-05`
- 团队对 MVP 边界的共识冻结

#### 风险

- 过早把 Hermes 的私有概念写进平台核心命名。
- Runtime 与 Adapter 边界冻结不清，导致后续代码互相污染。
- 过度追求通用抽象，骨架阶段就引入大量并不服务于 MVP 的扩展位。

#### 验证方式

- 评审模块树，确认每个目录的职责可用一句话说明。
- 评审 canonical naming 表，确认同一个概念只有一个主名。
- 评审 Adapter Contract，确认其语义面向平台内部，而不是面向某一具体节点实现。
- 以一条目标链路为例，检查是否能从入口对象一路映射到 RuntimeTask、Handoff 与 Adapter 调用对象。

### Stage 1：Entry Layer MVP

#### 目标

- 先实现一条明确的人类入口路径。
- 将入口输入归一化为平台内部标准任务对象与交接对象。
- 让 Entry 层只承担接入与归一化，不直接承担节点私有协议适配职责。

#### 输出

- 一个可用的人类入口实现，形式可以是 CLI、HTTP API 或最小服务接口。
- `IngressRequest -> RuntimeTask` 归一化逻辑。
- 入口级校验、请求 ID / trace ID 注入、最小错误响应结构。
- Entry Adapter baseline。

#### 依赖

- Stage 0 的 contracts 与 canonical models
- `standards/02`
- `standards/04`
- `design/02`

#### 风险

- Entry 层直接引入 Runtime 私有状态推进逻辑，导致边界失守。
- 入口输入归一化不足，后续 Runtime 仍需处理大量入口差异。
- 为追求未来多入口兼容而过度设计当前唯一入口。

#### 验证方式

- 用至少一类真实请求样例验证可以成功生成标准 `RuntimeTask`。
- 校验入口对象中是否完整注入 `trace_id`、`request_id`、来源信息与最小上下文。
- 验证 Entry 输出不直接依赖 Hermes 或 OpenClaw 的私有字段。
- 通过自动化测试或示例脚本，证明入口可以稳定提交任务到 Runtime。

### Stage 2：Runtime Core MVP

#### 目标

- 实现联邦运行时的最小可执行核心。
- 落地节点注册、发现、任务状态机、交接路由、生命周期与基础健康机制。
- 让 Runtime 具备独立于具体节点实现的稳定语义中枢能力。

#### 输出

- Node Registry runtime。
- Task state machine。
- Handoff routing core。
- Lifecycle manager baseline。
- Health / heartbeat baseline。
- Runtime Core executable baseline。

#### 依赖

- Stage 0 contracts
- Stage 1 entry normalization
- `standards/03`
- `standards/04`
- `standards/05`
- `standards/06`
- `design/03`

#### 风险

- 把 Runtime Core 做成“消息转发器”，而不是“联邦语义中枢”。
- 任务状态机与标准六状态机不一致。
- Handoff Router 与 Task Orchestrator 职责混淆。
- join / leave 与 heartbeat / health 混成单一状态字段。

#### 验证方式

- 节点能完成 register、join、heartbeat、leave 的完整状态变化。
- 任务能完成创建、受理、执行中、完成、失败、取消等最小状态推进。
- Handoff 路由能够记录责任链、上下游关系与 trace 关联。
- Runtime 在没有 UI 的情况下，也能通过日志和查询接口独立证明运行正确。

### Stage 3：Hermes Adapter MVP

#### 目标

- 将 Hermes 作为第一个高能力真实节点接入联邦运行时。
- 证明平台可以向 Hermes 派发任务、接收执行结果并映射回标准事件与任务状态。
- 形成第一条真实可跑通主链。

#### 输出

- Hermes Adapter。
- Hermes node descriptor / capability mapping。
- Hermes task invocation translator。
- Hermes response / event translator。
- 第一条可运行单节点链路。

#### 依赖

- Stage 2 Runtime Core
- `design/04`
- Hermes 的现有接口、调用方式、错误模型与状态反馈能力

#### 风险

- 将 Hermes 错误地当作 Main Agent 抽象本体。
- 直接把 Hermes 的私有状态机写入平台任务状态机。
- Hermes 流式输出、异步结果或错误模型映射不完整，导致 Runtime 状态失真。

#### 验证方式

- 从 Entry 提交任务后，任务可经 Runtime 派发给 Hermes。
- Hermes 执行结束后，结果能回流到 Runtime，并驱动任务状态收敛。
- 日志中可以关联 `request_id`、`task_id`、`node_id`、`trace_id`。
- 验证 Hermes 故障、超时或拒绝时，Runtime 可产生可审计失败记录。

### Stage 4：OpenClaw / Bridge Adapter MVP

#### 目标

- 将 OpenClaw nodes 与 Hermes Bridge 纳入同一联邦路径。
- 打通跨节点交接链，而不仅是单节点任务执行。
- 证明平台不是只能接 Hermes，而是具备异构接入能力。

#### 输出

- OpenClaw Adapter。
- Hermes Bridge Adapter。
- 跨节点 handoff executable path。
- 责任链、上下游节点链与最小失败回流机制。

#### 依赖

- Stage 3 Hermes Adapter
- Stage 2 Runtime Handoff Router
- OpenClaw node 的接口能力
- Hermes Bridge 的桥接能力与可调用方式

#### 风险

- 低估 OpenClaw 与 Hermes Bridge 的协议差异与错误语义差异。
- 跨节点链路只做到“调用成功”，但没做到责任链可追踪。
- handoff 对象内容不完整，导致下游节点无法承担责任。

#### 验证方式

- 至少完成一条 `Entry -> Runtime -> Hermes -> OpenClaw` 或 `Entry -> Runtime -> OpenClaw -> Hermes` 的真实链路。
- 至少完成一条涉及 Hermes Bridge 的桥接链路。
- 交接后每个节点都能看到完整最小上下文，不需要读取上游私有内存状态。
- 下游失败或取消时，能够回流到上游并更新主任务状态。

### Stage 5：Minimal Observability + Governance Hooks

#### 目标

- 为 MVP 提供最小可观测与最小治理能力。
- 确保没有 Dashboard 的情况下，系统仍可定位任务、节点与故障。
- 确保高风险操作已有治理挂点，而不是未来重构补齐。

#### 输出

- 结构化日志。
- trace correlation baseline。
- task query 接口。
- node health query 接口。
- minimal ACL / governance hooks。

#### 依赖

- Stage 2 Runtime Core
- Stage 3/4 实际链路
- `standards/05`
- `standards/08`

#### 风险

- 可观测性被错误理解为先做可视化面板，而非先做可查询数据面。
- ACL 与治理钩子做成硬编码特例，后续无法扩展。
- trace 只记录本地调用，跨节点关联丢失。

#### 验证方式

- 任一任务可以通过 `task_id` 查询当前状态、历史事件、责任链与节点路径。
- 任一节点可以查询当前 lifecycle、health、最近 heartbeat 与最近错误。
- 高风险动作如 install、replace、force leave 具备最小钩子接口。
- 在无 UI 场景下，通过 API、CLI 或日志即可完成故障定位。

### Stage 6：Department Package Install Baseline

#### 目标

- 让 Department Package 从文档概念变成最小可执行能力。
- 实现 manifest 解析、兼容性校验、安装执行与失败回滚基线。
- 为后续模板市场、资产分发与控制面安装视图预留真实数据基础。

#### 输出

- manifest parser。
- compatibility validator。
- install executor baseline。
- rollback baseline。
- 最小安装记录与安装结果查询。

#### 依赖

- `standards/07`
- `design/05`
- Stage 5 governance hooks
- 已确定的包格式与最小示例包

#### 风险

- 安装系统范围快速膨胀，变成完整包管理平台。
- 兼容性校验做得过浅，安装成功但运行失败。
- 回滚语义不清，导致失败后残留半安装状态。

#### 验证方式

- 至少一个 Department Package 能完成安装。
- 安装前能校验版本、依赖、目标环境与所需能力。
- 安装失败时能输出明确失败原因并执行最小回滚。
- 安装记录可被审计查询。

## 八、模块级落地建议

考虑到代码库可能尚未完全存在，建议按产品导向建立如下模块树。重点不是强行按技术分层，而是明确所有权边界。

- `ec_framework/contracts/`
- `ec_framework/entry/`
- `ec_framework/runtime/`
- `ec_framework/adapters/`
- `ec_framework/packages/`
- `ec_framework/observability/`
- `ec_framework/governance/`

各模块建议职责如下。

### `ec_framework/contracts/`

负责统一内部契约与 canonical models，包括：

- 任务对象模型
- handoff 对象模型
- node registry / lifecycle / health 模型
- adapter contract
- install contract
- event schema

这一层是全局命名与语义稳定源，不应混入任何 Hermes 或 OpenClaw 的私有实现细节。

### `ec_framework/entry/`

负责所有入口接入与归一化，包括：

- 人类入口实现
- 请求校验
- ingress 元数据注入
- `IngressRequest -> RuntimeTask` 转换
- 入口错误模型

这一层不负责跨节点路由与节点协议适配。

### `ec_framework/runtime/`

负责联邦核心运行时能力，包括：

- registry
- discovery
- lifecycle manager
- health manager
- task orchestrator
- handoff router
- main agent resolver
- state store
- runtime event bus

这一层是 MVP 成败核心，必须优先保证其语义完整性。

### `ec_framework/adapters/`

负责异构节点与桥接资产接入，包括：

- Hermes adapter
- OpenClaw adapter
- Hermes Bridge adapter
- capability mapper
- invocation translator
- response translator
- health probe / event subscription bridge

这一层必须被视为 MVP 一等工作，而不是“后面顺手接一下”。

### `ec_framework/packages/`

负责 Department Package 安装基线，包括：

- manifest parser
- compatibility validator
- install planner / executor
- rollback executor
- install records

这一层先解决“能装、能查、能回滚”，不追求市场化能力。

### `ec_framework/observability/`

负责最小可观测能力，包括：

- structured logging
- trace correlation
- metrics baseline
- task query projection
- node health query projection

这一层先建立数据面，再考虑 UI 面。

### `ec_framework/governance/`

负责基础治理接口与策略挂点，包括：

- ACL hooks
- approval hooks
- risk gate hooks
- audit record hooks

这一层先以可插拔接口为主，不追求一开始就做复杂策略引擎。

## 九、当前推荐执行阶段

当前推荐阶段不是继续扩展 MVP 范围，而是进入：

### Phase 1.5：Post-MVP Stabilization and Review Closure

目标：

- 关闭 `docs/reports/code-review-findings.md` 中阻塞合并/发布判断的 CRITICAL 与 HIGH 问题
- 完成 Entry、Runtime、Adapter 关键路径的工程化补强
- 重新建立“功能完成”和“可合并/可发布”之间的清晰门禁
- 在稳定化完成后，再决定是否推进最小 Control Plane / Governance Phase

### 推荐执行顺序

1. Review remediation / merge readiness
2. Runtime hardening
3. Entry hardening
4. Regression verification
5. Optional Phase 2 prep（已完成）
6. Phase 2：最小控制面（已完成）
7. Phase 3：完整控制面（已完成）
8. Phase 3.5：PostgreSQL 集成收口与测试覆盖率回升（当前阶段）

补充说明如下：

- `Review remediation` 优先于新增产品能力，因为当前仍存在明确记录在案的 CRITICAL/HIGH 问题。
- `Runtime hardening` 先于控制面扩展，因为关闭路径、错误传播、事件消费与审计链路是后续治理能力的基础。
- `Entry hardening` 需要优先补齐输入校验、错误处理与边界防护，避免“功能可用但边界不稳”。
- `Regression verification` 必须作为独立阶段存在，用于重新验证构建、测试、集成链路与审查结论。
- `Optional Phase 2 prep` 只在稳定化与审查收口完成后进入，避免重新落入”界面先行、底层后补”的倒挂。
- Phase 2 已完成：最小控制面查询接口、治理动作闭环、安装产品化、可观测性扩展、最小前端。
- Phase 3 已完成：治理审批流（propose→approve/reject→execute）、查询面增强（过滤/分页）、审计日志持久化、资产中心与包版本治理、嵌入式控制面 Dashboard。
- Phase 3.5 当前阶段：PostgreSQL 真实连接集成已完成（22 项集成测试全绿），但 api/store 包覆盖率下降需要回升，OpenClaw REST 适配器与 gateway 模式不兼容需要修复，新增代码尚未提交到 git。

## 十、当前阶段验收标准

### 10.1 Review remediation

至少满足：

- `code-review-findings.md` 中全部 CRITICAL 问题已关闭
- `code-review-findings.md` 中全部 HIGH 问题已关闭，或有明确且被接受的延期说明
- 不再存在会阻塞合并/发布判断的未处理关键缺陷

### 10.2 Runtime hardening

至少满足：

- 运行时关闭、事件消费与错误传播链路具备可解释的稳定行为
- 任务结果回流、状态推进与审计记录链路经过回归验证
- 故障路径可通过现有日志、trace、查询接口定位

### 10.3 Entry hardening

至少满足：

- 外部输入边界有明确校验
- 异常路径不会把内部错误直接暴露为未收口行为
- HTTP / CLI / dispatch 的错误反馈与状态处理一致

### 10.4 Regression verification

至少满足：

- Go runtime build / test 通过
- TypeScript entry build / test 通过
- 关键集成链路可自动回归
- 当前文档状态与代码审查结论一致

### 10.5 Phase 2 entry criteria

只有在以下条件满足后，才建议进入后续最小 Control Plane / Governance Phase：

- 稳定化阶段已收口
- 合并/发布判断不再被 CRITICAL/HIGH 问题阻塞
- 当前运行与审计查询面已经足以支撑最小治理入口

**Phase 2 与 Phase 3 已完成。** Phase 2 完成了最小控制面查询接口、治理动作闭环、安装产品化、可观测性扩展与最小前端。Phase 3 完成了治理审批流、查询面增强、审计日志持久化、资产中心与包版本治理、嵌入式控制面 Dashboard。PostgreSQL 真实数据库集成已完成但尚未提交，测试覆盖率需要回升。当前建议进入 Phase 3.5 补齐覆盖率与适配问题，再评估是否进入 Phase 4。

## 十一、风险与缓解

### 10.1 Hermes 角色混淆

风险表现：

- 把 Hermes 写成 Runtime Core 本体。
- 把 Hermes 写成抽象 Main Agent 的唯一实现。
- 平台命名与状态模型直接依赖 Hermes 私有语义。

缓解策略：

- 在 Stage 0 冻结 canonical naming，明确 Hermes 只属于 adapter 接入对象。
- 在代码结构上把 Hermes 相关实现限制在 `adapters/` 下。
- 在评审清单中加入“平台核心对象是否可脱离 Hermes 独立存在”的检查项。

### 10.2 Adapter 复杂度被低估

风险表现：

- 误以为 adapter 只是简单 HTTP 包装。
- 忽略状态映射、错误映射、权限映射、事件映射。
- Runtime 被迫处理本应由 adapter 隔离的私有差异。

缓解策略：

- 把 adapter 明确列为 MVP 一等模块。
- 在 Stage 3 / Stage 4 为每类 adapter 单独设验收标准。
- 明确 capability mapper、invocation translator、response translator、health probe 的责任拆分。

### 10.3 Handoff / Runtime 模型漂移

风险表现：

- Handoff Package 在 Runtime 落地时被随意简化或私有化。
- 上游标准语义与实际内部任务对象不一致。
- 节点间能“调通”，但不能“承担责任”。

缓解策略：

- 将 `standards/04` 作为 Handoff 落地的单一语义来源。
- 在 Stage 0 与 Stage 2 对 `RuntimeTask`、`HandoffPackage`、`TaskEvent` 建立显式映射关系。
- 每条跨节点链路验收都必须检查上下文完整性与责任链完整性。

### 10.4 Package / Install 范围膨胀

风险表现：

- 安装系统快速扩张为完整商店、版本中心、审批中心。
- 安装阶段引入过多产品化能力，阻塞主链交付。

缓解策略：

- 明确当前只做 manifest parse、compatibility validate、install execute、rollback baseline。
- 不在本阶段引入市场、评分、分发、订阅、复杂审批流。
- 安装系统验收以“能装、能查、能回滚”为准，而不是“能运营”。

### 10.5 可观测性变成 Dashboard First

风险表现：

- 团队把“可观测”理解成“先做图形界面”。
- 数据面未建立，UI 先行，最终出现界面有了但底层不可查的倒挂。

缓解策略：

- 明确 Stage 5 的输出是 logs、trace correlation、task query、node health query。
- 在无 Dashboard 前提下完成所有核心联调与故障定位能力。
- 只有在查询面稳定后，才考虑后续 Phase 2+ 的控制面与可视化。

## 十二、实施建议

本计划最后给出以下执行建议，作为整个 MVP 阶段的工作纪律。

### 11.1 先标准，后代码

所有实现必须先确认依赖的是哪一层标准与哪一篇产品文档，避免代码开发过程中重新发明概念或私自改写标准语义。

### 11.2 先跑通最小真实链，再扩抽象

优先打通一条最小真实链路，而不是一开始就做大而全抽象。只有真实链路跑通后，抽象边界才有现实检验基础。

### 11.3 不要在主链跑通前过度抽象

如果某个扩展点没有被当前 MVP 主链真实使用，就不应为了“未来可能会用”而先引入复杂泛化设计。当前应优先保证主链的可运行、可追踪、可治理。

### 11.4 不要从 Dashboard 开始

控制面和可视化不是当前阶段的起点。当前阶段应该从 contracts、runtime、adapter 和真实节点链路开始，再逐步补足管理与展示层。

### 11.5 把 Adapter 当作 MVP 核心工作

Adapter 不是边角工程，而是把现实资产纳入联邦平台的关键路径。Hermes、OpenClaw、Hermes Bridge 能否被稳定适配，直接决定 MVP 是否成立。

### 11.6 用里程碑驱动而不是模块堆积驱动

每一轮开发都应对准 M1-M5 的某个可验收里程碑，而不是单纯增加模块数量。模块存在的意义，是服务真实链路、可追踪状态与可验收能力。

### 11.7 先让系统可查，再让系统好看

MVP 阶段最重要的是出问题时能定位、任务状态能解释、节点状态能查询。界面体验可以后补，但查询面和审计面必须尽早到位。

### 11.8 保持“可替换 Hermes”的平台边界

即使 Hermes 是首个高价值节点，也应从一开始保持平台边界的独立性。这样后续才能稳定接入更多高能力节点，而不需要推翻核心实现。

## 十三、联调与阶段验收检查表

### 13.1 Stage 0 检查表

- canonical object model 已冻结
- 最小 Adapter Contract 已冻结
- 高风险动作治理矩阵已冻结
- 模块树已冻结
- 文档命名未混入 Hermes 私有核心术语

### 13.2 Stage 1 检查表

- 至少一个 human entry 可提交 `IngressRequest`
- Runtime 可创建 `RuntimeTask`
- `IngressRequest -> RuntimeTask` 映射已稳定
- `task_id` / `trace_id` / `request_id` 可关联查询

### 13.3 Stage 2 检查表

- 节点可完成 register / join / heartbeat / leave
- TaskExecutionState 与 NodeLifecycleState 可分别查询
- handoff 记录可审计回查
- 无 UI 也能通过日志与查询接口定位主链问题

### 13.4 Stage 3 检查表

- Hermes Adapter 可接收任务并回流结果
- 第一条单节点主链可跑通
- adapter 错误映射与事件回流可验证

### 13.5 Stage 4 检查表

- OpenClaw Adapter 可纳入统一调度
- 至少一条 handoff 链路可跨节点跑通
- 下游失败、取消、input-required 可回流到主任务
- Hermes Bridge 相关桥接链路可受控接入

### 13.6 Stage 5 检查表

- isolate / replace / force leave 具备治理钩子
- node health / task status 查询接口可用
- 无 Dashboard 也能完成故障定位

### 13.7 Stage 6 检查表

- 至少一个 Department Package 可被解析与安装
- 依赖与兼容性校验可执行
- 安装失败可回滚
- 安装记录可审计回查

## 结论

`ec-framework MVP` 的正确实施顺序，不是“先做完整产品壳，再补核心联邦语义”，而是：

- 先冻结契约与边界。
- 再打通 Entry -> Runtime -> Adapter -> Real Node 的第一条真实链。
- 再补最小观测、治理与安装基线。

只要本计划中的 Stage 0 至 Stage 6 能按顺序落地，并达成 M1 至 M5 里程碑，`ec-framework` 就将从文档体系正式进入“真实可运行联邦产品”的第一阶段。
