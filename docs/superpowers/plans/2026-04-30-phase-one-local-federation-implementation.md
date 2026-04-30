# Phase One Local Federation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a repeatable, automation-friendly phase-one personal federation path so one user can deploy `ec-framework`, join multiple nodes across machines, validate discovery/dispatch/callback closure, and operate the federation through clear documentation and acceptance criteria.

**Architecture:** This plan treats phase one as a documentation-and-operations closure project built on the existing runtime semantics. The work is organized around four concrete outputs: a personal deployment runbook, a bootstrap/deployment guide for automated setup, a federation join guide for heterogeneous agents, and an updated phase-one status/acceptance document that defines what is already ready versus what remains before stronger control-plane investment.

**Tech Stack:** Markdown documentation under `docs/`, existing Go runtime APIs and integration test references under `ec_framework/runtime_go/`, Docker Compose and environment configuration under `deploy/`, existing onboarding and production roadmap documents.

---

## File Structure

**Create:**
- `docs/superpowers/plans/2026-04-30-phase-one-local-federation-implementation.md` — this plan file
- `docs/onboarding/personal-local-federation-runbook.md` — single-user, multi-machine deployment and validation runbook
- `docs/onboarding/agent-bootstrap-deployment-guide.md` — automation-facing bootstrap/deployment guide for starting runtime and node processes
- `docs/onboarding/phase-one-local-federation-readiness.md` — phase-one readiness assessment and exit criteria document

**Modify:**
- `docs/onboarding/agent-federation-onboarding-guide.md` — narrow it to the federation join contract and make it explicitly the “join” guide
- `docs/plans/production-optimization-roadmap.md` — link phase-one closure outputs as the immediate near-term path
- `docs/index.md` — expose the new phase-one docs in the recommended reading order

**Reference while implementing:**
- `docs/superpowers/specs/2026-04-30-phase-one-local-federation-design.md`
- `docs/design/03-runtime-core.md`
- `docs/design/04-adapter-layer.md`
- `docs/test-resources/04-node-onboarding-manual.md`
- `ec_framework/runtime_go/api/live_runtime.go`
- `ec_framework/runtime_go/internal/adapters/adapter.go`
- `ec_framework/runtime_go/integration/hermes_openclaw_loop_test.go`
- `deploy/.env.example`
- `deploy/docker-compose.yml`

### Task 1: Write the personal local federation runbook

**Files:**
- Create: `docs/onboarding/personal-local-federation-runbook.md`
- Reference: `docs/test-resources/04-node-onboarding-manual.md`
- Reference: `docs/onboarding/agent-federation-onboarding-guide.md`
- Reference: `deploy/.env.example`
- Reference: `deploy/docker-compose.yml`

- [ ] **Step 1: Write the failing structure review checklist**

Create `docs/onboarding/personal-local-federation-runbook.md` with only this skeleton first:

```md
# 个人本地多机联邦运行手册

## 一、文档定位

## 二、适用边界

## 三、前置条件

## 四、最小部署拓扑

## 五、启动 Runtime

## 六、接入第一个节点

## 七、接入第二个节点

## 八、验证 discovery / dispatch / callback 闭环

## 九、常见故障排查

## 十、结论
```

Expected review result: FAIL because the file does not yet contain usable instructions.

- [ ] **Step 2: Expand the runbook into a usable draft**

Replace the skeleton with this content:

```md
# 个人本地多机联邦运行手册

## 一、文档定位

本文档说明单个用户如何在自己可控的多台机器上部署 `ec-framework`，并把多个异构 Agent 实例接入为一个可发现、可派发、可闭环的个人联邦系统。

它回答的是“我现在如何真正用起来”，不是多租户公网平台设计问题。

## 二、适用边界

本文档默认以下边界：

- 单用户
- 单 company 治理边界
- 节点清单受控
- PostgreSQL 作为状态存储基线
- callback 作为结果闭环基线
- 允许手工配置，但要求步骤可重复

本文档不覆盖：

- 开放公网注册
- 多租户隔离
- 云端控制面产品化

## 三、前置条件

需要提前准备：

- 一台运行 Runtime 的主机
- 一台或多台运行异构 Agent 的主机
- PostgreSQL 实例
- 可互通的网络地址
- 每个节点稳定的 `node_id`
- 每个节点明确的 callback 回流地址配置

建议至少准备两个节点：

- Hermes 类 webhook/callback 节点
- OpenClaw 或其他异构节点

## 四、最小部署拓扑

推荐的最小拓扑如下：

- Machine A：PostgreSQL + Go Runtime
- Machine B：Hermes 类节点
- Machine C：第二个异构节点

最小闭环目标：

1. Runtime 可启动
2. 节点可 join
3. `/nodes/agents` 可见
4. `/nodes/agents/discovery` 可见
5. `/dispatch/{taskId}` 可派发
6. `POST /callbacks/result/{taskId}` 可闭环

## 五、启动 Runtime

推荐优先使用 PostgreSQL 后端启动 Runtime，而不是长期停留在 memory store。

关键环境变量：

- `ECD_LISTEN_ADDR`
- `RUNTIME_STORE_BACKEND=postgres`
- `POSTGRES_DSN`
- 与具体 adapter 对应的 endpoint / token / secret

启动后先验证：

- `GET /health`
- `GET /nodes`
- `GET /tasks`

如果这些接口不可用，先不要进入节点接入步骤。

## 六、接入第一个节点

第一个节点建议使用 callback 路径最清晰的实现。

接入时至少确认：

- adapter 已在 Runtime 中注册
- 节点有稳定 `node_id`
- `DescribeNode()` 返回正确 Node/Agent 元数据
- 节点能被 Runtime 注册并 join
- Agent 在 `/nodes/agents` 可见
- Agent Catalog 已入库后在 `/nodes/agents/discovery` 可见

## 七、接入第二个节点

第二个节点的目的不是简单重复，而是验证异构协作。

至少确认：

- `department_scope` 过滤符合预期
- `targetable` 行为符合预期
- 第二个节点能作为独立 discovery 候选被查到
- 节点收到任务后能够通过 callback 形成闭环

如果第二个节点仍依赖临时桥接或人工补位，应记录为 phase-one 未收口项。

## 八、验证 discovery / dispatch / callback 闭环

建议固定执行以下验证：

### 1. 可见性验证

- `GET /nodes`
- `GET /nodes/agents`
- `GET /nodes/agents/discovery?company=...&department=...`

### 2. 派发验证

- 创建一个可路由任务
- 调用 `/dispatch/{taskId}`
- 确认目标节点收到任务

### 3. 结果闭环验证

分别验证：

- `completed`
- `failed`
- `input_required`
- 重复 callback 不破坏终态

### 4. ownership 语义验证

如果通过 handoff 下发到下游节点：

- 下游完成后 `execution_owner` 应回归上游 source
- `coordination_owner` 不应被静默篡改

## 九、常见故障排查

### 1. `/nodes/agents` 可见，但 discovery 不可见

优先检查：

- 节点是否 join 成功
- health 是否可用
- catalog 是否已持久化
- `company` / `department` 过滤是否匹配
- catalog 是否 stale

### 2. 派发成功但没有闭环

优先检查：

- 节点是否拿到正确 `task_id`
- callback URL 是否正确
- callback body 是否满足 runtime 约定
- `actor` 是否与 runtime 预期一致

### 3. 第二个节点接入困难

优先检查：

- adapter reality gap 是否仍未收口
- 节点私有协议是否与当前 adapter 假设不一致
- 是否实际需要 event-stream 方案而不是仅 callback-only

## 十、结论

如果以上步骤都能跑通，则当前系统已经满足“个人本地多机联邦可自用”的 phase-one 基线。

如果只能在单节点或单 adapter 情况下跑通，则应视为“语义基本正确，但阶段一仍未完全收口”。
```

- [ ] **Step 3: Review the runbook against the phase-one spec**

Review `docs/onboarding/personal-local-federation-runbook.md` and verify it answers all of these questions explicitly:

```text
1. Can one user actually use the system across multiple machines?
2. What is the minimum deployment path?
3. What validations prove discovery, dispatch, and callback closure?
4. What failures should the user check first?
```

Expected result: PASS only if each question is answered by its own section in the document.

- [ ] **Step 4: Commit the runbook**

Run:

```bash
git add docs/onboarding/personal-local-federation-runbook.md
git commit -m "docs: add personal local federation runbook"
```

### Task 2: Write the bootstrap and deployment guide

**Files:**
- Create: `docs/onboarding/agent-bootstrap-deployment-guide.md`
- Reference: `deploy/.env.example`
- Reference: `deploy/docker-compose.yml`
- Reference: `ec_framework/runtime_go/cmd/ecd`

- [ ] **Step 1: Write the failing draft for bootstrap responsibilities**

Create `docs/onboarding/agent-bootstrap-deployment-guide.md` with this initial checklist only:

```md
# Agent 自动部署与启动指引

- 安装依赖
- 配置环境变量
- 启动 Runtime
- 启动节点进程
- 验证接口
```

Expected review result: FAIL because the guide is too vague for an automation agent.

- [ ] **Step 2: Replace it with an automation-facing deployment guide**

Replace the file contents with:

```md
# Agent 自动部署与启动指引

## 一、文档定位

本文档面向负责“把框架真正启动起来”的自动化 Agent 或运维助手。

它解决的是 bootstrap / deployment 问题，不解决节点加入联邦契约细节。

## 二、目标结果

执行完成后，目标状态应为：

- PostgreSQL 可用
- Runtime 可启动
- Runtime API 可访问
- 至少一个节点进程已启动
- callback 回流地址配置完成
- 基础健康检查通过

## 三、必须准备的输入

自动化部署前，调用方至少要提供：

- Runtime 监听地址
- PostgreSQL 连接信息
- 目标 adapter 类型
- adapter endpoint / token / secret
- 节点对外可访问地址
- callback base URL

如果这些输入缺失，部署流程不应假装成功。

## 四、推荐启动顺序

1. 启动 PostgreSQL
2. 初始化 Runtime 配置
3. 启动 Go Runtime
4. 验证 `/health`
5. 启动目标节点或其宿主进程
6. 验证节点可被 Runtime 访问
7. 进入节点 join / discovery 验证

## 五、Runtime 启动要求

至少配置：

- `RUNTIME_STORE_BACKEND=postgres`
- `POSTGRES_DSN`
- `ECD_LISTEN_ADDR`

如果目标 adapter 依赖额外凭据，也应在启动前完成注入。

## 六、节点启动要求

自动化 Agent 在启动节点前，应先确认：

- 节点具备稳定 `node_id`
- 节点知道自身 callback 目标地址
- 节点暴露或可包装出 adapter contract 所需能力
- 节点启动后可接收任务或健康探测

## 七、启动后最小验证

至少执行：

- `GET /health`
- `GET /nodes`
- 节点健康探测或 adapter reachability 检查

只有这些都成功后，才应进入“自动加入联邦”阶段。

## 八、失败时的处理原则

自动化部署失败时，应明确报告失败位置，而不是笼统返回启动失败。

至少区分：

- PostgreSQL 不可用
- Runtime 启动失败
- Runtime API 不可达
- adapter 配置错误
- 节点进程未启动成功
- callback URL 配置错误

## 九、与加入联邦文档的边界

本文档只负责把系统和节点进程启动到“可加入联邦”的状态。

节点如何声明元数据、如何被 discovery 返回、如何满足 callback payload 契约，应交给《Agent 自动接入联邦系统指引》处理。
```

- [ ] **Step 3: Verify the guide separates deployment from federation joining**

Review the document and verify these two statements are both true:

```text
1. The guide tells an automation agent how to start the stack and node processes.
2. The guide does not attempt to redefine the federation join contract.
```

Expected result: PASS only if the document has an explicit scope boundary section.

- [ ] **Step 4: Commit the bootstrap guide**

Run:

```bash
git add docs/onboarding/agent-bootstrap-deployment-guide.md
git commit -m "docs: add agent bootstrap deployment guide"
```

### Task 3: Refactor the onboarding guide into the federation join contract

**Files:**
- Modify: `docs/onboarding/agent-federation-onboarding-guide.md`
- Reference: `ec_framework/runtime_go/internal/adapters/adapter.go`
- Reference: `docs/design/04-adapter-layer.md`

- [ ] **Step 1: Write the failing scope note at the top of the onboarding guide**

Add this note immediately after the main title in `docs/onboarding/agent-federation-onboarding-guide.md`:

```md
> 当前需要确认：本文档是否清楚聚焦“节点如何加入联邦”，而不是“如何启动整个系统”。
```

Expected review result: FAIL because the note identifies the required boundary but does not yet enforce it.

- [ ] **Step 2: Replace the note with a final positioning block**

Replace that note with:

```md
> 本文档是 **federation join / onboarding contract**。它回答“一个异构 Agent/Node 如何成为联邦中的有效节点”，不回答“如何完成 Runtime 与节点进程的自动部署与启动”。后者由 `docs/onboarding/agent-bootstrap-deployment-guide.md` 单独负责。
```

- [ ] **Step 3: Add an explicit boundary section before the adapter contract section**

Insert this section before `## 五、最小 Adapter Contract`:

```md
## 四点五、本文档不负责什么

本文档不负责：

- PostgreSQL 与 Runtime 的安装
- Docker Compose 或进程管理方式选择
- 主机层面的依赖安装
- 节点宿主进程本身如何被拉起

这些属于 bootstrap / deployment 问题，应由 `docs/onboarding/agent-bootstrap-deployment-guide.md` 负责。
```

- [ ] **Step 4: Run a textual review for scope clarity**

Review `docs/onboarding/agent-federation-onboarding-guide.md` and verify all three statements are true:

```text
1. The document still explains the 7-method adapter contract.
2. The document still explains /nodes/agents versus /nodes/agents/discovery.
3. The document now explicitly delegates deployment/bootstrap concerns elsewhere.
```

Expected result: PASS only if all three are visible in the file.

- [ ] **Step 5: Commit the onboarding guide refactor**

Run:

```bash
git add docs/onboarding/agent-federation-onboarding-guide.md
git commit -m "docs: clarify federation join onboarding scope"
```

### Task 4: Write the phase-one readiness document

**Files:**
- Create: `docs/onboarding/phase-one-local-federation-readiness.md`
- Reference: `docs/plans/production-optimization-roadmap.md`
- Reference: `docs/superpowers/specs/2026-04-30-phase-one-local-federation-design.md`

- [ ] **Step 1: Write the failing decision matrix skeleton**

Create `docs/onboarding/phase-one-local-federation-readiness.md` with this skeleton:

```md
# 阶段一本地联邦就绪度评估

## 当前已满足

## 当前未收口

## 下一步
```

Expected review result: FAIL because it does not yet define usable readiness criteria.

- [ ] **Step 2: Replace it with a readiness decision document**

Replace the file contents with:

```md
# 阶段一本地联邦就绪度评估

## 一、结论摘要

当前 `ec-framework` 已经具备阶段一个人本地多机联邦的核心语义能力。

更准确的判断是：

- 已接近“可真实自用”
- 但仍未达到“低心智负担的个人联邦产品”

因此当前状态应表述为：

> 语义骨架已成立，个人自用试点可行，产品化收口未完成。

## 二、当前已满足能力

当前已满足：

- Runtime 作为联邦核心
- Node 注册、join、health、lifecycle
- Agent descriptor 与 discovery-backed catalog
- dispatch 路径
- callback 结果闭环
- coordination / execution ownership 语义
- PostgreSQL 持久化基线

## 三、当前未收口项

最重要未收口项：

- 真实 adapter 接入差距尚未完全消除
- 自动部署路径不够标准化
- 自动加入联邦路径不够标准化
- dashboard 仍更像 inspection surface，而非个人 control plane
- 个人运维体验仍依赖较强实现理解

## 四、阶段一推荐收口顺序

推荐顺序：

1. 固化个人多机最小部署路径
2. 补齐自动部署/启动指引
3. 补齐联邦加入指引
4. 用统一 smoke test 验证 phase-one 基线
5. 再进入更强的个人 control plane 建设

## 五、阶段一完成标准

阶段一应至少满足：

- 单用户可重复部署
- 多节点可重复 join
- discovery / dispatch / callback 闭环可验证
- 至少两类真实 adapter 接入稳定
- control surface 足以支撑个人运维

## 六、与阶段二的边界

阶段一不应被误写成：

- 开放公网联邦
- 多租户产品
- 强信任/强隔离平台

这些属于阶段二问题。
```

- [ ] **Step 3: Review the document against the phase-one exit criteria**

Review the document and verify it clearly distinguishes:

```text
1. What is already usable now.
2. What is not yet closed.
3. What order the remaining work should follow.
4. Why this is still phase one rather than phase two.
```

Expected result: PASS only if each point maps to a dedicated section.

- [ ] **Step 4: Commit the readiness document**

Run:

```bash
git add docs/onboarding/phase-one-local-federation-readiness.md
git commit -m "docs: add phase-one local federation readiness assessment"
```

### Task 5: Update roadmap and docs index to surface phase-one outputs

**Files:**
- Modify: `docs/plans/production-optimization-roadmap.md`
- Modify: `docs/index.md`
- Reference: `docs/onboarding/personal-local-federation-runbook.md`
- Reference: `docs/onboarding/agent-bootstrap-deployment-guide.md`
- Reference: `docs/onboarding/agent-federation-onboarding-guide.md`
- Reference: `docs/onboarding/phase-one-local-federation-readiness.md`

- [ ] **Step 1: Add phase-one near-term output links to the roadmap**

Append this subsection before `## 十、结论` in `docs/plans/production-optimization-roadmap.md`:

```md
## 九点五、阶段一本地联邦近期收口输出

为了把当前系统真正推进到“个人本地多机联邦可自用”，近期应优先完成以下输出：

- `docs/onboarding/personal-local-federation-runbook.md`
- `docs/onboarding/agent-bootstrap-deployment-guide.md`
- `docs/onboarding/agent-federation-onboarding-guide.md`
- `docs/onboarding/phase-one-local-federation-readiness.md`

这四份文档分别承担：

- 个人部署与验证
- 自动部署与启动
- 自动加入联邦
- 阶段一是否已足够可用的判断依据
```

- [ ] **Step 2: Add a phase-one reading path to the docs index**

Add this subsection to `docs/index.md` near the runtime/deployment/documentation navigation area:

```md
## 阶段一本地联邦推荐阅读路径

如果目标是“单用户在多台机器上跑通个人联邦”，建议按以下顺序阅读：

1. `docs/onboarding/phase-one-local-federation-readiness.md`
2. `docs/onboarding/personal-local-federation-runbook.md`
3. `docs/onboarding/agent-bootstrap-deployment-guide.md`
4. `docs/onboarding/agent-federation-onboarding-guide.md`
5. `docs/plans/production-optimization-roadmap.md`
```

- [ ] **Step 3: Review docs navigation consistency**

Review `docs/index.md` and `docs/plans/production-optimization-roadmap.md` and verify both statements are true:

```text
1. A reader can find the phase-one “how to use it” path from the docs index.
2. The roadmap now points to concrete near-term closure outputs instead of only abstract priorities.
```

Expected result: PASS only if both documents visibly link the same four phase-one outputs.

- [ ] **Step 4: Commit the docs navigation update**

Run:

```bash
git add docs/index.md docs/plans/production-optimization-roadmap.md
git commit -m "docs: surface phase-one local federation reading path"
```

### Task 6: Run a documentation acceptance review

**Files:**
- Test: `docs/onboarding/personal-local-federation-runbook.md`
- Test: `docs/onboarding/agent-bootstrap-deployment-guide.md`
- Test: `docs/onboarding/agent-federation-onboarding-guide.md`
- Test: `docs/onboarding/phase-one-local-federation-readiness.md`
- Test: `docs/index.md`
- Test: `docs/plans/production-optimization-roadmap.md`

- [ ] **Step 1: Review the four-document phase-one package for coverage**

Use this checklist and verify each item manually:

```text
[ ] One document tells the user how to run a personal multi-machine federation.
[ ] One document tells an automation agent how to bootstrap and start the stack.
[ ] One document tells a heterogeneous node how to join the federation correctly.
[ ] One document tells the reader whether phase one is already ready enough and what remains.
```

Expected result: PASS only if each responsibility is owned by exactly one primary document.

- [ ] **Step 2: Review for overlap and ambiguity**

Use this checklist:

```text
[ ] Deployment/startup guidance is not mixed into the join contract.
[ ] Join semantics are not buried inside the generic runbook.
[ ] Readiness judgment is not mixed into the production roadmap only.
[ ] Docs index exposes the intended reading order.
```

Expected result: PASS only if no responsibility is duplicated as the primary source in multiple docs.

- [ ] **Step 3: Commit the acceptance-reviewed docs set**

Run:

```bash
git add docs/onboarding/personal-local-federation-runbook.md docs/onboarding/agent-bootstrap-deployment-guide.md docs/onboarding/agent-federation-onboarding-guide.md docs/onboarding/phase-one-local-federation-readiness.md docs/index.md docs/plans/production-optimization-roadmap.md
git commit -m "docs: close phase-one local federation guidance set"
```

- [ ] **Step 4: Report completion with remaining non-doc follow-ups**

Write this final note into the task handoff or PR description:

```md
Phase-one documentation closure is complete.

Remaining follow-ups are product and implementation work rather than missing phase-one framing docs:

- close real adapter reality gaps
- standardize smoke-test execution
- strengthen the personal control surface after backend closure
```
