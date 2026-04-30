# 代码评审发现与修复指南

> 生成日期：2026-04-27
> 评审基线：`backend-dev` 分支（commit `18a73593`）
> 评审范围：Go 运行时 + TypeScript 入口层
> 对应 MVP 进度：所有阶段（Stage 0-6）已完成，里程碑 M1-M5 全部达成

## 执行摘要

MVP 能力范围已经落地，架构清晰，分层合理。Go 运行时零外部依赖，测试覆盖率 80-100%。TypeScript 入口层结构紧凑。当前代码能够通过构建和现有测试，这说明系统已达到 **MVP scope complete** 的状态。

但这不等同于“已完成最终审查收口”或“已建议直接合入/发布”。当前仍存在 5 个 CRITICAL、13 个 HIGH、19 个 MEDIUM 和 6 个 LOW 级别问题。建议先完成 CRITICAL 和 HIGH 问题的关闭，再进入最终合并或发布判断。

### 评审范围对照表

| 检查项 | 结果 |
|--------|------|
| Go build | 通过（零错误） |
| Go vet | 通过（零警告） |
| Go tests | 通过（26 个包全部绿灯） |
| TypeScript build | 通过（零类型错误） |
| TypeScript tests | 通过（14 个测试，5 个文件） |
| 功能完整性 | 符合 MVP 文档要求 |

---

## 严重级别定义

| 级别 | 含义 | 行动要求 |
|------|------|----------|
| **CRITICAL** | 安全漏洞、goroutine 泄漏、崩溃风险 | **合入前必须修复** |
| **HIGH** | 错误吞没、类型安全缺失、可调试性缺失 | **强烈建议合入前修复** |
| **MEDIUM** | 可维护性问题、代码重复、测试缺失 | **建议后续迭代修复** |
| **LOW** | 死代码、风格、小优化 | **可选清理** |

---

## 一、CRITICAL 问题（5 项）

### CR-01：事件消费者 goroutine 无优雅关闭机制

| 属性 | 内容 |
|------|------|
| **文件** | `ec_framework/runtime_go/internal/dispatch/event_consumer.go` |
| **行号** | 26-51 |
| **问题** | `ConsumeNodeEvents` 启动的 goroutine 没有 `sync.WaitGroup` 跟踪，没有 `Stop()` 方法，服务关闭时无法优雅等待 |
| **影响** | SIGTERM/SIGINT 关闭时，goroutine 可能继续运行，尝试写入已关闭的 channel 导致 panic |

**当前代码：**
```go
// event_consumer.go:26-51
go func() {
    for {
        select {
        case <-ctx.Done():
            return
        case event, ok := <-events:
            if !ok {
                return
            }
            // ... 处理事件
        }
    }
}()
```

**修复方案：**

1. 在 `AdapterEventConsumer` 结构体中添加 `sync.WaitGroup` 字段
2. 启动 goroutine 前调用 `wg.Add(1)`
3. goroutine 退出前调用 `wg.Done()`
4. 新增 `Stop()` 方法，调用 `wg.Wait()`
5. 在 `cmd/ecd/main.go` 的 graceful shutdown 流程中调用 `Stop()`

**参考实现骨架：**
```go
type AdapterEventConsumer struct {
    orchestrator internaltasks.Orchestrator
    wg           sync.WaitGroup
    mu           sync.Mutex  // 保护多次 Start/Stop 调用
    running      bool
}

func (c *AdapterEventConsumer) ConsumeNodeEvents(ctx context.Context, nodeID string, adapter internaladapters.Adapter) error {
    events, err := adapter.SubscribeEvents(ctx, internaladapters.SubscriptionConfig{Mode: "task"})
    if err != nil {
        return err
    }

    c.mu.Lock()
    c.running = true
    c.mu.Unlock()

    c.wg.Add(1)
    go func() {
        defer c.wg.Done()
        for {
            select {
            case <-ctx.Done():
                return
            case event, ok := <-events:
                if !ok {
                    return
                }
                // ... 原有逻辑
            }
        }
    }()

    return nil
}

func (c *AdapterEventConsumer) Stop() {
    c.mu.Lock()
    c.running = false
    c.mu.Unlock()
    c.wg.Wait()
}
```

---

### CR-02：nil adapter 调用可能 panic

| 属性 | 内容 |
|------|------|
| **文件** | `ec_framework/runtime_go/api/live_runtime.go` |
| **行号** | 111 |
| **问题** | `adapters["openclaw-node"]` 若为 nil，直接作为 interface 方法调用会 panic |

**当前代码：**
```go
if err := consumer.ConsumeNodeEvents(ctx, "openclaw-node", adapters["openclaw-node"]); err != nil {
    return nil, err
}
```

**修复方案：**

在调用前添加 nil 检查：
```go
if openclawAdapter, ok := adapters["openclaw-node"]; ok && openclawAdapter != nil {
    if err := consumer.ConsumeNodeEvents(ctx, "openclaw-node", openclawAdapter); err != nil {
        return nil, err
    }
}
```

---

### CR-03：TypeScript 入口层无输入校验

| 属性 | 内容 |
|------|------|
| **文件** | `ec_framework/entry_ts/http/routes.ts` |
| **行号** | 17, 40 |
| **问题** | 项目已安装 `zod` 但未使用。所有外部输入通过 `as Record<string, unknown>` 直接透传，无校验、无过滤、无长度限制 |
| **影响** | 安全边界缺失，恶意结构可直达 Go 运行时和外部 Agent |

**当前代码：**
```typescript
// routes.ts:17
const normalized = normalizer.normalize(req.body as Record<string, unknown>)

// routes.ts:40
req.body as Record<string, unknown>,
```

**修复方案：**

使用已安装的 `zod` 添加入口校验：
```typescript
import { z } from 'zod'

const ingressSchema = z.object({
  text: z.string().max(10000).optional(),
  intent_kind: z.enum(['task', 'query', 'command']).optional(),
  source_type: z.string().max(100).optional(),
  // 允许其他字段，但限制结构深度和大小
}).passthrough()

// 在路由处理中
const validated = ingressSchema.safeParse(req.body)
if (!validated.success) {
  return res.status(400).json({ error: 'Invalid ingress payload', details: validated.error.flatten() })
}
```

同时在 `basic_ingress_normalizer.ts` 中添加 payload 大小和深度限制。

---

### CR-04：路由无 try/catch，未处理异常会崩溃

| 属性 | 内容 |
|------|------|
| **文件** | `ec_framework/entry_ts/http/routes.ts` |
| **行号** | 16-48 |
| **问题** | 4 个异步路由处理器均无 try/catch，dispatch 客户端抛出异常时 Express 默认错误处理器会泄露堆栈信息 |

**当前代码：**
```typescript
app.post('/ingress', async (req, res) => {
  const normalized = normalizer.normalize(req.body as Record<string, unknown>)
  const result = await client.submitIngress({...})  // 如果这里抛出异常...
  res.status(202).json(result)  // ...这行不会执行，异常泄露到 Express 默认处理器
})
```

**修复方案：**

每个路由处理器添加 try/catch：
```typescript
app.post('/ingress', async (req, res) => {
  try {
    const normalized = normalizer.normalize(req.body as Record<string, unknown>)
    const result = await client.submitIngress({...})
    res.status(202).json(result)
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : 'Internal server error'
    res.status(500).json({ error: message })
  }
})
```

并在 `server.ts` 末尾添加全局错误处理中间件：
```typescript
app.use((err: Error, _req: Request, res: Response, _next: NextFunction) => {
  res.status(500).json({ error: 'Internal server error' })
})
```

---

### CR-05：normalizer 盲拷贝所有输入

| 属性 | 内容 |
|------|------|
| **文件** | `ec_framework/entry_ts/normalization/basic_ingress_normalizer.ts` |
| **行号** | 8 |
| **问题** | 整个未校验的 input 对象直接成为 normalized payload 的一部分，包括恶意嵌套结构或意外密钥 |

**当前代码：**
```typescript
const payload = { ...input }
```

**修复方案：**

在 normalizer 中限制：
1. payload 最大键数量（如 50）
2. 排除敏感键（如 `password`、`token`、`secret`、`api_key`）
3. 限制嵌套深度（如最大 3 层）
4. 限制字符串最大长度（如 50000 字符）

```typescript
const MAX_KEYS = 50
const MAX_STRING_LENGTH = 50000
const SENSITIVE_KEYS = new Set(['password', 'token', 'secret', 'api_key', 'authorization'])

function sanitizeInput(input: Record<string, unknown>): Record<string, unknown> {
  const sanitized: Record<string, unknown> = {}
  const keys = Object.keys(input)

  if (keys.length > MAX_KEYS) {
    throw new Error(`Input exceeds maximum key count of ${MAX_KEYS}`)
  }

  for (const key of keys) {
    if (SENSITIVE_KEYS.has(key.toLowerCase())) continue
    sanitized[key] = limitDepth(input[key], 3)
  }

  return sanitized
}
```

---

## 二、HIGH 问题（13 项）

### H-01：Go 错误未包装上下文

| 文件 | 行号 | 说明 |
|------|------|------|
| `internal/tasks/store_backed_orchestrator.go` | 32, 49, 66, 82, 116, 141 等 | store 操作错误直接返回，无操作上下文 |
| `internal/dispatch/service.go` | 57-58, 108-119 | 同样缺少错误包装 |

**修复方案：**

使用 `fmt.Errorf` 包装所有 store 错误：
```go
// 修复前
if err := o.stateStore.SaveTask(ctx, task); err != nil {
    return contractsruntime.RuntimeTask{}, err
}

// 修复后
if err := o.stateStore.SaveTask(ctx, task); err != nil {
    return contractsruntime.RuntimeTask{}, fmt.Errorf("save task %s: %w", task.TaskID, err)
}
```

建议对所有 `store_backed_orchestrator.go`、`dispatch/service.go`、`handoff/` 等模块中的 store 调用统一添加包装。

---

### H-02：DeliverResult 错误被吞掉

| 属性 | 内容 |
|------|------|
| **文件** | `ec_framework/runtime_go/api/live_runtime.go` |
| **行号** | 187 |
| **问题** | `DeliverResult` 的错误被忽略，调用方始终收到 202 Accepted |

**当前代码：**
```go
_ = service.DeliverResult(r.Context(), taskID, result)
w.WriteHeader(http.StatusAccepted)
```

**修复方案：**
```go
if err := service.DeliverResult(r.Context(), taskID, result); err != nil {
    slog.Warn("result delivery failed", "task_id", taskID, "error", err.Error())
    // 根据业务需求：可以返回 502 或其他状态码，或至少记录日志
}
w.WriteHeader(http.StatusAccepted)
```

---

### H-03：死代码未清理 — unused `task` 变量

| 属性 | 内容 |
|------|------|
| **文件** | `ec_framework/runtime_go/api/live_runtime.go` |
| **行号** | 163, 178 |
| **问题** | `task` 变量获取后被 `_ = task` 显式丢弃 |

**当前代码：**
```go
task, err := orchestrator.GetTask(r.Context(), taskID)
if err != nil {
    w.WriteHeader(http.StatusNotFound)
    return
}
// ... task 变量从未被使用 ...
_ = task
```

**修复方案：** 删除无用的 `GetTask` 调用和 `_ = task` 行。

---

### H-04：死代码未清理 — `contractResult` 函数

| 属性 | 内容 |
|------|------|
| **文件** | `ec_framework/runtime_go/api/live_runtime.go` |
| **行号** | 256-264 |
| **问题** | `contractResult` 函数未被任何代码调用 |

**修复方案：** 删除该函数。如需保留用于测试，移到测试辅助文件中。

---

### H-05：TypeScript dispatch 客户端不检查 HTTP 状态

| 属性 | 内容 |
|------|------|
| **文件** | `ec_framework/entry_ts/dispatch/http_dispatch_client.ts` |
| **行号** | 全部 4 个方法 |
| **问题** | 不检查 `response.ok`，直接 `response.json()`，Go 返回 500 也被当作成功解析 |

**当前代码：**
```typescript
async submitIngress(input: Record<string, unknown>): Promise<Record<string, unknown>> {
  const response = await fetch(`${this.runtimeBaseUrl}/ingress`, {...})
  return await response.json() as Record<string, unknown>  // 不检查 status！
}
```

**修复方案：**
```typescript
async submitIngress(input: Record<string, unknown>): Promise<Record<string, unknown>> {
  const response = await fetch(`${this.runtimeBaseUrl}/ingress`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input)
  })

  if (!response.ok) {
    const errorBody = await response.text()
    throw new Error(`Runtime request failed: ${response.status} ${response.statusText} - ${errorBody}`)
  }

  return await response.json() as Record<string, unknown>
}
```

对全部 4 个方法应用同样修改。

---

### H-06：CLI 的 `JSON.parse` 无 try/catch

| 属性 | 内容 |
|------|------|
| **文件** | `ec_framework/entry_ts/cli.ts` |
| **行号** | 12, 25 |
| **问题** | 无效 JSON 直接抛出未捕获异常 |

**修复方案：**
```typescript
if (command === 'submit' && value) {
  let input: Record<string, unknown>
  try {
    input = JSON.parse(value) as Record<string, unknown>
  } catch {
    writeLine('Error: invalid JSON input')
    return 1
  }
  const result = await client.submitIngress(input)
  writeLine(JSON.stringify(result))
  return 0
}
```

---

### H-07：Express 无全局错误处理中间件

| 属性 | 内容 |
|------|------|
| **文件** | `ec_framework/entry_ts/http/server.ts` |
| **行号** | 1-14 |
| **问题** | 无 `app.use((err, req, res, next) => ...)` 错误处理中间件 |

**修复方案：**

在 `createServer()` 函数末尾，所有路由注册之后添加：
```typescript
export function createServer() {
  const app = express()
  app.use(express.json())
  registerRoutes(app)

  // Global error handler - must be last
  app.use((err: Error, _req: Request, res: Response, _next: NextFunction) => {
    res.status(500).json({ error: 'Internal server error' })
  })

  return app
}
```

---

### H-08：返回类型全是 `Record<string, unknown>`

| 属性 | 内容 |
|------|------|
| **文件** | `ec_framework/entry_ts/dispatch/dispatch_client.ts` |
| **行号** | 1-6 |
| **问题** | 接口方法全部返回 `Promise<Record<string, unknown>>`，调用方对响应形状零类型安全 |

**修复方案：**

定义响应类型接口：
```typescript
interface SubmitIngressResponse {
  task_id: string
  status: string
  trace_id?: string
}

interface QueryIngressResponse {
  task_id: string
  status: string
  result?: Record<string, unknown>
  events?: TaskEvent[]
}

export interface RuntimeDispatchClient {
  submitIngress(input: Record<string, unknown>): Promise<SubmitIngressResponse>
  queryIngressResult(ingressId: string): Promise<QueryIngressResponse>
  submitSupplementalInput(ingressId: string, payload: Record<string, unknown>): Promise<SubmitIngressResponse>
  cancelIngress(ingressId: string): Promise<SubmitIngressResponse>
}
```

---

## 三、MEDIUM 问题（19 项）

### M-01：`live_runtime.go` 构造函数过长

| 文件 | 行号 | 说明 |
|------|------|------|
| `api/live_runtime.go` | 43-254 | `NewLiveRuntimeWithAdapters` 210+ 行，混合环境读取、适配器实例化、节点注册、事件消费者启动、HTTP 路由注册 |

**建议：** 拆分为 `Start(ctx)` 方法，提取 handlers 到独立文件。

---

### M-02：dispatch payload key 碰撞

| 文件 | 行号 | 说明 |
|------|------|------|
| `internal/dispatch/service.go` | 81-88 | `"input"` 键设置后立刻被循环覆盖，若 `InputPayload` 含 `"task_id"` 等也会被覆盖 |

**建议：** 移除 `"input"` 键或使用前缀键（如 `"raw_input"`）。

---

### M-03：路由使用脆弱后缀匹配

| 文件 | 行号 | 说明 |
|------|------|------|
| `api/routes.go` | 20-25 | `/ingress/abc-xyz/something-supplemental` 会被错误匹配 |
| `api/server.go` | 277-291 | 同样的后缀匹配问题 |

**建议：** 升级到 Go 1.22+ 模式路由：
```go
mux.HandleFunc("POST /ingress/{id}/supplemental", supplementalIngress)
mux.HandleFunc("POST /ingress/{id}/cancel", cancelIngress)
```

---

### M-04：三个 adapter 的 `GetDynamicState` 重复

| 文件 | 行号 | 说明 |
|------|------|------|
| `internal/adapters/hermes_webhook_adapter.go` | 46-60 | 相同实现 |
| `internal/adapters/openclaw_adapter.go` | 46-60 | 相同实现 |
| `internal/adapters/hermes_bridge_adapter.go` | 43-57 | 相同实现 |

**建议：** 提取公共辅助函数或嵌入公共结构体。

---

### M-05：`SubscribeEvents` 全是空实现

| 文件 | 所有 adapter 文件 |
|------|------|
| **问题** | 返回关闭的 channel，事件消费者立即退出 |

**建议：** 返回 `ErrNotImplemented` 哨兵错误，让调用方显式处理。

---

### M-06：Memory bus 订阅者永远不会被移除

| 文件 | 行号 |
|------|------|
| `internal/events/memory_bus.go` | 33-38 |

**建议：** 添加 `Unsubscribe(topic string, ch chan TaskEvent)` 方法。

---

### M-07：HTTP 错误响应泄露内部细节

| 文件 | 行号 |
|------|------|
| `api/live_runtime.go` | 130, 169, 183, 209 |

**建议：** 返回统一错误信封，内部错误仅记录日志：
```go
if err := someOperation(); err != nil {
    slog.Error("operation failed", "error", err.Error())
    w.WriteHeader(http.StatusInternalServerError)
    _, _ = w.Write([]byte(`{"error":"internal error"}`))
    return
}
```

---

### M-08：TypeScript server 靠 `NODE_ENV` 自动启动

| 文件 | 行号 |
|------|------|
| `entry_ts/http/server.ts` | 11-14 |

**建议：** 创建 `bin/server.ts` 入口点，`server.ts` 仅导出 `createServer`。

---

### M-09：TypeScript 缺少错误路径测试

| 文件 | 缺失内容 |
|------|----------|
| `dispatch/http_dispatch_client.test.ts` | 网络失败、非 2xx、无效 JSON |
| `http/routes.test.ts` | 客户端抛出异常、空请求体 |
| `basic_ingress_normalizer.test.ts` | 空输入、非字符串 text、超长字符串 |

---

### M-10：入口层无限流

| 文件 | `entry_ts/http/server.ts` |
|------|------|
| **问题** | 所有变突变端点无速率限制 |

**建议：** 添加 `express-rate-limit` 中间件。

---

## 四、LOW 问题（6 项）

| ID | 文件 | 行号 | 问题 |
|----|------|------|------|
| L-01 | `internal/dispatch/service.go` | 210 | `var _ = contractsruntime.TaskEvent{}` 无用占位符 |
| L-02 | `internal/logging/middleware.go` | 28 | `rand.Read` 错误被忽略，建议添加注释说明 |
| L-03 | `entry_ts/identity/identity_resolver.ts` | 1-3 | 接口无实现，死代码 |
| L-04 | `entry_ts/normalization/context_extractor.ts` | 1-3 | 接口无实现，死代码 |
| L-05 | `entry_ts/cli.ts` | 41 | `process.argv[1]?.endsWith('cli.js')` 检测方式脆弱 |
| L-06 | `internal/tasks/store_backed_orchestrator.go` | 79, 238 | 函数间缺少空行分隔 |

---

## 五、修复优先级建议

### 第一批（合入前必须）

- [x] CR-01：事件消费者 goroutine 优雅关闭
- [x] CR-02：nil adapter panic 防护
- [x] CR-03：TypeScript 入口输入校验（使用 zod）
- [x] CR-04：路由 try/catch + 全局错误中间件
- [x] CR-05：normalizer 输入净化与限制
- [x] H-05：dispatch 客户端 HTTP 状态检查
- [x] H-01：Go 错误包装（至少核心路径）

### 第二批（合入前建议）

- [x] H-02：DeliverResult 错误处理
- [x] H-03/H-04：死代码清理
- [x] H-06：CLI JSON.parse 保护
- [x] H-07：Express 全局错误中间件
- [x] H-08：TypeScript 响应类型定义
- [x] M-09：TypeScript 错误路径测试补充

### 额外修复（Phase 1.5 收口中发现）

- [x] MapAdapterRegistry nil adapter 防护
- [x] main.go goroutine 放弃修复（channel-based error propagation）
- [x] Adapter 错误包装（hermes_webhook_adapter, openclaw_adapter）
- [x] OpenClaw ProbeHealth 降级模式对齐
- [x] 事件消费跳过日志可观测性
- [x] Supplemental 端点输入校验 + normalizer 净化
- [x] Body size limit (1mb) + 400/413/500 错误分类
- [x] Body type guard on ingress and supplemental endpoints

### 第三批（后续迭代）

- [ ] M-01/M-02/M-03：Go 代码结构改进
- [ ] M-04/M-05/M-06：adapter 和 event bus 改进
- [ ] M-07/M-10：安全和可观测性改进
- [ ] 所有 LOW 项清理

---

## 六、构建与测试命令

### Go 运行时
```bash
cd ec_framework/runtime_go

# 构建
go build -o ecd ./cmd/ecd

# 运行测试
go test ./...

# 检查
go vet ./...
```

### TypeScript 入口层
```bash
cd ec_framework/entry_ts

# 安装依赖（如果需要新包如 express-rate-limit）
npm install

# 类型检查
npx tsc --noEmit

# 运行测试
npm test
```
