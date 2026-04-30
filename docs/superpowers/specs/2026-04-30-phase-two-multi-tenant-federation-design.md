# Phase Two Multi-Tenant Federation Design

## 1. Document Positioning

This document defines the approved phase-two design direction for `ec-framework` as a **multi-tenant, networked federation platform**.

It is intentionally not an implementation commitment for the immediate next step.

Its purpose is to define the architectural boundary between:

- what belongs to a strong phase-one personal federation product
- what only becomes real when the system evolves into a broader hosted or networked multi-tenant platform

This document should prevent phase-one work from being distorted by assumptions that only make sense in phase two.

## 2. Goal and Scope

The goal of phase two is not simply to expose the existing runtime on the public internet.

The goal is to answer the harder platform questions that appear once the federation is expected to support:

- multiple tenants or companies
- less trusted or partially trusted nodes
- broader internet-facing deployment
- stronger operational guarantees
- productized governance and policy
- scalable control-plane behavior

This document therefore focuses on:

1. the essential difference between phase one and phase two
2. what the networked server or hosted layer must actually provide
3. whether local deployment still matters in phase two
4. which non-functional requirements become first-class architecture drivers
5. which capabilities should not be promised too early
6. what conditions must be true before phase two should begin in earnest

## 3. Core Positioning Decision

Phase two should be positioned as:

> **a platformization step, not a simple exposure step.**

This means phase two is not “run the same system on a public server and let more people join.”

Instead, it is a shift in trust model, governance model, operating model, and reliability requirements.

That shift is fundamental.

In phase one, the system can assume:

- a single user or tightly controlled team
- curated nodes
- a largely trusted environment
- manual governance and operator understanding
- tolerated rough edges in deployment and recovery

In phase two, the system must assume:

- multiple tenants with different interests
- nodes and adapters that are not implicitly trusted
- network partitions and internet-facing failure modes
- security and policy as product features, not conventions
- supportability, auditability, and operational recovery as first-class requirements

## 4. Essential Difference from Phase One

Phase one answers:

> can one user operate multiple agent nodes across their own machines as one governed federation?

Phase two answers:

> can the system safely and reliably support multiple independent tenants, nodes, and trust boundaries across a networked environment?

That is not just a scale increase.

It changes the meaning of several core capabilities:

- registration becomes an admission and identity problem
- discovery becomes a policy-filtered, trust-aware routing problem
- callback closure becomes a delivery, authentication, and replay problem
- dashboarding becomes a multi-tenant control-plane problem
- storage becomes an isolation, retention, and recovery problem
- adapter support becomes a compatibility and lifecycle governance problem

## 5. What the Networked Server Must Provide

Phase two should define the networked server or hosted layer as more than a runtime endpoint.

It should provide at least five roles.

### 5.1 Registry and discovery center

The hosted layer must manage:

- which nodes exist
- which tenants they belong to
- whether they are admitted and trusted
- which agents are discoverable
- whether a catalog is fresh enough to use
- which candidates are eligible for routing under current policy

This is no longer just a convenience lookup layer.
It becomes a trust-bearing system component.

### 5.2 Identity and trust hub

The hosted layer must establish and validate:

- tenant identity
- node identity
- credential ownership
- callback caller identity
- authorization to register, discover, dispatch, and mutate state

In phase two, identity cannot remain implicit or primarily environment-based.

### 5.3 Governance and control plane

The hosted layer must own:

- admission workflows
- policy application
- audit collection and review
- operator controls
- tenant-scoped configuration and governance status

This is where federation policy becomes operationally real rather than only conceptually defined.

### 5.4 Coordination and routing plane

The hosted layer must provide a stable place for:

- routing decisions
- dispatch constraints
- trust-aware candidate filtering
- cross-node coordination rules
- possibly future policy-aware workflow orchestration

This plane may still be implemented near the runtime core, but its responsibilities must be clearly separated from generic HTTP exposure.

### 5.5 Reliability and operations gateway

The hosted layer must provide the operational boundary for:

- callback authentication
- idempotency enforcement
- delivery validation
- retry semantics
- observability collection
- alerting and diagnostics surfaces

Once nodes interact across real network boundaries, this gateway responsibility becomes mandatory.

## 6. Local Deployment Decision in Phase Two

Phase two should not treat local deployment as obsolete.

It should instead distinguish three different deployment roles:

1. **local or edge execution nodes**
2. **tenant-controlled private runtimes**
3. **hosted federation control-plane services**

### 6.1 Why local deployment still matters

Local deployment remains important because many agent systems naturally live:

- on personal workstations
- inside private networks
- near local tools and credentials
- near data that cannot or should not move to a shared cloud service

A future federation platform that ignores this would break one of the system’s strongest advantages: heterogeneous agent collaboration across real execution environments.

### 6.2 Why local deployment is no longer the whole product

At the same time, phase two cannot assume that “everyone self-hosts everything” is an acceptable default product answer.

A multi-tenant networked product likely needs a mixed model:

- local nodes or private nodes where execution happens
- hosted registry, policy, and coordination services where federation control happens
- optional full self-hosting for tenants that require stronger control

Therefore, the correct phase-two question is not:

> should local deployment still exist?

It is:

> which capabilities must remain local, which capabilities belong in a hosted control plane, and which capabilities should be optionally self-hostable?

## 7. Non-Functional Requirements That Become First-Class

In phase two, these are not secondary concerns. They define the platform.

### 7.1 Authentication and authorization

The system must define:

- how nodes authenticate
- how tenants authenticate
- how adapters prove authority
- who may register nodes
- who may discover candidates
- who may dispatch work
- who may send result callbacks
- who may inspect governance and audit state

This requires explicit authn/authz design rather than environment trust.

### 7.2 Tenant isolation

The system must define the isolation boundary for:

- tasks
- nodes
- agent catalogs
- workflows
- audit events
- governance records
- policies
- package and install metadata

A core unresolved question is whether `company` remains equal to tenant in the product model or whether tenant becomes a higher-level container and company remains a governance object inside it.

For phase two planning, the safer default assumption is:

> tenant isolation must be explicit and stronger than the current single-company deployment assumption.

### 7.3 Trust and admission

Admission must become a true control point.

The system must define:

- how new nodes request entry
- how approval works
- how trust status affects discovery and routing
- how compromised or stale nodes are restricted
- whether policy participates directly in routing eligibility

This means admission can no longer be treated as a peripheral nice-to-have.

### 7.4 Delivery guarantees and closure semantics

Callback-only closure may remain part of the model, but phase two must define stronger delivery semantics around it.

The system must answer:

- what idempotency key or replay key is authoritative
- what retry behavior is allowed
- how duplicate delivery is handled
- how stale callbacks are handled
- how orphan callbacks are handled
- whether inbox/outbox patterns are required
- whether event replay becomes necessary

This is the area where phase two may require a stronger event or message backbone than phase one.

### 7.5 Observability and diagnostics

The system must support:

- tenant-scoped tracing
- node and adapter health visibility
- callback failure tracing
- routing diagnostics
- policy decision visibility
- audit review surfaces
- operational alerting

Without this, a multi-tenant federation becomes hard to support and hard to trust.

### 7.6 Quotas, metering, and cost boundaries

Phase two must decide whether the platform supports:

- tenant-level quotas
- node count limits
- task rate limits
- callback volume limits
- storage and retention limits
- metering for future billing or internal chargeback

Even if billing is not implemented early, metering boundaries should be considered part of the architecture.

### 7.7 Data governance, retention, and recovery

The system must define:

- backup and restore expectations
- retention periods
- deletion semantics
- audit immutability or tamper-evidence requirements
- disaster recovery expectations
- cross-tenant leakage prevention requirements

These are not optional once the platform begins to hold meaningful tenant activity.

### 7.8 Version compatibility and ecosystem governance

The system must define:

- how adapter contracts evolve
- how older nodes remain compatible or are rejected
- how workflow and package versions are governed
- how protocol compatibility is checked during admission and runtime use

In phase two, compatibility drift becomes a platform problem instead of a local engineering inconvenience.

## 8. Capabilities That Should Not Be Promised Too Early

Phase two planning should explicitly reject premature claims.

The project should not yet promise:

- open public registration for arbitrary nodes
- zero-modification onboarding for all heterogeneous agents
- strong distributed consistency across all federation events
- fully mature cross-tenant collaboration semantics
- hosted multi-tenant scale before phase-one operational closure is proven
- polished platform marketing claims that outpace trust, isolation, and recovery guarantees

This section is important because it protects the project from confusing “architecture direction” with “already deliverable product guarantee.”

## 9. Entry Conditions for Starting Phase Two

Phase two should only begin seriously once phase one is closed enough to be a stable foundation.

The recommended entry conditions are:

1. phase-one personal multi-machine federation is reproducibly usable
2. at least two real adapter patterns are operationally stable
3. deployment bootstrap is documented and automation-friendly
4. federation join guidance is documented and automation-friendly
5. callback closure, freshness semantics, and health semantics are stable
6. the control surface is strong enough for real operations, not only debugging
7. first-round security boundary cleanup is complete for management and callback surfaces

If these conditions are not met, phase two will pull attention away from unresolved phase-one realities and create architectural debt.

## 10. Strategic Recommendation

The strategic recommendation for phase two is:

- do not treat it as the next automatic sprint after backend hardening
- treat it as a deliberate platform design program
- keep local and edge execution as a core advantage
- externalize trust, policy, registry, and control-plane concerns in a disciplined way
- make non-functional requirements explicit before promising an internet-facing multi-tenant product

## 11. Conclusion

Phase two is a real future direction, but it should be entered honestly.

It is not merely “more users.”
It is a different class of system.

Therefore the correct architectural stance is:

- finish phase one as a strong personal federation product
- do not collapse local deployment into a cloud-only worldview
- define the hosted layer as registry + trust + policy + control plane + operations gateway
- treat authentication, isolation, reliability, observability, and recovery as first-class drivers before making broad external commitments
