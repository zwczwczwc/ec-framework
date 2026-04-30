# Phase 5：通用适配验证与高级可视化编排 — 设计规格

## 一、文档定位

本文是 Phase 5 的产品设计规格，定义三个阶段的边界、改动范围与验收标准。

Phase 5 总目标：
- 证明 ec-framework 的 Adapter Contract 是通用的，而非为 Hermes/OpenClaw 定制
- 将 Meta-Member 从 runtime 内嵌模块重构为独立 Agent 服务
- 为个人部署场景提供可视化的 Agent 协作流编排器

## 二、总体路线

```
Stage 1: nanobot 通用适配验证
    → 暴露 Contract 的定制偏见 → 输出 Contract v2 增补提案

Stage 2: Watchdog Agent 化
    → 从 runtime 删除内嵌 watchdog/admission/workflow/refinement 模块
    → Curator/Architect 职责转为业务 Agent 工具

Stage 3: 高级可视化编排器
    → Agent 维度的拖拽连线画布
    → Agent Hub（接入中心 + 接入清单向导）
    → Dashboard 从 dev-only 升级为产品功能
```

## 三、Meta-Member 重新分类

### 3.1 区分标准

| 角色 | 必须是元成员？ | 理由 |
|------|---------------|------|
| **Watchdog** | 是 | 需要外部视角；Agent 挂掉后无法自检；跨所有 Agent 统一监控 |
| **Curator** | 否 | "招聘经理"岗位——Hermes 等高能力 Agent + 评估工具即可胜任 |
| **Architect** | 否 | "数据分析+流程优化"岗位——任何 Agent + 模式分析工具即可 |

### 3.2 结论：1 元成员 + N 业务 Agent

唯一元成员：**Watchdog**（基于 nanobot，单进程 Python，< 100MB）

Curator 和 Architect 的职责转为**业务 Agent 工具**：
- 准入评估工具（`assess_agent_capability`、`check_compatibility`）
- 模式分析工具（`detect_handoff_patterns`、`propose_workflow`）
- 任何已接入的 Agent（Hermes、OpenClaw 等）都能调用这些工具

### 3.2.1 Admission source of truth

Phase 5 期间，`/admissions` 仍以 runtime 为 **source of truth**：
- 外部 Curator / 业务 Agent 负责生成 admission report、建议与分析结果
- runtime 保留 approve / reject 生命周期与持久化状态机
- 因此 Stage 2 下沉的是“评审能力与建议生成职责”，不是立即删除 admission 的产品 API 语义

只有当后续明确引入外部 admission authority 时，才考虑把 runtime 从状态机 owner 收缩为 append-only evidence store。

### 3.2.2 Meta-member API 迁移

`/meta-members` 现有语义是 watchdog / curator / architect 三角色配置中心。Phase 5 不将其视为“小清理”，而是一次显式 API 收缩：
- 短期兼容期：允许旧三角色配置模型继续被读取
- Phase 5 主语义：收敛为 Watchdog 优先配置入口
- Curator / Architect 相关配置若仍需保留，视为普通 Agent 工具配置，而不是元成员配置

### 3.3 Stage 2 的删除边界

Stage 2 删除的是 **runtime 内嵌决策/推理逻辑**，不是一刀切删除所有相关数据模型、持久化接口与 REST 面。

**优先删除的 Go 代码**：

```
ec_framework/runtime_go/internal/watchdog/      # 内嵌 Watchdog 决策逻辑
ec_framework/runtime_go/internal/refinement/    # 内嵌 PatternDetector / 自动提案逻辑
ec_framework/runtime_go/internal/adapters/curator_adapter.go  # Curator stub
```

**条件性下沉或替换**：

```
ec_framework/runtime_go/internal/admission/     # 内嵌评审职责下沉为外部 Agent 工具
ec_framework/runtime_go/internal/workflow/      # 内嵌自动编排执行/推理逻辑移除，但模板持久化能力默认保留
```

对应的 API 路由**不默认全部删除**，而是按产品依赖拆分：
- `/workflows`：Stage 3 编排器依赖，默认保留为模板/实例持久化 API
- `/admissions`：若 Agent Hub 仍使用 admission report 作为接入评估记录，则保留为数据记录 API
- `/meta-members`：从“三角色配置中心”收缩为 Watchdog 配置入口，或等价替换为 Watchdog 专用配置接口

**保留**：`contracts/workflow/`、`contracts/admission/`、`contracts/meta/` 中的类型定义，以及 `StateStore` 中仍被编排器/UI 依赖的 workflow/admission/meta 配置持久化能力。删除的是内嵌决策实现，不是数据模型本身。

## 四、Stage 1：nanobot 通用适配验证

### 4.1 目标

用 nanobot（第三方 Python Agent，OpenAI 兼容 API）验证 ec-framework Adapter Contract 对**轻量 callback-oriented Agent** 的通用适配能力。

本阶段输出的重点是：
- 验证当前 Contract 是否已经足以承载 lightweight Agent
- 若发现语义偏置，再输出 Contract v2 的增补建议
- 不把单一 nanobot 样本过度表述为“所有异构 Agent 已被完全证明通用”

### 4.2 7 方法适配分析

| 方法 | nanobot 端点 | 难度 | 说明 |
|------|-------------|------|------|
| `DescribeNode()` | 无动态端点 | 低 | 适配器中硬编码能力描述 |
| `GetDynamicState()` | 无 | 低 | 返回静态状态 |
| `SubmitTask()` | `POST /v1/chat/completions` | 低 | OpenAI 兼容，直接映射 |
| `SubmitHandoff()` | 同上 + 上下文注入 | 中 | Handoff 上下文包装为消息前缀 |
| `CancelTask()` | **无原生端点** | 高 | 需新增端点或 best-effort 软取消 |
| `ProbeHealth()` | `GET /health` | 低 | 直接可用 |
| `SubscribeEvents()` | 无事件流 | 中 | 回调模式替代：task 完成 → POST callback |

### 4.3 Contract v2 关键发现

`CancelTask` 缺失是 Contract 为 Hermes/OpenClaw 定制的最典型证据。Hermes 有 `DELETE /tasks/{id}`，OpenClaw 有 `CancellationToken`，但轻量 Agent 通常没有。

**建议 1：Contract v2 接受 `CancelTask` 返回 `(accepted bool, error)`，best-effort 即可。**

**建议 2：Contract v2 不应强依赖持续事件流。** 对于 nanobot 这类轻量 Agent，`SubscribeEvents()` 允许由 callback-only、polling-compatible 或 no-stream + result callback 的实现替代，而不是隐含要求 Hermes/OpenClaw 风格的持续事件订阅能力。

**Stage 1 exit decision (validated):** The nanobot adapter validates that the current 7-method Adapter interface is sufficient for callback-only agents. CancelTask best-effort semantics (returning `Accepted: false`) and SubscribeEvents returning a closed channel are both compatible with the existing contract. Contract v2 is therefore a documentation-only clarification — no interface method signature changes are required. The `AgentInfo` type added to `NodeDescriptorView` is an additive, non-breaking change.

### 4.4 交付物

- nanobot Adapter（Go，~200 行）
- Adapter Contract v2 增补提案（1 处语义放宽 + 1 处字段新增）
- 通用 Agent 接入清单（4 步标准化流程文档）
- nanobot E2E 验证：注册 → 提交任务 → 收到回执 → 健康查询

## 五、Stage 2：Watchdog Agent 化

### 5.1 架构

```
单个 nanobot 进程（Watchdog）
├── nanobot 代理循环 + Claude API
├── System Prompt：Watchdog 角色定义
├── Domain Tools：
│   ├── probe_all_nodes_health()   → runtime GET /nodes + /health/aggregate
│   ├── read_node_logs(node_id)     → runtime 查询接口
│   ├── diagnose_anomaly(node_id)   → LLM 推理分析
│   ├── attempt_fix(node_id, plan)  → 调用 runtime drain/restart
│   └── escalate_to_human(alert)    → 通知用户
├── cron: 每 5 分钟触发巡检
└── Adapter Contract: runtime 通过 HTTP 调用 Watchdog
```

### 5.1.1 迁移边界

Stage 2 的目标不是让 runtime 失去治理可观测性，而是把 Watchdog 的**巡检、诊断、决策**迁移到外部 Agent。runtime 继续承担：
- 节点、任务、治理记录、审计事件的持久化
- 对外提供健康查询、治理查询、审计查询 REST API
- 在 Watchdog 不可用时显式暴露降级状态

因此 Stage 2 应拆成两步：
1. **Externalize decision logic**：移除内嵌 Watchdog/PatternDetector/Curator 决策逻辑
2. **Cutover runtime dependencies**：将原本依赖内嵌实现的入口切换到外部 Watchdog Agent，并补齐降级行为与回滚路径

### 5.2 与 runtime 的通信

- Watchdog → runtime：通过 runtime 的 REST API 查询节点状态、执行修复操作
- runtime → Watchdog：通过标准的 Go Adapter（hermes_adapter 风格）调用 Watchdog 的 HTTP 端点

### 5.3 治理集成

Watchdog 的 LLM 决策结果（诊断、修复方案）自动创建 GovernanceRecord + AuditEvent。三种审批路径沿用 Phase 4 设计：
- **auto**：心跳超时 → 记录告警（无破坏性操作）
- **human**：drain/restart 操作 → 需人工审批
- **emergency**：默认禁用

### 5.4 Cutover / Rollback 顺序

Stage 2 不能只靠“删旧代码 + 接新 Agent”完成迁移，必须采用显式 cutover：

1. **保留旧 runtime 行为不变**，先部署外部 Watchdog（shadow / observe 模式）
2. **验证外部 Watchdog 能独立完成巡检、诊断、治理记录写入**
3. **runtime 暴露 Watchdog 可用性状态**（正常 / degraded / unavailable）
4. **切换为外部 Watchdog authoritative 模式**，同时禁用旧内嵌巡检/决策 loop
5. **验证没有重复 GovernanceRecord / AuditEvent**
6. **观察期通过后再删除旧内嵌 Watchdog / refinement / curator 决策逻辑**

Rollback 规则：
- 若外部 Watchdog 在切换后不可用，runtime 必须进入显式 degraded 模式
- 若 degraded 模式不满足运营要求，则允许回滚到上一个稳定版本
- Phase 5 MVP 不要求“热切回内嵌 watchdog”，但必须保证可回退到已知稳定版本，且数据模型不丢失

### 5.5 Approval pending / escalation 语义

当 Watchdog 提交需要人工审批的 drain/restart 提案后：
- 节点继续恶化时，runtime 保持该提案为 pending，不自动升级为 destructive action
- Watchdog 可重复追加诊断信息和告警事件，但不创建无限重复的破坏性提案
- 超过设定等待窗口后，系统必须显式提示“人工审批仍未处理”，而不是静默停留在 pending
- emergency 路径在 Phase 5 默认保持禁用，除非后续单独定义启用条件

## 六、Stage 3：高级可视化编排器

### 6.1 产品定位

面向**个人用户**的 Agent 协作流可视化编辑器，嵌入 runtime Dashboard（Dashboard 从 dev-only 升级为产品功能）。

### 6.2 编排粒度：Agent 维度

编排器画布上的每个节点是一个 **Agent**（不是 Node）。一个 Node 可暴露多个 Agent：

```
OpenClaw (Node: openclaw-1)
├── code-reviewer (Agent)  — 代码审查、静态分析
├── data-analyzer (Agent)  — 数据分析、可视化
└── ops-bot (Agent)        — 运维操作

Hermes (Node: hermes-1)
└── hermes-default (Agent) — 高能力主协调

nanobot (Node: nanobot-1)
└── py-runner (Agent)      — Python 脚本执行
```

### 6.3 架构改动

接口层改动较小，但**展示模型、调度数据流与兼容策略**并非零成本，需要明确写清。

| 改动 | 级别 | 说明 |
|------|------|------|
| `AgentInfo` struct | 新增 | 增加 Agent 级展示模型 |
| `NodeDescriptorView.Agents []AgentInfo` | 新增字段 | `omitempty`，向后兼容 |
| Adapter 实现填充 Agents 列表 | 增量 | hermes/openclaw/nanobot adapter |
| 节点查询视图扩展 | 中 | `/nodes` 或等价节点详情接口需返回 enriched descriptor view |
| Dispatch 传递 `target_agent_id` | 增量 | 先作为 adapter routing hint 透传 |
| `HandoffPayload` / `TaskPayload` | **零签名改动** | `map[string]any` 天然支持 |
| `Adapter` interface | **零签名改动** | 7 方法签名不变 |

**ec-framework 不管理 Node 内部 Agent 的生命周期**。Node 内有哪些 Agent 由 adapter 报告；Node 内部如何路由 `target_agent_id` 也是 adapter 实现层职责。

### 6.3.1 第一阶段语义边界

Stage 3 首阶段只做到 **Agent-aware routing hint**，不一步到位改成完整 agent-level runtime ownership：
- runtime 继续在 **Node 维度** 记录 owner / handoff / health 主体
- `target_agent_id` 先作为 payload hint 传给 adapter
- handoff 记录默认仍保留 `source_node_id` / `target_node_id`
- 是否扩展为 `source_agent_id` / `target_agent_id` 级可观测性，放到后续增强阶段再做

这样可以在保持向后兼容的前提下完成 Agent 维度编排 MVP。

### 6.3.2 Workflow execution owner

Phase 5 MVP 明确采用以下边界：
- runtime **保留最小 workflow state machine**，负责模板 CRUD、activate/deprecate、instantiate 与实例状态持久化
- runtime **不负责复杂自动编排推理**，也不在 Stage 3 MVP 中引入完整 BPMN/多分支执行引擎
- 画布“部署”生成的 WorkflowTemplate 由 runtime 保存；真正的边执行仍以现有 task dispatch / handoff 机制为基础逐步增强
- 因此 Stage 3 的第一阶段目标是 **agent-aware workflow definition + persistence + dispatch hinting**，不是一次性完成完整 workflow engine 重写

这意味着：
- `/workflows` 在 Phase 5 继续保留，不作为 Stage 2 删除对象
- `internal/workflow` 中与模板/实例生命周期直接相关的最小状态机能力暂时保留
- 真正的复杂 edge execution / capability routing engine，如有需要，放到后续增强阶段单列实现

### 6.3.3 `target_agent_id` 失效与 fallback 规则

`target_agent_id` 在 Phase 5 MVP 中是 **best-effort routing hint**，需定义失败语义：

- **unknown agent**：adapter 返回明确 rejection，runtime 记录可诊断错误
- **offline agent**：adapter 可返回 unavailable，并按模板/调用配置决定 fail-fast 或 fallback
- **stale saved reference**：已保存模板引用的 agent 后续不再由 node 报告时，部署前校验给出 warning，执行时按 fail-fast / fallback 规则处理
- **adapter ignores hint**：若 adapter 未实现 agent 级路由，则必须回退为 node-level routing，并在结果/日志中标记为 downgraded path

Phase 5 MVP 默认策略：
- 未指定 `target_agent_id`：保持现有 node-level 兼容行为
- 指定但无效：默认 fail-fast，并给出明确错误
- 是否允许 capability-based fallback，由后续增强阶段细化

### 6.4 三个 Tab

**Canvas（画布）**
- 从左侧 Agent 面板拖拽 Agent 到画布
- Agent 按所属 Node 分组展示
- 拖拽连线定义 Agent 间协作关系
- 双击连线编辑属性：触发条件、交接模式、目标 Node + Agent、审批要求
- 一键"部署"生成 WorkflowTemplate 写入 StateStore
- 实时显示 Agent 在线状态（绿/黄/红）

**Workflows（模板管理）**
- 已有工作流模板列表（从 StateStore 读取）
- 激活 / 停用 / 编辑模板
- 实例执行历史
- 从模板复制创建新模板
- 导入 / 导出模板 JSON

**Agent Hub（接入中心）**
- 已接入 Node 列表，展开查看内部分析 Agent
- 每个 Agent 的能力卡片（名称、描述、能力标签、在线状态）
- "添加新 Agent"向导（基于 Stage 1 输出的通用接入清单）
- 配置 Adapter 参数（URL、Token）
- "测试连接"按钮（调用 ProbeHealth）

### 6.5 技术选型

- **前端**：React 18 + TypeScript + Vite，React Flow（画布库）
- **后端**：优先复用现有 runtime REST API；如 Agent Hub 配置面需要新的 adapter config surface，可在 runtime 内增量补充
- **部署**：前端构建产物嵌入 runtime 二进制（替换现有 `dashboard.html` 的静态嵌入方式）

### 6.6 Dashboard 升级

移除 `ECD_DEV_DASHBOARD` 环境变量门禁。Dashboard 从"开发辅助工具"升级为 Phase 5 正式产品功能，默认启用。

但默认启用不是单纯去门禁，必须同时满足：
- Dashboard 至少具备基础访问控制，不默认暴露敏感配置操作给匿名访问者
- Agent Hub 中的 Adapter 参数（尤其 Token）必须做脱敏展示
- 配置写入类操作（新增 Agent、更新 adapter 参数、测试连接）必须被视为受控操作
- Agent 健康展示需明确区分“runtime authoritative”与“adapter-reported hint”

## 七、验收标准

### Stage 1 验收
- [ ] nanobot 作为 Node 在 runtime 注册成功
- [ ] 通过 ec-framework 入口向 nanobot 提交任务并收到完整回执
- [ ] 健康检查可查询 nanobot 状态
- [ ] 当 nanobot 不支持硬取消时，runtime 能正确处理 `CancelTask` 的 best-effort 结果
- [ ] 在无持续事件流条件下，runtime 仍可通过 callback 完成结果闭环
- [ ] 输出 Adapter Contract v2 增补提案
- [ ] 输出通用 Agent 接入清单文档

### Stage 2 验收
- [ ] Watchdog 作为独立 nanobot Agent 运行
- [ ] 定时巡检能检测到所有注册 Node 的健康状态
- [ ] 异常诊断结果自动创建 GovernanceRecord + AuditEvent
- [ ] runtime 中内嵌 watchdog / refinement / curator 决策逻辑已移除
- [ ] 若保留 `/workflows`、`/admissions`、`/meta-members` 作为产品 API，其行为与编排器依赖保持兼容
- [ ] 外部 Watchdog 不可用时，runtime 可显式暴露降级状态
- [ ] Go 全量测试通过

### Stage 3 验收
- [ ] 编排器画布可拖拽 Agent 并连线
- [ ] `/nodes` 或等价接口可返回 Node 下的 Agent 列表
- [ ] `target_agent_id` 可从画布配置透传到 adapter payload
- [ ] 未指定 `target_agent_id` 时，旧 node-only 路径保持兼容
- [ ] 部署的工作流模板可被 runtime 正确保存与实例化，且 `target_agent_id` 可作为 dispatch hint 透传给 adapter
- [ ] Agent Hub 中可查看所有已接入 Agent 及其能力
- [ ] "添加新 Agent"向导可用（以 nanobot 为例验证）
- [ ] Dashboard 默认启用，移除 ECD_DEV_DASHBOARD 门禁
- [ ] Go 全量测试通过 + TypeScript 全量测试通过

### 6.7 插件备选库

编排器 Agent Hub 的配套产物。维护一份已验证可接入的 Agent 清单，需要时可快速启用：

- **nanobot**：已验证接入（Go Adapter 就绪）
- **edict**：已验证可接入（文档级接入指南）
- 归档更多参考项目（zeroclaw 等），评估其接入可行性

清单格式：Agent 名称、技术栈、API 面、适配要点、推荐部署方式。

## 八、风险

| 风险 | 级别 | 缓解 |
|------|------|------|
| Watchdog 自身故障 | 中 | runtime Adapter ProbeHealth 检测 Watchdog 不可用 → 通知用户 |
| nanobot CancelTask 缺失 | 低 | Contract v2 接受 best-effort 语义 |
| 编排器复杂度过高 | 中 | 三个 Tab 各司其职，不追求企业级 BPMN 功能 |
| 删除内嵌模块引入回归 | 中 | 全量测试覆盖，合约类型保留兼容字段 |
