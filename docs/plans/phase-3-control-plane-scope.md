# ec-framework Phase 3 完整控制面范围定义

## 一、文档定位

本文定义 Phase 3 完整控制面与资产治理产品化的产品边界，作为 T3-1 的交付物。后续开发以本文为范围约束，不自行扩展。

## 二、Phase 2 已有能力

Phase 2 已交付的最小控制面能力：

- 任务：创建、查询单个、列表、统计、补充输入、记录结果、取消、事件查询、交接链查询
- 节点：列表、查询、统计、加入、离开、健康查询/更新、排空、替换、退役
- 安装：创建安装、列表、查询单个、统计、回滚、按节点过滤
- 治理：记录列表、记录创建、drain/replace/retire 自动写治理记录
- 健康：全局健康聚合
- 前端：只读 HTML 仪表盘（5 个区域，30 秒自动刷新）

## 三、Phase 3 需要补齐的能力

### 3.1 治理审批流（T3-2a）

Phase 2 的治理记录直接标记为 `executed`，跳过了审批。Phase 3 需要实现完整的 proposal → approval → execution 闭环。

| # | 路由 | 方法 | 说明 |
|---|------|------|------|
| 1 | `/governance/records/{id}` | GET | 查询单条治理记录 |
| 2 | `/governance/records/{id}/approve` | POST | 批准治理提案 |
| 3 | `/governance/records/{id}/reject` | POST | 驳回治理提案 |
| 4 | `/governance/records/{id}/execute` | POST | 执行已批准的治理动作 |

数据模型变更：
- `GovernanceRecord.Status` 新增 `proposed` / `approved` / `rejected` 状态流转
- `GovernanceRecord.ApprovedBy` 新增审批人字段
- StateStore 新增 `GetGovernanceRecord(ctx, id)` 方法
- 高风险动作（drain/replace/retire）改为先创建 `proposed` 记录，需审批后执行

### 3.2 查询面增强（T3-2b）

当前所有 List 操作返回全量数据，无分页、无过滤。Phase 3 需要补齐基础查询能力。

| # | 路由 | 方法 | 说明 |
|---|------|------|------|
| 1 | `/tasks?state=&limit=&offset=` | GET | 任务列表支持状态过滤与分页 |
| 2 | `/nodes?lifecycle_state=&health_state=` | GET | 节点列表支持状态过滤 |
| 3 | `/installs/?state=&limit=&offset=` | GET | 安装列表支持状态过滤与分页 |
| 4 | `/governance/records?action=&status=` | GET | 治理记录支持动作/状态过滤 |

StateStore 变更：
- 新增 `ListTasksFiltered(ctx, state, limit, offset)` 方法
- 新增 `ListNodesFiltered(ctx, lifecycleState, healthState)` 方法
- 新增 `ListInstallRecordsFiltered(ctx, state, nodeID, limit, offset)` 方法
- 新增 `ListGovernanceRecordsFiltered(ctx, action, status)` 方法

### 3.3 审计日志持久化（T3-2c）

当前 governance hooks 只写内存日志，进程重启后丢失。Phase 3 需要持久化审计事件。

| # | 路由 | 方法 | 说明 |
|---|------|------|------|
| 1 | `/audit/events` | GET | 查询审计事件列表 |
| 2 | `/audit/events/{id}` | GET | 查询单条审计事件 |

数据模型：
- 新增 `AuditEvent` 契约：event_id, event_type, actor, target_type, target_id, timestamp, payload
- StateStore 新增 `SaveAuditEvent` / `ListAuditEvents` / `GetAuditEvent` 方法
- Governance hooks 改为写 StateStore 而非仅写日志

### 3.4 资产中心与包版本治理（T3-3）

当前安装系统只有 `package_ref` 字符串引用，无包目录、无版本管理。Phase 3 需要建立最小资产中心。

| # | 路由 | 方法 | 说明 |
|---|------|------|------|
| 1 | `/packages` | GET | 列出已注册的包 |
| 2 | `/packages` | POST | 注册新包 |
| 3 | `/packages/{name}` | GET | 查询包详情（含版本列表） |
| 4 | `/packages/{name}/versions/{version}` | GET | 查询特定版本详情 |
| 5 | `/packages/{name}/versions/{version}/compatibility` | POST | 检查兼容性 |

数据模型：
- 新增 `PackageRecord` 契约：name, latest_version, description, created_at, updated_at
- 新增 `PackageVersion` 契约：name, version, checksum, manifest, compatibility, created_at
- StateStore 新增 `SavePackage` / `GetPackage` / `ListPackages` / `SavePackageVersion` / `GetPackageVersion` / `ListPackageVersions` 方法

### 3.5 控制面前端升级（T3-2d）

将当前只读 HTML 仪表盘升级为可交互的控制面。

功能清单：
- 节点管理：加入/排空/替换/退役操作按钮
- 任务详情：事件时间线、交接链可视化
- 治理工作台：提案/审批/驳回/执行操作
- 安装向导：包选择、版本选择、兼容性检查、安装触发、回滚
- 审计日志：可过滤、可搜索的审计事件列表
- 分页与过滤：所有列表支持分页和基础过滤

技术方案：
- 保持单 HTML 文件方案（零构建依赖），不引入 SPA 框架
- 使用原生 fetch + DOM 操作
- 新增操作确认弹窗（替代 alert/confirm）

## 四、明确不包含

- 多租户隔离与权限模型（远期）
- 实时 SSE/WebSocket 推送（保持轮询，30 秒间隔足够）
- 包 Marketplace / 外部仓库集成（远期）
- 高级策略引擎 / 自动优化（Phase 4）
- Watchdog / Trainer 运营化（Phase 4）
- 多人审批 / 投票机制（当前只做单人审批）
- 完整 SPA 前端框架迁移（保持零构建依赖）

## 五、任务拆解与依赖

### T3-1 规划完整控制面产品边界（本文档）

交付：本文档
状态：进行中

### T3-2a 治理审批流

目标：实现 proposal → approval → execution 闭环
依赖：T3-1
交付：
- StateStore 新增 GetGovernanceRecord
- GovernanceRecord 新增 ApprovedBy 字段
- 4 条新路由（get/approve/reject/execute）
- 高风险动作改为先创建 proposed 记录
- 审批流测试

### T3-2b 查询面增强

目标：分页、过滤、排序
依赖：T3-1
交付：
- StateStore 新增 4 个 Filtered 方法
- 4 条路由增加查询参数支持
- MemoryStore / PostgresStore 实现
- 查询面测试

### T3-2c 审计日志持久化

目标：审计事件持久化与查询
依赖：T3-1
交付：
- AuditEvent 契约
- StateStore 新增 3 个方法
- Governance hooks 改为写 StateStore
- 2 条新路由
- 审计日志测试

### T3-3 资产中心与包版本治理

目标：包目录、版本管理、兼容性检查
依赖：T3-1
交付：
- PackageRecord / PackageVersion 契约
- StateStore 新增 6 个方法
- 5 条新路由
- 安装流程与包目录集成
- 资产中心测试

### T3-2d 控制面前端升级

目标：可交互控制面
依赖：T3-2a, T3-2b, T3-2c, T3-3（需要后端 API 先就绪）
交付：
- 节点管理操作按钮
- 任务详情视图
- 治理工作台
- 安装向导
- 审计日志视图
- 分页与过滤

## 六、推荐执行顺序

1. T3-1 规划完整控制面产品边界（本文档）
2. T3-2a 治理审批流（核心闭环，优先）
3. T3-2b 查询面增强（与 T3-2a 可并行）
4. T3-2c 审计日志持久化（与 T3-2a 可并行）
5. T3-3 资产中心与包版本治理（与 T3-2a/b/c 可并行）
6. T3-2d 控制面前端升级（依赖所有后端 API 就绪）

## 七、验收标准

- 治理审批流：高风险动作必须经过审批才能执行
- 查询面：所有列表 API 支持基础过滤与分页
- 审计日志：所有治理动作产生可查询的审计事件
- 资产中心：包可注册、版本可管理、兼容性可检查
- 前端：所有后端能力可通过控制面操作
- Go build / test 全绿
- TypeScript build / test 全绿
