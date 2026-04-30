# Phase One Local Federation Design

## 1. Document Positioning

This document defines the approved phase-one design for `ec-framework` as a **personal, local, multi-machine agent federation**.

It does not redefine the standards layer or the existing runtime architecture. It clarifies how the current system should be evaluated, positioned, and improved so that a single user can reliably run multiple heterogeneous agent instances across their own machines and use them as one governed federation.

This is a phase-one design document, not a public platform launch plan.

## 2. Goal and Scope

The goal of phase one is not to solve open federation or multi-tenant internet deployment.

The goal is narrower and more practical:

1. Determine whether the current framework is already sufficient for one user to run a real personal federation across multiple machines.
2. Define the minimum operational path for that user to deploy and use it.
3. Identify which gaps are true blockers versus which gaps are productization and ergonomics gaps.
4. Decide whether the project should provide two distinct automation-facing guides:
   - one for automatic bootstrap/deployment
   - one for automatic federation joining
5. Establish the recommended next sequence after backend usability is good enough.

The phase-one default target is:

> one user, one company boundary, curated nodes, controlled networking, PostgreSQL-backed runtime, callback-first closure, manual or semi-automated governance.

## 3. Current Assessment

The current system is best described as:

> **usable in a controlled personal federation setting, but not yet productized enough to be considered a low-friction personal federation product.**

That distinction matters.

The current implementation already provides the essential federation backbone:

- runtime-centered task orchestration
- node registration and join/leave lifecycle
- node health tracking
- adapter-based heterogeneous node integration
- agent exposure through node descriptors
- discovery-backed candidate lookup through persisted agent catalog
- dispatch routing through the runtime
- callback-driven result closure
- ownership semantics for coordination owner versus execution owner
- PostgreSQL persistence as a realistic state baseline

These are enough to support a real phase-one deployment in a controlled environment.

However, phase one is not complete in the product sense because several capabilities are still too operator-heavy, too adapter-specific, or too dependent on manual understanding of the runtime internals.

## 4. Phase-One Capability Decision

### 4.1 Capabilities that are already sufficient

The current framework already satisfies the core semantic requirements for a personal multi-machine federation:

- A central runtime can act as the federation core.
- Multiple nodes can be represented as separately registered runtime carriers.
- Each node can expose one or more agents.
- Discovery is no longer limited to raw adapter declaration; persisted catalog semantics exist.
- Tasks can be routed and dispatched to remote nodes.
- Remote execution can return results through callback closure.
- Handoff and ownership semantics are strong enough for real multi-agent coordination.

This means the answer to “can I use this myself on my own machines?” is:

> **yes, in a controlled setup, with operator awareness and some current limitations.**

### 4.2 Capabilities that are not yet sufficiently closed

The current gaps are mostly about operational closure and product usability rather than missing federation semantics.

The most important gaps are:

1. **Adapter reality gap**
   - Hermes is the clearest working reference path.
   - OpenClaw still has a gateway/WebSocket versus REST adapter mismatch.
   - Some adapters are closer to stubs or partial references than hardened real connectors.

2. **Bootstrap friction**
   - A user can deploy the system, but not yet through a clear, standardized, automation-first bootstrap path.
   - Starting the runtime, configuring the store, wiring callback URLs, and attaching nodes still requires too much repo and architecture knowledge.

3. **Join automation gap**
   - A node can conceptually join the federation, but there is not yet a polished “read this contract and automatically register yourself correctly” path for heterogeneous agents.

4. **Operational ergonomics gap**
   - Health, freshness, callback validity, and dispatch closure are defined, but not yet packaged as a smooth personal operations experience.

5. **Control surface gap**
   - The embedded dashboard is useful as an inspection and development surface.
   - It is not yet the same thing as a strong personal control plane product.

6. **Security boundary maturity gap**
   - The current shape is acceptable for a single-user, self-controlled environment.
   - It is not yet the right boundary for broader or less trusted deployments.

## 5. Recommended Phase-One Usage Model

Phase one should be explicitly positioned as:

> **single-user, single-company, multi-node personal federation under controlled infrastructure.**

This means:

- The user runs one runtime as the federation core.
- The user runs or attaches multiple agent hosts on different local or personally controlled machines.
- All nodes belong to one governance boundary by default.
- The user curates which nodes are allowed to join.
- Callback-based result closure is the baseline mechanism.
- PostgreSQL is the recommended persistence path.

It should not be positioned in phase one as:

- public internet federation
- zero-touch arbitrary node joining
- fully automated multi-party trust federation
- open marketplace-style node ecosystem

## 6. Minimum Practical Deployment Path

Phase one needs a documented minimum practical path that a real user can follow repeatedly.

That path should be defined as:

1. Start a PostgreSQL-backed runtime.
2. Register the intended adapters.
3. Configure one or more remote nodes with stable node identity, callback target, and agent metadata.
4. Join those nodes into the runtime.
5. Verify both descriptor visibility and discovery visibility.
6. Dispatch a test task.
7. Verify callback closure for `completed`, `failed`, and `input_required`.
8. Verify that repeated callback does not break terminal state.

The current project is close to supporting this path, but phase one requires that this become a **first-class documented and repeatable flow**, not just a capability hidden across code, tests, and scattered docs.

## 7. Automation-Facing Documentation Decision

Phase one should explicitly provide **two different automation-facing documents or prompts**.

They should not be merged because they solve different problems.

### 7.1 Bootstrap / deployment prompt

This prompt is for agent hosts or operator-assistant agents that need to start the framework stack itself.

Its purpose is to answer:

- how to install prerequisites
- how to configure runtime storage
- how to start the runtime
- how to expose required endpoints
- how to configure callback URLs
- how to launch a supported adapter/node process
- how to run a minimal validation flow

This is a **bootstrap and deployment contract**.

It is especially relevant for systems like OpenClaw or other agent supervisors that may be asked to automatically deploy the runtime and its companion node processes.

### 7.2 Federation join prompt

This prompt is for heterogeneous agents or wrappers that need to become valid federation members.

Its purpose is to answer:

- what node metadata must be declared
- what agent metadata must be declared
- what adapter methods must exist
- what dispatch semantics must be honored
- what callback payloads are valid
- what discovery requirements must be met
- how to verify successful joining through smoke tests

This is a **federation onboarding contract**.

It is not about starting the process. It is about becoming a correct and discoverable runtime participant.

### 7.3 Decision

Phase one should ship both.

The bootstrap/deployment document solves “how do I get the system running?”

The federation join document solves “once running, how do I become a real node in the federation?”

Combining them would blur infrastructure concerns and federation contract concerns.

## 8. Backend-First and Product-Second Sequencing

The recommended sequence for phase one is:

1. **Short-term priority: backend usable**
   - make the personal multi-machine federation stable enough that the user can truly rely on it
   - reduce bootstrap friction
   - close the adapter reality gaps
   - standardize self-host deployment and joining flows

2. **Medium-term priority: personal federation product quality**
   - improve the control surface
   - make node state, task routing, callback status, and discovery status easier to understand
   - reduce the operator mental load
   - turn the system from “framework I can operate” into “personal federation product I want to keep using”

This means phase one should not stop at backend correctness.

Backend closure is the first threshold.

But the more important medium-term step is to make the personal federation experience excellent enough that the user can manage it confidently without living inside implementation details.

## 9. Control Plane Decision for Phase One

After the backend is sufficiently closed, phase one should invest in a stronger personal control plane.

This should not be interpreted as “do frontend first.”

The correct ordering is:

- federation semantics first
- deployment and onboarding repeatability second
- personal control plane strengthening third

The reason is that a control plane only becomes truly valuable once the runtime state, node state, discovery state, and callback state are stable enough to present coherently.

The phase-one control plane should focus on:

- runtime health and store health
- node registration and node join status
- agent descriptor visibility versus discovery visibility
- dispatch outcomes and callback closure outcomes
- freshness and stale-catalog visibility
- simple governance and audit inspection

It does not need to become a full public SaaS admin plane.

It needs to become a strong personal federation operations surface.

## 10. Exit Criteria for Phase One

Phase one should be considered complete only when the following are true:

1. A single user can reproducibly deploy the runtime on their own infrastructure.
2. The user can attach multiple heterogeneous nodes on different machines.
3. At least two real adapter patterns are stable in practice.
4. Joining a node is documented and verifiable through a standard smoke test.
5. Dispatch and callback closure work reliably in normal personal use.
6. Discovery-backed visibility is not just implemented but operationally understandable.
7. The user can inspect and manage the federation through a coherent control surface.

## 11. Conclusion

Phase one is already close enough to support real personal use, but it should be described honestly.

The current system is not “unfinished conceptually.”
It is “semantically capable, operationally promising, and not yet fully productized.”

Therefore the correct phase-one strategy is:

- accept that the backend foundation is already meaningful
- close the bootstrap and onboarding gaps
- ship both deployment and join guidance for automation
- then strengthen the personal control plane so the system becomes a genuinely good personal federation product rather than only a technically correct runtime framework
