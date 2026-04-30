# 阶段一双模式样例与验证资产

> **完整部署流程请参考 [README.md](../../README.md)**（Tier 1 Quickstart 或 Tier 2 Stable Self-Host）。本文档汇总已提供的样例资产并说明其用途。

## 一、文档定位

本文档定义阶段一双模式正式化后，继续推进实现与验证时所需要的最小样例资产。

它不替代运行手册，也不替代 readiness 判断。

它回答的是：

- Quickstart 最小样例到底需要包含什么
- Stable Self-Host 最小样例到底需要包含什么
- 后续开发应优先补哪些可直接执行的资产

## 二、样例资产总原则

样例资产的目标不是“做一个更漂亮的演示”，而是把文档中的运行路径变成可直接复现、可直接验证、可直接继续开发的输入。

因此样例资产必须满足：

- 尽量少依赖隐含知识
- 尽量少依赖人工猜测
- 能直接映射到现有 API 和运行时语义
- 能作为后续脚本化、半自动 smoke、实际实现补齐的依据

## 三、Quickstart 最小样例

Quickstart 样例面向第一次体验的用户。

### 3.1 目标

Quickstart 样例必须支持用户在不部署 PostgreSQL 的前提下，完成一次最小闭环：

1. 启动 Runtime
2. 接入至少一个节点
3. 看见节点和 agent
4. 发起一次 dispatch
5. 接收一次 callback closure

### 3.2 必须具备的资产

Quickstart 最小样例至少应包含：

#### 1. 最小环境变量样例

至少明确：

- `ECD_LISTEN_ADDR`
- `RUNTIME_STORE_BACKEND=memory`
- 对应 adapter 的 endpoint / token / secret
- callback base URL

#### 2. 最小启动命令样例

至少给出：

- Runtime 启动命令
- 节点进程启动命令或启动约定
- 启动后第一轮健康检查命令

#### 3. 最小请求样例

至少给出：

- 健康检查请求
- 查看节点请求
- 查看 discovery 请求
- 触发 dispatch 请求
- callback payload 示例

#### 4. 最小验收顺序

至少给出：

1. 启动 Runtime
2. 验证 `/health`
3. 启动节点
4. 验证 `/nodes/agents`
5. 验证 `/nodes/agents/discovery`
6. 触发 `/dispatch/{taskId}`
7. 验证 callback closure

### 3.3 Quickstart 不应承担的内容

Quickstart 样例不应一开始承担：

- 重启后状态保留验证
- 多节点长期治理验证
- 完整审计留痕验证
- 复杂三机异构拓扑

## 四、Stable Self-Host 最小样例

Stable Self-Host 样例面向准备长期自用的个人用户。

### 4.1 目标

Stable Self-Host 样例必须支持用户把 PostgreSQL 作为推荐基线，并形成一个可重复部署、可排障的双机最小路径。

### 4.2 必须具备的资产

Stable Self-Host 最小样例至少应包含：

#### 1. 最小拓扑样例

至少明确：

- Machine A：PostgreSQL + Runtime
- Machine B：至少一个远端节点

#### 2. PostgreSQL 启动样例

至少明确：

- `POSTGRES_DSN`
- `RUNTIME_STORE_BACKEND=postgres`
- Runtime 与 PostgreSQL 的启动顺序

#### 3. 双机闭环请求样例

至少给出：

- 节点 join 成功后的验证方式
- `/nodes/agents` 与 `/nodes/agents/discovery` 查询示例
- `/dispatch/{taskId}` 验证示例
- callback closure 验证示例

#### 4. 基础状态查询样例

至少明确用户在 Stable Self-Host 模式下应查看：

- 节点状态
- 任务状态
- 结果闭环状态
- 重启后的基础状态保留情况

## 五、后续开发应优先补齐的资产文件类型

为了达到“可以按文档继续开发”的程度，后续应优先补以下类型的资产：

### 5.1 配置样例

已提供：

- Quickstart `.env` 示例：`deploy/env-examples/quickstart.env`
- Stable Self-Host `.env` 示例：`deploy/env-examples/stable-selfhost.env`
- 通用 `.env.example`：`deploy/.env.example`（含双模式说明）

### 5.2 请求样例

已提供：

- HTTP request 示例集合：`docs/onboarding/examples/http-requests.md`
- 包含 health check、ingress submit、task query、node join/leave、agent discovery、dispatch、callback (completed/failed/input_required)、supplemental input、cancel 等完整示例

### 5.3 验收资产

已提供：

- Quickstart checklist：见 `docs/onboarding/personal-local-federation-runbook.md` 第七章
- Stable Self-Host checklist：见 `docs/onboarding/personal-local-federation-runbook.md` 第七章
- 半自动 smoke 验证脚本：`scripts/smoke-test.sh`

### 5.4 实现验证资产

已提供：

- memory backend 最小闭环验证记录：`docs/onboarding/validation-records.md`
- postgres backend 双机闭环验证记录：`docs/onboarding/validation-records.md`
- 已知限制清单：`docs/onboarding/validation-records.md`

## 六、建议的后续开发顺序

所有阶段一双模式样例资产已补齐。后续开发建议：

1. 用 `scripts/smoke-test.sh` 验证 Quickstart 最小闭环
2. 用 Docker Compose 验证 Stable Self-Host 双机闭环
3. 根据验证结果决定是否进入更强的个人 control plane 建设

## 七、结论

阶段一双模式文档已经回答了“应该支持什么”。

而本文档回答“接下来为了继续开发与验证，最少还要补什么样的资产”。

只要按本文档补齐最小配置样例、请求样例和验收资产，下一步开发就不再需要从讨论中重新提炼需求。