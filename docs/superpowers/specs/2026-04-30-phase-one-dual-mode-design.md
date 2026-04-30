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

## 3. The Dual-Mode Decision

Phase one should officially support two runtime modes.

### 3.1 Quickstart mode

Quickstart mode is the lightweight entry path.

Its purpose is to help a new user quickly verify that the framework can:

- start the runtime
- expose the core APIs
- attach at least one node
- perform discovery
- dispatch a task
- complete callback-based result closure

Quickstart mode should:

- allow `RUNTIME_STORE_BACKEND=memory`
- avoid requiring PostgreSQL
- optimize for shortest path to one successful closed loop
- explicitly allow non-persistent runtime state

Quickstart mode should not promise:

- durable state retention across restart
- stable audit/history retention
- long-lived personal operations baseline
- strong recovery semantics

### 3.2 Stable Self-Host mode

Stable Self-Host mode is the recommended longer-term personal deployment path.

Its purpose is to support a user who wants to keep using the framework as a real personal federation across their own machines.

Stable Self-Host mode should:

- recommend `RUNTIME_STORE_BACKEND=postgres`
- preserve runtime state in a more operationally useful way
- support clearer troubleshooting and state inspection
- act as the preferred path for repeatable personal use

Stable Self-Host mode should promise more than Quickstart, but still remain within phase-one boundaries.

It is not a multi-tenant platform, public federation product, or hosted control-plane offering.

## 4. Why Two Modes Are Necessary

A single-path phase-one story creates two failures at once.

If PostgreSQL is treated as mandatory, lightweight open-source users are blocked too early.

If memory mode is treated as the only easy path, personal users who want to keep using the system seriously are left without a clear stable recommendation.

The dual-mode model solves this by separating:

- **fast proof of value**
- **stable personal self-hosting**

That separation matches the current architecture more honestly.

The runtime already supports backend switching. The missing closure is not the conceptual ability to switch stores. The missing closure is that the project has not yet formalized, validated, and documented those two paths as two different user promises.

## 5. Phase-One Capability Model

The two modes must share one federation semantics model.

They should not define different onboarding contracts or different adapter semantics.

The following remain common across both modes:

- node identity and node join semantics
- agent exposure semantics
- discovery semantics
- dispatch semantics
- callback result closure semantics
- coordination owner versus execution owner semantics
- heterogeneous node onboarding contract

The difference between the two modes is not federation meaning.

The difference is:

- infrastructure weight
- state durability
- operational expectations
- readiness threshold

## 6. Acceptance Standards By Mode

### 6.1 Quickstart acceptance standard

Quickstart should be considered valid when a new user can:

1. choose the memory backend explicitly
2. start the runtime successfully
3. attach at least one node
4. observe node and agent visibility
5. perform one successful dispatch
6. receive one successful callback closure
7. understand that restart may discard state

Quickstart success is about proving the end-to-end semantic loop.

It is not invalidated by the lack of durable persistence.

### 6.2 Stable Self-Host acceptance standard

Stable Self-Host should be considered valid when a user can:

1. choose the PostgreSQL backend explicitly
2. start the runtime and supporting infrastructure repeatably
3. run a stable dual-machine closed loop as the minimum recommended baseline
4. inspect key runtime state after execution
5. retain useful state across restart as expected
6. use the system as a practical personal federation baseline

Stable Self-Host is the recommended path for longer-term personal use.

## 7. Documentation Implications

The docs set must stop presenting phase one as if there were only one supported infrastructure posture.

The following changes are required.

### 7.1 `docs/index.md`

The docs index must present two phase-one entry paths:

- Quickstart for lightweight first use
- Stable Self-Host for longer-term personal use

A new reader should understand that these are both official phase-one paths.

### 7.2 `docs/onboarding/personal-local-federation-runbook.md`

The runbook must be rewritten around two explicit sections:

- Quickstart mode
- Stable Self-Host mode

Each mode must state:

- who it is for
- required infrastructure
- minimum steps
- minimum closed-loop validation
- what it does not promise

### 7.3 `docs/onboarding/phase-one-local-federation-readiness.md`

The readiness document must split the readiness judgment into:

- Quickstart Ready
- Stable Self-Host Ready

Otherwise the project will keep collapsing a lightweight experience path and a stable self-host path into one unclear claim.

### 7.4 `docs/plans/production-optimization-roadmap.md`

The roadmap must stop implying that PostgreSQL is the single required baseline for all phase-one users.

It should instead say:

- PostgreSQL remains the recommended baseline for stable self-hosted use
- Quickstart may use memory mode as a lightweight experience path

## 8. Sample and Validation Implications

The project should treat validation assets as part of the open-source usability surface.

At minimum, phase one needs:

1. a Quickstart minimal example path
2. a Stable Self-Host minimal example path
3. a Quickstart checklist
4. a Stable Self-Host checklist

These assets are necessary because phase one should no longer rely on readers inferring operating mode from source code or scattered docs.

## 9. Recommended Work Sequence

The correct sequence for this refinement is:

1. validate that Quickstart really works as a minimal memory-backed closed loop
2. keep Stable Self-Host as the recommended PostgreSQL-backed self-use path
3. update the docs set to present both modes explicitly
4. add sample and acceptance assets for both modes
5. only after that invest further in smoother personal operations tooling

This sequence keeps the work grounded.

It avoids rewriting runtime semantics when the more immediate issue is that open-source user promises and project entry points are not yet aligned with the runtime's actual backend flexibility.

## 10. Phase-One Boundary After This Refinement

Even after dual-mode formalization, phase one still does not mean:

- public internet federation
- open dynamic multi-party joining
- hosted multi-tenant platform
- strong trust and policy federation
- production-grade public SaaS operations

The dual-mode decision improves personal open-source usability.

It does not convert phase one into phase two.

## 11. Conclusion

The correct phase-one open-source posture is:

- **Quickstart** for lightweight first experience with memory backend
- **Stable Self-Host** for longer-term personal use with PostgreSQL backend

Both should be official.

Both should share the same federation semantics.

They should differ only in infrastructure weight, persistence expectations, and operating promise.

The next work is therefore not to invent dual-mode support from scratch, but to validate it, document it, and turn it into a clear user-facing contract.