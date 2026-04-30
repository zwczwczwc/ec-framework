# 业务节点接入手册

> 基于 Phase 5 nanobot adapter 验证经验编写。
> 参考: `design/04-adapter-layer.md` (架构设计), `internal/adapters/adapter.go` (Go 接口定义), `internal/adapters/nanobot_adapter.go` (参考实现)

---

## 一、接入全景

新业务节点接入 ec-framework 联邦运行时，需要 **两侧配合**：

```
业务节点侧 (Node Side)                    ec-framework 侧 (Platform Side)
┌──────────────────────────────┐         ┌─────────────────────────────┐
│ 1. 提供任务接收端点           │         │ 1. 编写 Adapter (Go 代码)   │
│ 2. 完成后 POST 结果回调      │ ──────→ │ 2. 注册到 runtime           │
│ 3. 提供健康检查端点           │         │ 3. 编写契约测试             │
└──────────────────────────────┘         └─────────────────────────────┘
```

**关键数据流**：

```
Entry Layer ──ingress──→ Runtime ──dispatch──→ Adapter ──HTTP──→ 业务节点
                                                         │
                                                    执行任务
                                                         │
业务节点 ──POST──→ Runtime /callbacks/result/{taskId} ←── 结果回流
```

---

## 二、业务节点侧需要做的工作

### 2.1 必须提供的端点

| 端点 | 方法 | 用途 |
|------|------|------|
| 任务接收端点（由节点自行决定路径） | POST | Adapter 调用此端点提交任务，节点执行任务 |
| `/healthz` | GET | Adapter 做健康探测，返回 200=healthy, 非200=unhealthy |

### 2.2 必须提供的结果回流

**这是闭环的关键。** 任务完成后，业务节点**必须主动调用 runtime 的回调端点**把结果推回：

```
POST {runtime_base_url}/callbacks/result/{taskId}
Content-Type: application/json

{
  "actor":       "业务节点名称",
  "result_type": "completed | failed | input_required",
  "summary":     "任务执行摘要",
  "outputs":     [{"type": "text", "content": "..."}],
  "error_info":  {"code": "xxx", "message": "..."}   // failed 时提供
}
```

| 字段 | 必填 | 说明 |
|------|------|------|
| `actor` | 是 | 谁执行了任务（节点/agent 标识） |
| `result_type` | 是 | `completed`（成功）/ `failed`（失败）/ `input_required`（需要额外输入） |
| `summary` | 是 | 执行结果摘要 |
| `outputs` | 否 | 结构化输出结果 |
| `error_info` | 否 | 失败时的错误详情 |

**回调幂等性**: runtime 会对重复回调返回 `202 Accepted` 而不会重新处理，所以节点可以安全重试。对已处于终态（completed/failed/cancelled）任务的回调也会幂等接受。

**所有权归还**: 当任务通过 handoff 下发给节点执行时，节点回调完成后 runtime 会自动将 `execution_owner` 归还给上游的 `coordination_owner`。节点无需感知这一机制 — 只需按约定回调即可。

### 2.3 任务请求体约定

Adapter 调用业务节点任务端点时，会 POST 以下 JSON:

```json
{
  "task_id":   "平台分配的任务唯一标识",
  "goal":      "任务目标描述",
  "raw_input": {"...": "原始输入数据"}
}
```

节点执行完成后，**使用 `task_id` 回调 runtime**：

```bash
# 示例：任务完成
curl -X POST http://runtime:8080/callbacks/result/task-123 \
  -H "Content-Type: application/json" \
  -d '{"actor":"my-node","result_type":"completed","summary":"done","outputs":[]}'

# 示例：任务失败
curl -X POST http://runtime:8080/callbacks/result/task-123 \
  -H "Content-Type: application/json" \
  -d '{"actor":"my-node","result_type":"failed","summary":"timeout","error_info":{"code":"TIMEOUT","message":"Task timed out"}}'
```

### 2.4 节点侧无需关心的事

- 不需要了解 Go 接口或 ec-framework 内部类型
- 不需要处理 `target_agent_id`、`trace_id`（Adapter 在平台侧消化）
- 不需要实现事件流（只需一个 POST 回调即可）
- 不需要处理联邦任务状态机

### 2.5 节点侧 Checklist

- [ ] 任务端点可以接收 `{"task_id","goal","raw_input"}` 格式的 POST 请求
- [ ] 任务完成后 POST 到 `runtime/callbacks/result/{taskId}`
- [ ] 回调请求中携带正确的 `task_id`（从请求中获取，原样返回）
- [ ] `/healthz` 返回 200 表示可服务

---

## 三、ec-framework 侧需要做的工作

### 3.1 编写 Adapter (Go 代码)

实现 `internal/adapters/adapter.go` 中定义的 7 方法接口：

```go
type Adapter interface {
    DescribeNode(ctx context.Context) (NodeDescriptorView, error)
    GetDynamicState(ctx context.Context) (NodeDynamicStateView, error)
    SubmitTask(ctx context.Context, payload TaskPayload) (TaskSubmissionReceipt, error)
    SubmitHandoff(ctx context.Context, payload HandoffPayload) (HandoffSubmissionReceipt, error)
    CancelTask(ctx context.Context, taskID string) (TaskCancelResult, error)
    ProbeHealth(ctx context.Context) (HealthProbeResult, error)
    SubscribeEvents(ctx context.Context, config SubscriptionConfig) (<-chan map[string]any, error)
}
```

#### 各方法实现要点

| 方法 | nanobot 做法 | 你的 adapter 需要做的事 |
|------|-------------|----------------------|
| `DescribeNode` | 返回节点描述，声明暴露的 Agent | 声明节点身份、能力、暴露哪些 Agent |
| `GetDynamicState` | 委托给 `ProbeHealth`，映射 healthy→available | 映射节点状态为平台可用性 |
| `SubmitTask` | 提取 `goal`，POST 到节点任务端点 | 将 `TaskPayload` 翻译为节点私有协议 |
| `SubmitHandoff` | POST 到节点端点 | 将交接数据转发给下游 |
| `CancelTask` | 返回 `Accepted: false` | 如果有取消能力则执行，否则返回 false |
| `ProbeHealth` | GET 节点 `/healthz` | 调用节点健康端点 |
| `SubscribeEvents` | 返回 closed channel | 如果节点有事件流则转发，否则 closed channel（回调模式） |

#### 事件回流机制说明

`SubscribeEvents` 有两种工作模式：

**模式 A — 回调模式（推荐，nanobot 采用）**：

```go
func (a *MyAdapter) SubscribeEvents(ctx context.Context, _ SubscriptionConfig) (<-chan map[string]any, error) {
    ch := make(chan map[string]any)
    close(ch)  // 告诉 runtime：这个节点用回调，不用事件流
    return ch, nil
}
```

runtime 收到 closed channel 后，不再等待事件流，而是**依赖业务节点主动 POST 到 `/callbacks/result/{taskId}`**。

**模式 B — 事件流模式**：

如果节点支持原生事件推送，可以创建一个 goroutine 持续接收节点事件并写入 channel：

```go
func (a *MyAdapter) SubscribeEvents(ctx context.Context, _ SubscriptionConfig) (<-chan map[string]any, error) {
    ch := make(chan map[string]any, 8)
    go func() {
        for {
            event := waitForNodeEvent()
            if ctx.Err() != nil { close(ch); return }
            ch <- event
        }
    }()
    return ch, nil
}
```

### 3.2 AgentInfo 声明规则

`NodeDescriptorView.Agents` 用于描述**这个节点对外提供哪些 Agent**：

```go
Agents: []AgentInfo{{
    AgentID:         "py-runner",       // 全局唯一 Agent 标识
    DisplayName:     "Python Runner",   // 展示名
    Description:     "Single-process Python task execution",  // 描述
    DepartmentScope: []string{"automation"},                   // 部门归属
    Capabilities:    []string{"python", "automation"},         // 能力标签
    Targetable:      true,             // 是否可被显式做 agent 定向调用
}}
```

字段说明：
- `agent_id` — 节点 scope 内唯一 agent 标识
- `department_scope` — agent 归属的部门列表，空表示"所有部门"；DiscoverService 的 `FindAgentCandidates` 需要节点和 agent 两级都匹配同一个部门才会返回
- `targetable` — `true` 时可以被 `target_agent_id` 显式指定；`false` 表示只能通过节点级调度触发
- `capabilities` — 能力标签列表（如 `python`, `code_review`, `coordination`）

- 一个节点可以暴露多个 Agent
- Agent 发现路由 `/nodes/agents/discovery` 基于存储中的 catalog 数据返回 agent 候选视图（含 `department_scope`、`targetable`、`catalog_stale`）
- Dashboard 会展示 Agent 列表供用户可视化

### 3.3 注册到 runtime

Adapter 编写完成后，在 `api/live_runtime.go` 的 `NewLiveRuntimeWithAdapters` 函数中注册：

```go
adapters = map[string]internaladapters.Adapter{
    "hermes-node":   internaladapters.NewHermesWebhookAdapterWithSecret(hermesURL, hermesSecret),
    "openclaw-node": internaladapters.NewOpenClawAdapterWithToken(openclawURL, openclawToken),
    "nanobot-node":  internaladapters.NewNanobotAdapter(nanobotURL, nanobotToken),  // ← 新增
    "my-node":       internaladapters.NewMyAdapter(myNodeURL, myNodeToken),         // ← 新增
}
```

同时需要在 nodes 列表中注册节点记录：

```go
nodes := []contractsnode.NodeRecord{
    // ... 已有节点 ...
    {
        NodeID:      "my-node",
        CompanyID:   "local-dev",
        NodeKind:    "agent",
        AdapterType: "my-node",
        DisplayName: "My Service",
        CapabilityProfile: contractsnode.CapabilityProfile{
            CapabilityID:   "my-execution",
            CapabilityKind: "execution",
        },
        LifecycleState: "registered",
        HealthState:    "healthy",
    },
}
```

### 3.4 编写契约测试

每个 adapter 至少应覆盖以下测试维度（参考 `nanobot_adapter_test.go`）：

```go
// 1. 描述符测试 — 验证节点身份和 Agent 声明
// 2. 任务提交通道测试 — 验证请求到达正确端点
// 3. 取消测试 — 验证 best-effort 取消语义
// 4. 事件订阅测试 — 验证回调兼容
// 5. 健康探测测试 — 验证不可达/不健康状态
```

### 3.5 集成测试验证

创建集成测试（参考 `integration/nanobot_callback_test.go`），验证：

1. **任务完整生命周期**: ingress → dispatch → 节点执行 → callback → completed
2. **幂等回调**: 重复 callback 不损坏状态
3. **取消事件**: 取消后检查 `task_cancel_soft_rejected` 事件

---

## 四、典型接入流程

```
Day 1:  节点侧实现：任务接收端点 + 回调 runtime + healthz
Day 2:  平台侧：编写 Adapter（~100 行 Go 代码）+ 契约测试
Day 3:  注册到 runtime，端到端验证
```

对于 nanobot (OpenAI 兼容 API)，实际仅用了 **2 天**：半天编写 adapter + 半天测试。

---

## 五、Contract 边界

### Adapter 可以做的事

- 在 `SubmitTask` 内部做私有协议翻译
- 声明 `Agents` 暴露粒度
- 选择事件回流方式（callback / event stream / polling）
- 在 `CancelTask` 中返回 `Accepted: false` 表示不支持取消

### Adapter 不可以做的事

- 改写 Runtime Core 的任务状态机
- 用节点私有命名替代平台核心对象命名
- 绕过治理钩子直接执行高风险动作
- 在没有 trace/task 关联键的情况下回流结果

---

## 六、nanobot 接入复盘

### 6.1 接入结果

```
接口     现有 7 方法 → 零修改
代码量   1 个 adapter 文件 + 1 个测试文件 = ~200 行
测试     5 个契约测试 + 3 个集成测试 = 全部通过
影响面   无回归，无需修改 runtime 核心
```

### 6.2 验证的关键结论

| 验证点 | 结论 |
|--------|------|
| 7-method 接口是否足够 | 是，nanobot 零修改适配 |
| CancelTask 语义是否覆盖不支持取消的节点 | 是，`Accepted: false` 已足够 |
| SubscribeEvents 是否支持 callback-only 节点 | 是，closed channel 模式兼容 |
| AgentInfo 是否可 additive 添加 | 是，`omitempty` 确保向后兼容 |
| Contract v2 是否需要接口变更 | 否，仅需文档澄清 |

### 6.3 接入简化为 3 步

1. **节点侧**：实现任务接收端点 + 完成后回调 `/callbacks/result/{taskId}` + healthz
2. **平台侧**：实现 `NanobotAdapter(URL)` → 注册到 `AdapterMap`
3. **验证**：契约测试 + 回调集成测试通过

---

## 七、附录: 关键文件索引

| 文件 | 用途 |
|------|------|
| `internal/adapters/adapter.go` | Adapter 接口定义 + 所有类型 |
| `internal/adapters/nanobot_adapter.go` | nanobot 参考实现 |
| `internal/adapters/nanobot_adapter_test.go` | 契约测试参考 |
| `internal/adapters/hermes_webhook_adapter.go` | Hermes 节点 Adapter (参考 2) |
| `internal/adapters/openclaw_adapter.go` | OpenClaw 节点 Adapter (参考 3) |
| `integration/nanobot_callback_test.go` | 回调 + 取消集成测试 |
| `api/live_runtime.go:151-214` | 回调处理器 `/callbacks/result/` 源码 |
| `design/04-adapter-layer.md` | Adapter 层架构设计 |
