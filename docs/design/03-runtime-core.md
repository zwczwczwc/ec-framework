# 03-运行时核心设计

## 一、文档定位

本文定义 `ec-framework` 的 Runtime / Federation Core，即产品中的运行时核心与联邦协作中枢。

本文回答的是产品实现问题：

- 系统如何管理节点注册、发现、生命周期与健康。
- 任务如何在节点、Agent、公司边界之间流转。
- 主协同角色如何在产品中落地。
- 运行时如何对接 Adapter 层、入口层与未来控制面。

本文不是标准文档，不重新定义 `Company`、`Node`、`Agent`、`Main Agent`、`Task` 或 `Handoff Package` 的上位语义，而是把这些标准语义落实为产品级模块。

## 二、依赖标准文档

本文依赖以下标准文档：

- `standards/01-core-model.md`
- `standards/03-organization-runtime.md`
- `standards/04-communication-task.md`
- `standards/05-orchestration-governance.md`
- `standards/06-lifecycle-health.md`
- `standards/08-observability-security.md`

其中最关键的上位约束包括：

- `Company` 是组织边界。
- `Node` 是运行时承载实体。
- `Main Agent` 是角色，不是产品名。
- 任务状态、交接语义、生命周期与治理规则必须保持标准一致。

## 三、运行时核心的产品目标

Runtime Core 是 `ec-framework` 的第一核心。

它的产品目标不是“做一个大的消息转发器”，而是做一个真正具备联邦语义的运行时底座。

具体目标包括：

1. 管理联邦中的运行时实体。
2. 统一任务与交接流转。
3. 承接主协同、任务拆解、升级与收敛。
4. 对 Adapter 层暴露稳定接入面。
5. 对控制面暴露稳定观测与治理面。

## 四、运行时核心的职责边界

### 4.1 运行时核心负责什么

Runtime Core 负责：

- 节点注册与发现。
- 节点生命周期与健康管理。
- 任务受理、状态推进与归档。
- Handoff 路由与责任链维护。
- 主协同角色解析与任务主链管理。
- 基础权限检查与治理钩子执行。
- 替换、下线、隔离与恢复流程的运行时编排。

### 4.2 运行时核心不负责什么

Runtime Core 不负责：

- 直接适配所有外部异构协议。
- 直接实现每个具体节点的私有调用细节。
- 承担前端控制台展示职责。
- 承担模板市场与安装界面的交互层。

这意味着：

- 外部差异由 Entry 与 Adapter 层处理。
- 核心协同与治理语义由 Runtime Core 处理。

## 五、运行时核心的整体结构

建议运行时核心拆为以下核心模块：

1. Registry Service
2. Discovery Service
3. Lifecycle Manager
4. Health Manager
5. Task Orchestrator
6. Handoff Router
7. Main Agent Resolver
8. Governance Hooks
9. Event Bus
10. State Store

这些模块可以在部署上拆分，也可以在早期实现为单体模块，但语义边界建议从一开始就保持清晰。

## 六、核心模块设计

### 6.1 Registry Service

`Registry Service` 负责管理节点动态注册信息。

它承接的是标准中的 `Node Registry Contract` 语义。

负责内容包括：

- 节点上线注册
- 续约（含 agent catalog 版本追踪）
- 注册过期
- 主动下线
- 注册状态查询

节点续约时可通过 `RenewWithCatalogVersion` 同步上报 agent catalog 版本，Watchdog 检测到 catalog 过期时发出 `stale_agent_catalog` 告警，但不自动修改节点状态。

它不负责完整静态能力定义，静态定义仍应来自 `Node Card` 或对应产品映射对象。

### 6.2 Discovery Service

`Discovery Service` 负责把静态能力信息与动态注册状态组合成可用于运行时决策的发现视图。

典型查询包括：

- 具备某类能力的节点有哪些
- 当前健康可用节点有哪些
- 某公司边界内的候选节点有哪些
- 某类高能力节点是否可用
- `FindAgentCandidates` — 双重部门过滤（节点层面 + agent 层面），只返回健康/活跃节点下的可定向 agent

Agent 发现结果包含 `node_id`、`agent_id`、`department_scope`（agent 所属部门）、`targetable`（是否可被显式调用）及 `catalog_stale`（catalog 是否过期）标记。

### 6.3 Lifecycle Manager

`Lifecycle Manager` 负责节点、Agent、任务相关实体的生命周期推进与状态一致性。

它负责：

- join / leave 语义落地
- suspend / resume
- deprecate / retire
- replace / transfer

它不负责决定所有业务升级方向，但负责把治理动作落实成状态转换。

### 6.4 Health Manager

`Health Manager` 负责维护运行时健康视图。

数据来源包括：

- 心跳
- Watchdog 观测信号
- 任务失败率
- 超时与不可达事件
- 控制面治理动作

健康视图至少应区分：

- healthy
- degraded
- unavailable
- isolated
- unknown

### 6.5 Task Orchestrator

`Task Orchestrator` 是 Runtime Core 的任务中枢。

它负责：

- 创建任务记录
- 推进任务状态机
- 维护主任务链
- 触发子任务拆解
- 处理 `input-required`
- 处理取消与失败
- 形成最终收敛结论
- 记录 `coordination_owner`（谁对用户负责）与 `execution_owner`（谁在干活）分离
- Handoff 完成时自动归还 `execution_owner` 到上游 `source_node`

`RecordTaskResult` 对已处于终态（completed/failed/cancelled）的任务幂等返回，避免重复回调导致状态错误。

### 6.6 Handoff Router

`Handoff Router` 负责基于标准 `Handoff Package` 把任务责任在主体之间流转。

它负责：

- 路由到同公司不同节点
- 路由到不同公司
- 路由到特定高能力节点
- 记录责任转移关系
- 维护交接链可追踪性

### 6.7 Main Agent Resolver

`Main Agent Resolver` 负责在产品运行时中解析某个上下文下由谁承担主协同职责。

这里必须注意：

- 它解析的是角色承担者。
- 它不是把某个固定名字写死成主协同本体。

它可以综合以下信息做决策：

- 任务类型
- 来源入口
- 所属公司
- 可用节点集合
- 优先策略
- 治理限制

### 6.8 Governance Hooks

`Governance Hooks` 是运行时与治理能力的衔接点。

它用于：

- ACL 钩子
- 质量门钩子
- 高风险任务审批钩子
- 升级/隔离决策钩子
- 提案执行前校验钩子

这样可以保证 MVP 先有基础治理接口，而不是等完整控制台出来才开始补治理。

### 6.9 Event Bus

`Event Bus` 用于在运行时内部传播标准化事件。

主要用途：

- 生命周期事件
- 任务状态事件
- 健康变化事件
- 治理动作事件
- 安装/卸载影响事件

### 6.10 State Store

`State Store` 负责保存运行时的关键状态与关联索引。

至少应承载：

- 节点注册状态
- 节点健康状态
- 任务状态机
- 交接链路
- trace / task / ingress / node 关联索引

## 七、运行时 canonical object model 冻结稿

为避免实现阶段出现同义多名、状态混写和边界漂移，Runtime Core 在 MVP 阶段应冻结以下内部 canonical object model。

这些对象是 `ec-framework` 的产品内语义对象，不替代 standards 的上位定义，而是 products 对 standards 的稳定落地形式。

### 7.1 对象分层

运行时内部对象应分为四类：

1. 入口归一对象
2. 运行时主对象
3. 动态状态对象
4. 审计与事件对象

禁止把这四类对象混写成一个“万能任务结构”或“万能节点结构”。

### 7.2 入口归一对象

#### IngressRequest

`IngressRequest` 是 Entry Layer 归一化后的入口请求对象，用于承接来自用户、API、Webhook 或其他入口通道的原始输入。

最小语义应包括：

- `request_id`
- `trace_id`
- `source_type`
- `source_identity`
- `submitted_at`
- `payload`
- `context`
- `constraints`
- `intent_kind`
- `governance_context`

它的职责是承接入口事实，不承担运行时状态推进职责。

### 7.2.1 TaskContext 最小结构

`RuntimeTask.task_context` 是平台内部任务主载荷，承接自 `IngressRequest` 的归一化结果，并作为 adapter 提交与 handoff 构造的统一语义输入。

MVP 阶段的 `TaskContext` 最小字段应至少包括：

- `goal`：任务目标的标准化表达
- `input_payload`：归一化后的核心输入载荷
- `source_summary`：来源与背景摘要
- `constraints`：运行约束、权限约束、时效约束
- `attachments`：与任务关联的文件、引用或资源句柄
- `completed_context`：已完成阶段的上下文摘要，供后续 handoff 或恢复使用

`IngressRequest.payload` 不得直接原样充当 `task_context`。Entry 层必须先完成归一化与最小上下文整理，再生成 `RuntimeTask`。

adapter 的 `submitTask` 与 `submitHandoff` 必须以 `TaskContext` 为平台语义输入，不得要求 Runtime 暴露节点私有结构来补足参数。

### 7.3 运行时主对象

#### RuntimeTask

`RuntimeTask` 是 Runtime Core 内部主任务对象，是 standards 中 `Task` 在产品内的 canonical 落地形式。

最小语义应包括：

- `task_id`
- `trace_id`
- `company_id`
- `origin_request_id`
- `task_type`
- `task_context`
- `constraints`
- `current_state`
- `owner_node_id`
- `main_agent_binding`
- `created_at`
- `updated_at`

`RuntimeTask` 是任务状态推进的主记录，不应与 handoff 记录、节点健康记录或审计事件混写。

### 7.3.1 执行所有权与状态推进权

`current_state` 表示任务在平台工作流中的阶段，`owner_node_id` 表示当前承担执行责任的节点，`main_agent_binding` 表示当前承担主协同角色的绑定对象。三者相关，但不要求恒等。

在无 handoff 的普通执行期内，任务状态推进权默认归当前 `owner_node_id` 所属执行路径所有。

在 handoff 过渡期内：

- `HandoffRecord` 进入 `submitted` 前，状态推进权仍归上游执行方。
- `HandoffRecord` 进入 `accepted` 后，下游执行方获得后续执行推进权。
- 在过渡期内发生取消、补充输入、失败收敛等动作时，必须以当前 handoff 状态判断由上游还是下游负责响应，不允许同时由两侧并发推进同一任务状态。

`main_agent_binding` 可与 `owner_node_id` 分离。主协同角色负责协同决策与责任归属，不等同于必须亲自执行任务的节点。

#### HandoffRecord

`HandoffRecord` 是 Runtime Core 对 standards 中 `Handoff Package` 的运行时跟踪对象。

它应同时保存：

- 标准 handoff payload
- 上游任务与下游任务关系
- 发起节点
- 接收节点
- 责任转移时间点
- 当前 handoff 状态
- 回流结果摘要

`Handoff Package` 是跨主体交接载荷，`HandoffRecord` 是平台内的跟踪记录。两者相关，但不是同一个层次的对象。

#### NodeRecord

`NodeRecord` 是平台内对一个接入节点的统一主对象。

最小语义应包括：

- `node_id`
- `company_id`
- `node_kind`
- `adapter_type`
- `display_name`
- `capability_profile`
- `lifecycle_state`
- `health_state`
- `last_heartbeat_at`
- `last_seen_at`

`NodeRecord` 是运行时节点主视图，不等于 adapter 私有返回对象，也不等于静态 `Node Card` 原文。

### 7.4 动态状态对象

#### NodeLifecycleState

`NodeLifecycleState` 用于描述节点在联邦中的生命周期位置，建议最小集合包括：

- `registered`
- `joining`
- `active`
- `draining`
- `leaving`
- `left`
- `replaced`
- `retired`

#### NodeHealthState

`NodeHealthState` 用于描述节点健康性，建议最小集合包括：

- `healthy`
- `degraded`
- `unavailable`
- `isolated`
- `unknown`

必须明确：

- 生命周期状态回答“它在联邦中处于什么阶段”
- 健康状态回答“它现在是否可用、是否可靠”

二者禁止合并成一个状态字段。

#### TaskExecutionState

`TaskExecutionState` 应与 `standards/04-communication-task.md` 保持一致，至少覆盖：

- `created`
- `in-progress`
- `input-required`
- `completed`
- `cancelled`
- `failed`

产品实现可以增加内部瞬时技术状态，但不得破坏对外语义映射，也不得让 adapter 私有状态反向定义平台任务状态。

### 7.5 审计与事件对象

#### TaskEvent

`TaskEvent` 是任务相关标准化事件。

最小语义应包括：

- `event_id`
- `trace_id`
- `task_id`
- `handoff_id`（如适用）
- `node_id`（如适用）
- `event_type`
- `event_time`
- `payload`
- `actor`

#### GovernanceEvent

`GovernanceEvent` 用于记录审批、拦截、隔离、替换、回滚等治理动作。

#### InstallRecord

`InstallRecord` 用于记录 Department Package 的安装执行事实。

它在 Runtime 视角中是安装执行事实与审计链的统一对象；在安装系统细化设计中，会进一步展开为 `plan_id`、`execution_state`、`rollback_record_id` 等执行字段。

### 7.5.1 TaskResult 与产物对象

Runtime Core 必须区分“任务状态结束”与“任务结果对象”。

`completed`、`failed`、`cancelled` 等终态只表示状态收敛，不等同于结果结构本身。MVP 阶段应冻结最小 `TaskResult` 语义，至少包括：

- `result_type`：结果类别，如 `success` / `failure` / `cancelled`
- `summary`：面向平台查询与审计的结果摘要
- `outputs`：结构化结果集合，可包含文本结果、文件引用、结构化数据结果
- `error_info`：失败时的标准化错误信息
- `partial_outputs`：如执行中产生阶段性结果，允许结构化挂载

`TaskEvent.payload` 可承载结果事件，但不得把所有结果都压扁为无类型字符串。MVP 阶段即使不引入完整 artifact 体系，也必须预留 `outputs` / `partial_outputs` 这类结构化产物位，避免后续 adapter 与 query 层围绕私有结果格式分叉实现。

### 7.6 静态声明与动态状态分离要求

以下边界必须冻结：

- `Node Card` / capability manifest 属于静态声明
- `NodeRecord` / health / lifecycle 属于动态运行时视图
- `Department Package Manifest` 属于资产声明
- `InstallRecord` 属于安装执行事实
- `Handoff Package` 属于交接载荷
- `HandoffRecord` 属于平台内跟踪记录

禁止把静态声明对象直接当作动态状态对象原地修改。

### 7.7 命名冻结要求

在 MVP 阶段，产品文档、实施计划与未来代码骨架应优先使用本节对象命名。

如确需新增别名，必须满足：

1. 不与 standards 语义冲突
2. 不引入 Hermes / OpenClaw 私有命名污染
3. 能明确映射到现有 canonical object

否则不得新增新的核心对象名。

## 八、开发级对象与状态迁移表

为了让 Runtime Core 可以直接进入模块实现与契约实现阶段，MVP 阶段应进一步冻结以下开发级表格。

### 8.1 RuntimeTask 最小字段表

| 字段 | 含义 | 必填 |
|------|------|------|
| `task_id` | 主任务唯一标识 | 是 |
| `trace_id` | 跨入口、运行时、adapter 的统一追踪键 | 是 |
| `company_id` | 当前任务所属组织边界 | 是 |
| `origin_request_id` | 入口请求关联键 | 是 |
| `task_type` | 任务类型 | 是 |
| `task_context` | 任务上下文主载荷 | 是 |
| `constraints` | 路由、权限、时限等约束 | 否 |
| `current_state` | 当前任务状态 | 是 |
| `owner_node_id` | 当前主要执行节点 | 否 |
| `main_agent_binding` | 当前主协同角色承担者 | 否 |
| `created_at` | 创建时间 | 是 |
| `updated_at` | 最近更新时间 | 是 |

### 8.2 HandoffRecord 最小字段表

| 字段 | 含义 | 必填 |
|------|------|------|
| `handoff_id` | 交接记录唯一标识 | 是 |
| `parent_task_id` | 上游任务 | 是 |
| `child_task_id` | 下游任务，如已创建 | 否 |
| `source_node_id` | 发起交接节点 | 是 |
| `target_node_id` | 接收交接节点 | 是 |
| `handoff_package` | 标准交接载荷 | 是 |
| `handoff_state` | 当前交接状态 | 是 |
| `created_at` | 发起时间 | 是 |
| `completed_at` | 收敛时间 | 否 |
| `result_summary` | 回流结果摘要 | 否 |

### 8.3 NodeRecord 最小字段表

| 字段 | 含义 | 必填 |
|------|------|------|
| `node_id` | 节点唯一标识 | 是 |
| `company_id` | 所属组织 | 是 |
| `node_kind` | 节点种类 | 是 |
| `adapter_type` | 对应 adapter 类型 | 是 |
| `display_name` | 展示名称 | 是 |
| `capability_profile` | 静态能力视图 | 是 |
| `lifecycle_state` | 生命周期状态 | 是 |
| `health_state` | 健康状态 | 是 |
| `last_heartbeat_at` | 最近心跳时间 | 否 |
| `last_seen_at` | 最近可达时间 | 否 |

### 8.4 TaskEvent 最小字段表

| 字段 | 含义 | 必填 |
|------|------|------|
| `event_id` | 事件唯一标识 | 是 |
| `trace_id` | 追踪键 | 是 |
| `task_id` | 关联任务 | 是 |
| `handoff_id` | 关联交接 | 否 |
| `node_id` | 关联节点 | 否 |
| `event_type` | 事件类型 | 是 |
| `event_time` | 事件时间 | 是 |
| `payload` | 事件载荷 | 是 |
| `actor` | 事件触发主体 | 否 |

### 8.5 Runtime Core 模块职责映射表

| 模块 | 主要读写对象 |
|------|--------------|
| Registry Service | `NodeRecord` |
| Discovery Service | `NodeRecord` + capability view |
| Lifecycle Manager | `NodeLifecycleState` |
| Health Manager | `NodeHealthState` + health events |
| Task Orchestrator | `RuntimeTask` |
| Handoff Router | `HandoffRecord` + `HandoffPackage` |
| Main Agent Resolver | `RuntimeTask.main_agent_binding` |
| Governance Hooks | `GovernanceEvent` |
| Event Bus | `TaskEvent` / `GovernanceEvent` |
| State Store | 上述所有主对象与索引 |

### 8.6 TaskExecutionState 状态迁移表

| 当前状态 | 允许迁移到 |
|----------|------------|
| `created` | `in-progress` / `cancelled` / `failed` |
| `in-progress` | `input-required` / `completed` / `cancelled` / `failed` |
| `input-required` | `in-progress` / `cancelled` / `failed` |
| `completed` | 无 |
| `cancelled` | 无 |
| `failed` | 无 |

不得出现从终态重新回到进行态的默认迁移。若后续需要重试，应创建新的任务实例或显式 retry 语义，而不是偷偷改写原状态。

### 8.7 生命周期与健康并行关系表

| lifecycle_state | 允许的典型 health_state |
|-----------------|-------------------------|
| `registered` | `unknown` / `healthy` |
| `joining` | `unknown` / `healthy` / `degraded` |
| `active` | `healthy` / `degraded` / `unavailable` |
| `draining` | `healthy` / `degraded` |
| `leaving` | `healthy` / `degraded` / `unknown` |
| `left` | `unknown` |
| `replaced` | `unknown` |
| `retired` | `unknown` |

必须允许生命周期和健康状态并行存在，不能要求两者完全一一对应。

### 8.8 NodeLifecycleState 状态迁移表

| 当前状态 | 允许迁移到 |
|----------|------------|
| `registered` | `joining` / `retired` |
| `joining` | `active` / `draining` / `retired` |
| `active` | `draining` / `replaced` / `retired` |
| `draining` | `leaving` / `replaced` / `retired` |
| `leaving` | `left` |
| `left` | 无 |
| `replaced` | 无 |
| `retired` | 无 |

### 8.9 HandoffState 状态迁移表

| 当前状态 | 允许迁移到 |
|----------|------------|
| `created` | `submitted` / `failed` |
| `submitted` | `accepted` / `rejected` / `failed` |
| `accepted` | `in-progress` / `failed` |
| `in-progress` | `completed` / `failed` / `cancelled` |
| `completed` | 无 |
| `rejected` | 无 |
| `cancelled` | 无 |
| `failed` | 无 |

### 8.10 GovernanceEvent 最小字段表

| 字段 | 含义 | 必填 |
|------|------|------|
| `event_id` | 治理事件唯一标识 | 是 |
| `event_type` | install approval / isolate / replace / rollback 等 | 是 |
| `trace_id` | 追踪键 | 否 |
| `task_id` | 关联任务 | 否 |
| `node_id` | 关联节点 | 否 |
| `install_id` | 关联安装执行 | 否 |
| `proposal_ref` | 提案引用 | 否 |
| `approval_ref` | 审批引用 | 否 |
| `event_time` | 事件时间 | 是 |
| `payload` | 事件详情 | 是 |
| `actor` | 触发主体 | 否 |

### 8.11 运行时异常处理冻结

Runtime Core 至少应显式区分以下异常来源：

- 节点未注册
- 节点不可达
- 健康降级导致不可调度
- handoff 目标拒绝
- governance hook 拦截
- adapter 返回非法事件或非法状态
- state store 写入失败

## 九、Hermes 在运行时中的正确定位

必须再次强调：

- Hermes 是具体高能力节点或进程。
- Hermes 不是 Runtime Core 本身。
- Hermes 不是抽象 Main Agent 本体。

在运行时里，Hermes 的正确定位通常是：

1. 被 Adapter 层接入的一个高能力 Node 目标。
2. 在某些任务上下文中可被解析为承担 Main Agent 角色的候选者。

这意味着：

- Runtime Core 应支持 Hermes。
- 但 Runtime Core 不能被 Hermes 绑死。
- 未来应允许其他高能力节点同样承担主协同角色。

## 十、任务与交接流

建议在产品中采用如下主路径：

1. Entry Layer 提交 `IngressRequest`
2. Runtime 创建主任务
3. Main Agent Resolver 解析主协同承担者
4. Task Orchestrator 启动处理
5. 如需跨节点或跨公司，Handoff Router 构造并发送标准交接
6. 子结果回流后，Task Orchestrator 继续推进状态
7. 达到收敛条件后完成、失败、取消或升级

这条路径要点在于：

- 责任链必须清晰
- 状态机必须统一
- 每次交接必须可审计

## 十一、替换、隔离与恢复

运行时核心必须支持面对不稳定节点时的基础联邦操作：

### 11.1 隔离

当某节点健康异常或权限异常时，Runtime 应支持将其标记为：

- 不再接收新任务
- 不再作为主协同候选
- 保留审计可见性

### 11.2 替换

当某高能力节点不可用时，Runtime 应支持：

- 把候选主协同角色切换到其他节点
- 把新任务路由到替代节点
- 根据策略决定旧任务是回收、迁移还是失败

### 11.3 恢复

节点恢复后，Runtime 应支持：

- 恢复注册与健康状态
- 恢复为候选节点
- 控制恢复节奏，避免雪崩重入

## 十二、MVP 范围

MVP 的运行时核心必须优先实现：

1. 节点注册与发现
2. 基础健康管理
3. 主任务状态机
4. 标准 Handoff 路由
5. Main Agent 角色解析
6. 基础 ACL / 治理钩子
7. 基础事件流与审计记录

MVP 不要求：

- 完整可视化治理台
- 高级自动优化引擎
- 全自动提案执行平台

这些应被放在控制面和后续阶段中演进。

## 十三、与控制面的关系

Runtime Core 必须从一开始就为 Control Plane 预留稳定接口，但不能反过来依赖完整 Dashboard 才能存在。

运行时应优先提供：

- 查询接口
- 事件订阅接口
- 治理命令接口
- 审计与观测数据接口

这样 Control Plane 可以后接，而不是先有 UI 再补底层语义。

## 十四、总结

Runtime / Federation Core 是 `ec-framework` 的心脏。

它的核心职责不是“转发消息”，而是：

- 管理联邦实体
- 推动任务协同
- 维护责任链
- 落实治理边界

同时要始终坚持两条边界：

- Hermes 是重要高能力节点，但不是运行时本体。
- 控制面是后接治理层，不是运行时 MVP 的前提。
