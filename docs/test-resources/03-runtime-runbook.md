# Runtime MVP 本地联调运行手册

## 目标

验证 MVP 核心链路已经在运行时代码层面打通：

`Hermes -> Runtime -> OpenClaw -> Runtime -> Hermes`

当前手册聚焦后端最小可验收能力，不宣称完整产品化交互体验已完成。

## 本地依赖前提

### OpenClaw

- 健康检查地址：`http://127.0.0.1:19001/healthz`
- WebSocket 网关：`ws://127.0.0.1:19001`
- 当前状态来源：`docs/test-resources/02-openclaw-deployment.md`

### Hermes

- 代码入口能力已确认存在：`webhook / gateway / acp / dashboard / cli`
- 本轮 Runtime MVP 代码侧采用 webhook adapter 语义验证
- 当前状态来源：`docs/test-resources/01-hermes-deployment.md`

## 代码实现落点

### 适配器

- OpenClaw adapter：`ec_framework/runtime_go/internal/adapters/openclaw_adapter.go`
- Hermes webhook adapter：`ec_framework/runtime_go/internal/adapters/hermes_webhook_adapter.go`

### 调度与回流

- Dispatch：`ec_framework/runtime_go/internal/dispatch/service.go`
- Adapter event consumer：`ec_framework/runtime_go/internal/dispatch/event_consumer.go`
- Task orchestrator：`ec_framework/runtime_go/internal/tasks/store_backed_orchestrator.go`
- Routing rules：`ec_framework/runtime_go/internal/resolver/routing_rules.go`
- Handoff mapping：`ec_framework/runtime_go/internal/handoff/service.go`

### 集成测试

- OpenClaw loop：`ec_framework/runtime_go/integration/openclaw_flow_test.go`
- Hermes webhook loop：`ec_framework/runtime_go/integration/hermes_webhook_flow_test.go`
- Hermes/OpenClaw collaboration：`ec_framework/runtime_go/integration/hermes_openclaw_loop_test.go`

## 核心验证命令

在 `ec_framework/runtime_go` 目录执行：

```bash
go test ./...
```

## 分项验收

### 1. OpenClaw 健康探测

```bash
go test ./internal/adapters -run 'TestOpenClawAdapterProbeHealthReadsHealthz|TestOpenClawAdapterProbeHealthMarksUnhealthyOnNonOK' -count=1
```

验收口径：
- 能识别 `200` 为 `healthy`
- 能识别非 `200` 为 `unhealthy`

### 2. OpenClaw 执行闭环

```bash
go test ./integration -run 'TestOpenClawFlowPersistsPartialAndCompletedEvents|TestOpenClawFlowPersistsInputRequired|TestOpenClawFlowHandlesFailedCallback' -count=1
```

验收口径：
- `partial_output` 可进入 Runtime 事件流
- `input_required` 可进入 Runtime 状态机
- `failed` / `completed` 可更新任务状态

### 3. Hermes webhook 基线闭环

```bash
go test ./internal/adapters -run 'TestHermesWebhookAdapterSubmitTaskPostsJSONPayload|TestHermesWebhookAdapterSubmitTaskRejectsNonAcceptedStatus' -count=1

go test ./integration -run 'TestHermesWebhookFlowCreatesTaskAndReceivesCallback|TestHermesWebhookFlowCarriesInputRequiredBackToRuntime' -count=1
```

验收口径：
- Runtime 能向 Hermes webhook adapter 下发任务
- Hermes webhook body 包含 `task_id` 与 `goal`
- Hermes 结果/事件能回流 Runtime

### 4. Hermes -> OpenClaw 协作链路

```bash
go test ./integration -run 'TestHermesRequestRoutesToOpenClawAndPersistsHandoff|TestHermesRequestPersistsInputRequiredStateAfterOpenClawEvent|TestOpenClawCompletionReturnsPayloadToHermes|TestOpenClawInputRequiredReturnsPayloadToHermes' -count=1
```

验收口径：
- Hermes 源任务可路由到 OpenClaw
- Runtime 会持久化 handoff 记录
- OpenClaw 完成结果可通过 Runtime 交回 Hermes
- OpenClaw 的 `input_required` 可通过 Runtime 交回 Hermes

### 5. Runtime return leg 生产路径

```bash
go test ./internal/dispatch -run 'TestDeliverResultRoutesCompletedTaskBackToOriginNode' -count=1
```

验收口径：
- return leg 不再是测试中手动调用 Hermes adapter
- Runtime dispatch service 已具备 `DeliverResult` 生产代码路径

## MVP 当前真实完成口径

当前版本已完成以下核心后端能力验证：

1. Hermes 请求进入 Runtime
2. Runtime 按规则将执行型任务派发到 OpenClaw
3. OpenClaw 中间事件与最终结果进入 Runtime
4. Runtime 持久化 task event / handoff
5. Runtime 可将完成结果与 `input_required` 返回 Hermes adapter

## 当前仍保留的明确边界

以下内容不应被误判为当前已完全产品化完成：

- Hermes 真实外部 webhook 监听地址、认证、启动参数的实机联调还需要结合本地 Hermes 服务继续验证
- 当前 return leg 已进入运行时代码路径并有测试覆盖，但仍以最小 adapter payload 语义为主
- Dashboard / Control Plane / 完整会话级同步不在本轮 MVP 验收范围内

## 建议的最终验收步骤

按顺序执行：

```bash
go test ./internal/adapters -count=1

go test ./internal/dispatch -count=1

go test ./integration -count=1

go test ./... -count=1
```

最终标准：
- 全部通过
- 至少覆盖一条成功链路
- 至少覆盖一条 `input_required` 链路
- 至少覆盖一条失败链路
- 至少覆盖一条结果返回 Hermes 链路
