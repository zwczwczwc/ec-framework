# ec-framework 文档导航

## 文档分层

```
docs/
├── index.md                          # 本文档 - 导航入口
├── Agent联邦架构文档总领.md           # 架构全景总览
├── standards/                        # 标准层 - 抽象语义与协议约束
│   ├── 00-overview.md                # 标准总览
│   ├── 01-core-model.md             # 核心概念模型
│   ├── 02-entry-interaction.md      # 入口与交互标准
│   ├── 03-organization-runtime.md   # 组织与运行时实体
│   ├── 04-communication-task.md     # 通信与任务协议
│   ├── 05-orchestration-governance.md # 编排与治理
│   ├── 06-lifecycle-health.md       # 生命周期与健康
│   ├── 07-capabilities-install.md   # 能力与安装标准
│   ├── 08-observability-security.md # 可观测性与安全
│   └── 09-evolution-roadmap.md      # 标准演进路线图
├── design/                           # 设计层 - ec-framework 的产品落地方案
│   ├── 00-overview.md               # 产品总览
│   ├── 01-architecture.md           # 系统架构
│   ├── 02-entry-layer.md            # 入口层设计
│   ├── 03-runtime-core.md           # 运行时核心设计
│   ├── 04-adapter-layer.md          # Adapter 层设计
│   ├── 05-package-install.md        # Package 与安装系统
│   ├── 06-collaboration-flow.md     # 主动工作与协作流
│   ├── 07-control-plane.md          # 控制面与管理平台
│   ├── 08-mvp-planning.md           # MVP 与阶段规划
│   └── 09-implementation-plan.md    # 产品实施计划（历史基线）
├── constraints/                      # 约束层
│   ├── 01-tech-stack.md             # 技术选型冻结
│   └── 02-deployment-constraints.md # 部署约束冻结
├── plans/                            # 计划层
│   ├── implementation-plan.md       # 当前执行计划（历史基线，Phase 1.5-4 已完成）
│   ├── mvp-progress.md              # MVP 进度追踪（最新状态入口）
│   ├── post-mvp-roadmap.md          # 后续路线图与任务拆解（含 Phase 4 完成记录）
│   └── phase-1.5-task-breakdown.md  # Phase 1.5 任务拆解（已完成，历史参考）
├── reports/                          # 报告层
│   └── code-review-findings.md      # 第三方代码评审发现
├── onboarding/                       # 接入与运行手册
│   ├── personal-local-federation-runbook.md   # 个人本地多机联邦运行手册
│   ├── agent-bootstrap-deployment-guide.md    # Agent 自动部署与启动指引
│   ├── agent-federation-onboarding-guide.md   # Agent 自动接入联邦系统指引
│   ├── phase-one-local-federation-readiness.md # 阶段一本地联邦就绪度评估
│   ├── phase-one-dual-mode-samples.md         # 阶段一样例与验证资产
│   ├── validation-records.md                  # 阶段一验证记录与已知限制
│   └── examples/                              # HTTP 请求示例
│       └── http-requests.md                   # 完整 API 请求示例集合
├── test-resources/                   # 测试资源
│   ├── 01-hermes-deployment.md       # Hermes 部署说明
│   ├── 02-openclaw-deployment.md     # OpenClaw 部署说明
│   ├── 03-runtime-runbook.md         # Runtime MVP 本地运行手册
│   └── 04-node-onboarding-manual.md  # 节点接入操作手册
└── superpowers/                      # Phase 4 生成物（归档）
    ├── plans/2026-04-29-phase4-active-evolution.md  # TDD 实施计划（已完成）
    └── specs/2026-04-29-phase4-active-evolution-design.md  # Phase 4 设计规格
```

## 当前文档角色

- `../README.md`：**用户和 Agent 的首要入口**。包含部署方式（Tier 1/2）、完整 API 参考、Agent 接入指南。环境安装与部署请优先参考 README.md。
- `design/`：定义架构边界、阶段划分与产品落地方向。Phase 1.5-4 均已交付。
- `plans/mvp-progress.md`：当前状态快照、里程碑完成度。**最新工程状态入口**。
- `plans/post-mvp-roadmap.md`：Phase 1.5-4 的完整任务拆解、验收记录与设计原则审查结果。
- `plans/implementation-plan.md`：历史执行计划，Phase 1.5-4 已全部完成。保留为基线参考。
- `plans/phase-1.5-task-breakdown.md`：Phase 1.5 任务拆解，已完成。保留为历史参考。
- `reports/code-review-findings.md`：合并/发布审查门禁依据，CRITICAL/HIGH 问题已全部关闭。
- `superpowers/`：Phase 4 实施期间 AI 生成的规划/设计产物，已完成实施。归档参考。

## 阅读路径

### 部署与使用（用户入口）

> **优先参考 [README.md](../README.md)**。README.md 是部署、API 参考和 Agent 接入的首要入口。

1. [README.md](../README.md) - **首要入口**：双模式部署、完整 API、Agent 接入指南
2. [运行手册](onboarding/personal-local-federation-runbook.md) - 双模式运行细节、验收清单、故障排查

### 快速理解架构

1. [Agent 联邦架构文档总领](Agent联邦架构文档总领.md) - 全景总览
2. [标准总览](standards/00-overview.md) - 抽象概念与协议
3. [产品总览](design/00-overview.md) - ec-framework 落地方案
4. [系统架构](design/01-architecture.md) - 具体系统设计

### 当前工程状态

1. [MVP 进度](plans/mvp-progress.md) - 最新工程状态，Phase 1.5-4 全部完成
2. [Post-MVP 路线图](plans/post-mvp-roadmap.md) - 全部 Phase 任务拆解与验收记录
3. [代码评审报告](reports/code-review-findings.md) - CRITICAL/HIGH 已全部关闭

## 阶段一 Quickstart 推荐阅读路径

如果目标是”尽快体验一次最小闭环，不先部署 PostgreSQL”，建议按以下顺序阅读：

1. `docs/onboarding/phase-one-local-federation-readiness.md`
2. `docs/onboarding/personal-local-federation-runbook.md`
3. `docs/onboarding/phase-one-dual-mode-samples.md`
4. `docs/onboarding/examples/http-requests.md`
5. `docs/onboarding/agent-federation-onboarding-guide.md`

配置样例：`deploy/env-examples/quickstart.env`
验证脚本：`scripts/smoke-test.sh`

## 阶段一 Stable Self-Host 推荐阅读路径

如果目标是”把个人联邦稳定运行在自己可控的机器上”，建议按以下顺序阅读：

1. `docs/onboarding/phase-one-local-federation-readiness.md`
2. `docs/onboarding/personal-local-federation-runbook.md`
3. `docs/onboarding/phase-one-dual-mode-samples.md`
4. `docs/onboarding/examples/http-requests.md`
5. `docs/onboarding/agent-bootstrap-deployment-guide.md`
6. `docs/onboarding/agent-federation-onboarding-guide.md`
7. `docs/plans/production-optimization-roadmap.md`

配置样例：`deploy/env-examples/stable-selfhost.env`

## 阶段二多租户联网准备阅读路径

如果目标是“评估何时进入多租户联网联邦”，建议按以下顺序阅读：

1. `docs/federation-platform/multi-tenant-federation-boundaries.md`
2. `docs/federation-platform/multi-tenant-trust-and-admission-design.md`
3. `docs/federation-platform/multi-tenant-closure-and-delivery-semantics.md`
4. `docs/federation-platform/multi-tenant-nfr-baseline.md`
5. `docs/plans/production-optimization-roadmap.md`

### 按开发主题查找

| 开发主题 | 标准层 | 设计层 |
|---------|--------|--------|
| Entry 层 | [入口与交互标准](standards/02-entry-interaction.md) | [入口层设计](design/02-entry-layer.md) |
| Runtime 核心 | [组织与运行时实体](standards/03-organization-runtime.md) + [通信与任务协议](standards/04-communication-task.md) | [运行时核心设计](design/03-runtime-core.md) |
| Adapter 层 | [通信与任务协议](standards/04-communication-task.md) | [Adapter 层设计](design/04-adapter-layer.md) |
| 安装系统 | [能力与安装标准](standards/07-capabilities-install.md) | [Package 与安装](design/05-package-install.md) |
| 协作流 | [编排与治理](standards/05-orchestration-governance.md) | [协作流](design/06-collaboration-flow.md) |
| 控制平面 | [可观测性与安全](standards/08-observability-security.md) | [控制面与管理平台](design/07-control-plane.md) |
| 主动进化 | [标准演进路线图](standards/09-evolution-roadmap.md) | [Phase 4 设计规格](superpowers/specs/2026-04-29-phase4-active-evolution-design.md) |

## 归档说明

- `archive/` 下所有内容仅作历史参考
- 开发、设计、评审应以 `docs/` 下文件为准
- 历史工具产物（如 `archive/superpowers-docs/`）不作为现行来源
- `superpowers/` 下内容为 Phase 4 实施期间生成的产物，已完成实施。保留为归档参考，不作为现行设计来源
