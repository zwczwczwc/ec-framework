# 阶段一本地联邦就绪度评估

> **环境安装与部署请参考 [README.md](../../README.md)**。本文档评估阶段一发布就绪度，并跟踪缺口收口进度。

## 一、结论摘要

当前 `ec-framework` 不应再只用单一口径描述阶段一就绪度。

更准确的判断是：

- **Quickstart Ready** 应回答“新用户能否不依赖 PostgreSQL 先跑通一次最小闭环”
- **Stable Self-Host Ready** 应回答“个人用户能否把系统作为较稳定的长期自用联邦基线”

因此当前状态应表述为：

> 阶段一语义骨架已成立，双模式方向在架构上成立，但 Quickstart 与 Stable Self-Host 需要分别验证与收口。

## 二、Quickstart Ready 判断

如果满足以下条件，则可以认为阶段一已经达到 Quickstart Ready：

- memory backend 可显式选择
- Runtime 可正常启动
- 至少一个节点可 join
- `/nodes/agents` 与 `/nodes/agents/discovery` 可验证
- `/dispatch/{taskId}` 与 callback closure 可验证
- 文档明确说明重启后状态丢失属于预期

当前判断：**Quickstart 已正式验证通过**。

- 2026-04-30 memory 模式最小闭环验证完成，全部 9 步通过（见 `validation-records.md` 第一节）
- smoke-test.sh 可半自动验证
- README.md Tier 1 提供了完整复制-粘贴式体验流程

## 三、Stable Self-Host Ready 判断

如果满足以下条件，则可以认为阶段一已经达到 Stable Self-Host Ready：

- postgres backend 可显式选择
- Runtime 与 PostgreSQL 可重复部署
- 双机闭环可稳定跑通
- 关键状态可查询
- 重启后基础状态保留符合预期
- 文档明确其为长期自用推荐路径

当前判断：**Stable Self-Host 已正式验证通过**。

- 2026-04-30 postgres 模式验证完成，全部 13 步通过（见 `validation-records.md` 第二节）
- README.md Tier 2 提供了完整设置流程与推荐拓扑
- Docker Compose 一键部署可用

## 四、当前缺口

缺口收口进度（截至 2026-04-30）：

| 缺口 | 状态 | 收口证据 |
|------|------|---------|
| Quickstart(memory) 路径未正式验证 | **已收口** | `validation-records.md` 记录了完整闭环验证 |
| 文档偏单路径表达 | **已收口** | README.md 已重写为双模式入口；runbook/readiness/samples 均已双模式化 |
| Quickstart 最小样例资产不足 | **已收口** | `deploy/env-examples/quickstart.env`、`examples/http-requests.md`、`smoke-test.sh` 均已提供 |
| Stable Self-Host 开源用户友好化不够 | **已收口** | README.md Tier 2 提供了完整的复制-粘贴式启动流程 |
| checklist / smoke 验收路径未完全固定 | **已收口** | `scripts/smoke-test.sh` 已提供；runbook 第七、八章 checklist 均完备 |
| dashboard 仍更像 inspection surface | **仍为缺口** | 尚未建设为更强的个人 control plane（属阶段二问题）

## 五、建议收口顺序（已完成）

1. [x] 验证 Quickstart(memory) 最小闭环是否真实跑通 -- 2026-04-30 通过
2. [x] 固化 Stable Self-Host(postgres) 作为长期自用推荐路径 -- README.md Tier 2
3. [x] 把双模式入口同步到 runbook、readiness、roadmap、index -- 全部文档已同步
4. [x] 补 Quickstart 与 Stable 的样例和 checklist -- 全部资产已提供
5. [ ] 进入更强的个人 control plane 建设 -- 阶段二任务

## 六、阶段边界

即使采用双模式正式化，阶段一也不应被误写成：

- 开放公网联邦
- 多租户产品
- 强信任/强隔离平台
- 公网托管控制面

这些属于阶段二问题。

## 七、后续验证项（已完成）

- [x] 验证 Quickstart(memory) 最小闭环是否已真实跑通 -- 见 `validation-records.md` 第一节（2026-04-30 验证通过）
- [x] 补 Quickstart 最小样例资产 -- `deploy/env-examples/quickstart.env`、`examples/http-requests.md`
- [x] 补 Stable Self-Host 最小推荐样例 -- `deploy/env-examples/stable-selfhost.env`、`deploy/.env.example`
- [x] 补半自动 smoke 验证路径 -- `scripts/smoke-test.sh`

此清单中所有资产均已补齐。`docs/onboarding/phase-one-dual-mode-samples.md` 已从资产定义清单更新为已提供资产的汇总目录。