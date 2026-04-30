# 04-Adapter层设计

## 一、文档定位

本文定义 `ec-framework` 的 Adapter Layer，说明系统如何把现实中的异构节点、桥接资产和现有进程接入到统一联邦运行时中。

本文回答的核心问题是：

- Hermes、OpenClaw nodes、Hermes Bridge 这类现实资产如何被纳入产品。
- Adapter 层与 Runtime Core、Entry Layer 的边界怎么划分。
- Adapter 层应该标准化到什么程度，才能既不绑死平台，又不失去工程可落地性。

本文是产品实现文档，不是标准文档。它不会改写 `Node`、`Agent`、`Task` 或 `Handoff Package` 的标准语义，而是定义这些标准语义在现实异构系统中的接入方式。

## 二、依赖标准文档

本文依赖以下标准文档：

- `standards/01-core-model.md`
- `standards/03-organization-runtime.md`
- `standards/04-communication-task.md`
- `standards/05-orchestration-governance.md`
- `standards/06-lifecycle-health.md`
- `standards/08-observability-security.md`

同时依赖本产品文档：

- `design/02-entry-layer.md`
- `design/03-runtime-core.md`

## 三、Adapter 层的产品目标

Adapter Layer 的目标不是把所有现实系统都硬塞进 Runtime Core，而是通过适配层隔离现实差异，让平台维持统一联邦语义。

其具体目标包括：

1. 标准化接入现实异构节点。
2. 隔离不同节点协议、调用方式和能力表达差异。
3. 让 Runtime Core 面向统一 Node/Task/Handoff 语义工作。
4. 让具体节点可以升级、替换、并存，而不重写平台核心。

## 四、Adapter 层的边界

### 4.1 Adapter 层负责什么

Adapter Layer 负责：

- 将现实节点映射为产品内可管理的 Node 目标。
- 将节点能力映射为统一能力描述。
- 将节点私有调用协议映射为标准任务与交接调用。
- 将节点状态、健康、错误与事件映射为统一运行时信号。
- 维护接入所需的认证、连接、重试和回调桥接逻辑。

### 4.2 Adapter 层不负责什么

Adapter Layer 不负责：

- 改写 Runtime Core 的任务状态机。
- 重定义标准交接语义。
- 替代入口层做人类输入归一化。
- 替代控制面做治理审批。

Adapter 层的价值在于“翻译”和“隔离”，而不是“重新定义平台”。

## 五、Adapter 层在系统中的位置

Adapter Layer 位于 Runtime Core 与现实节点资产之间。

典型路径如下：

Runtime Core -> Adapter Contract -> Specific Adapter -> Real Node / Bridge / Process

入口层在需要直连现实节点入口能力时，也可以通过 Adapter 层间接接入，但不应让入口层直接依赖节点私有协议。

## 六、统一 Adapter Contract

为了避免每种节点接入方式都直接污染 Runtime Core，建议定义统一适配器契约。

一个产品级适配器至少应提供以下语义接口：

- `describeNode()`
- `getDynamicState()`
- `submitTask(taskPayload)`
- `submitHandoff(handoffPayload)`
- `cancelTask(taskId)`
- `probeHealth()`
- `subscribeEvents()`

这不是对外标准协议，而是 `ec-framework` 内部产品接口。

它的作用是：

- 让 Runtime Core 调用方式统一。
- 让不同适配器具备一致接入面。
- 让替换和测试更容易。

## 七、最小 Adapter Contract 冻结稿

为了避免每种节点接入方式都反向塑造 Runtime Core，MVP 阶段应冻结 `ec-framework` 内部最小 Adapter Contract。

这是一组产品内部契约，不是 standards 对外协议，也不是要求所有外部节点原生遵守的统一开放协议。

### 7.1 契约目标

最小 Adapter Contract 的目标是：

1. 让 Runtime Core 只面向统一接入面工作
2. 让具体节点差异留在 adapter 内部消化
3. 让替换 Hermes、OpenClaw 或其他节点时不需要重写 Runtime 语义
4. 让契约测试、错误映射测试和事件完整性测试可标准化进行

### 7.2 最小接口集合

一个产品级 adapter 至少应提供以下语义接口：

- `describeNode()`
- `getDynamicState()`
- `submitTask(taskPayload)`
- `submitHandoff(handoffPayload)`
- `cancelTask(taskId)`
- `probeHealth()`
- `subscribeEvents()`

这七个接口是 MVP 最小集合。新增接口可以有，但不能替代这组基础语义。

### 7.3 各接口语义冻结

#### describeNode()

用于返回节点的静态描述与能力视图。

最小输出应可映射到：

- 平台 `node_kind`
- adapter 类型
- 能力声明
- 身份标识
- 所属组织边界
- 连接元数据摘要
- Agent 列表，每个 agent 携带 `department_scope`（部门归属）、`targetable`（是否可被显式调用）、`capabilities`（能力标签）

它回答”这个节点是什么、宣称能做什么”，不回答实时负载和健康状态。

#### getDynamicState()

用于返回节点动态状态快照。

最小输出应可映射到：

- availability
- busy/idle 或容量摘要
- 最近可达性
- 当前运行异常摘要
- 最后更新时间

它回答“这个节点现在怎么样”，不回答长期静态能力定义。

#### submitTask(taskPayload)

用于把平台标准任务提交给节点执行。

最小语义要求：

- 接受平台 canonical task payload
- 返回可关联的外部执行引用或确认结果
- 允许异步完成
- 必须保留 `task_id` / `trace_id` 关联

adapter 可做协议翻译，但不得丢失平台任务身份。

`taskPayload` 的平台语义来源为 Runtime Core 中定义的 `TaskContext`，adapter 不得自行扩写为节点私有主对象格式。

#### submitHandoff(handoffPayload)

用于把标准交接提交给下游节点。

最小语义要求：

- 保留标准 handoff payload 的责任链信息
- 不得擅自删除 `routing`、`constraints`、`task_context` 等关键字段
- 返回可跟踪的提交结果
- 为后续事件回流保留关联键

#### cancelTask(taskId)

用于请求取消已提交任务。

最小语义要求：

- 明确区分“已受理取消”“无法取消”“目标未知”“已结束无需取消”
- 不得把所有取消结果压扁成简单成功/失败

#### probeHealth()

用于主动健康探测。

最小语义要求：

- 返回平台可映射的健康结论
- 如可能，返回错误类别与容量压力摘要
- 能区分认证问题、网络问题、节点内部问题、超时问题

#### subscribeEvents()

用于接收节点侧事件流或回调。

最小语义要求：

- 可回流任务状态变化
- 可回流部分输出或阶段性结果
- 可回流失败/取消/超时信息
- 可回流健康变化或可达性变化

如果节点不支持原生订阅，adapter 也应通过轮询、回调桥接或其他方式补齐最小事件回流能力。

### 7.4 输入输出映射要求

Adapter Contract 必须完成四类统一映射：

1. 能力映射
2. 状态映射
3. 事件映射
4. 错误映射

其中：

- 能力映射负责把节点私有能力表示转成平台能力视图
- 状态映射负责把节点运行状态转成 lifecycle / health / availability 可用视图
- 事件映射负责把回调、流式输出、轮询结果转成标准 TaskEvent / GovernanceEvent
- 错误映射负责把节点私有错误转成平台可治理错误分类

### 7.5 错误分类冻结

MVP 阶段 adapter 至少应支持以下统一错误分类：

- `auth_error`
- `transport_error`
- `timeout`
- `capacity_error`
- `invalid_request`
- `internal_node_error`
- `unsupported_operation`

允许具体 adapter 在内部保留更细分错误，但对 Runtime 暴露时至少应归一到上述集合之一。

### 7.6 事件完整性要求

只支持“同步提交 + 最终黑盒成功/失败”不够。

MVP 阶段 adapter 至少应保证下列事件可回流其一或多项：

- task accepted
- partial output
- input required
- task completed
- task failed
- task cancelled
- health changed

如果某节点天然做不到全部事件，也必须在 adapter 文档中明确缺失项和降级行为，不能静默缺失。

### 7.7 明确禁止事项

Adapter 不得：

- 改写 Runtime Core 的任务状态机
- 用 Hermes 或 OpenClaw 私有命名替代平台核心对象命名
- 直接把节点私有状态原样上抛给 Runtime 要求其理解
- 绕过治理钩子直接执行高风险动作
- 把高风险失败压缩成不可审计的黑盒错误
- 在没有 trace / task 关联键的情况下回流结果

### 7.7.1 Opaque Remote Agent 原则

Adapter 必须将被接入节点视为平台外部的黑盒执行体。平台可以消费其标准化能力、标准化状态、标准化事件和标准化结果，但不得要求 Runtime 理解或依赖节点内部记忆结构、内部工具链、内部推理过程或节点私有对象模型。

因此：

- 节点私有状态不得原样上抛为 Runtime 主对象字段
- 节点私有工具列表、私有记忆、内部推理链不得作为平台标准查询面的前提
- 节点私有错误码可作为附加诊断信息保留，但不得替代平台标准错误分类
- 任何跨节点协作必须通过 adapter 翻译为平台标准语义后再进入 Runtime

这条原则的目的不是屏蔽所有节点差异，而是防止平台核心语义被任一具体节点实现反向塑形。

### 7.8 契约测试要求

每个 adapter 在 MVP 阶段至少应具备以下测试视角：

1. 契约接口测试
2. 能力映射测试
3. 状态映射测试
4. 错误映射测试
5. 健康探测测试
6. 取消语义测试
7. 事件回流完整性测试

是否同一套实现语言、同一套运行环境不重要，重要的是 Runtime 对 adapter 的预期要被稳定验证。

## 八、适配器内部模块建议

每个具体 Adapter 建议内部包含以下能力：

### 8.1 Capability Mapper

把外部节点能力声明映射为平台统一能力视图。

### 8.2 Invocation Translator

把平台任务调用转换成节点私有调用。

### 8.3 Response Translator

把节点返回、回调或流式输出转换为平台统一结果和事件。

### 8.4 Health Probe

把节点可达性、运行异常、容量压力映射为统一健康状态。

### 8.5 Security Context Bridge

负责将平台侧安全上下文、访问范围和身份信息映射到节点可识别的安全输入。

## 九、开发级接口与映射表

为了让 Adapter Layer 可以直接进入实现与契约测试阶段，MVP 阶段应补充以下开发级表格。

### 9.1 最小 Adapter Contract 输入输出表

| 接口 | 主要输入 | 主要输出 |
|------|----------|----------|
| `describeNode()` | adapter 上下文 | `NodeDescriptorView` |
| `getDynamicState()` | adapter 上下文 | `NodeDynamicStateView` |
| `submitTask(taskPayload)` | `RuntimeTask` 映射载荷 | `TaskSubmissionReceipt` |
| `submitHandoff(handoffPayload)` | `HandoffPackage` 映射载荷 | `HandoffSubmissionReceipt` |
| `cancelTask(taskId)` | 平台 `task_id` 或 adapter 外部引用 | `TaskCancelResult` |
| `probeHealth()` | adapter 上下文 | `HealthProbeResult` |
| `subscribeEvents()` | 订阅配置 | 标准事件流或回调桥接 |

### 9.2 describeNode 输出最小语义表

| 字段 | 含义 |
|------|------|
| `external_node_id` | 节点外部身份 |
| `node_kind` | 平台视图中的节点类型 |
| `display_name` | 展示名称 |
| `capability_profile` | 静态能力视图 |
| `company_scope` | 所属组织边界 |
| `adapter_metadata` | adapter 必需的附加元信息 |

### 9.2.1 capability_profile 最小结构冻结

`capability_profile` 是平台对节点静态能力视图的统一表达，不等同于节点私有能力说明原文。

MVP 阶段最小结构至少包括：

- `capability_id`：平台内稳定能力标识
- `capability_kind`：能力类别，如 `task_execution` / `handoff_reception` / `orchestration` / `installation_support`
- `input_contract_summary`：输入要求摘要
- `output_contract_summary`：输出能力摘要
- `constraints`：前置条件、权限限制、环境限制
- `protocol_support`：支持的接入或交互方式摘要

Adapter 负责把 Hermes、OpenClaw 或其他节点的私有能力声明翻译为该统一结构。Runtime 的 Discovery 与 Resolver 只能依赖 `capability_profile` 做能力判断，不得反向读取 adapter 私有原始能力字段。

### 9.3 getDynamicState 输出最小语义表

| 字段 | 含义 |
|------|------|
| `availability` | 当前可用性 |
| `load_hint` | 当前负载摘要 |
| `last_seen_at` | 最近可达时间 |
| `health_hint` | 健康提示 |
| `runtime_warnings` | 运行异常摘要 |

### 9.4 submitTask / submitHandoff 回执表

| 字段 | 含义 |
|------|------|
| `accepted` | 是否受理 |
| `external_reference_id` | 外部执行引用 |
| `accepted_at` | 受理时间 |
| `execution_mode` | sync / async / callback / polling |
| `message` | 受理说明 |

### 9.5 错误映射表

| 平台错误分类 | 说明 |
|--------------|------|
| `auth_error` | 认证失败、凭证失效 |
| `transport_error` | 网络传输失败 |
| `timeout` | 超时 |
| `capacity_error` | 负载或容量不足 |
| `invalid_request` | 请求格式或参数非法 |
| `internal_node_error` | 节点内部错误 |
| `unsupported_operation` | 节点不支持该操作 |

### 9.6 标准事件回流表

| 事件类型 | 最小要求 |
|----------|----------|
| `task accepted` | 返回受理确认和关联键 |
| `partial output` | 返回阶段性结果，不改变终态 |
| `input required` | 返回缺失输入说明 |
| `task completed` | 返回完成结果 |
| `task failed` | 返回失败分类与摘要 |
| `task cancelled` | 返回取消确认或取消失败原因 |
| `health changed` | 返回健康变化结论 |

### 9.7 三类 adapter 差异边界表

| adapter | 主要挑战 | 不允许做的事 |
|---------|----------|--------------|
| Hermes Adapter | 高能力节点语义丰富、可能有流式输出 | 不得把 Hermes 私有角色体系写成平台核心对象 |
| OpenClaw Adapter | 节点种类多、历史协议差异大 | 不得要求 Runtime 直接理解 OpenClaw 私有状态 |
| Hermes Bridge Adapter | 历史桥接逻辑较薄且偏任务通道 | 不得把 Bridge 直接抬升为平台核心语义 |

## 十、Hermes 的 Adapter 设计

### 10.1 Hermes 的产品定位

必须先明确：

- Hermes 是具体高能力节点或高能力进程。
- Hermes 不是抽象 Main Agent 本体。
- Hermes 不是整个 `ec-framework` 平台本身。

因此 Hermes 在本层中的正确位置是：

- 一个被接入的平台高能力节点目标。
- 一个可在某些上下文承担主协同角色的候选运行体。

### 10.2 Hermes Adapter 的职责

`Hermes Adapter` 建议负责：

- 将 Hermes 描述为一个可发现 Node。
- 将 Hermes 的任务接收能力映射为平台统一调用。
- 将 Hermes 的结果、流式输出、异常和状态映射为平台统一事件。
- 将 Hermes 的可用性、负载与错误映射为健康状态。

### 10.3 Hermes Adapter 的边界

Hermes Adapter 不应：

- 把 Hermes 私有状态机强加给平台任务状态机。
- 把 Hermes 命名体系直接当成平台核心术语。
- 假设 Hermes 永远是唯一主协同承担者。

## 十一、OpenClaw Adapter 设计

### 11.1 OpenClaw nodes 的定位

`OpenClaw nodes` 是现实中的业务节点集合，是平台的重要接入对象，而不是平台自身。

### 11.2 OpenClaw Adapter 的职责

`OpenClaw Adapter` 建议负责：

- 把 OpenClaw 节点注册为统一 Node。
- 把其能力暴露映射为平台候选能力。
- 让 Runtime 能向其提交任务或交接请求。
- 处理其私有协议差异、错误模型与结果回流。

### 11.3 OpenClaw Adapter 的挑战

典型挑战包括：

- 节点能力表达不统一
- 调用协议存在历史包袱
- 状态回传不完整
- 安全上下文模型与平台不一致

因此适配器层必须承担足够明确的兼容与补齐职责，而不是把这些差异原样抛给 Runtime。

## 十二、Hermes Bridge Adapter 设计

### 12.1 Hermes Bridge 的定位

`Hermes Bridge` 是桥接资产，不是联邦平台本体。

它更适合作为一种现有桥接能力来源，被纳入 Adapter 层实现中。

### 12.2 Hermes Bridge Adapter 的职责

`Hermes Bridge Adapter` 应负责：

- 封装 Hermes Bridge 的已有桥接逻辑。
- 将桥接逻辑纳入统一 Adapter Contract。
- 将桥接侧的事件、错误、状态和返回结构标准化。

### 12.3 为什么不直接把 Hermes Bridge 当平台

因为桥接代码的目标通常是“连通某些具体系统”，而平台的目标是“承载长期稳定的统一联邦语义”。

直接把 Bridge 视为平台，会导致：

- 平台边界与桥接实现边界混淆
- 现实历史包袱侵入核心架构
- 后续难以接入非 Hermes 体系节点

## 十三、连接与网络基础设施

像 Tailscale 这样的基础设施应被视为底层网络可达性条件，而不是 Adapter 语义本身。

因此：

- Adapter 可以利用 Tailscale 建立可达性。
- 但 Adapter Contract 不应依赖某个特定网络产品的私有概念。
- 平台要保留未来切换其他网络可达性方案的空间。

## 十四、状态、事件与错误映射

每个 Adapter 都需要处理三类统一映射：

### 14.1 状态映射

将节点侧状态映射为平台统一状态，例如：

- idle
- busy
- unavailable
- degraded
- maintenance

### 14.2 事件映射

将节点侧事件映射为平台统一 Event，例如：

- task accepted
- partial output
- task completed
- task failed
- health changed

### 14.3 错误映射

将节点私有错误映射为统一错误分类，例如：

- auth_error
- transport_error
- timeout
- capacity_error
- invalid_request
- internal_node_error

## 十五、治理与安全要求

Adapter 层必须配合平台治理，而不是成为治理盲区。

至少应满足：

- 节点调用可审计
- 节点身份可识别
- 错误与超时可观察
- 高风险调用可拦截
- 凭证使用范围可控

适配器不应把所有外部调用都包装成“黑盒成功/失败”，否则控制面与运行时都会失去治理能力。

## 十六、MVP 范围

MVP 阶段建议优先实现三类适配器：

1. Hermes Adapter
2. OpenClaw Adapter
3. Hermes Bridge Adapter

同时具备以下最小能力：

- 节点描述
- 健康探测
- 任务提交
- 标准事件回流
- 基础取消
- 审计记录

MVP 不要求：

- 所有历史节点全量接入
- 复杂自适应路由优化
- 自动能力学习与自动契约生成

## 十七、测试策略

Adapter 层测试建议至少覆盖：

1. 契约测试
2. 状态映射测试
3. 错误映射测试
4. 健康探测测试
5. 取消与超时测试
6. 回流与事件完整性测试

这样能保证平台换节点实现时，Runtime Core 不需要同步大改。

## 十八、总结

Adapter Layer 的本质是：

- 它吸收现实差异。
- 它保护运行时核心。
- 它让平台可以接入 Hermes、OpenClaw nodes、Hermes Bridge 等既有资产。

同时要始终守住三条边界：

- Hermes 是重要接入对象，不是平台本体。
- Bridge 是桥接资产，不是联邦运行时本体。
- 网络基础设施是连接条件，不是平台抽象本身。
