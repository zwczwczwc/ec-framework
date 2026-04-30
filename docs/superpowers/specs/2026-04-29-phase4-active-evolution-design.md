# Phase 4: Active Evolution — 设计规格

> 日期：2026-04-29
> 状态：Draft
> 前置：Phase 3（Full Control Plane）已完成，Phase 3.5（PostgreSQL Integration & Hardening）进行中
> 对应任务：#17 规划主动进化平台能力

## 一、概述

Phase 4 将 ec-framework 从"人工治理的静态控制面"推向"元成员自治的主动进化平台"。核心变化是引入三个元成员（Meta-Member）——Watchdog、Curator、Architect——分别管辖联邦的健康自治、资产准入和工作流编排三个正交维度。

### 核心原则

1. **元成员是 Agent，不是平台功能** — 每个元成员通过标准 Adapter 接入联邦，与普通 Agent 同级但拥有特殊治理权限角色。
2. **治理管道复用** — 所有元成员动作走标准 proposal → approval → execution 管道，审计日志天然完整。
3. **可插拔** — 每个元成员可独立启停、可替换实现、可配置策略。
4. **人工权限最高** — 元成员的自治动作是推荐草案，人类可以确认、修改或否决。
5. **渐进交付** — 五个子阶段依次推进，每阶段交付独立可用的价值。

## 二、元成员体系

### 2.1 角色定义

| 元成员 | 管辖维度 | 核心职责 | 对应现有能力 |
|--------|----------|----------|-------------|
| Watchdog | 健康与自治 | 节点健康监控、故障检测、自动恢复、自治治理动作 | health / lifecycle / governance hooks |
| Curator | 发现与准入 | 外部 Agent 发现、准入评估、Adapter 生成草稿、资产版本管理 | install / adapters / department package |
| Architect | 编排与进化 | 工作流模板管理、能力匹配、自动提炼、编排策略优化 | handoff / resolver / dispatch |

### 2.2 为什么不设独立 Auditor

审计是平台内建能力而非角色职责：
- `audit_events` 表和 `AuditPersistHooks` 已是标准管道
- 所有元成员动作自动写审计记录
- 审计应该是约束而非角色——任何角色都受审计约束
- 独立 Auditor 会与 Watchdog 的异常检测职责重叠，增加元成员间通信复杂度

### 2.3 元成员与联邦的关系

```
┌─────────────────────────────────────────────────┐
│                 Meta-Member Layer                │
│                                                  │
│   ┌───────────┐ ┌───────────┐ ┌───────────────┐ │
│   │  Watchdog  │ │  Curator  │ │   Architect   │ │
│   │ (health &  │ │ (discover │ │ (workflow &   │ │
│   │  healing)  │ │  & admit) │ │  orchestrate) │ │
│   └─────┬─────┘ └─────┬─────┘ └───────┬───────┘ │
│         │              │               │          │
│         └──────────────┼───────────────┘          │
│                        │                          │
│            ┌───────────▼───────────┐              │
│            │  Governance Pipeline  │              │
│            │  proposal→approval→   │              │
│            │  execution→audit      │              │
│            └───────────┬───────────┘              │
└────────────────────────┼──────────────────────────┘
                         │
┌────────────────────────┼──────────────────────────┐
│                 Federation Layer                   │
│                        │                          │
│   ┌────────┐ ┌────────▼┐ ┌────────┐ ┌────────┐  │
│   │ Hermes │ │ OpenClaw│ │ Bridge │ │ Agent-N│  │
│   └────────┘ └─────────┘ └────────┘ └────────┘  │
│                                                    │
│   Runtime Core: registry / dispatch / handoff      │
└────────────────────────────────────────────────────┘
```

### 2.4 可插拔机制

每个元成员通过标准 Adapter 接入平台：
- **Adapter 接口** — 复用现有 7 方法契约（Describe/SubmitTask/SubmitHandoff/CancelTask/ProbeHealth/SubscribeEvents/ConsumeEvent）
- **权限角色** — 每个元成员有独立的 governance role，限定可执行的治理动作范围
- **策略配置** — 自动审批策略、扫描频率、编排偏好等可独立配置
- **独立启停** — 元成员可以按需启停，不影响联邦运行时核心

## 三、Watchdog — 运行时守护

### 3.1 职责范围

- 节点健康持续监控（心跳超时检测、健康状态变更监听）
- 故障检测与根因分析（区分节点掉线、服务异常、网络分区）
- 自治治理动作执行（drain / isolate / replace / reroute）
- 策略驱动的自动审批（可配置策略范围与动作阈值）
- 任务重路由与故障恢复（受影响任务自动重新派发到健康节点）

### 3.2 治理管道交互

Watchdog 通过标准治理管道执行自治动作，走三条路径：

1. **Proposal** — Watchdog 检测到异常后，通过 `POST /governance/records` 创建治理提案
2. **Approval** — 根据策略配置决定审批路径：
   - **标准路径**：低风险动作（drain）→ 策略自动审批 → 执行
   - **确认路径**：高风险动作（replace / force leave）→ 需人工确认 → 执行
   - **紧急路径**：节点完全失联且影响级联故障 → 自动执行 → 事后 30 分钟内补提治理记录和审计
3. **Execution** — 审批通过后执行治理动作，调用 `POST /nodes/{id}/drain|replace|leave` 等 API
4. **Audit** — 所有动作自动写审计记录（紧急路径的审计记录标记 `emergency=true`）

紧急路径的触发条件由 `emergency_actions` 策略配置控制，默认关闭，需显式启用。

### 3.3 策略配置模型

```json
{
  "watchdog": {
    "health_check_interval": "30s",
    "heartbeat_timeout": "90s",
    "auto_approve": {
      "drain": true,
      "isolate": true,
      "replace": false,
      "force_leave": false
    },
    "emergency_actions": {
      "node_unresponsive": "isolate",
      "cascade_failure_threshold": 3
    },
    "reroute_policy": "capability_fallback"
  }
}
```

### 3.4 与现有架构的增量

| 新增 | 复用 |
|------|------|
| Watchdog Agent 实现 | health / lifecycle 模块 |
| 健康监控策略引擎 | governance hooks 管道 |
| 自治动作决策逻辑 | audit 持久化管道 |
| 快速通道（紧急动作） | 7 方法 Adapter 契约 |

## 四、Architect — 工作流与能力编排

### 4.1 核心概念

**Agent Workflow** 是 Handoff 的上层抽象：
- 底层：工作流实例化后，每一步交接走标准 Handoff 管道
- 上层：增加模板定义、实例化、版本管理、能力匹配等机制
- 类比：skill 是人类工作流的总结，Agent Workflow 是 Agent 协作流的总结

### 4.2 工作流模板定义

```json
{
  "workflow_template": {
    "name": "code-review-pipeline",
    "version": "1.0.0",
    "description": "代码审查与自动修复流水线",
    "steps": [
      {
        "id": "step-1",
        "name": "代码生成",
        "capability_required": "code_generation",
        "preferred_agent": "hermes",
        "fallback_strategy": "capability_match",
        "input_mapping": {"task.prompt": "step.prompt"},
        "output_mapping": {"step.result": "next.code_input"}
      },
      {
        "id": "step-2",
        "name": "代码审查",
        "capability_required": "code_review",
        "preferred_agent": null,
        "fallback_strategy": "capability_match",
        "input_mapping": {"prev.code_input": "step.code"},
        "output_mapping": {"step.result": "next.review_result"}
      }
    ],
    "error_handling": {
      "on_step_failure": "retry_with_fallback",
      "max_retries": 2,
      "on_workflow_failure": "notify_human"
    }
  }
}
```

### 4.3 Agent 分配策略

混合模式——"首选 Agent + 能力 fallback"：

1. 模板中可指定 `preferred_agent`（绑定具体 Agent）或留空（纯能力匹配）
2. 实例化时优先使用 preferred_agent，若不可用则走 resolver 按能力需求发现替代
3. `fallback_strategy` 控制回退行为：`capability_match`（按能力匹配）、`manual`（需人工指定）、`fail`（直接失败）
4. Architect 可以根据运行数据建议更新 preferred_agent

### 4.4 工作流实例化流程

```
工作流模板 ──→ 实例化请求 ──→ 步骤展开
                                │
                    ┌───────────▼───────────┐
                    │ Step 1: 能力匹配       │
                    │ preferred_agent 可用？  │
                    │   是 → 绑定 Agent      │
                    │   否 → resolver 发现   │
                    └───────────┬───────────┘
                                │
                    ┌───────────▼───────────┐
                    │ 提交任务到 Runtime     │
                    │ 走标准 Ingress 管道    │
                    └───────────┬───────────┘
                                │
                    ┌───────────▼───────────┐
                    │ 任务完成后触发 Handoff  │
                    │ 携带 output_mapping    │
                    │ 进入 Step 2            │
                    └───────────────────────┘
```

### 4.5 自动提炼机制

Architect 从运行数据中提炼工作流：

1. **模式识别** — 统计 Handoff 链路出现频率，识别反复出现的 Agent 协作模式
2. **聚类分析** — 将相似的链路按任务类型、能力需求、成功率聚类
3. **草案生成** — 高频 + 高成功率的链路自动生成工作流模板草案
4. **人工确认** — Architect 通过治理管道提交草案，人类审批后成为正式模板
5. **持续优化** — 基于运行数据建议模板优化（调整步骤、更换首选 Agent）

提炼阈值配置：
```json
{
  "architect": {
    "refinement": {
      "min_occurrences": 10,
      "min_success_rate": 0.85,
      "clustering_similarity": 0.8,
      "auto_propose": true,
      "require_human_approval": true
    }
  }
}
```

### 4.6 人工可视化编排

在现有 Dashboard 扩展 Workflow Tab：
- 拖拽式步骤编排（Agent 节点 + 连线）
- 步骤属性编辑（能力需求、首选 Agent、fallback 策略、输入输出映射）
- 提炼草案查看与编辑（Architect 提议的模板可在 UI 中修改）
- 工作流版本管理（查看历史版本、回滚）
- 实例监控（查看正在执行的工作流实例状态）

## 五、Curator — 资产生命周期管理

### 5.1 职责范围

- 外部 Agent 发现（GitHub 扫描、配置源订阅）
- 准入评估（协议兼容性、安全性、质量评分）
- Adapter 生成草稿（分析目标 Agent API/协议）
- 准入报告生成，人类审批后注册上线
- 资产版本管理与兼容性维护

### 5.2 anything-agent 接入流程

```
发现 ──→ 评估 ──→ 适配 ──→ 审批 ──→ 注册 ──→ 上线
 │        │        │        │        │        │
GitHub    协议     Adapter  治理     Adapter  Handoff
扫描      兼容性   代码     管道     注册     可用
          安全性   草稿     审批
          质量评   人类
          分       审核
```

阶段详情：

1. **发现** — Curator 定期扫描配置的 GitHub 源，识别新 Agent 或 Agent 框架更新
2. **评估** — 生成准入报告：协议类型、API 端点、认证方式、安全风险、与现有联邦的兼容性
3. **适配** — 自动分析目标 Agent 的 API/协议，生成 Adapter 代码草稿（4.4 阶段人类审核，4.5 阶段全自动）
4. **审批** — 通过治理管道提交准入提案，人类审核 Adapter 代码和准入报告后批准
5. **注册** — 注册新 Agent 节点、部署 Adapter、配置路由规则
6. **上线** — Agent 进入联邦，可被 dispatch 和 handoff 调用

### 5.3 准入评估模型

```json
{
  "admission_report": {
    "agent_name": "example-agent",
    "source": "github.com/example/agent",
    "discovered_at": "2026-04-29T10:00:00Z",
    "compatibility": {
      "protocol": "REST",
      "auth_type": "bearer_token",
      "api_endpoints": ["/tasks", "/health", "/cancel"],
      "adapter_complexity": "low"
    },
    "security": {
      "data_exposure_risk": "low",
      "auth_requirements": "token-based",
      "network_access": "outbound-only"
    },
    "quality": {
      "github_stars": 500,
      "last_updated": "2026-04-25",
      "test_coverage": "reported 80%+",
      "community_activity": "active"
    },
    "recommendation": "admit",
    "recommended_adapter_type": "rest_adapter",
    "estimated_integration_effort": "low"
  }
}
```

## 六、渐进路径

### 6.1 阶段总览

| 阶段 | 名称 | 方向 | 交付价值 |
|------|------|------|----------|
| 4.1 | Watchdog MVP | 自治守护 | 节点故障自动恢复 |
| 4.2 | Architect 工作流基线 | 编排能力 | 人工可视化编排 + 工作流定义执行 |
| 4.3 | Architect 自动提炼 | 编排进化 | 从运行数据自动提炼工作流草案 |
| 4.4 | Curator 资产发现 | 生态扩展 | anything-agent 发现 + 人工审批接入 |
| 4.5 | Curator 自动适配 | 生态成熟 | 全自动 Agent 接入（远期） |

### 6.2 依赖关系

```
Phase 3.5 ──→ 4.1 ──→ 4.2 ──→ 4.3 ──→ 4.4 ──→ 4.5
(收口)      Watchdog  Workflow  Auto-   Curator  Auto-
            MVP       Baseline  Refine  Discover Adapt
```

- Watchdog 是 Architect 工作流执行可靠性的前提（故障自动恢复保障工作流不中断）
- Architect 的能力匹配是 Curator 评估新 Agent 价值的依据
- Curator 的资产发现反过来扩展 Architect 可编排的 Agent 池

### 6.3 进入条件

- Phase 3.5（PostgreSQL Integration & Hardening）已完成
- 测试覆盖率回升至 80% 以上
- OpenClaw 适配器问题已有明确解决方案
- 所有代码变更已提交

## 七、新增契约与数据模型

### 7.1 元成员注册

扩展 `NodeRecord` 的 `Capabilities` 以标识元成员角色：

```go
type MetaMemberRole string

const (
    MetaMemberWatchdog  MetaMemberRole = "watchdog"
    MetaMemberCurator   MetaMemberRole = "curator"
    MetaMemberArchitect MetaMemberRole = "architect"
)
```

元成员注册时在 Capabilities 中声明 `meta_member_role`，平台据此分配治理权限。

### 7.2 工作流模板 CRD

```go
type WorkflowTemplate struct {
    ID          string
    Name        string
    Version     string
    Description string
    Steps       []WorkflowStep
    ErrorHandling WorkflowErrorHandling
    CreatedBy   string    // "human" | "architect_refined"
    Status      string    // "draft" | "active" | "deprecated"
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

type WorkflowStep struct {
    ID               string
    Name             string
    CapabilityRequired string
    PreferredAgent   *string   // nil = 纯能力匹配
    FallbackStrategy string    // "capability_match" | "manual" | "fail"
    InputMapping     map[string]string
    OutputMapping    map[string]string
}

type WorkflowErrorHandling struct {
    OnStepFailure     string // "retry_with_fallback" | "fail_workflow" | "notify_human"
    MaxRetries        int
    OnWorkflowFailure string // "notify_human" | "rollback" | "ignore"
}
```

### 7.3 工作流实例

```go
type WorkflowInstance struct {
    ID           string
    TemplateID   string
    TemplateVer  string
    Status       string   // "running" | "completed" | "failed" | "cancelled"
    CurrentStep  int
    StepResults  []WorkflowStepResult
    TaskID       string   // 关联的 RuntimeTask ID
    CreatedAt    time.Time
    CompletedAt  *time.Time
}

type WorkflowStepResult struct {
    StepID    string
    AgentID   string
    TaskID    string
    Status    string
    Output    map[string]any
    StartedAt time.Time
    EndedAt   *time.Time
}
```

### 7.4 准入报告

```go
type CompatibilityAssessment struct {
    Protocol          string   // "REST" | "WebSocket" | "gRPC" | "CLI"
    AuthType          string   // "bearer_token" | "api_key" | "none" | "custom"
    APIEndpoints      []string // 可识别的 API 端点列表
    AdapterComplexity string   // "low" | "medium" | "high"
}

type SecurityAssessment struct {
    DataExposureRisk  string   // "low" | "medium" | "high"
    AuthRequirements  string   // 认证要求描述
    NetworkAccess     string   // "outbound-only" | "bidirectional" | "inbound-required"
}

type QualityAssessment struct {
    GitHubStars       int
    LastUpdated       string   // ISO 8601
    TestCoverage      string   // "reported X%" | "unknown"
    CommunityActivity string   // "active" | "moderate" | "inactive"
}

type AdmissionReport struct {
    ID              string
    AgentName       string
    Source          string
    Compatibility   CompatibilityAssessment
    Security        SecurityAssessment
    Quality         QualityAssessment
    Recommendation  string   // "admit" | "deny" | "needs_review"
    AdapterDraft    *string  // 生成的 Adapter 代码草稿路径
    ReviewedBy      *string  // 人工审批人
    Status          string   // "pending" | "approved" | "rejected"
    CreatedAt       time.Time
}
```

### 7.5 数据库新增表

```sql
-- 工作流模板
CREATE TABLE workflow_templates (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(128) NOT NULL,
    version VARCHAR(32) NOT NULL,
    description TEXT,
    steps JSONB NOT NULL,
    error_handling JSONB,
    created_by VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'draft',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(name, version)
);

-- 工作流实例
CREATE TABLE workflow_instances (
    id VARCHAR(64) PRIMARY KEY,
    template_id VARCHAR(64) NOT NULL REFERENCES workflow_templates(id),
    template_version VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'running',
    current_step INT NOT NULL DEFAULT 0,
    step_results JSONB,
    task_id VARCHAR(64),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMP
);

-- 准入报告
CREATE TABLE admission_reports (
    id VARCHAR(64) PRIMARY KEY,
    agent_name VARCHAR(128) NOT NULL,
    source TEXT NOT NULL,
    compatibility JSONB,
    security JSONB,
    quality JSONB,
    recommendation VARCHAR(32),
    adapter_draft_path TEXT,
    reviewed_by VARCHAR(64),
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

## 八、API 新增端点

### 8.1 工作流管理

| 路由 | 方法 | 用途 |
|------|------|------|
| `/workflows` | POST | 创建工作流模板 |
| `/workflows` | GET | 列出工作流模板（支持 ?status= 过滤） |
| `/workflows/{id}` | GET | 获取工作流模板详情 |
| `/workflows/{id}` | PUT | 更新工作流模板 |
| `/workflows/{id}/instantiate` | POST | 实例化工作流 |
| `/workflows/instances` | GET | 列出工作流实例 |
| `/workflows/instances/{id}` | GET | 获取工作流实例状态 |

### 8.2 准入管理

| 路由 | 方法 | 用途 |
|------|------|------|
| `/admissions` | GET | 列出准入报告 |
| `/admissions/{id}` | GET | 获取准入报告详情 |
| `/admissions/{id}/approve` | POST | 批准准入（注册 Agent） |
| `/admissions/{id}/reject` | POST | 拒绝准入 |

### 8.3 元成员配置

| 路由 | 方法 | 用途 |
|------|------|------|
| `/meta-members` | GET | 列出元成员状态 |
| `/meta-members/{role}/config` | GET | 获取元成员策略配置 |
| `/meta-members/{role}/config` | PUT | 更新元成员策略配置 |

## 九、风险与缓解

| 风险 | 级别 | 缓解策略 |
|------|------|----------|
| Watchdog 自治动作误触发 | 高 | 策略分级：低风险自动审批、高风险人工确认；紧急动作事后补审 |
| 工作流实例化后 Agent 不可用 | 中 | "首选 Agent + 能力 fallback" 混合分配；Watchdog 保障故障恢复 |
| Curator 自动适配生成错误的 Adapter | 高 | 4.4 阶段人工审核 Adapter 代码；4.5 阶段仅首次自动接入需人类确认 |
| 元成员成为单点故障 | 中 | 元成员可独立启停；平台核心不依赖元成员在线 |
| 工作流提炼噪声过高 | 中 | 配置合理的出现频率和成功率阈值；人工审批过滤 |
| 准入安全风险 | 高 | 准入报告必须包含安全评估；高风险 Agent 必须人工审批 |

## 十、与现有架构的一致性

### 10.1 不破坏的约束

- Hermes 不是平台本体 — 元成员通过 Adapter 接入，与 Hermes 同级
- Dashboard 不是 MVP 前提 — 元成员可通过 API 独立工作，Dashboard 只是辅助
- 治理管道复用 — 不新建独立决策机制
- 7 方法 Adapter 契约 — 元成员复用标准接口

### 10.2 渐进扩展的边界

- StateStore 接口扩展（新增 workflow_templates / workflow_instances / admission_reports 表）
- contracts 层新增 workflow / admission 子包
- governance 角色扩展（新增 meta_member_role 字段）
- Dashboard 新增 Workflow / Admissions Tab
