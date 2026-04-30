# Phase One Dual-Mode Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Formalize phase one as two official user paths — Quickstart with memory backend and Stable Self-Host with PostgreSQL backend — through aligned docs, acceptance criteria, and validation tasks.

**Architecture:** This plan treats the work as a documentation-and-validation closure effort, not a runtime redesign. The implementation updates the phase-one onboarding surface so the same federation semantics are presented through two operating modes with distinct infrastructure promises, acceptance criteria, and sample paths.

**Tech Stack:** Markdown documentation under `docs/`, existing Go runtime backend selection via `RUNTIME_STORE_BACKEND`, onboarding docs, roadmap docs, and phase-one design/spec files.

---

## File Structure

**Create:**
- `docs/superpowers/specs/2026-04-30-phase-one-dual-mode-design.md` — approved dual-mode design baseline for phase one
- `docs/superpowers/plans/2026-04-30-phase-one-dual-mode-implementation.md` — this plan file

**Modify:**
- `docs/index.md` — split phase-one reader entry into Quickstart and Stable Self-Host paths
- `docs/onboarding/personal-local-federation-runbook.md` — rewrite as two explicit operating modes
- `docs/onboarding/phase-one-local-federation-readiness.md` — split readiness into Quickstart Ready and Stable Self-Host Ready
- `docs/plans/production-optimization-roadmap.md` — align roadmap language with dual-mode positioning

**Reference while implementing:**
- `docs/superpowers/specs/2026-04-30-phase-one-local-federation-design.md`
- `docs/superpowers/specs/2026-04-30-phase-one-dual-mode-design.md`
- `docs/onboarding/agent-federation-onboarding-guide.md`
- `docs/onboarding/agent-bootstrap-deployment-guide.md`
- `ec_framework/runtime_go/api/store_factory.go`
- `ec_framework/runtime_go/internal/store/memory_store.go`
- `ec_framework/runtime_go/internal/store/postgres_store.go`

### Task 1: Write the dual-mode spec

**Files:**
- Create: `docs/superpowers/specs/2026-04-30-phase-one-dual-mode-design.md`
- Reference: `docs/superpowers/specs/2026-04-30-phase-one-local-federation-design.md`
- Reference: `docs/onboarding/personal-local-federation-runbook.md`
- Reference: `docs/onboarding/phase-one-local-federation-readiness.md`

- [ ] **Step 1: Write the positioning skeleton**

Create `docs/superpowers/specs/2026-04-30-phase-one-dual-mode-design.md` with this skeleton first:

```md
# Phase One Dual-Mode Design

## 1. Document Positioning

## 2. Goal

## 3. The Dual-Mode Decision

## 4. Why Two Modes Are Necessary

## 5. Phase-One Capability Model

## 6. Acceptance Standards By Mode

## 7. Documentation Implications

## 8. Sample and Validation Implications

## 9. Recommended Work Sequence

## 10. Phase-One Boundary After This Refinement

## 11. Conclusion
```

Expected result: FAIL because the structure does not yet define the two official operating modes.

- [ ] **Step 2: Replace the skeleton with the full dual-mode design**

Replace the file contents with the approved dual-mode design covering:

```md
# Phase One Dual-Mode Design

## 1. Document Positioning

This document defines the approved phase-one refinement for `ec-framework` as an open-source project serving personal users.

It does not replace the earlier phase-one design. It narrows and formalizes one key product decision that emerged from follow-up discussion:

> phase one should officially support **two operating modes** rather than imply that PostgreSQL is mandatory for every user.

This is a positioning and closure document. It clarifies how phase one should be presented, validated, and documented so that new users can both try the system quickly and adopt it for longer-term self-hosted personal use.

## 2. Goal

The goal is to make phase one genuinely usable for open-source personal users by removing the false choice between:

- a technically correct but infrastructure-heavy path
- a lightweight path that exists in code but is not officially supported in docs or validation

The phase-one goal is therefore refined to:

1. let new users run a minimum closed loop without first deploying PostgreSQL
2. keep a stronger PostgreSQL-backed path for users who want stable self-hosted personal use
3. present both paths as first-class, with explicit capability boundaries
4. align docs, sample paths, and validation criteria with those two official modes
```

Continue the rest of the document using the approved discussion outcome: Quickstart with `memory`, Stable Self-Host with `postgres`, shared federation semantics, distinct acceptance thresholds, required doc updates, and phase-one boundary preservation.

- [ ] **Step 3: Run the spec self-review**

Check the new spec and confirm all of the following are true:

```text
1. It defines both Quickstart and Stable Self-Host explicitly.
2. It says the two modes share one federation semantics model.
3. It distinguishes infrastructure weight from protocol meaning.
4. It lists the required doc changes.
5. It does not blur phase one into phase two.
```

Expected result: PASS only if every item maps to a named section.

- [ ] **Step 4: Commit the dual-mode spec**

Run:

```bash
git add docs/superpowers/specs/2026-04-30-phase-one-dual-mode-design.md
git commit -m "docs: add phase-one dual-mode design"
```

### Task 2: Rewrite the runbook around Quickstart and Stable Self-Host

**Files:**
- Modify: `docs/onboarding/personal-local-federation-runbook.md`
- Reference: `docs/superpowers/specs/2026-04-30-phase-one-dual-mode-design.md`
- Reference: `docs/onboarding/agent-federation-onboarding-guide.md`
- Reference: `docs/onboarding/agent-bootstrap-deployment-guide.md`

- [ ] **Step 1: Write the failing dual-mode structure**

Replace the current top-level section flow with this structure stub:

```md
# 个人本地多机联邦运行手册

## 一、文档定位

## 二、双模式总览

## 三、Quickstart 模式

## 四、Stable Self-Host 模式

## 五、共用接入与闭环验证

## 六、常见失败定位

## 七、结论
```

Expected result: FAIL because the file still lacks actionable mode-specific instructions.

- [ ] **Step 2: Write the Quickstart and Stable sections fully**

Update the document so it explicitly contains:

```md
## 二、双模式总览

阶段一正式支持两种路径：

- **Quickstart**：面向第一次体验的用户，允许 `RUNTIME_STORE_BACKEND=memory`，目标是最快跑通一次最小闭环。
- **Stable Self-Host**：面向准备长期自用的个人用户，推荐 `RUNTIME_STORE_BACKEND=postgres`，目标是形成更稳定的个人联邦基线。

两种模式共享同一套联邦语义：

- node join
- agent visibility
- discovery
- dispatch
- callback closure

差异不在联邦协议，而在基础设施重量、持久化能力和运行预期。
```

Then add complete sections for:

- Quickstart mode with prerequisites, env choice, minimum startup, minimum closure validation, and what it does not promise
- Stable Self-Host mode with PostgreSQL recommendation, dual-machine minimum, and why it is the long-term recommendation
- shared closure validation for `/nodes/agents`, `/nodes/agents/discovery`, `/dispatch/{taskId}`, and `POST /callbacks/result/{taskId}`
- failure handling that explicitly distinguishes memory-mode limitations from actual faults

- [ ] **Step 3: Review the runbook for user-path clarity**

Check the final runbook against this checklist:

```text
1. A new user can tell which mode to choose.
2. A lightweight user is not forced into PostgreSQL.
3. A long-term self-host user still gets a recommended PostgreSQL path.
4. Both modes validate the same minimum federation loop.
```

Expected result: PASS only if all four statements are answered directly in the document.

- [ ] **Step 4: Commit the runbook rewrite**

Run:

```bash
git add docs/onboarding/personal-local-federation-runbook.md
git commit -m "docs: formalize dual-mode phase-one runbook"
```

### Task 3: Split the readiness document into two readiness levels

**Files:**
- Modify: `docs/onboarding/phase-one-local-federation-readiness.md`
- Reference: `docs/superpowers/specs/2026-04-30-phase-one-dual-mode-design.md`
- Reference: `docs/plans/production-optimization-roadmap.md`

- [ ] **Step 1: Write the failing readiness split skeleton**

Replace the current conclusion-and-capability layout with this structure:

```md
# 阶段一本地联邦就绪度评估

## 一、结论摘要

## 二、Quickstart Ready 判断

## 三、Stable Self-Host Ready 判断

## 四、当前缺口

## 五、建议收口顺序

## 六、阶段边界
```

Expected result: FAIL because the file does not yet define concrete criteria for each readiness level.

- [ ] **Step 2: Fill in the two-level readiness model**

Add content that explicitly says:

```md
## 二、Quickstart Ready 判断

如果满足以下条件，则可以认为阶段一已经达到 Quickstart Ready：

- memory backend 可显式选择
- Runtime 可正常启动
- 至少一个节点可 join
- `/nodes/agents` 与 `/nodes/agents/discovery` 可验证
- `/dispatch/{taskId}` 与 callback closure 可验证
- 文档明确说明重启后状态丢失属于预期

## 三、Stable Self-Host Ready 判断

如果满足以下条件，则可以认为阶段一已经达到 Stable Self-Host Ready：

- postgres backend 可显式选择
- Runtime 与 PostgreSQL 可重复部署
- 双机闭环可稳定跑通
- 关键状态可查询
- 重启后基础状态保留符合预期
- 文档明确其为长期自用推荐路径
```

Then adjust the rest of the document so the remaining gaps and recommended sequence are framed against those two readiness levels.

- [ ] **Step 3: Review readiness language for mode confusion**

Check the final file and confirm:

```text
1. It no longer treats phase-one readiness as a single undifferentiated claim.
2. It separates lightweight experience readiness from stable self-host readiness.
3. It still keeps both within phase-one scope.
```

Expected result: PASS only if all three are clearly true from the headings and summary language.

- [ ] **Step 4: Commit the readiness rewrite**

Run:

```bash
git add docs/onboarding/phase-one-local-federation-readiness.md
git commit -m "docs: split phase-one readiness into dual modes"
```

### Task 4: Align roadmap language with dual-mode phase one

**Files:**
- Modify: `docs/plans/production-optimization-roadmap.md`
- Reference: `docs/superpowers/specs/2026-04-30-phase-one-dual-mode-design.md`

- [ ] **Step 1: Write the failing wording note**

Insert this note near the phase-one closure subsection:

```md
> 待确认：这里是否仍把 PostgreSQL 写成所有阶段一用户的默认强制前提。
```

Expected result: FAIL because the note identifies the ambiguity without resolving it.

- [ ] **Step 2: Replace the note with dual-mode wording**

Update the phase-one-related sections so they state:

```md
- 对 Quickstart 用户，允许以 memory backend 作为轻量体验路径
- 对 Stable Self-Host 用户，PostgreSQL 仍是推荐基线
- 两者都属于阶段一正式支持范围，但承诺级别不同
```

Also make sure phase-one near-term outputs mention:

- dual-mode runbook updates
- readiness split
- validation/checklist work

- [ ] **Step 3: Review roadmap consistency**

Confirm all of the following:

```text
1. PostgreSQL is no longer implied to be mandatory for every phase-one user.
2. PostgreSQL is still positioned as the recommended stable self-host baseline.
3. The roadmap still preserves the distinction between phase one and phase two.
```

Expected result: PASS only if all three can be quoted directly from the updated roadmap.

- [ ] **Step 4: Commit the roadmap alignment**

Run:

```bash
git add docs/plans/production-optimization-roadmap.md
git commit -m "docs: align phase-one roadmap with dual-mode support"
```

### Task 5: Split the docs index into Quickstart and Stable reading paths

**Files:**
- Modify: `docs/index.md`
- Reference: `docs/onboarding/personal-local-federation-runbook.md`
- Reference: `docs/onboarding/phase-one-local-federation-readiness.md`
- Reference: `docs/plans/production-optimization-roadmap.md`

- [ ] **Step 1: Write the failing single-path placeholder**

Replace the current phase-one reading-path heading with:

```md
## 阶段一本地联邦推荐阅读路径

待拆分为 Quickstart 与 Stable Self-Host 两条路径。
```

Expected result: FAIL because a reader still cannot follow a real path.

- [ ] **Step 2: Replace it with two explicit entry paths**

Update the index with two subsections:

```md
## 阶段一 Quickstart 推荐阅读路径

如果目标是“尽快体验一次最小闭环，不先部署 PostgreSQL”，建议按以下顺序阅读：

1. `docs/onboarding/phase-one-local-federation-readiness.md`
2. `docs/onboarding/personal-local-federation-runbook.md`
3. `docs/onboarding/agent-federation-onboarding-guide.md`

## 阶段一 Stable Self-Host 推荐阅读路径

如果目标是“把个人联邦稳定运行在自己可控的机器上”，建议按以下顺序阅读：

1. `docs/onboarding/phase-one-local-federation-readiness.md`
2. `docs/onboarding/personal-local-federation-runbook.md`
3. `docs/onboarding/agent-bootstrap-deployment-guide.md`
4. `docs/onboarding/agent-federation-onboarding-guide.md`
5. `docs/plans/production-optimization-roadmap.md`
```

- [ ] **Step 3: Review the index from a new-user perspective**

Check the updated index against this checklist:

```text
1. A lightweight user has a shorter path.
2. A stable self-host user has a stronger operational path.
3. The two paths share docs where appropriate without becoming ambiguous.
```

Expected result: PASS only if all three are obviously true from the headings and link order.

- [ ] **Step 4: Commit the index update**

Run:

```bash
git add docs/index.md
git commit -m "docs: split phase-one docs index into dual paths"
```

### Task 6: Add the follow-up validation and sample plan sections

**Files:**
- Modify: `docs/onboarding/personal-local-federation-runbook.md`
- Modify: `docs/onboarding/phase-one-local-federation-readiness.md`
- Reference: `docs/superpowers/specs/2026-04-30-phase-one-dual-mode-design.md`

- [ ] **Step 1: Add Quickstart and Stable checklist sections**

Append checklist sections to the runbook or readiness doc with this exact structure:

```md
## Quickstart checklist

- [ ] 使用 `RUNTIME_STORE_BACKEND=memory`
- [ ] Runtime 成功启动
- [ ] 至少一个节点成功 join
- [ ] `/nodes/agents` 可见
- [ ] `/nodes/agents/discovery` 可见
- [ ] `/dispatch/{taskId}` 可验证
- [ ] callback closure 可验证
- [ ] 已知晓重启后状态可能丢失

## Stable Self-Host checklist

- [ ] 使用 `RUNTIME_STORE_BACKEND=postgres`
- [ ] PostgreSQL 与 Runtime 可重复启动
- [ ] 双机闭环可跑通
- [ ] 关键状态可查询
- [ ] 重启后基础状态保留符合预期
- [ ] 已理解其为长期自用推荐路径
```

- [ ] **Step 2: Add explicit follow-up validation work items**

Add a short section that says the remaining next work after docs closure is:

```md
- 验证 Quickstart(memory) 最小闭环是否已真实跑通
- 补 Quickstart 最小样例资产
- 补 Stable Self-Host 最小推荐样例
- 补半自动 smoke 验证路径
```

- [ ] **Step 3: Review the docs set for closure completeness**

Verify the final docs set answers all of these questions:

```text
1. Can I try it quickly without PostgreSQL?
2. Can I self-host it more stably with PostgreSQL?
3. Do both paths belong to phase one?
4. Do both paths share the same federation semantics?
5. Is the next work after docs closure clearly stated?
```

Expected result: PASS only if all five answers can be found without reading source code.

- [ ] **Step 4: Commit the validation additions**

Run:

```bash
git add docs/onboarding/personal-local-federation-runbook.md docs/onboarding/phase-one-local-federation-readiness.md
git commit -m "docs: add dual-mode validation checklists"
```

## Self-Review

- Spec coverage: This plan covers dual-mode formalization, runbook rewrite, readiness split, roadmap alignment, index split, and validation/checklist follow-up work.
- Placeholder scan: The plan contains no TBD/TODO placeholders; every task includes explicit file paths, text to add, commands, and review criteria.
- Type consistency: The plan consistently uses `Quickstart`, `Stable Self-Host`, `RUNTIME_STORE_BACKEND=memory`, and `RUNTIME_STORE_BACKEND=postgres` throughout.
