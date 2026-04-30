# Phase Two Multi-Tenant Federation Preparation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Produce the design, boundary decisions, and validation artifacts required before `ec-framework` can responsibly begin a multi-tenant, networked federation phase.

**Architecture:** This plan is intentionally a preparation plan rather than a direct product implementation plan. It converts the phase-two spec into concrete design artifacts and decision records covering tenant boundaries, trust and admission, hosted-versus-local deployment roles, callback delivery guarantees, and non-functional readiness gates so the team can decide when phase two should start without distorting phase-one closure work.

**Tech Stack:** Markdown documentation under `docs/`, existing Go runtime and admission/discovery concepts under `ec_framework/runtime_go/`, current roadmap and phase-two spec documents, current callback and onboarding semantics.

---

## File Structure

**Create:**
- `docs/superpowers/plans/2026-04-30-phase-two-multi-tenant-federation-preparation.md` — this plan file
- `docs/multi-tenant-federation-boundaries.md` — product boundary and deployment role decision record
- `docs/multi-tenant-trust-and-admission-design.md` — trust, identity, authn/authz, and admission design draft
- `docs/multi-tenant-closure-and-delivery-semantics.md` — callback/delivery/retry/replay decision draft
- `docs/multi-tenant-nfr-baseline.md` — phase-two non-functional requirements baseline and readiness gates

**Modify:**
- `docs/plans/production-optimization-roadmap.md` — add an explicit note that phase two starts only after the documented preparation set is complete
- `docs/index.md` — expose a phase-two preparation reading path

**Reference while implementing:**
- `docs/superpowers/specs/2026-04-30-phase-two-multi-tenant-federation-design.md`
- `docs/superpowers/specs/2026-04-30-phase-one-local-federation-design.md`
- `docs/plans/production-optimization-roadmap.md`
- `docs/onboarding/agent-federation-onboarding-guide.md`
- `docs/design/03-runtime-core.md`
- `docs/design/04-adapter-layer.md`
- `ec_framework/runtime_go/internal/admission/`
- `ec_framework/runtime_go/internal/discovery/`
- `ec_framework/runtime_go/internal/store/schema.sql`

### Task 1: Write the multi-tenant boundaries decision record

**Files:**
- Create: `docs/multi-tenant-federation-boundaries.md`
- Reference: `docs/superpowers/specs/2026-04-30-phase-two-multi-tenant-federation-design.md`
- Reference: `docs/superpowers/specs/2026-04-30-phase-one-local-federation-design.md`

- [ ] **Step 1: Write the failing outline only**

Create `docs/multi-tenant-federation-boundaries.md` with this outline:

```md
# 多租户联网联邦边界说明

## 阶段二是什么

## 本地部署是否保留

## 云端提供什么
```

Expected review result: FAIL because the document does not yet define stable decisions or boundaries.

- [ ] **Step 2: Replace it with a full boundary decision record**

Replace the file contents with:

```md
# 多租户联网联邦边界说明

## 一、文档定位

本文档用于回答阶段二到底是什么，不是什么。

它的目的不是启动实现，而是防止阶段一工作被错误地拉成公网多租户平台工程。

## 二、阶段二的本质

阶段二不是把当前 Runtime 暴露到公网后允许更多节点加入。

阶段二的本质是：

- 信任模型变化
- 治理模型变化
- 运维模型变化
- 非功能要求上升为架构主约束

## 三、阶段一与阶段二的边界

阶段一默认：

- 单用户或单受控团队
- 单 company 治理边界
- 节点清单受控
- 强人工治理
- callback-first 闭环

阶段二默认：

- 多租户或多公司
- 节点不再天然可信
- 网络边界真实存在
- 不能依赖人工运维兜底
- 必须产品化 trust / policy / ops

## 四、本地部署在阶段二是否保留

结论：保留，但角色变化。

阶段二至少区分三类部署角色：

1. 本地或边缘执行节点
2. 租户自管私有 runtime
3. 托管联邦控制面服务

阶段二不应走向“只有云端，没有本地”的单一路线。

## 五、云端或联网服务器提供什么

至少提供：

- registry / discovery center
- identity / trust hub
- governance / control plane
- coordination / routing plane
- reliability / operations gateway

## 六、当前不要承诺什么

当前不要承诺：

- 开放公网任意节点注册
- 所有异构 agent 零改造接入
- 强一致分布式事件系统
- 已完成跨租户协作语义

## 七、阶段二启动前提

只有当阶段一个人本地多机联邦已稳定可复用时，阶段二才应真正启动。
```

- [ ] **Step 3: Review the document for boundary clarity**

Review the document and verify it answers these questions with explicit sections:

```text
1. Why phase two is not just “phase one on the internet”.
2. Why local deployment still matters.
3. What the hosted/networked layer must provide.
4. What should not yet be promised.
```

Expected result: PASS only if each question maps to its own visible section.

- [ ] **Step 4: Commit the boundaries document**

Run:

```bash
git add docs/multi-tenant-federation-boundaries.md
git commit -m "docs: add multi-tenant federation boundaries record"
```

### Task 2: Write the trust and admission design draft

**Files:**
- Create: `docs/multi-tenant-trust-and-admission-design.md`
- Reference: `ec_framework/runtime_go/internal/admission/`
- Reference: `docs/design/03-runtime-core.md`
- Reference: `docs/onboarding/agent-federation-onboarding-guide.md`

- [ ] **Step 1: Write the failing design prompt list**

Create `docs/multi-tenant-trust-and-admission-design.md` with this placeholder list only:

```md
# 多租户信任与准入设计

- 节点身份
- tenant 身份
- admission
- policy
```

Expected review result: FAIL because the document does not yet define concrete decision points.

- [ ] **Step 2: Replace it with a concrete decision draft**

Replace the file contents with:

```md
# 多租户信任与准入设计

## 一、文档定位

本文档用于明确阶段二必须先回答的 trust / identity / admission 问题。

它不直接实现认证系统，而是定义必须先做出的架构决策。

## 二、必须回答的身份问题

至少要明确：

- tenant 如何标识
- node 如何标识
- credential 归属给谁
- callback 调用方如何证明身份
- 谁可以注册节点
- 谁可以查看 discovery 结果
- 谁可以发起 dispatch

## 三、admission 的角色提升

阶段二中 admission 不能再只是附属能力。

它应至少承担：

- 新节点接入审批
- 信任状态持久化
- 对 discovery / routing 的资格约束
- 被撤销或异常节点的限制入口

## 四、policy 与 discovery / dispatch 的关系

必须明确：

- policy 是否直接影响候选可见性
- policy 是否只影响 dispatch，还是同时影响 discovery
- 被限制节点是否完全不可见，还是可见但不可路由

## 五、推荐的前置决策清单

进入阶段二前，应形成明确决策：

1. `company` 是否继续等于 tenant
2. admission 审批结果如何影响 discovery
3. callback 身份校验采用何种机制
4. 节点撤销或降级如何影响现有任务

## 六、结论

如果这些问题没有形成书面决策，就不应进入真正的多租户实现阶段。
```

- [ ] **Step 3: Review the admission design draft**

Review the document and verify it clearly distinguishes:

```text
1. identity questions
2. admission questions
3. policy-routing interaction questions
4. explicit pre-phase-two decisions
```

Expected result: PASS only if each category is separated by section.

- [ ] **Step 4: Commit the trust and admission draft**

Run:

```bash
git add docs/multi-tenant-trust-and-admission-design.md
git commit -m "docs: add multi-tenant trust and admission design draft"
```

### Task 3: Write the closure and delivery semantics draft

**Files:**
- Create: `docs/multi-tenant-closure-and-delivery-semantics.md`
- Reference: `docs/onboarding/agent-federation-onboarding-guide.md`
- Reference: `docs/design/03-runtime-core.md`

- [ ] **Step 1: Write the failing semantics checklist**

Create `docs/multi-tenant-closure-and-delivery-semantics.md` with this list only:

```md
# 多租户闭环与投递语义

- callback
- retry
- replay
- stale callback
```

Expected review result: FAIL because the document lacks decisions and boundaries.

- [ ] **Step 2: Replace it with a structured phase-two semantics draft**

Replace the file contents with:

```md
# 多租户闭环与投递语义

## 一、文档定位

本文档用于定义阶段二需要增强的 closure / delivery 语义范围。

当前 callback-only 闭环可以继续作为 baseline，但阶段二必须明确更强的投递规则。

## 二、当前可继承的基础

当前系统已经具备：

- callback 结果回流路径
- 终态幂等接受
- ownership return 语义

这些不需要在阶段二被推翻。

## 三、阶段二必须新增回答的问题

必须明确：

- 权威幂等键是什么
- retry contract 是什么
- duplicate callback 如何处理
- stale callback 如何处理
- orphan callback 如何处理
- 是否需要 inbox / outbox
- 是否需要 replay 机制

## 四、推荐的讨论顺序

建议按以下顺序收口：

1. 先固定 callback auth + idempotency
2. 再定义 retry / duplicate / stale / orphan 语义
3. 最后再判断是否需要更强事件骨干

## 五、结论

阶段二不应直接重写当前 closure 模型。

更合理的路径是：在保留当前 callback baseline 的前提下，逐层补强 delivery semantics。
```

- [ ] **Step 3: Review the semantics draft for incremental evolution**

Review the document and verify both statements are true:

```text
1. Phase two is framed as strengthening the current callback baseline rather than replacing it immediately.
2. The document lists the exact delivery questions that must be decided before implementation.
```

Expected result: PASS only if both are visible in the document.

- [ ] **Step 4: Commit the closure semantics draft**

Run:

```bash
git add docs/multi-tenant-closure-and-delivery-semantics.md
git commit -m "docs: add multi-tenant closure semantics draft"
```

### Task 4: Write the phase-two NFR baseline

**Files:**
- Create: `docs/multi-tenant-nfr-baseline.md`
- Reference: `docs/superpowers/specs/2026-04-30-phase-two-multi-tenant-federation-design.md`
- Reference: `docs/plans/production-optimization-roadmap.md`

- [ ] **Step 1: Write the failing NFR heading list**

Create `docs/multi-tenant-nfr-baseline.md` with this heading-only draft:

```md
# 多租户非功能基线

## 安全

## 可靠性

## 可观测性

## 隔离
```

Expected review result: FAIL because the document has categories but no baseline statements.

- [ ] **Step 2: Replace it with a concrete NFR baseline draft**

Replace the file contents with:

```md
# 多租户非功能基线

## 一、文档定位

本文档定义阶段二进入真实实现前必须先冻结的非功能要求类别。

这不是详细 SLO 文档，而是“哪些问题必须先成为架构主约束”的清单。

## 二、必须纳入 phase-two baseline 的 NFR 类别

### 1. 认证与授权

必须明确：

- 节点认证
- tenant 认证
- callback 身份校验
- 管理面授权

### 2. 租户隔离

必须明确：

- 数据隔离
- policy 隔离
- audit 隔离
- discovery 可见性隔离

### 3. 可靠性与恢复

必须明确：

- retry 与幂等边界
- 备份恢复
- 灾难恢复目标
- 节点离线或网络分区下的处理

### 4. 可观测性

必须明确：

- trace
- metrics
- routing diagnostics
- callback diagnostics
- tenant-scoped audit review

### 5. 配额与计量

必须明确：

- 任务量限制
- 节点数限制
- callback 量限制
- 计量字段保留

## 三、阶段二未冻结这些 NFR 前不应承诺什么

在这些 NFR 未冻结前，不应承诺：

- 公网多租户可用
- 托管平台可用
- 强 SLA
- 企业级信任边界

## 四、结论

阶段二首先是 NFR 驱动的架构收口阶段，其次才是功能扩张阶段。
```

- [ ] **Step 3: Review the NFR baseline draft**

Review the document and verify it clearly answers:

```text
1. Which NFR categories are mandatory for phase two.
2. Why they are architecture drivers rather than polish items.
3. Which product claims must wait until they are frozen.
```

Expected result: PASS only if each point is directly stated in the document.

- [ ] **Step 4: Commit the NFR baseline**

Run:

```bash
git add docs/multi-tenant-nfr-baseline.md
git commit -m "docs: add multi-tenant non-functional baseline"
```

### Task 5: Update roadmap and docs index for phase-two preparation

**Files:**
- Modify: `docs/plans/production-optimization-roadmap.md`
- Modify: `docs/index.md`
- Reference: `docs/multi-tenant-federation-boundaries.md`
- Reference: `docs/multi-tenant-trust-and-admission-design.md`
- Reference: `docs/multi-tenant-closure-and-delivery-semantics.md`
- Reference: `docs/multi-tenant-nfr-baseline.md`

- [ ] **Step 1: Add a phase-two preparation subsection to the roadmap**

Insert this subsection before `## 十、结论` in `docs/plans/production-optimization-roadmap.md`, after any phase-one closure subsection:

```md
## 九点六、阶段二多租户联网前置准备输出

在阶段一个人本地多机联邦未稳定前，不应直接进入多租户联网实现。

进入阶段二前，至少应先完成以下准备输出：

- `docs/multi-tenant-federation-boundaries.md`
- `docs/multi-tenant-trust-and-admission-design.md`
- `docs/multi-tenant-closure-and-delivery-semantics.md`
- `docs/multi-tenant-nfr-baseline.md`

这四份文档分别承担：

- 阶段二边界判断
- trust / admission / policy 设计前置
- closure / delivery 语义前置
- 非功能基线前置
```

- [ ] **Step 2: Add a phase-two preparation reading path to the docs index**

Add this subsection to `docs/index.md`:

```md
## 阶段二多租户联网准备阅读路径

如果目标是“评估何时进入多租户联网联邦”，建议按以下顺序阅读：

1. `docs/multi-tenant-federation-boundaries.md`
2. `docs/multi-tenant-trust-and-admission-design.md`
3. `docs/multi-tenant-closure-and-delivery-semantics.md`
4. `docs/multi-tenant-nfr-baseline.md`
5. `docs/plans/production-optimization-roadmap.md`
```

- [ ] **Step 3: Review the navigation consistency**

Review both documents and verify:

```text
1. The roadmap makes phase two contingent on preparation outputs rather than immediate implementation.
2. The docs index gives a reader a concrete preparation reading path.
```

Expected result: PASS only if both conditions are visibly true.

- [ ] **Step 4: Commit the phase-two navigation update**

Run:

```bash
git add docs/index.md docs/plans/production-optimization-roadmap.md
git commit -m "docs: surface phase-two preparation reading path"
```

### Task 6: Run a preparation-package acceptance review

**Files:**
- Test: `docs/multi-tenant-federation-boundaries.md`
- Test: `docs/multi-tenant-trust-and-admission-design.md`
- Test: `docs/multi-tenant-closure-and-delivery-semantics.md`
- Test: `docs/multi-tenant-nfr-baseline.md`
- Test: `docs/index.md`
- Test: `docs/plans/production-optimization-roadmap.md`

- [ ] **Step 1: Review package coverage**

Use this checklist and verify each item manually:

```text
[ ] One document defines phase-two product and deployment boundaries.
[ ] One document defines trust, identity, admission, and policy decision points.
[ ] One document defines closure and delivery questions before stronger implementation.
[ ] One document defines mandatory non-functional baseline categories.
```

Expected result: PASS only if each responsibility has exactly one primary owner document.

- [ ] **Step 2: Review the package for premature implementation pressure**

Use this checklist:

```text
[ ] The package does not pretend phase two should start immediately.
[ ] The package does not claim that local deployment disappears.
[ ] The package does not claim that callback baseline must be rewritten immediately.
[ ] The package frames phase two as a platformization step.
```

Expected result: PASS only if all four statements are true across the document set.

- [ ] **Step 3: Commit the preparation-reviewed docs set**

Run:

```bash
git add docs/multi-tenant-federation-boundaries.md docs/multi-tenant-trust-and-admission-design.md docs/multi-tenant-closure-and-delivery-semantics.md docs/multi-tenant-nfr-baseline.md docs/index.md docs/plans/production-optimization-roadmap.md
git commit -m "docs: add phase-two federation preparation set"
```

- [ ] **Step 4: Report completion with explicit stop condition**

Write this final note into the task handoff or PR description:

```md
Phase-two preparation documentation is complete.

This does not mean phase two implementation should begin immediately.

The intended stop condition is:

- complete phase-one closure first
- use these documents to decide whether and when a true multi-tenant federation program should start
```
