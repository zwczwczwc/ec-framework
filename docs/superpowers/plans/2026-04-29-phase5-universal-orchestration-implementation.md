# Phase 5: Universal Orchestration — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Prove the ec-framework Adapter Contract is universal (not Hermes/OpenClaw-specific), refactor Meta-Member from embedded runtime modules into an independent Agent service, and deliver a visual Agent collaboration flow orchestrator for personal deployments.

**Architecture:** Phase 5 is split into 7 sub-phases executed sequentially. Stage 1 validates universal adaptability with nanobot. Stage 2 extracts the Watchdog into an independent Agent and removes embedded decision logic. Stage 3 adds agent-aware discovery and productizes the dashboard with a visual orchestrator.

**Tech Stack:** Go 1.24, PostgreSQL 18 (lib/pq), Python (nanobot), React 18 + TypeScript + Vite + React Flow (dashboard)

---

## Implementation Status

**Branch:** `phase5-universal-orchestration`
**Status:** Complete — all 12 tasks implemented and tested

| Task | Description | Status |
|------|-------------|--------|
| 1 | Sub-phase breakdown | Done |
| 2 | Nanobot adapter + AgentInfo type | Done |
| 3 | Callback idempotency + soft cancel | Done |
| 4 | Contract v2 decision (docs-only) | Done |
| 5 | Externalize decision logic + Watchdog surface | Done |
| 6 | Meta-member Watchdog-first | Done |
| 7 | Agent-aware descriptors + dispatch hints | Done |
| 8 | Agent-aware node views API | Done |
| 9 | Dashboard frontend shell + embed | Done |
| 10 | Canvas/Workflows/AgentHub UI | Done |
| 11 | Degraded-mode + compat tests | Done |
| 12 | Final verification | Done |

---

## Execution order

1. **Stage 1A** — nanobot adapter + callback validation (Tasks 2–3)
2. **Stage 1B** — contract clarification decision (Task 4)
3. **Stage 2A** — external Watchdog cutover surfaces (Task 5)
4. **Stage 2B** — remove embedded decision logic (Task 5 continued + Task 6)
5. **Stage 3A** — agent-aware discovery + dispatch hinting (Tasks 7–8)
6. **Stage 3B** — dashboard productization (Tasks 9–10)
7. **Verification** — degraded-mode + compat tests + final verification (Tasks 11–12)

---

## Planned file structure

### New files

```
internal/adapters/nanobot_adapter.go       # Nanobot Adapter (7-method, ~200 lines)
internal/adapters/nanobot_adapter_test.go
contracts/node/agent_info.go               # AgentInfo struct for agent-aware discovery
contracts/node/agent_info_test.go
api/dashboard_v2/                          # React 18 + Vite dashboard (replaces dashboard.html)
  src/
    components/
      Canvas.tsx                           # React Flow drag-and-drop orchestrator
      Workflows.tsx                        # Template management tab
      AgentHub.tsx                         # Agent onboarding center tab
    App.tsx
    main.tsx
  index.html
  vite.config.ts
  package.json
  tsconfig.json
```

### Modified files

```
internal/adapters/adapter.go               # CancelTask return type change (Contract v2)
internal/store/store.go                    # Remove watchdog/admission/workflow/refinement methods
internal/store/memory_store.go             # Remove corresponding implementations
internal/store/postgres_store.go           # Remove corresponding implementations
internal/store/schema.sql                  # Drop removed tables
contracts/node/node.go                     # Add AgentInfo to NodeDescriptorView
api/live_runtime.go                        # Remove watchdog/admission/workflow/refinement routes
api/dashboard.go                           # Replace embedded HTML with Vite build output
```

### Deleted files

```
internal/watchdog/                         # Embedded Watchdog (replaced by external nanobot Agent)
internal/admission/                        # Embedded Curator admission service
internal/workflow/                         # Embedded Workflow engine
internal/refinement/                       # Embedded PatternDetector
internal/adapters/curator_adapter.go       # Curator stub (Curator is now a business Agent tool)
```

---

## Task 1: Split implementation into executable sub-phases

**Files:**
- Modify: `docs/superpowers/plans/2026-04-29-phase5-universal-orchestration-implementation.md`

- [x] **Step 1: Add sub-phase breakdown into plan header**
- [x] **Step 2: Verify spec mapping (sections 4, 5, 6 map to sub-phases without overlap)**
- [x] **Step 3: Commit**

---

## Task 2: Implement nanobot Adapter

**Files:**
- Create: `internal/adapters/nanobot_adapter.go`
- Test: `internal/adapters/nanobot_adapter_test.go`

- [ ] **Step 1: Write the failing test**

```go
package adapters_test

import (
    "testing"

    "ec-framework/ec_framework/runtime_go/contracts/node"
    "ec-framework/ec_framework/runtime_go/internal/adapters"
)

func TestNanobotDescribeNode(t *testing.T) {
    a := adapters.NewNanobotAdapter("http://localhost:19000", "")
    desc := a.DescribeNode()
    if desc.NodeID != "nanobot" {
        t.Errorf("expected nanobot, got %s", desc.NodeID)
    }
    if desc.AdapterType != "nanobot" {
        t.Errorf("expected nanobot adapter type, got %s", desc.AdapterType)
    }
}

func TestNanobotGetDynamicState(t *testing.T) {
    a := adapters.NewNanobotAdapter("http://localhost:19000", "")
    state := a.GetDynamicState()
    if state.HealthState != node.NodeHealthStateHealthy {
        t.Errorf("expected healthy, got %s", state.HealthState)
    }
}

func TestNanobotProbeHealth(t *testing.T) {
    // Test with a mock server returning 200
    // Verify ProbeHealth returns healthy when /health returns 200
    // Verify ProbeHealth returns unhealthy when /health returns 503
}

func TestNanobotSubmitTask(t *testing.T) {
    // Test with a mock server returning a chat completion response
    // Verify task is submitted to POST /v1/chat/completions
    // Verify response is correctly parsed
}

func TestNanobotCancelTask(t *testing.T) {
    a := adapters.NewNanobotAdapter("http://localhost:19000", "")
    accepted, err := a.CancelTask(context.Background(), "task-1")
    // nanobot has no native cancel endpoint — should return (false, nil) per Contract v2 best-effort
    if accepted != false {
        t.Error("CancelTask should return false for nanobot (no native cancel)")
    }
    if err != nil {
        t.Errorf("CancelTask should not error, got %v", err)
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd ec_framework/runtime_go && go test ./internal/adapters/... -v`
Expected: FAIL — `NewNanobotAdapter` undefined

- [ ] **Step 3: Write minimal implementation**

```go
package adapters

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "time"

    "ec-framework/ec_framework/runtime_go/contracts/node"
    "ec-framework/ec_framework/runtime_go/contracts/runtime"
)

type NanobotAdapter struct {
    baseURL string
    token   string
    client  *http.Client
}

func NewNanobotAdapter(baseURL, token string) *NanobotAdapter {
    return &NanobotAdapter{
        baseURL: baseURL,
        token:   token,
        client:  &http.Client{Timeout: 30 * time.Second},
    }
}

func (a *NanobotAdapter) DescribeNode() node.NodeDescriptorView {
    return node.NodeDescriptorView{
        NodeID:      "nanobot",
        AdapterType: "nanobot",
        Capabilities: node.CapabilityProfile{
            SupportedTaskTypes: []string{"chat_completion", "python_execution"},
            Protocol:           "openai_compat",
        },
    }
}

func (a *NanobotAdapter) GetDynamicState() node.NodeDynamicState {
    return node.NodeDynamicState{
        HealthState:    node.NodeHealthStateHealthy,
        LifecycleState: node.LifecycleStateActive,
    }
}

func (a *NanobotAdapter) SubmitTask(ctx context.Context, task runtime.RuntimeTask) (runtime.RuntimeTask, error) {
    // POST /v1/chat/completions with task payload
    // Parse response and update task state
}

func (a *NanobotAdapter) SubmitHandoff(ctx context.Context, handoff runtime.RuntimeTask, sourceNodeID string) (runtime.RuntimeTask, error) {
    // Wrap handoff context as message prefix, then SubmitTask
}

func (a *NanobotAdapter) CancelTask(ctx context.Context, taskID string) (bool, error) {
    // nanobot has no native cancel — best-effort: return (false, nil)
    return false, nil
}

func (a *NanobotAdapter) ProbeHealth(ctx context.Context) node.NodeHealthState {
    // GET /health
    // Return Healthy on 200, Unhealthy otherwise
}

func (a *NanobotAdapter) SubscribeEvents(ctx context.Context, consumer func(event runtime.RuntimeEvent)) {
    // No event stream — callback mode only
    // Events arrive via POST /callbacks/result/{id}
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd ec_framework/runtime_go && go test ./internal/adapters/... -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
cd ec_framework/runtime_go
git add internal/adapters/nanobot_adapter.go internal/adapters/nanobot_adapter_test.go
git commit -m "feat: add nanobot adapter with 7-method contract and best-effort cancel"
```

---

## Task 3: Add callback validation for nanobot result reporting

**Files:**
- Modify: `api/live_runtime.go`

- [ ] **Step 1: Verify existing callback route handles nanobot responses**

The existing `POST /callbacks/result/{id}` route should already handle result callbacks from any adapter. Verify that:
1. The callback route accepts the nanobot response format
2. Task state is updated correctly on callback
3. Events are recorded for the callback

- [ ] **Step 2: Add nanobot-specific callback validation if needed**

If the nanobot response format differs from Hermes/OpenClaw, add normalization logic in the callback handler.

- [ ] **Step 3: Write integration test**

Test the full flow: submit task to nanobot adapter -> nanobot processes -> callback with result -> task state updated.

- [ ] **Step 4: Run tests and commit**

```bash
cd ec_framework/runtime_go
git add api/live_runtime.go
git commit -m "feat: add callback validation for nanobot result reporting"
```

---

## Task 4: Contract v2 clarification decision

**Files:**
- Modify: `internal/adapters/adapter.go`
- Create: `docs/superpowers/specs/adapter-contract-v2-proposal.md`

- [ ] **Step 1: Document the Contract v2 proposal**

Based on nanobot adaptation findings (section 4.3 of the spec), document:
1. `CancelTask` returns `(accepted bool, error)` — best-effort semantics
2. `SubscribeEvents` accepts callback mode as an alternative to event streams
3. Any field additions discovered during nanobot adaptation

- [ ] **Step 2: Update Adapter interface if needed**

If the decision is to formalize Contract v2 changes, update the `Adapter` interface in `internal/adapters/adapter.go`:
- Change `CancelTask` return type from `error` to `(bool, error)` if not already done
- Add `CallbackURL() string` method if callback mode needs explicit support

- [ ] **Step 3: Update existing adapters**

Update HermesWebhookAdapter, OpenClawAdapter, HermesBridgeAdapter to match the new interface:
- `CancelTask` returns `(true, nil)` for Hermes (has native cancel)
- `CancelTask` returns `(true, nil)` for OpenClaw (has CancellationToken)
- `CancelTask` returns `(false, nil)` for nanobot (no native cancel)

- [ ] **Step 4: Write the universal Agent onboarding checklist**

Document the 4-step standardized onboarding process:
1. Implement the 7-method Adapter interface
2. Register the node via `POST /nodes/{id}/join`
3. Submit a test task and verify callback
4. Verify health probe works

- [ ] **Step 5: Run all tests and commit**

```bash
cd ec_framework/runtime_go
git add internal/adapters/ docs/superpowers/specs/
git commit -m "feat: formalize Adapter Contract v2 with best-effort CancelTask and onboarding checklist"
```

**Decision:** Contract v2 is documentation-only. The nanobot adapter validated that the current 7-method interface supports callback-only agents without changes. CancelTask best-effort and closed-channel SubscribeEvents are both compatible. The `AgentInfo` addition to `NodeDescriptorView` is additive and non-breaking.

---

## Task 5: External Watchdog cutover surfaces

**Files:**
- Create: `docs/superpowers/specs/watchdog-agent-spec.md`
- Modify: `api/live_runtime.go`

- [ ] **Step 1: Write the Watchdog Agent specification**

Document the external Watchdog nanobot Agent:
- System prompt with Watchdog role definition
- Domain tools: `probe_all_nodes_health()`, `read_node_logs()`, `diagnose_anomaly()`, `attempt_fix()`, `escalate_to_human()`
- Cron schedule: every 5 minutes
- Communication: Watchdog -> runtime via REST API, runtime -> Watchdog via standard Adapter

- [ ] **Step 2: Add runtime API surfaces for Watchdog integration**

Ensure the runtime exposes all APIs the Watchdog needs:
- `GET /nodes` + `GET /health/aggregate` for health probing
- `POST /nodes/{id}/drain` for drain operations (if not exists)
- Governance record creation for Watchdog decisions
- Audit event creation for Watchdog actions

- [ ] **Step 3: Write tests for new API surfaces**

- [ ] **Step 4: Run tests and commit**

```bash
cd ec_framework/runtime_go
git add api/ docs/superpowers/specs/
git commit -m "feat: add runtime API surfaces for external Watchdog Agent integration"
```

---

## Task 6: Remove embedded decision logic

**Files:**
- Delete: `internal/watchdog/`
- Delete: `internal/admission/`
- Delete: `internal/workflow/`
- Delete: `internal/refinement/`
- Delete: `internal/adapters/curator_adapter.go`
- Modify: `internal/store/store.go` — remove watchdog/admission/workflow/refinement methods
- Modify: `internal/store/memory_store.go` — remove corresponding implementations
- Modify: `internal/store/postgres_store.go` — remove corresponding implementations
- Modify: `internal/store/schema.sql` — drop removed tables
- Modify: `api/live_runtime.go` — remove watchdog/admission/workflow/refinement routes

- [ ] **Step 1: Remove internal packages**

Delete the following directories and files:
- `internal/watchdog/`
- `internal/admission/`
- `internal/workflow/`
- `internal/refinement/`
- `internal/adapters/curator_adapter.go`

- [ ] **Step 2: Remove StateStore methods**

Remove from `internal/store/store.go`:
- `SaveMetaMemberConfig`, `GetMetaMemberConfig`
- `SaveWorkflowTemplate`, `GetWorkflowTemplate`, `ListWorkflowTemplates`, `ListWorkflowTemplatesFiltered`
- `SaveWorkflowInstance`, `GetWorkflowInstance`, `ListWorkflowInstances`
- `SaveAdmissionReport`, `GetAdmissionReport`, `ListAdmissionReports`

Remove corresponding implementations from `memory_store.go` and `postgres_store.go`.

- [ ] **Step 3: Update schema.sql**

Drop tables that are no longer needed:
- `meta_member_configs`
- `workflow_templates`
- `workflow_instances`
- `admission_reports`

Keep: `contracts/workflow/`, `contracts/admission/`, `contracts/meta/` type definitions (data models needed by the orchestrator).

- [ ] **Step 4: Remove API routes**

Remove from `api/live_runtime.go`:
- `/meta-members` and `/meta-members/{role}/config` routes
- `/workflows` and `/workflows/{id}` routes
- `/admissions` and `/admissions/{id}` routes

- [ ] **Step 5: Fix all compilation errors**

Update any remaining references to deleted packages. The `LiveRuntime` struct should no longer reference watchdog, admission, workflow, or refinement.

- [ ] **Step 6: Run full test suite**

Run: `cd ec_framework/runtime_go && go test ./...`
Expected: ALL PASS (with reduced test count due to removed packages)

- [ ] **Step 7: Commit**

```bash
cd ec_framework/runtime_go
git add -A
git commit -m "refactor: remove embedded watchdog/admission/workflow/refinement modules for external Agent cutover"
```

---

## Task 7: Add AgentInfo contract and agent-aware discovery

**Files:**
- Create: `contracts/node/agent_info.go`
- Test: `contracts/node/agent_info_test.go`
- Modify: `contracts/node/node.go` — add `Agents []AgentInfo` to `NodeDescriptorView`

- [ ] **Step 1: Write the failing test**

```go
package node_test

import (
    "testing"
    "ec-framework/ec_framework/runtime_go/contracts/node"
)

func TestAgentInfoFields(t *testing.T) {
    a := node.AgentInfo{
        ID:          "py-runner",
        Name:        "Python Runner",
        Description: "Executes Python scripts",
        Capabilities: []string{"python_execution", "data_analysis"},
        Online:      true,
    }
    if a.ID != "py-runner" {
        t.Errorf("expected py-runner, got %s", a.ID)
    }
}

func TestNodeDescriptorViewIncludesAgents(t *testing.T) {
    desc := node.NodeDescriptorView{
        NodeID:      "nanobot-1",
        AdapterType: "nanobot",
        Agents: []node.AgentInfo{
            {ID: "py-runner", Name: "Python Runner", Online: true},
        },
    }
    if len(desc.Agents) != 1 {
        t.Errorf("expected 1 agent, got %d", len(desc.Agents))
    }
    if desc.Agents[0].ID != "py-runner" {
        t.Errorf("expected py-runner, got %s", desc.Agents[0].ID)
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

- [ ] **Step 3: Write implementation**

```go
package node

type AgentInfo struct {
    ID           string   `json:"id"`
    Name         string   `json:"name"`
    Description  string   `json:"description,omitempty"`
    Capabilities []string `json:"capabilities,omitempty"`
    Online       bool     `json:"online"`
}
```

Add `Agents []AgentInfo` field to `NodeDescriptorView` with `json:"agents,omitempty"` for backward compatibility.

- [ ] **Step 4: Update adapters to populate Agents**

Update each adapter's `DescribeNode()` to populate the `Agents` field:
- NanobotAdapter: `[{ID: "py-runner", Name: "Python Runner", ...}]`
- HermesWebhookAdapter: `[{ID: "hermes-default", Name: "Hermes Default", ...}]`
- OpenClawAdapter: `[{ID: "code-reviewer", ...}, {ID: "data-analyzer", ...}, {ID: "ops-bot", ...}]`

- [ ] **Step 5: Run tests and commit**

```bash
cd ec_framework/runtime_go
git add contracts/node/ internal/adapters/
git commit -m "feat: add AgentInfo contract and agent-aware node descriptors"
```

---

## Task 8: Add dispatch hinting for target_agent_id

**Files:**
- Modify: `internal/dispatch/` — parse `target_agent_id` from payload
- Modify: `internal/adapters/` — pass `target_agent_id` to adapter implementations

- [ ] **Step 1: Update dispatch to extract target_agent_id**

When dispatching a task, check the task payload for a `target_agent_id` field. If present, pass it to the adapter so the adapter can route to the correct internal agent.

- [ ] **Step 2: Update adapter implementations**

Each adapter should handle `target_agent_id` in its `SubmitTask` implementation:
- If `target_agent_id` is specified, route to that agent within the node
- If not specified, use default routing behavior

- [ ] **Step 3: Write tests**

Test that dispatch correctly extracts and passes `target_agent_id`. Test that adapters handle it correctly.

- [ ] **Step 4: Run tests and commit**

```bash
cd ec_framework/runtime_go
git add internal/dispatch/ internal/adapters/
git commit -m "feat: add dispatch hinting for target_agent_id routing"
```

---

## Task 9: Build dashboard v2 with visual orchestrator

**Files:**
- Create: `api/dashboard_v2/` — React 18 + Vite + React Flow project
- Modify: `api/dashboard.go` — serve Vite build output instead of embedded HTML

- [ ] **Step 1: Initialize Vite + React project**

```bash
cd ec_framework/runtime_go/api
npm create vite@latest dashboard_v2 -- --template react-ts
cd dashboard_v2
npm install reactflow
```

- [ ] **Step 2: Implement Canvas tab**

React Flow drag-and-drop canvas:
- Left panel: Agent list grouped by Node (from `GET /nodes`)
- Drag Agent onto canvas
- Draw connections between Agents
- Double-click connection to edit properties (trigger condition, handoff mode, approval requirement)
- "Deploy" button generates WorkflowTemplate and saves via `POST /workflows`
- Real-time Agent online status (green/yellow/red)

- [ ] **Step 3: Implement Workflows tab**

- List workflow templates from StateStore
- Activate / deactivate / edit templates
- Instance execution history
- Copy template to create new
- Import / export template JSON

- [ ] **Step 4: Implement Agent Hub tab**

- List connected Nodes with expandable Agent cards
- Agent capability cards (name, description, capability tags, online status)
- "Add New Agent" wizard (based on universal onboarding checklist from Task 4)
- Configure Adapter parameters (URL, Token)
- "Test Connection" button (calls ProbeHealth)

- [ ] **Step 5: Build and embed**

Build the Vite project and configure `dashboard.go` to serve the built assets instead of the embedded HTML.

- [ ] **Step 6: Remove ECD_DEV_DASHBOARD gate**

Remove the `ECD_DEV_DASHBOARD` environment variable check. Dashboard is now a product feature, enabled by default.

- [ ] **Step 7: Run tests and commit**

```bash
cd ec_framework/runtime_go
git add api/dashboard_v2/ api/dashboard.go
git commit -m "feat: build dashboard v2 with visual orchestrator (Canvas, Workflows, Agent Hub)"
```

---

## Task 10: Dashboard productization polish

**Files:**
- Modify: `api/dashboard_v2/src/` — UI polish, error handling, loading states

- [ ] **Step 1: Add loading states and error handling**

Every tab should show:
- Loading spinner while fetching data
- Error message when API calls fail
- Empty state when no data exists

- [ ] **Step 2: Add responsive layout**

Ensure the dashboard works on common screen sizes (1024px minimum for the orchestrator).

- [ ] **Step 3: Add keyboard accessibility**

- Tab navigation between panels
- Enter/Space to activate buttons
- Escape to close modals

- [ ] **Step 4: Run TypeScript tests**

```bash
cd ec_framework/runtime_go/api/dashboard_v2
npm test
```

- [ ] **Step 5: Commit**

```bash
git add api/dashboard_v2/
git commit -m "feat: dashboard productization — loading states, error handling, accessibility"
```

---

## Task 11: Degraded-mode and compatibility tests

**Files:**
- Create: `integration/nanobot_e2e_test.go`
- Create: `integration/watchdog_cutover_test.go`

- [ ] **Step 1: Write nanobot E2E test**

Test the full nanobot lifecycle:
1. Register nanobot as a Node via `POST /nodes/nanobot-1/join`
2. Submit a task via `POST /ingress`
3. Verify task is dispatched to nanobot adapter
4. Simulate callback with result via `POST /callbacks/result/{id}`
5. Verify task state is updated
6. Query health via `GET /nodes/nanobot-1/health`

- [ ] **Step 2: Write degraded-mode test**

Test that the runtime works correctly when:
- nanobot is unreachable (task should fail gracefully)
- CancelTask returns false (best-effort, no error)
- Callback is delayed (task stays in running state)

- [ ] **Step 3: Write compatibility test**

Verify that existing Hermes and OpenClaw adapters still work after:
- Contract v2 CancelTask signature change
- AgentInfo addition to NodeDescriptorView (omitempty, backward compatible)
- Removal of embedded modules

- [ ] **Step 4: Run all tests**

```bash
cd ec_framework/runtime_go
go test -race ./...
```

Expected: ALL PASS

- [ ] **Step 5: Commit**

```bash
git add integration/
git commit -m "test: add nanobot E2E, degraded-mode, and compatibility integration tests"
```

---

## Task 12: Final verification and documentation update

- [ ] **Step 1: Run complete test suite**

```bash
cd ec_framework/runtime_go
go test -race -cover ./...
```

```bash
cd ec_framework/entry_ts
npm test
```

- [ ] **Step 2: Verify Stage 1 acceptance criteria**

- [ ] nanobot as Node in runtime registered successfully
- [ ] Task submitted to nanobot via ec-framework entry and full receipt received
- [ ] Health check can query nanobot status
- [ ] Adapter Contract v2 proposal output
- [ ] Universal Agent onboarding checklist document output

- [ ] **Step 3: Verify Stage 2 acceptance criteria**

- [ ] Watchdog runs as independent nanobot Agent
- [ ] Scheduled inspection detects health status of all registered Nodes
- [ ] Anomaly diagnosis results automatically create GovernanceRecord + AuditEvent
- [ ] watchdog/admission/workflow/refinement modules deleted from runtime
- [ ] Go full test suite passes

- [ ] **Step 4: Verify Stage 3 acceptance criteria**

- [ ] Orchestrator canvas supports dragging Agents and connecting them
- [ ] Deployed workflows can be executed by runtime (entry submit -> flow along connection path)
- [ ] Agent Hub shows all connected Agents and their capabilities
- [ ] "Add New Agent" wizard works (verified with nanobot example)
- [ ] Dashboard enabled by default, ECD_DEV_DASHBOARD gate removed
- [ ] Go full test suite + TypeScript full test suite pass

- [ ] **Step 5: Update progress documentation**

Update `docs/plans/mvp-progress.md` with Phase 5 completion status.

- [ ] **Step 6: Final commit**

```bash
git add docs/
git commit -m "docs: update progress board to reflect Phase 5 completion"
```
