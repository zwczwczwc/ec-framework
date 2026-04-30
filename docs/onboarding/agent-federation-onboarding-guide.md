# Agent 自动接入联邦系统指引

> 本文档是 **federation join / onboarding contract**。它回答”一个异构 Agent/Node 如何成为联邦中的有效节点”，不回答”如何完成 Runtime 与节点进程的自动部署与启动”。后者由 `docs/onboarding/agent-bootstrap-deployment-guide.md` 单独负责。
>
> **环境安装与部署请参考 [README.md](../../README.md)**（Tier 1 Quickstart 或 Tier 2 Stable Self-Host），再回到本文档执行节点接入契约。

## 一、文档定位

本文档说明一个自动化 Agent/Node 如何接入 `ec-framework` 联邦系统，并在 Runtime 中变成：

- 可注册
- 可发现
- 可定向
- 可派发任务
- 可回流结果
- 可被治理与审计

本文档是操作型接入指引，不替代 `docs/design/03-runtime-core.md` 或 `docs/design/04-adapter-layer.md` 的架构设计职责。它的目标是回答：

> 一个新的自动化 Agent 实例，要怎样才能真正成为联邦里的一个可用节点？

## 二、适用对象

本文档适用于：

- 新 Adapter 的实现者
- 新 Node 的接入者
- 平台内部负责节点注册、发现与验证的工程师
- 需要确认“已接入节点是否真的可用”的运维或集成人员

## 三、先建立正确心智模型

接入前需要先明确四层对象：

- **Company**：治理与租户边界
- **Department**：能力/责任/安装域
- **Node**：运行时承载实体
- **Agent**：Node 暴露出来的执行主体

在当前系统中：

- 一个外部自动化实例通常先被接入为一个 `Node`
- 该 `Node` 再对外声明一个或多个 `Agent`
- Runtime 通过 Node 完成注册、健康、生命周期与治理
- Runtime 通过 Agent 完成发现、定向和执行主体选择

## 四、接入总流程

一个新的自动化 Agent/Node 进入联邦系统，建议按以下顺序完成：

1. 实现 Adapter Contract
2. 提供 Node 静态描述与动态状态
3. 让 Runtime 能注册并 join 该 Node
4. 让 Agent 信息可见
5. 让 Agent Catalog 可被 discovery 使用
6. 让 dispatch 可以把任务派发给该节点
7. 让结果可以通过 callback 或 event stream 回流
8. 完成最小 smoke test

可以把它理解为一条最小闭环：

`Adapter implemented -> Node visible -> Agent discoverable -> Task dispatchable -> Result closable`

## 四点五、本文档不负责什么

本文档不负责：

- PostgreSQL 与 Runtime 的安装
- Docker Compose 或进程管理方式选择
- 主机层面的依赖安装
- 节点宿主进程本身如何被拉起

这些属于 bootstrap / deployment 问题，应由 `docs/onboarding/agent-bootstrap-deployment-guide.md` 负责。

## 五、最小 Adapter Contract

当前接入最关键的代码契约位于：

- 接口定义：`ec_framework/runtime_go/internal/adapters/adapter.go`（`Adapter` interface）
- 参考实现（按成熟度排序）：
  - `ec_framework/runtime_go/internal/adapters/hermes_webhook_adapter.go` -- E2E 验证通过，推荐参考
  - `ec_framework/runtime_go/internal/adapters/nanobot_adapter.go` -- Chat Completions 协议，轻量参考
  - `ec_framework/runtime_go/internal/adapters/openclaw_adapter.go` -- REST 适配
  - `ec_framework/runtime_go/internal/adapters/hermes_bridge_adapter.go` -- 桥接转发
  - `ec_framework/runtime_go/internal/adapters/curator_adapter.go` -- Stub，Phase 5 对接

最小 Contract 为：

- `DescribeNode(ctx)`
- `GetDynamicState(ctx)`
- `SubmitTask(ctx, payload)`
- `SubmitHandoff(ctx, payload)`
- `CancelTask(ctx, taskID)`
- `ProbeHealth(ctx)`
- `SubscribeEvents(ctx, config)`

### 5.1 DescribeNode

作用：返回节点的静态描述。

必须能够稳定表达：

- 节点身份
- 节点类型
- 能力描述
- 公司边界
- 暴露的 Agent 列表

### 5.2 GetDynamicState

作用：返回节点当前的动态状态。

建议至少能表达：

- availability
- health hint
- last seen
- runtime warnings

### 5.3 SubmitTask

作用：接收 Runtime 下发的标准任务负载，并转译成节点私有协议。

要求：

- 保留 `task_id` / `trace_id` 关联能力
- 返回可跟踪的回执
- 不得把节点私有执行模型反向强加给 Runtime

### 5.4 SubmitHandoff

作用：接收 Runtime 的标准交接负载。

要求：

- 保留 handoff 责任链语义
- 不删除关键 routing / constraints / task_context

### 5.5 CancelTask

作用：处理取消请求。

要求：

- 明确区分已受理取消与不支持取消
- 不要把所有情况压扁成单一成功/失败黑盒

### 5.6 ProbeHealth

作用：为 Runtime 提供主动健康探测能力。

要求：

- 至少能区分 healthy / unhealthy
- 最好能区分 transport/auth/timeout/internal 这类问题

### 5.7 SubscribeEvents

作用：让 Runtime 接收节点回流的事件。

支持两种模式：

- 原生事件流模式
- callback-only 模式（返回 closed channel，由节点主动回调 Runtime）

## 六、Node 和 Agent 元数据要求

### 6.1 Node 侧必须清楚的字段

一个接入节点至少要清楚：

- `node_id`
- `company_scope` 或所属 company
- `node_kind`
- `capability_profile`
- `lifecycle_state`
- `health_state`

### 6.2 Agent 侧必须清楚的字段

一个暴露给联邦系统的 Agent 至少要清楚：

- `agent_id`
- `display_name`
- `description`
- `department_scope`
- `capabilities`
- `targetable`

### 6.3 department_scope 的含义

`department_scope` 表达的是该 Agent 属于哪些能力/责任域。

它不是简单标签，也不是 UI 分类。

当前 discovery 语义要求：

- Node 层的 `DepartmentScope` 要匹配
- Agent 层的 `DepartmentScope` 也要匹配

只有两层都匹配，`FindAgentCandidates` 才会返回该 Agent。

### 6.4 targetable 的含义

`targetable=true` 表示这个 Agent 可以被显式定向调用。

`targetable=false` 表示它只能通过节点级调度或隐式选择进入执行链。

## 七、两条可见性路径必须区分清楚

当前系统中，Agent 的可见性有两条不同路径：

### 7.1 `/nodes/agents`

这是 **adapter descriptor 视图**。

它回答的是：

> 这个 adapter 声称该节点暴露了哪些 Agent？

它更接近静态声明视图。

### 7.2 `/nodes/agents/discovery`

这是 **persisted catalog / discovery-backed 视图**。

它回答的是：

> 当前真正可被发现、可被路由、可被过滤的 Agent 候选有哪些？

它依赖：

- 节点已在 store 中注册
- 节点状态可用
- agent catalog 已持久化
- company / department 过滤通过
- freshness 状态未失效或虽失效但仍被标记返回

### 7.3 实际接入判断标准

一个节点“声明了 Agent”不等于“联邦系统已经可以真正调用它”。

最低标准必须是：

- `/nodes/agents` 可见
- `/nodes/agents/discovery` 也可见

只有这样，才算真正完成了 discovery 接入。

## 八、注册与激活流程

一个新节点建议按以下方式进入激活状态：

1. Runtime 中存在该节点的 Adapter 注册
2. 节点被注册到 store
3. 节点完成 join
4. 节点健康状态可探测
5. 节点 Agent Catalog 被写入 store
6. discovery 查询能返回候选

如果其中任一步缺失，就会出现“看似接入，实际不可调度”的假象。

## 九、任务派发与结果回流

### 9.1 派发入口

Runtime 的派发路径是：

- `/dispatch/{id}`

这一步会把 Runtime Task 派发给目标 Adapter。

### 9.2 结果回流入口

当前推荐的最小结果回流路径是：

- `POST /callbacks/result/{taskId}`

推荐请求体至少包含：

- `actor`
- `result_type`
- `summary`
- `outputs`
- `error_info`（失败时）

### 9.3 当前支持的 result_type

最少应支持：

- `completed`
- `failed`
- `input_required`

### 9.4 幂等与终态语义

当前 Runtime 支持终态幂等接受：

- 如果任务已处于 `completed` / `failed` / `cancelled`
- 重复 callback 不应破坏状态

这意味着节点在 callback 侧可以安全重试，但必须保持 `task_id` 关联稳定。

### 9.5 ownership return 语义

如果任务通过 handoff 下发到下游节点执行，则下游完成后：

- `execution_owner` 会回归上游 handoff source
- `coordination_owner` 不一定变化

节点本身不需要实现这条逻辑，但必须理解：

> 回调闭环不只是“告诉 Runtime 完成了”，而是会触发 Runtime 内部责任链恢复。

## 十、callback-only 与 event-stream 两种接入模式

### 10.1 callback-only 模式

适合：

- webhook 节点
- 结果天然异步返回的外部 agent
- 当前最小接入模型

实现方式：

- `SubscribeEvents()` 返回 closed channel
- 节点在完成后主动 POST 回 Runtime callback 接口

### 10.2 event-stream 模式

适合：

- 支持原生事件推送的节点
- WebSocket / stream 型执行节点
- 需要更连续事件回流的运行时

实现方式：

- `SubscribeEvents()` 持续产出标准化事件
- Runtime 消费事件并更新任务状态

### 10.3 当前推荐

当前如果节点已经有稳定 callback 能力，优先使用 callback-only 模式。

如果节点天然是事件流模型，再考虑 event-stream 接入。

## 十一、Agent Catalog 与 Freshness

接入 discovery-backed 搜索时，必须关注 catalog 持久化。

### 11.1 为什么 catalog 很重要

因为 `/nodes/agents/discovery` 不是直接读取 adapter 的瞬时描述，而是依赖 store 中的 agent catalog。

### 11.2 最小要求

必须确保以下信息进入 store：

- 节点下暴露哪些 Agent
- 每个 Agent 的 `department_scope`
- 每个 Agent 的 `targetable`
- Agent 的基础标识信息

### 11.3 freshness 含义

catalog freshness 决定 discovery 结果是否可信。

如果 catalog 过旧，系统可能：

- 返回候选但打上 `catalog_stale`
- 或在未来策略下进一步收紧路由资格

因此，新节点接入后不只是“写一次 catalog”，还应有 refresh 机制。

## 十二、最小接入 Checklist

一个新 Agent/Node 接入完成前，至少检查以下项目：

- [ ] Adapter 已实现 7 方法 Contract
- [ ] 节点在 `/nodes` 可见
- [ ] Agent 在 `/nodes/agents` 可见
- [ ] Agent 在 `/nodes/agents/discovery` 可见
- [ ] `department_scope` 过滤符合预期
- [ ] `targetable` 行为符合预期
- [ ] `/dispatch/{id}` 能成功派发到该节点
- [ ] 节点能通过 callback 或 event stream 回流结果
- [ ] `completed` / `failed` / `input_required` 语义可验证
- [ ] 重复 callback 不破坏终态
- [ ] handoff 执行完成后 ownership 语义不被破坏
- [ ] 健康检查能反映真实可用性

## 十三、最小 smoke test 建议

接入完成后，建议至少执行三类验证：

### 13.1 可见性验证

- GET `/nodes`
- GET `/nodes/agents`
- GET `/nodes/agents/discovery?company=...&department=...`

### 13.2 派发验证

- 创建一个可路由任务
- 调用 `/dispatch/{taskId}`
- 确认目标节点收到任务

### 13.3 闭环验证

分别验证：

- `completed`
- `failed`
- `input_required`
- 重复 callback

## 十四、常见故障排查

### 14.1 已注册但不可发现

优先检查：

- node 是否 join 成功
- node health 是否可用
- node DepartmentScope 是否设置
- catalog 是否已保存
- catalog 是否过旧

### 14.2 可发现但不可 target

优先检查：

- `targetable` 是否为 `false`
- 是否用了显式 `target_agent_id`
- agent 级 department_scope 是否匹配

### 14.3 已派发但没有闭环

优先检查：

- 节点是否拿到了正确 `task_id`
- callback URL 是否配置正确
- callback body 是否满足 runtime 约定
- event stream 是否真的有事件进入 Runtime
- actor 是否与运行时预期一致

### 14.4 callback 发送成功但状态没更新

优先检查：

- `result_type` 是否正确
- 任务是否已在终态
- actor 是否被 Runtime 视为冲突来源
- 是否走错了 callback path

## 十五、当前已知约束

当前接入新节点时，应明确知道以下约束：

- Hermes webhook 路径是当前较清晰的参考实现
- OpenClaw 当前存在 gateway / REST adapter 不匹配问题
- Dashboard 不是接入真源
- adapter descriptor 可见不等于 discovery 可路由
- callback-only 是当前最小闭环基线，但不是未来唯一模式

## 十六、推荐参考文件

建议接入时配合阅读：

- `docs/design/03-runtime-core.md`
- `docs/design/04-adapter-layer.md`
- `docs/test-resources/04-node-onboarding-manual.md`
- `ec_framework/runtime_go/internal/adapters/adapter.go`
- `ec_framework/runtime_go/api/live_runtime.go`
- `ec_framework/runtime_go/internal/discovery/`
- `ec_framework/runtime_go/integration/hermes_openclaw_loop_test.go`

## 十七、结论

一个自动化 Agent 真正接入 `ec-framework`，不是“实现一个 adapter 就结束”，而是要完成五件事：

1. 有稳定的 Adapter Contract 实现
2. 有正确的 Node/Agent 元数据表达
3. 有可被 discovery 使用的 catalog
4. 有可被 dispatch 调用的执行路径
5. 有可闭环的结果回流能力

只要这五件事都完成，它就不再只是“被声明支持的节点”，而是“联邦系统中可真正协作的执行主体”。