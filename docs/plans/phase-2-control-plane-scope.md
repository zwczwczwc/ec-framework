# ec-framework Phase 2 最小控制面范围定义

## 一、文档定位

本文定义 Phase 2 最小控制面的产品边界，作为 T2-1 的交付物。后续开发以本文为范围约束，不自行扩展。

## 二、已有能力

当前 API 已覆盖：
- 任务：创建、查询单个、补充输入、记录结果、取消
- 节点：列表、查询、加入、离开、健康查询
- 事件：按任务查询事件历史
- 安装：创建安装、列表、查询单个

## 三、需要补齐的能力

| # | 路由 | 方法 | 对应底层 | 理由 |
|---|------|------|----------|------|
| 1 | `/tasks` | GET | 新增 StateStore.ListTasks | 任务列表巡检/统计 |
| 2 | `/tasks/{id}/handoffs` | GET | StateStore.ListHandoffsForTask | 任务交接链追踪 |
| 3 | `/handoffs/{id}` | GET | StateStore.GetHandoff | 交接详情查询 |
| 4 | `/nodes/{id}/drain` | POST | LifecycleManager.Drain | 节点安全排空 |
| 5 | `/nodes/{id}/replace` | POST | LifecycleManager.Replace | 滚动升级/故障恢复 |
| 6 | `/nodes/{id}/retire` | POST | LifecycleManager.Retire | 节点退役终态 |
| 7 | `/nodes/{id}/health` | POST | HealthManager.UpdateHealth | 外部健康状态推送 |
| 8 | `/health` | GET | ListNodes + API 聚合 | 全局健康聚合视图 |

## 四、明确不包含

- 任务筛选/分页/排序（先返回全量）
- 治理事件持久化与查询（当前 governance hooks 只写日志，需要先做持久化再暴露查询）
- Handoff 人工发起/接受/拒绝（交接由 dispatch 内部自动管理）
- 节点硬删（应走生命周期流转，不应直接 DeleteNode）
- 完整 Dashboard 前端（本阶段只补齐 API，前端按 T2-3 独立推进）

## 五、实现策略

1. 先扩展 StateStore 接口新增 ListTasks
2. 在 MemoryStore / PostgresStore 中实现 ListTasks
3. 在 server.go / live_runtime.go 中注册 8 条新路由
4. 补齐对应测试
5. 全量回归验证

## 六、验收标准

- 8 条新路由全部可用
- ListTasks 返回全量任务列表
- Handoff 查询可追踪任务交接链
- Drain / Replace / Retire 可通过 API 触发
- UpdateHealth 可外部推送
- /health 返回全局健康聚合
- Go build / test 全绿
