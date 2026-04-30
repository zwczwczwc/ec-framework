# 08-MVP与阶段规划

## 一、文档定位

本文定义 `ec-framework` 的 MVP 范围与后续阶段规划，用于把产品目标拆分为可执行、可验收、可逐步扩展的阶段路线。

本文负责回答“各阶段应该包含什么、不应该包含什么”，是阶段边界的设计层权威文档；当前实时执行状态与后续收口顺序，请以 `docs/plans/mvp-progress.md` 和 `docs/plans/implementation-plan.md` 为准。

本文不是标准路线图文档，而是产品实现优先级文档。重点回答：

- 第一阶段必须做什么。
- 第一阶段明确不做什么。
- 哪些能力应延后到 Phase 2+。
- 为什么控制面不是 MVP 前提。

## 二、依赖标准文档

本文依赖以下标准文档：

- `standards/00-overview.md`
- `standards/02-entry-interaction.md`
- `standards/03-organization-runtime.md`
- `standards/04-communication-task.md`
- `standards/05-orchestration-governance.md`
- `standards/07-capabilities-install.md`
- `standards/08-observability-security.md`

同时依赖以下产品文档：

- `design/00-overview.md`
- `design/01-architecture.md`
- `design/02-entry-layer.md`
- `design/03-runtime-core.md`
- `design/04-adapter-layer.md`
- `design/05-package-install.md`
- `design/06-collaboration-flow.md`
- `design/07-control-plane.md`

## 三、阶段规划的基本原则

阶段规划必须遵循以下原则：

1. 先建立联邦运行底座，再做大规模产品包装。
2. 先打通最小真实链路，再扩展生态与控制面。
3. 先保证 Hermes、OpenClaw nodes 等现有资产可接入，再谈更多理想化抽象。
4. 先做真实可运行 MVP，再做完整 Dashboard 和高级治理体验。

## 当前项目状态说明

截至当前版本（2026-04-29），MVP 范围内的核心能力（Stage 0-6）及后续 Phase 1.5（稳定化）、Phase 2（最小控制面）、Phase 3（完整控制面）、Phase 3.5（PostgreSQL 集成）、Phase 4（主动进化）均已全部完成。

这意味着：

- 本文中的 MVP / Phase 划分继续有效，作为历史架构参考。
- 当前项目已完成从 MVP 到 Phase 4 的全部规划能力。
- 如需查看最新状态与后续建议，请参考 `docs/plans/mvp-progress.md` 与 `docs/plans/post-mvp-roadmap.md`。

## 四、MVP 的目标定义

MVP 的目标不是“把所有愿景都做完”，而是证明以下命题成立：

1. 现有异构节点可以被统一接入。
2. 系统可以承接外部输入并形成标准化任务流。
3. Runtime Core 可以管理节点、任务、交接与主协同链。
4. Hermes 可以作为具体高能力节点被接入并承担部分主协同职责。
5. OpenClaw nodes 可以作为现实业务节点纳入联邦运行。
6. 基础安装与治理钩子可用。

## 五、MVP 必须包含的能力

### 5.1 Entry MVP

必须包含：

- 至少一种人类入口
- 至少一种 Agent / A2A Lite 入口
- 至少一种系统事件入口
- 统一入口归一化

### 5.2 Runtime MVP

必须包含：

- 节点注册与发现
- 任务创建与六状态机推进
- Handoff 路由
- Main Agent 角色解析
- 基础健康管理
- 基础治理钩子

### 5.3 Adapter MVP

必须包含：

- Hermes Adapter
- OpenClaw Adapter
- Hermes Bridge Adapter

### 5.4 Package / Install MVP

必须包含：

- 基础 Department Package 清单解析
- 基础兼容性校验
- 基础安装执行
- 基础审计与回滚

### 5.5 Observability MVP

必须包含：

- 基础日志
- 基础 trace 链路关联
- 节点健康视图数据接口
- 任务状态查询接口

## 六、MVP 明确不包含的能力

为了避免 MVP 失控，以下能力明确不作为前置要求：

1. 完整图形化 Dashboard
2. 完整控制面管理平台
3. 市场化资产商店
4. 高级可视化流程设计器
5. 全自动提案-审批-执行平台
6. 大规模多租户运营后台

这几项都很有价值，但都不应阻塞联邦底座的 MVP 启动。

## 七、为什么 Dashboard 不是 MVP 前提

这是本阶段规划里必须反复强调的原则。

原因很简单：

- 没有 Runtime Core，就没有真实可治理对象。
- 没有 Adapter 层，就没有真实节点接入对象。
- 没有 Entry 层，就没有真实任务流。

此时先做完整 Dashboard，只会出现“界面先行、底层后补”的倒挂。

因此正确顺序是：

1. 先让系统能跑。
2. 再让系统更好看、更好管。

## 八、Hermes 相关阶段定位

在阶段规划中也必须明确：

- Hermes 是具体高能力节点或进程。
- MVP 需要接入 Hermes。
- 但 MVP 不是“做出 Hermes 等于做出平台”。

平台 MVP 的目标是：

- 证明 Hermes 能作为平台中的重要节点被接入与编排。
- 证明 Hermes 不是唯一合法中心。
- 证明平台未来还能接入其他高能力节点。

## 九、阶段划分建议

### Phase 0：架构冻结与接口基线

目标：

- 冻结标准依赖边界
- 确认内部接口契约
- 确认运行时主模块边界
- 确认适配器契约

交付：

- 文档完备
- 内部接口草案
- MVP 范围冻结

### Phase 1：联邦底座 MVP

目标：

- 打通 Entry -> Runtime -> Adapter -> Real Node 主链路
- 接入 Hermes 与 OpenClaw nodes
- 跑通基本任务与交接流

交付：

- 可接入外部输入
- 可发现节点
- 可执行任务
- 可追踪主链
- 可做基本安装与回滚

### Phase 2：治理增强与最小控制面

目标：

- 补强审计、审批、隔离、替换
- 提供基础管理视图
- 提供基本安装管理界面

交付：

- 基础控制台
- 节点与任务查询界面
- 审批与安装记录视图

### Phase 3：完整控制面与生态化装配

目标：

- 提供完整 Dashboard / 管理平台
- 引入更完整的包管理与模板市场能力
- 强化多节点、多公司、多部门治理能力

交付：

- 完整控制面
- 资产中心
- 包版本治理与回滚界面

### Phase 4：主动进化与高级运营能力

目标：

- 引入更完整的 Proposal / Approval / Execution 平台化能力
- Watchdog / Trainer 运营化
- 策略分析与高级优化

交付：

- 提案中心
- 训练建议中心
- 高级联邦运营能力

## 十、阶段验收标准

### 10.1 Phase 1 验收

至少满足：

- 有真实入口接入
- 有真实节点注册
- 有真实任务跑通
- 有真实交接跑通
- 有 Hermes 接入
- 有 OpenClaw 节点接入

### 10.2 Phase 2 验收

至少满足：

- 节点和任务可查询
- 基础治理动作可执行
- 安装记录与审计记录可查看

### 10.3 Phase 3 验收

至少满足：

- 完整控制面可支持日常管理
- 资产与模板管理具备产品体验

### 10.4 Phase 4 验收

至少满足：

- 提案制进化能力可闭环
- 风险、审批、执行、回滚形成完整体系

## 十一、风险点

当前阶段规划中的主要风险包括：

1. 把 Hermes 误写成平台本体
2. 把 Dashboard 误写成 MVP 前提
3. Adapter 层与 Runtime 边界不清
4. 安装系统被拖到过晚，导致资产无法真正产品化
5. 任务状态机与交接链路未统一，导致后续控制面无法治理

这些风险都应在 Phase 0 就用文档和接口冻结方式尽量消除。

## 十二、总结

`ec-framework` 的阶段规划本质上是在回答一句话：

- 先把“联邦能跑起来”做出来，再把“联邦更好管、更好装、更好看”做出来。

因此阶段优先级必须坚定地站在：

- Entry
- Runtime
- Adapter
- Install

之前，而不是先站在 Dashboard 上。
