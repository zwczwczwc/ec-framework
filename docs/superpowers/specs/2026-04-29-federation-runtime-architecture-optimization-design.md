# Federation Runtime Architecture Optimization Design

## 1. Document Positioning

This document records the approved architecture optimization direction for `ec-framework` based on the current standards, current implementation, and current collaboration goals.

It does not replace the existing standards layer or product layer. Instead, it clarifies how the current framework should evolve to better support:

- reusable remote agent capability
- multi-node federation inside a shared governance boundary
- future multi-company federation without forcing it as the default deployment model
- task handoff with mandatory result closure
- node-level registration plus agent-level discovery and targeting

This document is an optimization design, not a rewrite proposal. The goal is to preserve the correct parts of the current architecture and tighten the parts that are still only partially realized.

## 2. Scope and Goal

The goal of this design is to answer four questions clearly:

1. How should `Company`, `Department`, `Node`, `Agent`, and `Main Agent` be used in the current product?
2. How should remote agent instances be discovered and reused?
3. Whether registry/discovery must exist, and whether they must be split into a separate registry-center product?
4. Whether bidirectional closure is required, and how to support it without over-binding the platform to a single callback mechanism?

## 3. Current Assessment

The current framework direction is fundamentally reasonable.

The strongest parts of the existing standards and design are:

- clear separation between standards and product implementation
- clear separation between runtime semantics and adapter translation
- explicit distinction between static declaration and dynamic runtime state
- correct recognition that Hermes is a concrete node target, not the platform itself
- correct recognition that the runtime is a federation core, not just a message forwarder

The current issues are not primarily conceptual failures. They are architecture gaps where the standards already imply stronger semantics than the implementation has fully realized.

The key gaps are:

- `Company` and `Department` are still too easy to misread as deployment labels instead of governance/capability labels
- registration and discovery exist in design intent, but are not yet treated strongly enough as first-class runtime modules
- remote agent reuse needs a clearer model than plain node-level dispatch
- handoff semantics need to clearly distinguish task transfer from conversation ownership transfer
- result closure is still too easy to interpret as optional or callback-only

## 4. Core Product Positioning

`ec-framework` should be positioned as an **agent federation runtime for heterogeneous agent instances**.

Its purpose is not to unify all internal implementations of Hermes, OpenClaw, Nanobot, or future frameworks.

Its purpose is to let them participate in a shared federation runtime with:

- shared task semantics
- shared handoff semantics
- shared governance hooks
- shared observability and auditability
- reusable remote execution capability

A remote agent instance should be reusable in a way similar to calling a local subagent, but the semantics are different from local skill invocation.

A local skill is a tool fragment.
A remote agent is a governed execution subject.

Therefore, the platform should support this product principle:

> One agent framework instance should be able to call another heterogeneous agent instance similarly to how it calls a local subagent, but this must be expressed as federated task collaboration with governance, audit, constraints, and result closure rather than as ungoverned local function expansion.

## 5. Organization and Runtime Entity Model

### 5.1 Company

`Company` should be treated as a **governance, trust, permission, and audit boundary**.

It should not be treated by default as:

- a single framework instance
- a single process
- a single machine
- a single deployment unit

The default interpretation should be organizational and governance-oriented.

### 5.2 Department

`Department` should be treated first as a **capability domain, installation domain, and responsibility domain**, not as an administrative org-chart department.

This allows `Department Package` to remain meaningful as an installable capability unit without forcing the platform to model real-world HR structures.

A department in the current product should answer questions like:

- which capability domain does this belong to?
- what package/install scope does this operate in?
- what responsibility domain does this task or asset belong to?

It should not yet be treated as a full organizational tree object.

#### Department Scope Decision

`Department` should be **company-scoped by default**.

This means:

- a department belongs to exactly one `Company`
- multiple nodes inside the same company may advertise support for the same department
- node-level participation in a department is expressed through node capability declaration and agent exposure, not by redefining the department itself as node-scoped

A node may therefore:

- support zero departments
- support one department
- support multiple departments within its owning company

This keeps department identity stable while allowing flexible multi-node participation.

In practical terms:

- `Department` defines the capability/responsibility/install domain
- `Node` defines which runtime carrier currently participates in that domain
- `Agent` defines which execution subject inside the node can serve that domain

### 5.3 Node

`Node` should be the **runtime registration and governance carrier**.

A concrete Hermes instance, OpenClaw instance, Nanobot instance, or other runtime endpoint should normally be modeled as a `Node`.

A node is the primary runtime unit for:

- registration
- lifecycle
- health
- isolation
- governance
- high-level routing eligibility

### 5.4 Agent

`Agent` should be the **execution subject exposed by a node**.

A node may expose one or more agents. These may represent:

- a single default execution agent
- multiple persistent agents with different workspaces
- role-specialized agents inside a single node
- managed workspace agents in a heterogeneous external framework

### 5.5 Main Agent

`Main Agent` must remain a **role**, not a fixed product object.

It represents the agent that currently carries primary coordination responsibility for a given task context.

It is not globally unique, and it is not hard-bound to Hermes.

#### Main Agent Persistence Decision

`Main Agent` should be persisted as a **task-scoped coordination binding**, not as a standalone global runtime entity.

In practical terms, each runtime task should carry a binding equivalent to:

- `main_agent_node_id`
- `main_agent_id` (when agent-granular identity is known)
- `main_agent_binding_reason` or equivalent binding provenance
- `main_agent_bound_at`

This binding is related to, but not identical to:

- current execution ownership
- current handoff source/target
- current user entry node

The main-agent binding answers:

- who currently holds primary coordination responsibility for this task context

It does not necessarily answer:

- who is currently executing the active sub-step
- who owns the latest downstream handoff execution segment

This distinction is required so that:

- upstream coordination may remain stable while execution moves downstream
- audit can distinguish coordination responsibility from execution responsibility
- handoff chains do not silently overwrite coordination semantics

## 6. Default Deployment Model

The default current implementation model should be:

> **single company, multiple nodes**

This means:

- Hermes, OpenClaw, Nanobot, Curator, and similar instances default to different nodes under the same company
- different frameworks do not automatically imply different companies
- multiple companies remain part of the long-term federation semantics, but are not the default deployment assumption

Different companies should only be introduced when there is a real governance or trust boundary separation.

## 7. Handoff Semantics

### 7.1 Default Meaning of Handoff

The default meaning of `handoff` should be:

> **transfer task execution responsibility, not user relationship ownership**

This means:

- the upstream entry node keeps user-facing ownership by default
- downstream nodes receive standardized task responsibility
- downstream nodes return standardized progress and result information to the upstream responsibility chain
- the upstream side decides how to answer the user, request more input, continue orchestration, or conclude the task

### 7.2 Two Types of Handoff

#### Task Handoff

Task Handoff should be the default mode.

It transfers:

- execution responsibility
- stage responsibility
- standardized context
- routing and constraint context

It does not transfer:

- user conversation ownership
- final answer ownership
- primary entry responsibility

#### Conversation Handoff

Conversation Handoff should exist only as a special governed mode.

It transfers:

- user interaction ownership
- direct reply authority
- conversation control responsibility

This must not be the default mode and should require explicit policy allowance or approval.

#### Policy Control Point

The policy decision for Conversation Handoff should be owned by the runtime governance layer.

In practical terms:

- governance hooks or the runtime policy engine decide whether Conversation Handoff is allowed
- discovery may expose only agents/nodes that are structurally eligible
- resolution may select among eligible candidates
- adapters must not unilaterally upgrade Task Handoff into Conversation Handoff

### 7.3 Practical Consequence

For the current Hermes-centered user interaction scenario, the default should always be Task Handoff.

If a user asks Hermes a question and Hermes delegates work to other agent instances, the downstream nodes must return standardized results to Hermes or the upstream runtime chain. The downstream node should not be assumed to directly conclude the user interaction unless Conversation Handoff is explicitly invoked.

## 8. Registration, Discovery, and Resolution Architecture

### 8.1 Architecture Judgment

The platform needs explicit registration and discovery semantics.

However, it does **not** currently need a separately deployed “registry center product”.

The correct optimization direction is:

> keep Registry, Discovery, and Resolution as explicit first-class modules inside Runtime Core

### 8.2 Static Declaration Layer

The static declaration layer should contain:

- Company Card
- Node Card
- Department/capability declarations
- stable agent exposure metadata where appropriate

This layer defines what a company or node claims to be in stable terms.

### 8.3 Registry Layer

The registry layer should define runtime presence facts.

It is responsible for:

- join
- renew
- leave
- expire
- runtime node presence
- binding runtime registration to static node identity
- lifecycle and health state recording
- latest known agent advertisement snapshot

It is not responsible for final routing decisions.

### 8.4 Discovery Layer

The discovery layer should combine:

- static declaration
- company scope
- department/capability scope
- current registration state
- health state
- lifecycle state
- governance eligibility

It should output:

- node candidate views
- agent candidate views
- availability views for coordination and execution

#### Discovery Boundary Decision

Discovery is responsible for producing **eligible candidate sets**, not final target choice.

That means discovery should apply hard filters such as:

- company boundary mismatch
- department/capability mismatch
- lifecycle disqualification (`left`, `retired`, `replaced`, equivalent)
- health disqualification (`unavailable`, `isolated`, equivalent)
- governance rules that make a node/agent categorically ineligible

Discovery should not apply soft preference ranking or final route arbitration.

### 8.5 Resolution Layer

The resolution layer should choose actual targets from discovery candidates.

It should include:

- main-agent resolution
- task target resolution
- handoff target resolution
- reroute/failover decisions
- policy-aware preference application

Resolution should not be hidden inside adapters.

#### Resolution Boundary Decision

Resolution consumes discovery-approved candidates and performs:

- ranking
- tie-breaking
- fallback selection
- preference strategy application
- final target selection for current execution

If policy is expressed as a hard prohibition, it should be enforced in discovery eligibility. If policy is expressed as a preference or routing strategy, it should be enforced in resolution.

## 9. Watchdog-Assisted Runtime Maintenance

The platform should not make Watchdog the registry or discovery authority itself.

Instead, the recommended split is:

- **Registry/State Store** remains the authoritative fact layer
- **Watchdog** acts as runtime supervisor and reconciliation executor

Watchdog should be responsible for:

- active health probing
- heartbeat/lease expiry checks
- catalog reconciliation triggers
- recovery detection
- degradation/unavailability detection
- isolation or reroute suggestions

It should not become the sole owner of:

- static declaration
- registration authority
- discovery truth
- routing decisions
- task orchestration outcomes

#### Watchdog Suggestion Boundary

When Watchdog produces isolation or reroute suggestions, those suggestions should be treated as **advisory inputs** unless an explicit governance policy authorizes automatic execution.

Therefore:

- Watchdog may detect and recommend
- Registry/State Store records resulting authoritative state
- Discovery consumes authoritative state
- Resolution and orchestrator decide next execution behavior unless policy explicitly permits automatic watchdog-triggered actions

This gives the architecture a lighter implementation path while preserving correct semantics.

## 10. Persistence Model

### 10.1 What Must Be Persisted

The following should be persisted as authoritative facts:

#### Static declarations
- company identity and metadata
- node identity and stable capabilities
- department/capability scope metadata

#### Dynamic node runtime state
- node registration state
- current lifecycle state
- current health state
- lease/heartbeat timestamps
- last seen timestamps
- runtime presence/session binding

#### Latest agent advertisement snapshot
- node-scoped agent identities
- capability tags
- workspace scope
- targeting policy
- latest advertised metadata version

### 10.2 What Should Not Be the Primary Persisted Truth

Composed discovery views should not be treated as the primary authoritative persistence layer.

They may be cached or materialized for performance, but the primary truth should remain:

- static declaration facts
- dynamic runtime registration facts
- latest advertised agent catalog facts

## 11. Automatic Registration and Update Flow

### 11.1 Node Join

When a node joins:

1. it binds to its static identity and company scope
2. it registers runtime presence
3. it advertises its current agent catalog or agent catalog version
4. it becomes eligible for discovery once active and healthy enough

### 11.2 Renew / Heartbeat

While alive, a node should periodically renew:

- presence validity
- last seen timestamp
- health snapshot
- optionally load/availability signals
- current agent catalog version

### 11.3 Leave

When a node exits normally:

- it should explicitly leave/deregister
- runtime should mark it leaving/left
- discovery should stop routing new work to it
- historical facts remain queryable

### 11.4 Expire

When a node disappears abnormally:

- watchdog or lease logic detects heartbeat expiry
- runtime marks the node unavailable/expired-like
- discovery removes it from active candidate pools
- orchestrator decides how affected tasks should be recovered, rerouted, or failed

### 11.5 Agent Catalog Update

Agent-level exposure should be updated through a node-managed advertisement model.

Recommended update pattern:

- node advertises an `agent_catalog_version`
- watchdog or runtime compares versions over time
- on version change, the runtime refreshes the full agent catalog snapshot
- node-side events may also proactively announce agent additions/removals/changes

The preferred practical strategy is:

> event-driven update plus heartbeat-based reconciliation

#### Agent Advertisement Authority and Freshness

The authoritative source of agent exposure should be:

- static declaration for stable node identity and broad capability intent
- live node advertisement for current callable agent catalog

If stable declaration and live advertisement differ:

- static declaration remains authoritative for node identity, company scope, and broad declared capability envelope
- live advertisement remains authoritative for current callable agent list, targetability, and workspace-level exposure

If live advertisement becomes stale while node heartbeat remains valid:

- previously known agent catalog may remain queryable as stale metadata
- stale agents must not be treated as fully targetable without policy allowing stale fallback
- discovery should downgrade targetability confidence until a fresh catalog is reconciled

A catalog should be considered stale when any of the following is true:

- its version is older than the latest known node-advertised version
- it has exceeded the allowed freshness TTL since `advertised_at`
- watchdog or runtime has positive evidence that the catalog can no longer be trusted

Default behavior for stale catalogs should be:

- node-targeted routing may still be allowed if node health and governance remain eligible
- agent-targeted routing should be disallowed by default until a fresh catalog is reconciled
- stale entries may remain visible for audit and diagnostics, but not as normal precise targeting candidates

## 12. Node-Level Registration, Agent-Level Discovery, Dual-Granularity Invocation

### 12.1 Core Principle

The platform should adopt this principle:

> **Node is the registration subject. Agent is the resolvable execution subject.**

### 12.2 Why This Model

This model preserves three important things at once:

1. clean federation-level governance boundaries
2. remote agent reuse at finer granularity than whole-node black-box invocation
3. internal autonomy for heterogeneous frameworks

### 12.3 Registration Granularity

Registry should only register nodes as top-level dynamic runtime subjects.

It should not expand every internal persistent agent into a top-level federation node.

### 12.4 Discovery Granularity

Discovery should expose two levels:

#### Node Discovery View
- which nodes are alive
- which nodes are healthy enough
- which nodes belong to which company/departments
- which nodes can receive new work

#### Agent Discovery View
For each node, expose agents with at least:

- `agent_id`
- `display_name`
- `workspace_scope`
- `capabilities`
- `role_tags`
- `availability`
- `constraints`
- `targetability`
- `department_scope`

#### Department Evaluation Rule

Department eligibility should be evaluated at **both node level and agent level**.

The rule should be:

- node level declares which departments the node may serve at all
- agent level declares which subset of those departments the agent may specifically serve

Therefore:

- an agent cannot serve a department that its owning node does not advertise
- a node may advertise a broader department set than any single agent under it
- resolution may only target an agent when both node-level and agent-level department eligibility are satisfied

### 12.5 Identity Model

Agent identity should be **node-scoped**.

That means:

- `agent_id` is unique within a node
- global selection should resolve through `(node_id, agent_id)`

This avoids wrongly turning every internal workspace agent into a free-floating top-level federation object.

### 12.6 Invocation Modes

The runtime should support two invocation modes:

#### Node-targeted invocation
Specify only:
- `target_node_id`

Do not specify:
- `target_agent_id`

Meaning:
- the target node decides internally which agent should handle the task

#### Agent-targeted invocation
Specify both:
- `target_node_id`
- `target_agent_id`

Meaning:
- the upstream side wants a specific agent within the target node to handle the task

This is required to support reuse of specific persistent agents, specific workspaces, and role-specialized remote execution subjects.

#### Targeted Invocation Fallback Rule

If `target_agent_id` is supplied and the target node is reachable, but the requested agent is missing, not targetable, or no longer eligible, the default behavior should be:

- **fail explicitly**
- do not silently downgrade to node-targeted execution

A policy-controlled fallback to node-targeted execution may be allowed in the future, but it must be explicit, auditable, and opt-in. Silent fallback would break caller intent and make workspace- or role-specific routing unreliable.

The failure contract should be:

- if the target is rejected before downstream execution begins, record a handoff/task submission rejection without opening an active downstream execution segment
- if the target becomes ineligible after an active downstream execution segment exists, treat it as runtime execution failure/recovery handling rather than simple submission rejection

This distinction is required for correct persistence, retries, and audit interpretation.

### 12.7 Responsibility Boundary

Runtime is responsible for:

- cross-node discovery and resolution
- policy checks
- handoff routing
- ownership and closure semantics
- whether precise targeting is allowed

Node is responsible for:

- internal agent scheduling
- internal workspace management
- routing to the requested agent when `target_agent_id` is specified
- explicit failure when the requested agent cannot be targeted

### 12.8 Main Agent and Internal Agent Scheduling

Main Agent should not be forced to route every internal sub-agent call inside a node.

The preferred split is:

- cross-node collaboration is governed by Runtime/Main-Agent/Resolver logic
- node-internal scheduling remains node-autonomous

This preserves federation semantics without over-centralizing every internal execution detail.

## 13. Bidirectional Closure Requirement

### 13.1 Required Conclusion

Under the approved Task Handoff model, bidirectional closure should be treated as mandatory.

More precisely:

> any node that participates in federated task handoff must provide standardized status and result return capability through its adapter

### 13.2 Why It Is Mandatory

If upstream user responsibility remains at the entry side, then downstream execution without standardized return flow breaks:

- task state progression
- handoff responsibility chain
- user-facing answer convergence
- governance traceability
- runtime observability

In the Hermes scenario, if Hermes delegates work but cannot reliably receive standardized completion/failure/input-required state from downstream nodes, the user interaction cannot be completed coherently.

### 13.3 Closure Is Not Callback-Only

Closure must not be narrowed into one network mechanism.

Closure should instead mean:

> the runtime can continue to receive standardized task progress and result semantics after dispatch, and can use them to drive the unified state machine

Valid implementation forms include:

- callback
- polling
- event subscription
- adapter-side bridge translation

What is mandatory is the **closure semantics**, not a single transport mechanism.

### 13.4 Minimum Closure State Semantics

Any node participating in handoff closure must be able to return standardized semantics sufficient to map into both **task-level states** and **handoff-segment states/events**.

#### Task-level states

At task level, the platform must support at least:

- `created`
- `in-progress`
- `input-required`
- `completed`
- `failed`
- `cancelled`

`timeout` is not a separate canonical task state in this design. It is a runtime condition that must be resolved into:

- explicit failure
- explicit recovery flow
- explicit cancellation

but never implicit success.

#### Handoff-segment states/events

At handoff-segment level, the platform must support at least:

- `submitted`
- `accepted`
- `in-progress`
- `partial-output` event
- `input-required`
- `completed`
- `failed`
- `cancelled`
- `timed-out` condition requiring runtime recovery decision

The interpretation rules should be:

- `partial-output` is an event layered onto an active `in-progress` segment, not a terminal state
- `input-required` is a resumable blocking state, not a terminal success/failure state
- `accepted` means the downstream side has taken responsibility for the segment but has not yet completed it
- duplicate terminal closure for the same task/handoff segment must be treated idempotently
- abandonment or unreachable downstream execution must not be silently treated as success; it must surface as timeout, failure, or explicit recovery handling

### 13.5 Ownership Chain Decision

The canonical task ownership chain should be treated as **linear at the handoff control level** for the current design.

This means:

- a task has one current coordination binding
- a handoff transfers one active downstream execution responsibility at a time
- final task closure is authoritative only when recognized by the upstream runtime/orchestrator that still owns the user-facing responsibility chain

Future fan-out/fan-in orchestration may be introduced later, but it should not be assumed in this design. The current design should optimize for auditable linear responsibility transfer and closure.

#### Ownership Persistence Fields

At minimum, runtime persistence should distinguish:

- `coordination_owner_node_id`
- `coordination_owner_agent_id` when known
- `execution_owner_node_id`
- `execution_owner_agent_id` when known
- `current_handoff_id` when a downstream execution segment is active
- `upstream_responsibility_node_id` or equivalent parent responsibility reference

The operational rule should be:

- coordination ownership remains with the upstream/main-agent side unless explicitly rebound
- execution ownership moves to the downstream handoff target when the handoff segment is accepted
- when a downstream segment completes, execution ownership returns to the upstream responsibility chain unless a new handoff segment is immediately opened
- final user-facing closure remains under the coordination owner recognized by the runtime

## 14. Adapter Contract Optimization Direction

The current seven-method adapter skeleton remains broadly correct and does not need to be abandoned.

However, its semantics must be tightened.

### 14.1 `describeNode()`

This should continue to expose node identity and capability profile, but should also be treated as the node’s stable exposure point for node-scoped agent metadata when available.

It should support describing:

- node identity
- capability profile
- company scope
- exposed agent list or stable agent view metadata

### 14.2 `getDynamicState()`

This should remain the dynamic snapshot entry point for node runtime state and should continue to map to:

- availability
- load hint
- last seen
- health hint
- runtime warnings

It may also participate indirectly in determining whether agent-targeted invocation is currently viable.

### 14.3 `submitTask(taskPayload)`

This should preserve:

- platform `task_id`
- `trace_id`
- external execution reference
- accepted/not accepted result
- execution mode hint (`sync`, `async`, `callback`, `polling`, `subscription`)

Task payload should be treated as standardized platform task context, not as a node-private object model.

### 14.4 `submitHandoff(handoffPayload)`

This should not be treated as a weak alias of `submitTask()`.

It should preserve explicit handoff semantics including:

- handoff relationship identity
- parent/child responsibility linkage
- downstream external reference
- expected closure return semantics

### 14.5 `cancelTask(taskId)`

Cancel semantics should be explicit enough to distinguish at least:

- accepted cancel
- soft-rejected cancel
- unsupported cancel
- already terminal
- target unknown/not found

This keeps cancel behavior inside the same federated closure model.

### 14.6 `probeHealth()`

This remains the active probe entry point for watchdog and health reconciliation.

It should continue to map node-specific health outcomes into platform health categories.

### 14.7 `subscribeEvents()`

This method should be treated as one valid closure/event return channel, but not as a strict requirement that every external node natively support streaming subscriptions.

If the node cannot provide native event subscription, the adapter may bridge closure semantics through:

- callback translation
- polling translation
- other standardized bridge logic

The important requirement is:

- adapter must expose a standard return-flow semantic surface to the runtime

## 15. Result Return Semantics

The runtime should freeze a standardized result return semantic object with at least:

- `result_type`
- `summary`
- `outputs`
- `error_info`
- `partial_outputs`
- `input_request`
- `completed_at`

This is needed so that adapters do not each invent incompatible result structures.

The semantics should map as follows:

- `result_type=success` maps to `completed`
- `result_type=failure` maps to `failed`
- `result_type=cancelled` maps to `cancelled`
- `input_request` present maps to `input-required`
- `partial_outputs` present without terminal result maps to `in-progress` plus partial-output event semantics
- missing completion after timeout/reachability loss must map to timeout/failure/recovery handling, never implicit success

Duplicate terminal result submission for the same task or handoff segment should be idempotent and auditable.

## 16. Canonical Identity Rules

The implementation plan must treat the following identifiers as canonical:

- `company_id` for governance boundary identity
- `department_id` for company-scoped capability/install/responsibility domain identity
- `node_id` for runtime carrier identity
- `agent_id` as node-scoped execution-subject identity
- `task_id` for runtime task identity
- `handoff_id` for responsibility-transfer identity

Global agent targeting must resolve through `(node_id, agent_id)`.

Closure and audit records should retain references to both:

- the current immediate `handoff_id` when applicable
- the owning `task_id`

This is required so that result return, responsibility transfer, and final closure remain queryable at both task level and handoff-segment level.

## 17. Recommended Overall Optimization Path

The recommended architecture optimization path is:

1. Preserve the standards/product separation and existing runtime/adaptor split
2. Re-anchor `Company` as governance boundary rather than instance boundary
3. Re-anchor `Department` as capability/install/responsibility domain
4. Treat current deployment as single-company multi-node by default
5. Formalize Registry, Discovery, and Resolution as explicit Runtime Core modules
6. Keep registry inside runtime rather than splitting out a separate registry-center product
7. Use Watchdog to assist lease expiry, health reconciliation, and catalog refresh
8. Persist static declaration facts, dynamic node registration state, and latest agent advertisement snapshot
9. Register nodes at node granularity, discover and resolve callable agents at agent granularity
10. Treat handoff as task transfer by default, not conversation ownership transfer
11. Make standardized closure mandatory for handoff participants
12. Treat callback, polling, subscription, and bridge approaches as equivalent closure mechanisms as long as they satisfy platform semantics

## 18. Final Judgment

The current framework is worth continuing and optimizing.

The architecture does not need to be abandoned or rewritten from scratch.

The correct path is to tighten the following four judgments into explicit architecture law:

1. `Company` is not an instance; `Node` is the runtime carrier instance.
2. `Department` should first mean capability/install/responsibility domain, not administrative org tree.
3. Registration is node-level; discovery and targeting refine to node-contained agents.
4. Handoff transfers task execution responsibility by default, so standardized result closure is mandatory.

Once these are made explicit, the existing runtime, adapter, watchdog, and governance directions become much more coherent and extensible.
