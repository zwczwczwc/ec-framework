# ec-framework

Agent 联邦运行时框架——通过统一的 HTTP API 将异构 Agent 节点（Hermes、OpenClaw 等）组织为联邦网络，实现跨 Agent 的任务派发、协作流转与结果闭环。

**双模式支持**：零依赖内存模式（5 分钟体验）与 PostgreSQL 持久化模式（长期自用）。

---

## 目录

- [部署方式](#部署方式)
  - [Tier 1: Quickstart（内存模式）](#tier-1-quickstart内存模式)
  - [Tier 2: Stable Self-Host（PostgreSQL 模式）](#tier-2-stable-self-hostpostgresql-模式)
  - [Docker Compose（一键启动完整栈）](#docker-compose一键启动完整栈)
- [API 参考](#api-参考)
- [Agent 接入指南](#agent-接入指南)
  - [接入总览](#接入总览)
  - [最小 Adapter 契约](#最小-adapter-契约)
  - [Node 与 Agent 元数据](#node-与-agent-元数据)
  - [回调闭环](#回调闭环)
  - [接入验收清单](#接入验收清单)
- [项目结构](#项目结构)
- [测试](#测试)
- [文档导航](#文档导航)

---

## 部署方式

项目支持两种部署等级，用户可根据需求选择：

| | Tier 1: Quickstart | Tier 2: Stable Self-Host |
|---|---|---|
| **存储后端** | memory（进程内存） | PostgreSQL 15 |
| **持久化** | 重启后全部丢失 | 重启后状态保留 |
| **外部依赖** | 无 | PostgreSQL |
| **适合** | 初次体验、验证闭环 | 长期自用、稳定联邦基线 |
| **启动耗时** | < 1 分钟 | ~5 分钟（含 PG 部署） |

两种模式共享完全相同的联邦语义（节点注册、Agent 发现、任务派发、回调闭环），区别仅在于基础设施重量。

### Tier 1: Quickstart（内存模式）

**前置条件**：Go 1.24+

```bash
# 1. 复制环境变量配置
cp deploy/env-examples/quickstart.env .env
source .env

# 2. 启动 Runtime
cd ec_framework/runtime_go
go run ./cmd/ecd

# 3. 验证健康状态
curl http://localhost:8080/health
# → "ok"

# 4. 查看已注册节点
curl http://localhost:8080/nodes
```

启动后即可进行 [闭环验证](#快速验证)：

```bash
# 查看每个节点暴露的 Agent
curl http://localhost:8080/nodes/agents

# 搜索可用的 Agent 候选（按公司/部门过滤）
curl "http://localhost:8080/nodes/agents/discovery?company=local-dev&department=engineering"

# 提交任务、派发、回调 → 详见 API 参考
```

> **注意**：内存模式下重启 Runtime 会丢失所有状态（节点、任务、审计记录）。这是预期行为，不是 bug。如需要持久化，请使用 Tier 2。

**配置文件**：`deploy/env-examples/quickstart.env`

### Tier 2: Stable Self-Host（PostgreSQL 模式）

**前置条件**：Go 1.24+、PostgreSQL 15+

```bash
# 1. 创建 PostgreSQL 数据库
psql -U postgres -c "CREATE USER ec WITH PASSWORD 'ec' SUPERUSER"
psql -U postgres -c "CREATE DATABASE ec_framework OWNER ec"

# 2. 初始化表结构
psql -U ec -d ec_framework < ec_framework/runtime_go/internal/store/schema.sql

# 3. 配置并启动
cp deploy/env-examples/stable-selfhost.env .env
# 编辑 .env 中的 POSTGRES_DSN 以匹配你的 PG 连接信息
source .env
cd ec_framework/runtime_go
go run ./cmd/ecd
```

**推荐拓扑**（个人长期自用基线）：

```
┌─────────────────────┐     ┌──────────────────────────────┐
│  Machine A          │     │  Machine B                   │
│  ├─ PostgreSQL :5432│     │  ├─ Hermes (webhook 节点)     │
│  └─ ecd Runtime:8080│◄───►│  └─ OpenClaw (异构 worker)    │
└─────────────────────┘     └──────────────────────────────┘
```

**配置文件**：`deploy/env-examples/stable-selfhost.env`

### Docker Compose（一键启动完整栈）

```bash
cd deploy
cp .env.example .env
docker-compose up
```

启动后：Go Runtime `:8080` | TS Entry `:3000` | PostgreSQL `:5432`

---

## API 参考

所有接口返回 JSON，基础路径为 Runtime 地址（默认 `http://localhost:8080`）。

### 核心闭环

| 端点 | 方法 | 说明 |
|------|------|------|
| `/health` | GET | 健康检查 |
| `/ingress` | POST | 提交新任务 |
| `/ingress/{id}` | GET | 查询任务状态 |
| `/ingress/{id}/supplemental` | POST | 补充任务输入 |
| `/ingress/{id}/cancel` | POST | 取消任务 |
| `/dispatch/{id}` | POST | 派发任务到 Adapter |
| `/callbacks/result/{id}` | POST | 回调任务结果 |

### 任务查询

| 端点 | 方法 | 说明 |
|------|------|------|
| `/tasks` | GET | 列出任务（支持 `?state=&limit=&offset=`） |
| `/tasks/stats` | GET | 按状态统计任务 |
| `/tasks/{id}` | GET | 查看单任务 |
| `/tasks/{id}/events` | GET | 查看任务事件历史 |
| `/tasks/{id}/handoffs` | GET | 查看任务的交接链 |

### 节点管理

| 端点 | 方法 | 说明 |
|------|------|------|
| `/nodes` | GET | 列出节点（支持 `?lifecycle_state=&health_state=`） |
| `/nodes/stats` | GET | 按生命周期状态统计 |
| `/nodes/agents` | GET | 按节点查看 Agent 信息 |
| `/nodes/agents/discovery` | GET | 搜索可路由 Agent（`?company=&department=`） |
| `/nodes/{id}` | GET | 查看单节点 |
| `/nodes/{id}/join` | POST | 节点加入联邦 |
| `/nodes/{id}/leave` | POST | 节点退出联邦 |
| `/nodes/{id}/health` | GET | 查看节点健康 |
| `/nodes/{id}/health` | POST | 更新节点健康状态 |
| `/nodes/{id}/drain` | POST | 排空节点 |
| `/nodes/{id}/replace` | POST | 替换节点 |
| `/nodes/{id}/retire` | POST | 退役节点 |

### 治理

| 端点 | 方法 | 说明 |
|------|------|------|
| `/governance/records` | GET | 列出治理记录（支持 `?action=&status=`） |
| `/governance/records` | POST | 创建治理记录 |
| `/governance/records/{id}` | GET | 查看治理记录 |
| `/governance/records/{id}/approve` | POST | 批准 |
| `/governance/records/{id}/reject` | POST | 拒绝 |
| `/governance/records/{id}/execute` | POST | 执行 |
| `/health/aggregate` | GET | 聚合健康摘要 |

### 审计与包管理

| 端点 | 方法 | 说明 |
|------|------|------|
| `/audit/events` | GET | 列出审计事件 |
| `/audit/events/{id}` | GET | 查看单审计事件 |
| `/packages` | GET/POST | 列出/创建包 |
| `/packages/{name}` | GET | 查看包详情 |
| `/packages/{name}/versions` | GET/POST | 查看/创建版本 |
| `/installs` | POST | 安装部门包 |
| `/installs/{id}/rollback` | POST | 回滚安装 |

### 工作流与准入（Phase 3-4）

| 端点 | 方法 | 说明 |
|------|------|------|
| `/workflows` | GET/POST | 列出/创建模板（支持 `?status=`） |
| `/workflows/{id}` | GET/PUT | 查看/更新模板 |
| `/workflows/{id}/activate` | POST | 激活模板 |
| `/workflows/{id}/deprecate` | POST | 弃用模板 |
| `/workflows/{id}/instantiate` | POST | 实例化工作流 |
| `/workflows/instances` | GET | 列出工作流实例 |
| `/admissions` | GET/POST | 列出/创建准入报告 |
| `/admissions/{id}/approve` | POST | 批准准入 |
| `/admissions/{id}/reject` | POST | 拒绝准入 |
| `/meta-members` | GET | 列出 Meta-Member 角色 |
| `/meta-members/{role}/config` | GET/PUT | 查看/更新配置 |
| `/watchdog/status` | GET | 看门狗子系统状态 |
| `/dashboard` | GET | 嵌入式控制台（需 `ECD_DEV_DASHBOARD=true`） |

### 快速验证

使用项目提供的 smoke 脚本：

```bash
bash scripts/smoke-test.sh http://localhost:8080
```

或手动执行关键端点：

```bash
# 健康
curl http://localhost:8080/health

# 查看节点
curl http://localhost:8080/nodes | jq .

# 查看 Agent
curl http://localhost:8080/nodes/agents | jq .

# 发现 Agent
curl "http://localhost:8080/nodes/agents/discovery?company=local-dev" | jq .

# 创建任务
curl -X POST http://localhost:8080/ingress \
  -H "Content-Type: application/json" \
  -d '{"request_id":"r-1","trace_id":"t-1","intent_kind":"query","goal":"test"}'

# 查询任务
curl http://localhost:8080/tasks | jq .
```

完整的 HTTP 请求示例集合见 `docs/onboarding/examples/http-requests.md`。

---

## Agent 接入指南

本节说明一个异构 Agent 如何接入 ec-framework 联邦系统。完整入手指南见 `docs/onboarding/agent-federation-onboarding-guide.md`。

### 接入总览

接入一个 Agent 的最小闭环：

```
实现 Adapter Contract → Node 注册并加入 → Agent 可见 → 可被 Discovery 搜索 → 可派发任务 → 可回调结果
```

### 最小 Adapter 契约

文件位置：`ec_framework/runtime_go/internal/adapters/adapter.go`

需要实现 7 个方法：

| 方法 | 作用 |
|------|------|
| `DescribeNode(ctx)` | 返回节点的静态描述（身份、类型、能力、暴露的 Agent 列表） |
| `GetDynamicState(ctx)` | 返回节点运行时动态状态（可用性、健康提示） |
| `SubmitTask(ctx, payload)` | 接收 Runtime 下发的任务，转译为节点私有协议 |
| `SubmitHandoff(ctx, payload)` | 接收 Runtime 下发的交接负载 |
| `CancelTask(ctx, taskID)` | 处理取消请求 |
| `ProbeHealth(ctx)` | 返回 `healthy`/`unhealthy`，供 Runtime 主动探测 |
| `SubscribeEvents(ctx, config)` | 事件回流：流模式返回事件 channel，回调模式返回 closed channel |

**参考实现**（按成熟度排序）：

| Adapter | 文件 | 成熟度 |
|---------|------|--------|
| Hermes Webhook | `internal/adapters/hermes_webhook_adapter.go` | E2E 验证通过，推荐参考 |
| Nanobot | `internal/adapters/nanobot_adapter.go` | Chat Completions 协议，轻量参考 |
| OpenClaw | `internal/adapters/openclaw_adapter.go` | REST 适配，gateway 模式下部分可用 |
| Hermes Bridge | `internal/adapters/hermes_bridge_adapter.go` | 桥接转发 |
| Curator | `internal/adapters/curator_adapter.go` | Stub，Phase 5 对接外部服务 |

### Node 与 Agent 元数据

接入节点前必须明确以下字段：

**Node 层面**（`contracts/node/`）：
- `node_id`：全局稳定标识
- `company_id`：所属公司/组织边界
- `node_kind`：节点类型（`agent`/`worker`/`meta-member` 等）
- `capability_profile`：节点级能力描述

**Agent 层面**（每个 Agent 必须声明）：
- `agent_id`：唯一标识
- `display_name`：可读名称
- `department_scope`：所属部门/能力域（用于 Discovery 过滤）
- `capabilities`：能力列表
- `targetable`：是否可被显式定向调用

> **重要**：Agent 在 `/nodes/agents` 可见 ≠ 已成功接入。必须在 `/nodes/agents/discovery` 中也可见，才算完成 Discovery 接入。

### 回调闭环

当前推荐的最小结果回流方式：

```bash
POST /callbacks/result/{taskId}
Content-Type: application/json

{
  "actor": "your-node-id",
  "result_type": "completed",
  "summary": "任务执行结果简述",
  "outputs": [{"key": "value"}]
}
```

支持的 `result_type`：`completed`、`failed`、`input_required`

**幂等性**：Runtime 支持终态幂等——如果任务已处于终态（completed/failed/cancelled），重复回调不会破坏状态。节点在回调失败时可以安全重试。

**回调模式**：支持两种——
- **callback-only**（推荐）：`SubscribeEvents()` 返回 closed channel，节点完成后主动 POST 结果
- **event-stream**：`SubscribeEvents()` 持续产出事件，Runtime 消费并更新状态

### 接入验收清单

- [ ] Adapter 已实现全部 7 方法
- [ ] 节点在 `GET /nodes` 可见
- [ ] Agent 在 `GET /nodes/agents` 可见
- [ ] Agent 在 `GET /nodes/agents/discovery` 可见（`department_scope` 过滤正确）
- [ ] `POST /dispatch/{id}` 能成功派发到该节点
- [ ] `POST /callbacks/result/{id}` 能完成回调闭环
- [ ] `completed` / `failed` / `input_required` 三种结果均可验证
- [ ] 重复回调不破坏终态
- [ ] 健康检查能反映真实可用性

接入完成后参考 `docs/onboarding/validation-records.md` 中的验证记录模板。

---

## 项目结构

```
ec_framework/
├── runtime_go/              # Go 运行时（核心）
│   ├── cmd/ecd/             # 入口二进制 main.go
│   ├── api/                 # HTTP 层（路由、LiveRuntime、Dashboard）
│   ├── contracts/           # 领域类型（node, task, handoff, audit, ...）
│   ├── internal/            # 内部实现
│   │   ├── adapters/        # Adapter 实现
│   │   ├── store/           # StateStore + MemoryStore + PostgresStore + schema.sql
│   │   ├── tasks/           # Orchestrator（任务状态机）
│   │   ├── lifecycle/       # 节点生命周期（join/leave/drain/retire）
│   │   ├── health/          # 健康管理
│   │   ├── handoff/         # 任务交接路由
│   │   ├── discovery/       # Agent 发现服务
│   │   ├── dispatch/        # 任务派发
│   │   ├── resolver/        # 任务→节点解析
│   │   ├── registry/        # 节点注册
│   │   ├── governance/      # 治理钩子
│   │   ├── admission/       # 准入服务
│   │   ├── workflow/        # 工作流引擎
│   │   ├── watchdog/        # 看门狗
│   │   ├── refinement/      # 模式检测
│   │   ├── install/         # 包安装
│   │   ├── events/          # 事件总线
│   │   ├── logging/         # 结构化日志
│   │   └── testutil/        # 测试工具
│   └── integration/         # 端到端集成测试
├── entry_ts/                # TypeScript 入口层
│   ├── http/                # Express 路由
│   ├── normalization/       # 请求规范化（Zod）
│   └── dispatch/            # 转发到 Go Runtime
└── contracts/               # 共享 Go 枚举类型
```

```
deploy/
├── docker-compose.yml       # 一键部署
├── Dockerfile.runtime       # Go Runtime 镜像
├── Dockerfile.entry         # TS Entry 镜像
├── .env.example             # 环境变量配置模板
└── env-examples/
    ├── quickstart.env       # Tier 1 最小配置
    └── stable-selfhost.env  # Tier 2 推荐配置
```

---

## 测试

```bash
# Go Runtime — 全部包
cd ec_framework/runtime_go
go test ./...
go test -race ./...          # 竞态检测

# TypeScript Entry Layer
cd ec_framework/entry_ts
npm test

# PostgreSQL 集成测试
cd ec_framework/runtime_go
go test -tags=postgres_integration ./internal/store/...
```

---

## 文档导航

### 入门路径

| 你要做什么 | 从这里开始 |
|------------|-----------|
| 5 分钟跑通第一个闭环 | → [Tier 1: Quickstart](#tier-1-quickstart内存模式) |
| 搭建长期稳定的个人联邦 | → [Tier 2: Stable Self-Host](#tier-2-stable-self-hostpostgresql-模式) |
| 让我的 Agent 接入联邦 | → [Agent 接入指南](#agent-接入指南) |
| 查看全部 API | → [API 参考](#api-参考) |
| 用 Docker 一键部署 | → [Docker Compose](#docker-compose一键启动完整栈) |

### 文档分层

```
docs/
├── index.md                              # 文档导航入口
├── Agent联邦架构文档总领.md               # 架构全景总览
├── standards/                            # 标准层 — 抽象语义与协议约束
├── design/                               # 设计层 — 产品落地方案
├── onboarding/                           # 入门与运行手册
│   ├── personal-local-federation-runbook.md   # 主运行手册
│   ├── phase-one-local-federation-readiness.md # 就绪度评估
│   ├── phase-one-dual-mode-samples.md         # 样例资产定义
│   ├── validation-records.md                  # 验证记录与已知限制
│   ├── examples/http-requests.md              # 完整 HTTP 请求示例
│   ├── agent-federation-onboarding-guide.md   # Agent 接入指引
│   └── agent-bootstrap-deployment-guide.md    # Agent 部署指引
├── plans/                                # 执行计划与进度
│   ├── mvp-progress.md                   # 最新状态入口
│   ├── post-mvp-roadmap.md               # 后续路线图
│   └── implementation-plan.md            # 历史基线（已完成）
├── constraints/                          # 技术选型与部署约束
├── reports/                              # 代码评审报告
├── test-resources/                       # 测试资源与部署说明
└── superpowers/                          # Phase 4 生成物（归档）
```

### 当前版本状态

- **版本**：v1（Phase One Dual-Mode）
- **MVP 范围（Stage 0-6）**：已全部完成
- **所有 CRITICAL/HIGH 审查问题**：已关闭
- **测试**：Go 27 包全绿 | TS 39 测试全绿 | PG 22 集成测试全绿
- **已知限制**：见 `docs/onboarding/validation-records.md`
- **当前阶段**：Phase 4 已完成，待规划 Phase 5

### 重点文档

| 文档 | 用途 |
|------|------|
| [mvp-progress.md](docs/plans/mvp-progress.md) | 最新实施状态 |
| [code-review-findings.md](docs/reports/code-review-findings.md) | 代码审查记录 |
| [01-tech-stack.md](docs/constraints/01-tech-stack.md) | 技术选型冻结 |
| [post-mvp-roadmap.md](docs/plans/post-mvp-roadmap.md) | 全部 Phase 任务拆解 |
