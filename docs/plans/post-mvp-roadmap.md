# ec-framework Post-MVP 路线图与任务拆解

## 一、文档定位

本文是 `docs/plans/implementation-plan.md` 的后续执行拆解文档，负责回答以下问题：

- 当前稳定化阶段具体要做哪些事。
- 非 MVP 阶段应该按什么顺序推进。
- 哪些任务可以并行，哪些必须串行。
- 后续讨论与开发应以什么任务边界作为依据。

本文不重新定义 MVP 边界，也不替代 `design/08-mvp-planning.md` 的阶段设计职责。MVP / Phase 的边界仍以设计层文档为准；本文只负责把后续工作拆成可执行任务清单。

## 二、使用方式

后续讨论与开发建议统一按以下方式引用本文：

1. 讨论某一阶段是否开始时，先看本文中的“进入条件”。
2. 讨论某一任务是否应该做时，先看本文中的“范围边界”。
3. 讨论实现顺序时，先看本文中的“依赖关系”和“并行建议”。
4. 进入具体开发前，再回到对应代码与审查报告细化实现方案。

## 三、总原则

后续阶段必须继续遵守以下原则：

1. 先收口已完成 MVP，再扩展非 MVP 能力。
2. 先补数据面、查询面、治理面，再做重前端可视化面。
3. 先做最小控制面，再决定是否进入完整 Dashboard 改造。
4. 先保证 Runtime / Entry / Adapter / Install 的稳定边界，再做产品化包装。
5. 所有非 MVP 任务都不应重新破坏 `Hermes 不是平台本体` 与 `Dashboard 不是 MVP 前提` 这两条边界。

## 四、阶段总览

| 阶段 | 名称 | 目标 | 状态 |
|------|------|------|------|
| Phase 1.5 | Post-MVP Stabilization and Review Closure | 收口 MVP，形成稳定基线 | 已完成 |
| Phase 2 | Minimal Control Plane / Governance | 建立最小控制面与治理闭环 | 已完成 |
| Phase 3 | Full Control Plane / Ecosystem Packaging | 完整控制面与资产治理产品化 | 已完成 |
| Phase 3.5 | PostgreSQL Integration & Hardening | 数据库集成、测试覆盖率回升、OpenClaw 适配修复 | 已完成 |
| Phase 4 | Active Evolution / Advanced Operations | 主动进化、训练、策略优化 | 已完成 |

## 五、Phase 1.5：Post-MVP Stabilization and Review Closure

### 5.1 目标

本阶段的目标不是继续加功能，而是把当前 `MVP scope complete` 收口成可稳定演进的工程基线。

### 5.2 任务清单

#### T1.5-1 关闭 CRITICAL 审查问题

目标：
- 清零 `docs/reports/code-review-findings.md` 中全部 CRITICAL 问题。

交付：
- 每个 CRITICAL 问题都有明确修复或明确关闭依据。
- 不再存在阻塞最终合并/发布判断的关键缺陷。

依赖：
- 无。

并行建议：
- 可分模块并行处理，但需要统一验收口径。

#### T1.5-2 关闭 HIGH 审查问题

目标：
- 清理当前主要工程质量风险。

交付：
- 全部 HIGH 问题关闭，或保留少量有明确延期理由且不阻塞当前基线的项。

依赖：
- 建议在 T1.5-1 进入收尾后开始。

并行建议：
- 可与 Runtime / Entry hardening 交叉推进，但以审查问题收口为主线。

#### T1.5-3 补强 Runtime 稳定性

目标：
- 补强关闭路径、错误传播、事件消费与结果回流稳定性。

交付：
- Runtime 关键链路具备稳定、可解释的行为。
- 故障路径可以通过日志、trace、查询接口定位。

依赖：
- T1.5-1 / T1.5-2 中与 Runtime 相关的问题应优先纳入。

并行建议：
- 可与 Entry hardening 并行，但应先保证状态机与回流链路稳定。

#### T1.5-4 补强 Entry 输入边界

目标：
- 收口外部输入的校验、错误处理与边界行为。

交付：
- 入口对异常请求有一致、可诊断的处理。
- 不再把内部异常以未收口方式暴露到边界层。

依赖：
- 与 Runtime 接口语义保持一致。

并行建议：
- 可与 Runtime hardening 并行，但最终需联合回归。

#### T1.5-5 执行回归验证

目标：
- 证明稳定化与审查收口后的基线可靠。

交付：
- Go runtime build / test 通过。
- TypeScript entry build / test 通过。
- 关键集成链路回归通过。

依赖：
- T1.5-1 至 T1.5-4 完成。

并行建议：
- 作为独立收口任务，不建议与大规模功能开发并行。

#### T1.5-6 评估 Phase 2 进入条件

目标：
- 判断是否具备进入最小控制面阶段的条件。

交付：
- 明确 Phase 2 是否启动。
- 若启动，明确只做最小控制面，不做完整前端重构。

依赖：
- T1.5-5 完成。

### 5.3 进入 Phase 2 的条件

只有满足以下条件后，才建议进入 Phase 2：

- CRITICAL 问题已关闭。
- HIGH 问题已关闭或不再阻塞当前基线。
- Runtime / Entry 基础稳定性已验证。
- 查询面、日志面、审计面已足以支撑最小控制面入口。

## 六、Phase 2：Minimal Control Plane / Governance

### 6.1 目标

本阶段的目标不是做完整 Dashboard，而是建立最小控制面，让系统从“可通过 API / 日志查”进入“具备最小查询与轻治理入口”。

### 6.2 范围边界

本阶段包含：

- 节点查询
- 任务查询
- 安装记录查询
- 审计记录查询
- 基础健康状态查询
- 最小治理动作入口

本阶段不包含：

- 完整视觉化 Dashboard 重构
- 高级流程编排器
- Marketplace 产品化
- 大规模多租户运营后台

### 6.3 任务清单

#### T2-1 定义最小控制面范围

目标：
- 冻结 Phase 2 的最小产品边界。

交付：
- 明确页面/模块范围。
- 明确只读与轻操作边界。
- 明确哪些治理动作允许进入最小控制面。

依赖：
- Phase 1.5 收口完成。

并行建议：
- 应先做，作为 Phase 2 其他任务的约束。

#### T2-2 建设控制面查询接口

目标：
- 补齐控制面所需的数据查询与聚合 API。

交付：
- 节点、任务、安装、审计、健康状态查询接口。
- 必要的数据聚合与关联字段。

依赖：
- T2-1。

并行建议：
- 可拆成节点/任务/安装/审计四个子方向并行。

#### T2-3 实现最小控制面前端

目标：
- 基于稳定查询接口实现最小控制面前端。

交付：
- 节点查询视图。
- 任务查询视图。
- 安装记录视图。
- 审计记录视图。

依赖：
- T2-2。

并行建议：
- 可以先做只读页面，再逐步加轻治理入口。

#### T2-4 增强治理动作闭环

目标：
- 为高风险动作提供最小 proposal / approval / execution / audit 闭环。

优先覆盖：
- install
- rollback
- node isolate
- node replace
- force leave / force remove

交付：
- 治理动作定义与最小流程。
- 与审计记录关联的执行痕迹。

依赖：
- T2-1。
- 与 T2-2 / T2-3 强相关。

并行建议：
- 可先在 API / hook 层落地，再决定是否暴露到前端。

#### T2-5 扩展可观测性查询面

目标：
- 让控制面不只是“看当前状态”，还能看链路与上下文。

交付：
- trace 关联查询增强。
- 节点健康历史视图数据。
- 任务责任链与结果回流查询能力。

依赖：
- T2-2。

并行建议：
- 可与 T2-3 并行，但应先稳定数据面。

#### T2-6 增强安装系统产品化能力

目标：
- 在 install baseline 基础上补足产品化所需的最小管理能力。

交付：
- 安装记录查询增强。
- 版本治理基础字段。
- 回滚记录与安装结果可视化。

依赖：
- T2-2。
- 与 T2-3 / T2-4 协同。

并行建议：
- 可稍晚于查询面与最小前端，但不应拖到 Phase 3 才开始。

### 6.4 Phase 2 推荐顺序

1. T2-1 定义最小控制面范围
2. T2-2 建设控制面查询接口
3. T2-5 扩展可观测性查询面
4. T2-3 实现最小控制面前端
5. T2-4 增强治理动作闭环
6. T2-6 增强安装系统产品化能力

### 6.5 可并行项

可并行：
- 节点查询 / 任务查询 / 安装记录 / 审计记录 API
- 控制面前端中的多个只读页面
- 可观测性查询增强中的不同投影

必须串行：
- 先定义最小范围，再建设接口
- 先稳定查询接口，再建设控制面前端主流程
- 先形成最小治理动作模型，再暴露复杂治理入口

## 七、Phase 3：Full Control Plane / Ecosystem Packaging

### 7.1 目标

本阶段目标是从“最小控制面可用”走向“完整控制面与资产治理产品化”。

### 7.2 任务清单

#### T3-1 规划完整控制面产品边界

目标：
- 明确完整 Dashboard 的模块与分层。

交付：
- 控制面功能地图。
- 页面/模块边界。
- 与 Runtime / Governance / Install 的责任切分。

#### T3-2 建设完整控制面

可能包含：
- 更完整的节点管理
- 更完整的任务视图
- 更完整的治理操作台
- 更完整的审计与安装管理视图

#### T3-3 建设资产中心与包版本治理

可能包含：
- 资产中心
- 包版本治理
- 回滚管理界面
- 安装模板与资产组织能力

### 7.3 进入条件

- Phase 2 已验证最小控制面有效。
- 查询面与治理面已稳定。
- 不再需要依赖大量临时接口或临时页面支撑日常管理。

## 八、Phase 3.5：PostgreSQL Integration & Hardening

### 8.0.1 目标

Phase 3 完成了完整控制面与资产治理产品化，但引入了 PostgreSQL 真实连接后产生了新的工程收口需求：测试覆盖率下降、OpenClaw 适配器与 gateway 模式不兼容、新增路由缺乏单元测试。本阶段的目标是补齐这些差距，让系统在数据库持久化层面也达到稳定基线。

### 8.0.2 任务清单

#### T3.5-1 补强 api 包测试覆盖率

目标：
- 当前 api 包覆盖率从 85.9% 降至 42.2%，需要补强 pgSQLAdapter 和新增路由的单元测试。

交付：
- api 包覆盖率回升至 80% 以上。
- 新增路由（install CRUD、governance 审批、package 版本管理）均有对应单元测试。

依赖：
- 无。

并行建议：
- 可与 T3.5-2 并行。

#### T3.5-2 补强 store 包测试覆盖率

目标：
- 当前 store 包覆盖率从 95.2% 降至 27.4%，PostgresStateStore 的大量方法未在默认测试中覆盖。

交付：
- 补充 PostgresStateStore 的 mock 测试或增加集成测试默认运行策略。
- store 包覆盖率回升至 80% 以上。

依赖：
- 无。

并行建议：
- 可与 T3.5-1 并行。

#### T3.5-3 修复 OpenClaw 适配器

目标：
- 当前 OpenClaw adapter 以 REST 方式调用 /hooks/agent，但 gateway 模式下 OpenClaw 只暴露 WebSocket 接口。

交付：
- 评估两种方案：
  1. 为 OpenClaw 编写 WebSocket 适配器
  2. 切换 OpenClaw 配置为 REST 模式（如果支持）
- 至少一种方案实现并验证。

依赖：
- 需要 OpenClaw 的 WebSocket 协议文档或 REST 模式配置方式。

并行建议：
- 可与 T3.5-1/T3.5-2 并行，但需要先确认 OpenClaw 的协议能力。

#### T3.5-4 提交 PostgreSQL 集成代码

目标：
- 整理并提交 PostgreSQL 集成代码。

交付（已完成）：
- 所有变更文件已提交到 backend-dev 分支。
- 包含 store_factory.go、live_runtime.go、dashboard.go、runtime_store_test.go、go.mod、go.sum、postgres_integration_test.go。

依赖：
- T3.5-1 和 T3.5-2 建议先完成测试补强，再统一提交。

并行建议：
- 不建议并行，应作为本阶段的收口提交。

### 8.0.3 进入条件

- Phase 3 已完成。
- PostgreSQL 18 可在本地环境启动。
- Hermes 实例可在本地环境启动并验证。

### 8.0.4 完成标准

- Go 测试全绿，27+ 包覆盖率均达到 80% 以上。
- PostgreSQL 集成测试全绿（22 项）。
- OpenClaw 适配器问题有明确解决方案。
- 所有代码变更已提交。

## 九、Phase 4：Active Evolution / Advanced Operations

### 9.1 目标

本阶段目标是引入平台级主动进化与高级运营能力，而不是停留在人工治理与静态控制面。

### 9.2 任务清单

#### T4-1 规划主动进化平台能力

目标：
- 定义 Meta-Member 体系（Watchdog / Curator / Architect）与主动进化平台的产品边界。

交付：
- Phase 4 设计规格文档（537 行），包含 5 个子阶段、20 项任务。
- 三大 Meta-Member 角色定义：Watchdog（健康/自治）、Curator（发现/准入）、Architect（工作流/编排）。
- 治理管道复用：所有 meta-member 动作走 proposal → approval → execution → audit 管道。
- 可插拔 meta-member：每个通过标准 7 方法 Adapter Contract 接入，独立启停。
- 三条审批路径：auto（低风险/策略驱动）、human（高风险/人工确认）、emergency（事后审计/默认禁用）。

状态：**已完成**

#### T4-2 Watchdog MVP（子阶段 4.1）

目标：
- 实现节点健康检查与自动决策框架。

交付：
- `contracts/meta/meta_member.go`：MetaMemberRole 常量 + IsValidRole 校验。
- `internal/watchdog/strategy.go`：策略配置（AutoApprovePolicy、EmergencyActions、DefaultStrategy）。
- `internal/watchdog/watchdog.go`：CheckNodeHealth + DecideAction + recordGovernanceDecision。
- DecideAction 创建治理记录 + 审计事件（auto 路径 status=approved，human 路径 status=proposed）。
- StateStore 扩展：SaveMetaMemberConfig / GetMetaMemberConfig。
- API 路由：GET /meta-members、GET/PUT /meta-members/{role}/config。
- schema.sql 新增 meta_member_configs 表。

状态：**已完成**

#### T4-3 Workflow Baseline（子阶段 4.2）

目标：
- 实现工作流模板 CRUD 与实例化。

交付：
- `contracts/workflow/workflow_template.go`：WorkflowTemplate、WorkflowStep、WorkflowInstance、InstanceStatus 状态机。
- `internal/workflow/store_backed_engine.go`：Engine（CreateTemplate、ActivateTemplate、DeprecateTemplate、Instantiate、Get/List）。
- API 路由：POST/GET /workflows、GET/PUT /workflows/{id}、POST /workflows/{id}/activate|deprecate|instantiate、GET /workflows/instances。
- schema.sql 新增 workflow_templates + workflow_instances 表。
- activate 路由创建治理记录 + 审计事件。

状态：**已完成**

#### T4-4 Auto-Refinement（子阶段 4.3）

目标：
- 实现 Handoff 模式检测与工作流自动提案。

交付：
- `internal/refinement/pattern_detector.go`：Detect（按节点对分组统计交接频率/成功率）+ ProposeWorkflows（构建链式序列 → 生成 draft 模板）。
- StateStore 扩展：ListAllHandoffs。
- 提取子方法：buildChains、chainNodeIDs、newTemplate（降低嵌套层级）。

状态：**已完成**

#### T4-5 Curator Discovery（子阶段 4.4）

目标：
- 实现外部 Agent 准入服务。

交付：
- `contracts/admission/admission_report.go`：AdmissionReport、CompatibilityAssessment、SecurityAssessment、QualityAssessment。
- `internal/admission/service.go`：Submit / Approve / Reject（状态机校验）。
- API 路由：GET/POST /admissions、GET /admissions/{id}、POST /admissions/{id}/approve|reject（含 reviewer 校验 + 审计事件）。
- StateStore 扩展：SaveAdmissionReport / GetAdmissionReport / ListAdmissionReports。
- schema.sql 新增 admission_reports 表。

状态：**已完成**

#### T4-6 Auto-Adapt Stub（子阶段 4.5）

目标：
- 为 Curator 的完整自动适配能力预留接口。

交付：
- `internal/adapters/curator_adapter.go`：实现全部 7 方法 Adapter Contract（stub）。
- SubscribeEvents 返回 nil channel + error（未实现提示）。

状态：**已完成**

### 9.3 进入条件

- Phase 3 已具备完整控制面。
- 基础治理、审计、安装与查询面已稳定。
- 团队已准备进入更高复杂度的平台运营阶段。

### 9.4 Phase 4 设计原则合规审查结果

2026-04-29 完成独立 Agent 双重审查（设计原则合规 + 代码质量），结果：

| 检查项 | 结果 |
|--------|------|
| 分层隔离 | ✅ 通过（Dashboard 已加 ECD_DEV_DASHBOARD 门禁） |
| Hermes 定位 | ✅ 通过 |
| Canonical object model | ✅ 通过 |
| 状态/静态分离 | ✅ 通过 |
| Adapter Contract | ✅ 通过 |
| 治理管道 | ✅ 通过（Watchdog/Workflow/Install 均创建治理记录+审计事件） |
| Dashboard-first inversion | ✅ 已修复（环境变量门禁 + dev-only 声明） |
| Opaque Remote Agent | ✅ 通过 |
| 命名自律 | ✅ 通过 |
| 风险治理矩阵 | ✅ 通过 |

代码质量审查修复项：
- ListInstallRecords 静默吞 JSON 反序列化错误 → 已修复为显式错误传播
- ProposeWorkflows 82 行 + 4 层嵌套 → 已提取 buildChains/chainNodeIDs/newTemplate 子方法
- Instantiate 未使用 input 参数 → 已存储到 WorkflowInstance.Input
- MemoryStore 过滤方法 context.Background() → 已修复为传递 ctx
- schema.sql TIMESTAMP → TIMESTAMPTZ 一致性修复
- CuratorAdapter SubscribeEvents 返回 nil channel 而非 closed channel
- GetMetaMemberConfig 死代码 nil 检查移除
- PatternDetector 指针变异 → 值类型不可变模式

## 十、任务类型划分

### 9.1 后端 / 数据面任务

- T1.5-1
- T1.5-2
- T1.5-3
- T1.5-4
- T1.5-5
- T2-2
- T2-4
- T2-5
- T2-6

### 9.2 前端 / 控制面任务

- T2-3
- T3-1
- T3-2
- T3-3

### 9.3 架构 / 产品边界任务

- T1.5-6
- T2-1
- T3-1
- T4-1
- T4-2
- T4-3

## 十一、推荐排期方式

> 截至 2026-04-29，Phase 1.5 至 Phase 4 的全部任务均已完成。本章节保留为历史参考，不代表当前排期建议。后续规划应基于现有能力集制定新阶段目标。

## 十一、讨论与开发约定

从本文开始，后续讨论与开发建议统一遵循以下约定：

1. 讨论“下一步做什么”时，以本文的阶段与任务编号为准。
2. 讨论“某项前端是否现在开始做”时，先判断它属于 T2-3 还是 T3-2。
3. 讨论“某项治理能力是否现在进入”时，先判断它属于 T2-4 还是 T4-1。
4. 讨论“某项安装能力是否应该现在做”时，先判断它是 T2-6 的最小产品化，还是 T3-3 的完整资产化。
5. 如果某项需求会破坏 `先收口、再扩展` 的顺序，默认延后，不直接插入当前阶段。

## 十二、结论

Phase 1.5 至 Phase 4 的规划与实施工作已全部完成。系统已具备：联邦运行时核心、Hermes/OpenClaw 适配器接入、最小控制面查询与治理、完整控制面仪表盘、PostgreSQL 持久化、主动进化平台（Watchdog/Workflow/Refinement/Admission/Curator）。

后续建议基于现有能力集规划新阶段方向（如：E2E 验证、生产级部署、多租户运营、OpenClaw WebSocket 适配修复等）。