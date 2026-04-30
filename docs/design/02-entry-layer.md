# 02-入口层设计

## 一、文档定位

本文从产品实现视角定义 `ec-framework` 的 Entry Layer，说明系统如何承接外部请求、做入口归一化、形成可路由任务，并把处理责任移交给运行时核心。

本文是产品实现文档，不是标准文档。它不重写入口语义标准，而是在产品层回答以下问题：

- `ec-framework` 里入口层由哪些模块组成。
- 外部请求如何被接住、归一化、审计和转发。
- Hermes 在入口侧应承担什么角色，不应承担什么角色。
- MVP 应把入口能力做到什么程度。

## 二、依赖标准文档

本文依赖以下标准文档：

- `standards/01-core-model.md`
- `standards/02-entry-interaction.md`
- `standards/03-organization-runtime.md`
- `standards/04-communication-task.md`
- `standards/05-orchestration-governance.md`
- `standards/08-observability-security.md`

其中最直接的上位约束是：

- `Entry` 是系统外部交互边界，不是内部协同中心。
- `Entry Adapter` 负责归一化，不负责改写运行时治理语义。
- 外部异构输入必须能归一化为标准 `Task`、`Handoff` 或 `Event`。

## 三、入口层的产品目标

Entry Layer 的产品目标不是做一个“大而全的前台应用层”，而是做一个足够稳定、可扩展、可审计的入口承接与归一化层。

具体目标包括：

1. 承接多种外部来源。
2. 统一入口身份与上下文。
3. 形成标准化任务入口载荷。
4. 把入口责任与运行时协同责任明确分离。
5. 为后续多入口扩展保留清晰接口。

## 四、入口层的职责边界

### 4.1 入口层负责什么

Entry Layer 负责：

- 接收来自用户、外部系统、Webhook、API、定时触发器等输入。
- 识别入口来源与基础身份。
- 抽取上下文并归一化。
- 把输入映射为产品内部的统一 `IngressRequest` 或等价入口对象。
- 将入口请求交给 Runtime / Federation Layer 做后续编排。
- 记录入口级审计事件与基础观测数据。

### 4.2 入口层不负责什么

Entry Layer 不负责：

- 替代 Runtime 做主路由决策。
- 承担跨节点协同和任务拆解。
- 直接实现 Department Package 的安装与治理。
- 承担控制面 Dashboard 的管理职责。
- 用产品偶然实现替代标准中的主协同角色定义。

换句话说，入口层只负责“把外部世界正确带入系统”，不负责“代替系统完成内部组织决策”。

## 五、入口层在系统架构中的位置

在 `ec-framework` 中，入口层位于产品最外侧，与 Runtime / Federation Layer 通过明确的内部接口衔接。

典型路径为：

外部来源 -> Entry Adapter -> Entry Gateway -> Ingress Normalizer -> Runtime Dispatch API

这里的关键原则是：

- 入口可以很多。
- 运行时核心应尽量少知道入口差异。
- 入口差异应尽量消解在 Entry Adapter 与归一化逻辑中。

## 六、入口层的内部模块划分

### 6.1 Entry Gateway

`Entry Gateway` 是产品层的入口承接模块，用于接住实际到来的请求。

它负责：

- 暴露统一接入点。
- 分发到不同 Entry Adapter。
- 执行基础限流、基础鉴权钩子、请求尺寸校验、协议级错误处理。

它不负责：

- 复杂任务语义解释。
- 跨节点编排。
- 主协同角色选择。

### 6.2 Entry Adapter Registry

`Entry Adapter Registry` 用于管理当前系统支持的入口适配器集合。

它负责：

- 按入口类型选择合适的适配器。
- 管理适配器元信息。
- 让新入口类型可以按插件化方式接入。

适配器注册信息至少应包含：

- 适配器 ID
- 支持的入口类型
- 支持的传输协议
- 所需配置项
- 是否支持同步响应
- 是否支持身份归一化

### 6.3 Identity Resolver

`Identity Resolver` 负责把外部来源身份映射为产品内部可用的入口身份上下文。

它只负责形成标准化身份信息，不负责替代完整权限裁决。

输出应至少包括：

- 来源主体标识
- 来源主体类型
- 所属组织或租户范围
- 已验证状态
- 可供后续 ACL 判断的基础标签

### 6.4 Context Extractor

`Context Extractor` 用于抽取请求中的业务上下文、会话上下文、来源上下文与关联对象。

典型内容包括：

- 会话 ID
- 请求 ID
- 引用资源 ID
- 附件元信息
- 来源通道信息
- 外部系统上下文

### 6.5 Ingress Normalizer

`Ingress Normalizer` 是入口层的核心语义模块，用于把入口数据转换为统一的内部入口请求对象。

建议产物结构至少包括：

- `ingress_id`
- `entry_type`
- `source_identity`
- `source_context`
- `normalized_payload`
- `intent_kind`
- `trace_context`
- `governance_context`

其中 `intent_kind` 至少需要能区分：

- task
- handoff
- event

### 6.6 Runtime Dispatch Client

`Runtime Dispatch Client` 负责把入口归一化产物提交到运行时核心。

它的职责是：

- 调用统一内部分发接口。
- 处理同步确认或异步受理结果。
- 把受理结果返回给入口调用侧。

它不应包含复杂业务判断，否则入口与运行时边界会重新混乱。

## 七、入口来源分类与产品落地方式

### 7.1 人类入口

典型包括：

- 聊天入口
- Web 表单入口
- 管理操作入口
- 人工审核提交入口

产品要求：

- 支持会话语义。
- 支持人类身份映射。
- 支持请求上下文保留。
- 支持同步反馈“已接收/处理中/需要补充输入”等状态。

### 7.2 Agent 入口

典型包括：

- Hermes 发起的协作请求
- OpenClaw node 发起的任务交接
- 外部联邦节点发来的 A2A Lite 载荷

产品要求：

- 支持标准化 `Handoff Package` 映射。
- 支持来源节点与来源公司识别。
- 支持责任链追踪。
- 支持将 Agent 输入与普通用户输入区分处理。

### 7.3 系统入口

典型包括：

- Webhook
- 定时任务
- 外部事件推送
- 监控告警事件

产品要求：

- 明确是事件还是任务触发。
- 保留来源系统签名与校验结果。
- 对事件型输入和任务型输入采用不同归一化路径。

## 八、Hermes 在入口层的定位

这里必须明确：

- Hermes 是一个具体高能力节点或进程。
- Hermes 不是抽象 Entry Layer 本身。
- Hermes 也不是整个产品平台本体。

在入口层里，Hermes 可以有两种合法定位：

1. 作为某类高能力统一入口承接目标。
2. 作为 Runtime 已选定的主协同节点，在入口受理后接收任务。

但无论哪种情况，都不能把文档写成：

- “Hermes 就是入口层”
- “Hermes 就是平台”
- “只要有 Hermes 就等于有联邦入口架构”

正确表述应是：

- Entry Layer 可以把 Hermes 作为一种高能力入口/处理目标接入。
- Hermes 通过 Adapter 和 Runtime 体系被纳入平台，而不是反向定义平台。

## 九、入口层与运行时核心的接口设计

### 9.1 内部接口目标

入口层对运行时核心只暴露一个统一的内部分发语义接口，避免不同入口绕过标准分发路径直接各自实现私有调用。

建议最小语义接口为：

- `submitIngress(input)`
- `queryIngressResult(ingressId)`
- `submitSupplementalInput(ingressId, payload)`
- `cancelIngress(ingressId)`

### 9.2 提交结果类型

入口层提交到运行时核心后，至少应能拿到以下几类统一结果：

- accepted
- completed
- input-required
- rejected
- failed

对于长任务，入口层通常只需要先返回 `accepted` 或 `input-required`，不应强制同步完成。

## 十、开发级接口与对象映射表

为了让 Entry Layer 可以直接进入详细开发，MVP 阶段应冻结以下开发级接口与对象映射。

### 10.1 IngressRequest 最小字段表

| 字段 | 含义 | 来源 | 必填 |
|------|------|------|------|
| `request_id` | 本次入口请求唯一标识 | Entry Gateway 生成或透传 | 是 |
| `trace_id` | 贯穿入口到运行时的追踪标识 | Entry Gateway 生成或透传 | 是 |
| `source_type` | 来源类别，如 human / agent / system | Entry Adapter 识别 | 是 |
| `source_identity` | 来源主体身份摘要 | Identity Resolver | 是 |
| `submitted_at` | 进入系统时间 | Entry Gateway | 是 |
| `payload` | 归一化前的业务输入载荷 | Entry Adapter | 是 |
| `context` | 会话、资源、附件、外部系统上下文 | Context Extractor | 是 |
| `constraints` | 时间、权限、资源、路由限制 | Entry Adapter / policy | 否 |
| `intent_kind` | `task` / `handoff` / `event` | Ingress Normalizer | 是 |
| `governance_context` | 供 ACL / 审批钩子使用的上下文 | Identity Resolver / policy | 否 |

### 10.2 Entry 到 Runtime 接口表

| 接口 | 输入 | 输出 | 说明 |
|------|------|------|------|
| `submitIngress(input)` | `IngressRequest` | `IngressAcceptedResult` / `IngressRejectedResult` / `IngressCompletedResult` / `IngressInputRequiredResult` / `IngressFailedResult` | 统一入口提交接口 |
| `queryIngressResult(ingressId)` | `ingress_id` | 当前入口处理结果视图 | 用于长任务查询 |
| `submitSupplementalInput(ingressId, payload)` | `ingress_id` + 补充输入 | 更新后的处理结果视图 | 处理 `input-required` |
| `cancelIngress(ingressId)` | `ingress_id` | 取消受理结果 | 请求取消未完成链路 |

### 10.3 submitIngress 结果语义表

| 结果类型 | 含义 | Entry 行为 |
|----------|------|-----------|
| `accepted` | Runtime 已受理，进入异步处理 | 返回受理确认与查询键 |
| `completed` | 极短链路已完成 | 直接返回最终结果 |
| `input-required` | 需要补充输入后继续 | 返回缺失项与补充入口 |
| `rejected` | 在治理或校验阶段被拒绝 | 返回拒绝原因，不创建主任务 |
| `failed` | 在入口到运行时交接过程中失败 | 返回失败原因并记录审计 |

### 10.4 来源类型到 intent 映射要求

| source_type | 常见来源 | 允许的默认 intent |
|-------------|----------|-------------------|
| `human` | 聊天、表单、人工操作 | `task` |
| `agent` | Hermes、OpenClaw、A2A Lite | `task` / `handoff` |
| `system` | webhook、cron、监控事件 | `event` / `task` |

### 10.5 Entry 异常处理冻结

Entry Layer 至少应显式区分以下失败类型：

- 身份不可识别
- 鉴权失败
- 限流拒绝
- 载荷非法
- intent 无法归一化
- Runtime 不可达
- Runtime 返回拒绝

这些失败不得全部压缩成单一“入口失败”。

## 十一、观测与安全要求

### 11.1 可观测要求

入口层至少应记录：

- 请求到达时间
- 入口类型
- 适配器 ID
- 来源身份摘要
- 归一化结果类型
- 分发结果
- trace 关联 ID

### 11.2 安全要求

入口层至少应支持：

- 基础来源认证
- 请求签名校验或会话认证
- 基础限流与重放保护
- 请求尺寸与危险载荷校验
- 基于来源类型的预过滤

注意：入口层只做基础接入安全，不替代完整 ACL 决策。

## 十二、MVP 范围

MVP 阶段，入口层建议只覆盖最关键能力：

1. 一类人类入口
2. 一类 Agent / A2A Lite 入口
3. 一类系统事件入口
4. 统一归一化模型
5. 与 Runtime 的统一分发接口
6. 基础日志、trace、鉴权与限流

MVP 不要求：

- 完整多租户可视化入口管理
- 高级入口编排控制台
- 全量入口市场或自助配置平台

这些属于后续控制面优化范畴。

## 十三、后续演进方向

入口层 Phase 2+ 可以继续演进：

1. 入口路由规则可配置化
2. 入口适配器热插拔
3. 会话恢复与回放工具
4. 入口治理视图
5. 高级风险拦截与沙箱

但这些都不应改变入口层的根本边界。

## 十四、总结

Entry Layer 在 `ec-framework` 中的本质是：

- 它是接入层。
- 它是归一化层。
- 它是基础审计层。
- 它不是内部协同中心。

同时必须记住两条底线：

- Hermes 是具体高能力节点/进程，不是抽象入口层本体。
- 入口层是 MVP 核心组成，但控制台不是入口层前提。
