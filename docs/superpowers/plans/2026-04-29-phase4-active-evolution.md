# Phase 4: Active Evolution — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Introduce three meta-members (Watchdog, Curator, Architect) that transform ec-framework from a statically-governed platform into an actively-evolving federation with autonomous healing, workflow orchestration, and asset discovery.

**Architecture:** Meta-members are Agents that connect via the standard 7-method Adapter contract, hold special governance roles, and execute all actions through the existing governance pipeline (proposal → approval → execution → audit). Phase 4 is split into 5 sequential sub-phases: 4.1 (Watchdog MVP), 4.2 (Architect Workflow Baseline), 4.3 (Architect Auto-Refinement), 4.4 (Curator Discovery), 4.5 (Curator Auto-Adapt).

**Tech Stack:** Go 1.24, PostgreSQL 18 (lib/pq), existing ec-framework runtime

---

## File Structure

### New files

```
contracts/workflow/
  workflow_template.go     # WorkflowTemplate, WorkflowStep, WorkflowErrorHandling, WorkflowInstanceState
contracts/admission/
  admission_report.go      # AdmissionReport, CompatibilityAssessment, SecurityAssessment, QualityAssessment
contracts/meta/
  meta_member.go           # MetaMemberRole constants
internal/workflow/
  store_backed_engine.go   # WorkflowEngine interface + StoreBackedEngine
  store_backed_engine_test.go
internal/watchdog/
  watchdog.go              # Watchdog struct, health monitor, decision engine
  watchdog_test.go
  strategy.go              # WatchdogStrategy config, approval policy
  strategy_test.go
internal/admission/
  service.go               # AdmissionService interface + impl
  service_test.go
internal/refinement/
  pattern_detector.go      # HandoffPattern detection
  pattern_detector_test.go
internal/store/
  schema.sql               # Extended with 3 new tables + meta_member_config
api/
  live_runtime.go          # Extended with workflow/admission/meta-member routes
  dashboard.html            # Extended with Workflow + Admissions tabs
```

### Modified files

```
internal/store/store.go           # Add 9 new StateStore methods
internal/store/memory_store.go    # Implement new methods
internal/store/postgres_store.go  # Implement new methods
internal/store/schema.sql         # Add 4 new tables
contracts/node/node.go            # Add MetaMemberRole to CapabilityProfile
contracts/governance/governance_event.go  # Add emergency flag
api/live_runtime.go               # Register new routes
```

---

## Phase 4.1: Watchdog MVP

### Task 1: Add MetaMemberRole contract

**Files:**
- Create: `contracts/meta/meta_member.go`
- Test: `contracts/meta/meta_member_test.go`

- [ ] **Step 1: Write the failing test**

```go
package meta_test

import (
    "testing"
    "ec-framework/ec_framework/runtime_go/contracts/meta"
)

func TestMetaMemberRoleConstants(t *testing.T) {
    if meta.RoleWatchdog != "watchdog" {
        t.Errorf("expected watchdog, got %s", meta.RoleWatchdog)
    }
    if meta.RoleCurator != "curator" {
        t.Errorf("expected curator, got %s", meta.RoleCurator)
    }
    if meta.RoleArchitect != "architect" {
        t.Errorf("expected architect, got %s", meta.RoleArchitect)
    }
}

func TestIsValidMetaMemberRole(t *testing.T) {
    tests := []struct {
        role    string
        isValid bool
    }{
        {meta.RoleWatchdog, true},
        {meta.RoleCurator, true},
        {meta.RoleArchitect, true},
        {"unknown", false},
        {"", false},
    }
    for _, tt := range tests {
        if got := meta.IsValidRole(tt.role); got != tt.isValid {
            t.Errorf("IsValidRole(%q) = %v, want %v", tt.role, got, tt.isValid)
        }
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd ec_framework/runtime_go && go test ./contracts/meta/... -v`
Expected: FAIL — package does not exist

- [ ] **Step 3: Write minimal implementation**

```go
package meta

type Role string

const (
    RoleWatchdog  Role = "watchdog"
    RoleCurator   Role = "curator"
    RoleArchitect Role = "architect"
)

func IsValidRole(r string) bool {
    switch Role(r) {
    case RoleWatchdog, RoleCurator, RoleArchitect:
        return true
    }
    return false
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd ec_framework/runtime_go && go test ./contracts/meta/... -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
cd ec_framework/runtime_go
git add contracts/meta/meta_member.go contracts/meta/meta_member_test.go
git commit -m "feat: add MetaMemberRole contract for Phase 4 meta-members"
```

---

### Task 2: Add WatchdogStrategy config and meta_member_config to StateStore

**Files:**
- Create: `internal/watchdog/strategy.go`
- Test: `internal/watchdog/strategy_test.go`
- Modify: `internal/store/store.go`
- Modify: `internal/store/memory_store.go`
- Modify: `internal/store/postgres_store.go`
- Modify: `internal/store/schema.sql`

- [ ] **Step 1: Write the failing test for WatchdogStrategy**

```go
package watchdog_test

import (
    "testing"
    "ec-framework/ec_framework/runtime_go/internal/watchdog"
)

func TestDefaultStrategy(t *testing.T) {
    s := watchdog.DefaultStrategy()
    if s.HealthCheckInterval != "30s" {
        t.Errorf("expected 30s, got %s", s.HealthCheckInterval)
    }
    if s.HeartbeatTimeout != "90s" {
        t.Errorf("expected 90s, got %s", s.HeartbeatTimeout)
    }
    if s.AutoApprove.Drain != true {
        t.Error("drain should be auto-approved by default")
    }
    if s.AutoApprove.Replace != false {
        t.Error("replace should NOT be auto-approved by default")
    }
    if s.EmergencyActions.Enabled != false {
        t.Error("emergency actions should be disabled by default")
    }
}

func TestStrategyShouldAutoApprove(t *testing.T) {
    s := watchdog.DefaultStrategy()
    if !s.ShouldAutoApprove("drain") {
        t.Error("drain should be auto-approved")
    }
    if s.ShouldAutoApprove("replace") {
        t.Error("replace should NOT be auto-approved")
    }
    if s.ShouldAutoApprove("unknown_action") {
        t.Error("unknown action should NOT be auto-approved")
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd ec_framework/runtime_go && go test ./internal/watchdog/... -v`
Expected: FAIL — package does not exist

- [ ] **Step 3: Write minimal implementation**

```go
package watchdog

import "time"

type AutoApprovePolicy struct {
    Drain     bool `json:"drain"`
    Isolate   bool `json:"isolate"`
    Replace   bool `json:"replace"`
    ForceLeave bool `json:"force_leave"`
}

type EmergencyActions struct {
    Enabled               bool   `json:"enabled"`
    NodeUnresponsive      string `json:"node_unresponsive"`
    CascadeFailureThreshold int   `json:"cascade_failure_threshold"`
}

type Strategy struct {
    HealthCheckInterval string            `json:"health_check_interval"`
    HeartbeatTimeout    string            `json:"heartbeat_timeout"`
    AutoApprove         AutoApprovePolicy `json:"auto_approve"`
    EmergencyActions    EmergencyActions  `json:"emergency_actions"`
    ReroutePolicy       string            `json:"reroute_policy"`
}

func DefaultStrategy() *Strategy {
    return &Strategy{
        HealthCheckInterval: "30s",
        HeartbeatTimeout:    "90s",
        AutoApprove: AutoApprovePolicy{
            Drain:     true,
            Isolate:   true,
            Replace:   false,
            ForceLeave: false,
        },
        EmergencyActions: EmergencyActions{
            Enabled:               false,
            NodeUnresponsive:      "isolate",
            CascadeFailureThreshold: 3,
        },
        ReroutePolicy: "capability_fallback",
    }
}

func (s *Strategy) ShouldAutoApprove(action string) bool {
    switch action {
    case "drain":
        return s.AutoApprove.Drain
    case "isolate":
        return s.AutoApprove.Isolate
    case "replace":
        return s.AutoApprove.Replace
    case "force_leave":
        return s.AutoApprove.ForceLeave
    default:
        return false
    }
}

func (s *Strategy) HealthCheckDuration() time.Duration {
    d, err := time.ParseDuration(s.HealthCheckInterval)
    if err != nil {
        return 30 * time.Second
    }
    return d
}

func (s *Strategy) HeartbeatTimeoutDuration() time.Duration {
    d, err := time.ParseDuration(s.HeartbeatTimeout)
    if err != nil {
        return 90 * time.Second
    }
    return d
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd ec_framework/runtime_go && go test ./internal/watchdog/... -v`
Expected: PASS

- [ ] **Step 5: Add MetaMemberConfig to StateStore interface**

In `internal/store/store.go`, add these methods to the `StateStore` interface:

```go
    // Meta-member config operations
    SaveMetaMemberConfig(ctx context.Context, role string, config map[string]any) error
    GetMetaMemberConfig(ctx context.Context, role string) (map[string]any, error)
```

- [ ] **Step 6: Implement in MemoryStore**

In `internal/store/memory_store.go`, add:

```go
func (m *MemoryStateStore) SaveMetaMemberConfig(_ context.Context, role string, config map[string]any) error {
    m.mu.Lock()
    defer m.mu.Unlock()
    if m.metaMemberConfigs == nil {
        m.metaMemberConfigs = make(map[string]map[string]any)
    }
    m.metaMemberConfigs[role] = config
    return nil
}

func (m *MemoryStateStore) GetMetaMemberConfig(_ context.Context, role string) (map[string]any, error) {
    m.mu.RLock()
    defer m.mu.RUnlock()
    if m.metaMemberConfigs == nil {
        return nil, fmt.Errorf("config for role %s not found", role)
    }
    config, ok := m.metaMemberConfigs[role]
    if !ok {
        return nil, fmt.Errorf("config for role %s not found", role)
    }
    return config, nil
}
```

Add `metaMemberConfigs map[string]map[string]any` field to `MemoryStateStore` struct.

- [ ] **Step 7: Implement in PostgresStore**

In `internal/store/postgres_store.go`, add:

```go
func (p *PostgresStateStore) SaveMetaMemberConfig(ctx context.Context, role string, config map[string]any) error {
    data, _ := json.Marshal(config)
    _, err := p.execDB.ExecContext(ctx,
        `INSERT INTO meta_member_configs (role, config, updated_at) VALUES ($1, $2, NOW())
         ON CONFLICT (role) DO UPDATE SET config = $2, updated_at = NOW()`,
        role, data)
    return err
}

func (p *PostgresStateStore) GetMetaMemberConfig(ctx context.Context, role string) (map[string]any, error) {
    var data []byte
    err := p.queryDB.QueryRowContext(ctx,
        `SELECT config FROM meta_member_configs WHERE role = $1`, role).Scan(&data)
    if err != nil {
        return nil, fmt.Errorf("config for role %s not found: %w", role, err)
    }
    var config map[string]any
    if err := json.Unmarshal(data, &config); err != nil {
        return nil, err
    }
    return config, nil
}
```

- [ ] **Step 8: Add meta_member_configs table to schema.sql**

```sql
CREATE TABLE IF NOT EXISTS meta_member_configs (
    role VARCHAR(32) PRIMARY KEY,
    config JSONB NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

- [ ] **Step 9: Run all tests**

Run: `cd ec_framework/runtime_go && go test ./...`
Expected: ALL PASS

- [ ] **Step 10: Commit**

```bash
cd ec_framework/runtime_go
git add internal/watchdog/ internal/store/store.go internal/store/memory_store.go internal/store/postgres_store.go internal/store/schema.sql
git commit -m "feat: add Watchdog strategy config and meta-member config persistence"
```

---

### Task 3: Implement Watchdog health monitor

**Files:**
- Create: `internal/watchdog/watchdog.go`
- Test: `internal/watchdog/watchdog_test.go`

- [ ] **Step 1: Write the failing test**

```go
package watchdog_test

import (
    "context"
    "testing"
    "time"

    "ec-framework/ec_framework/runtime_go/contracts/node"
    "ec-framework/ec_framework/runtime_go/contracts/runtime"
    "ec-framework/ec_framework/runtime_go/internal/watchdog"
    "ec-framework/ec_framework/runtime_go/internal/store"
)

func TestWatchdogDetectsUnhealthyNode(t *testing.T) {
    s := store.NewMemoryStateStore()
    ctx := context.Background()

    // Register a node with stale heartbeat
    staleTime := time.Now().Add(-120 * time.Second)
    s.SaveNode(ctx, node.NodeRecord{
        NodeID:         "node-1",
        LifecycleState: node.LifecycleStateActive,
        HealthState:    node.NodeHealthStateHealthy,
        LastHeartbeatAt: &staleTime,
    })

    w := watchdog.New(s, watchdog.DefaultStrategy())
    alerts := w.CheckNodeHealth(ctx)

    if len(alerts) != 1 {
        t.Fatalf("expected 1 alert, got %d", len(alerts))
    }
    if alerts[0].NodeID != "node-1" {
        t.Errorf("expected node-1, got %s", alerts[0].NodeID)
    }
    if alerts[0].Reason != "heartbeat_timeout" {
        t.Errorf("expected heartbeat_timeout, got %s", alerts[0].Reason)
    }
}

func TestWatchdogNoAlertForHealthyNode(t *testing.T) {
    s := store.NewMemoryStateStore()
    ctx := context.Background()

    freshTime := time.Now()
    s.SaveNode(ctx, node.NodeRecord{
        NodeID:         "node-2",
        LifecycleState: node.LifecycleStateActive,
        HealthState:    node.NodeHealthStateHealthy,
        LastHeartbeatAt: &freshTime,
    })

    w := watchdog.New(s, watchdog.DefaultStrategy())
    alerts := w.CheckNodeHealth(ctx)

    if len(alerts) != 0 {
        t.Fatalf("expected 0 alerts, got %d", len(alerts))
    }
}

func TestWatchdogIgnoresNonActiveNodes(t *testing.T) {
    s := store.NewMemoryStateStore()
    ctx := context.Background()

    staleTime := time.Now().Add(-120 * time.Second)
    s.SaveNode(ctx, node.NodeRecord{
        NodeID:         "node-3",
        LifecycleState: node.LifecycleStateLeft,
        HealthState:    node.NodeHealthStateUnknown,
        LastHeartbeatAt: &staleTime,
    })

    w := watchdog.New(s, watchdog.DefaultStrategy())
    alerts := w.CheckNodeHealth(ctx)

    if len(alerts) != 0 {
        t.Fatalf("expected 0 alerts for non-active node, got %d", len(alerts))
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd ec_framework/runtime_go && go test ./internal/watchdog/... -v`
Expected: FAIL — `watchdog.New` undefined

- [ ] **Step 3: Write minimal implementation**

```go
package watchdog

import (
    "context"
    "time"

    "ec-framework/ec_framework/runtime_go/contracts/node"
    "ec-framework/ec_framework/runtime_go/internal/store"
)

type HealthAlert struct {
    NodeID string
    Reason string
    Action string
}

type Watchdog struct {
    store    store.StateStore
    strategy *Strategy
}

func New(s store.StateStore, strategy *Strategy) *Watchdog {
    return &Watchdog{store: s, strategy: strategy}
}

func (w *Watchdog) CheckNodeHealth(ctx context.Context) []HealthAlert {
    var alerts []HealthAlert
    nodes, err := w.store.ListNodes(ctx)
    if err != nil {
        return alerts
    }

    timeout := w.strategy.HeartbeatTimeoutDuration()
    now := time.Now()

    for _, n := range nodes {
        if n.LifecycleState != string(node.LifecycleStateActive) {
            continue
        }
        if n.LastHeartbeatAt == nil {
            alerts = append(alerts, HealthAlert{
                NodeID: n.NodeID,
                Reason: "heartbeat_timeout",
                Action: "drain",
            })
            continue
        }
        if now.Sub(*n.LastHeartbeatAt) > timeout {
            alerts = append(alerts, HealthAlert{
                NodeID: n.NodeID,
                Reason: "heartbeat_timeout",
                Action: "drain",
            })
        }
    }
    return alerts
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd ec_framework/runtime_go && go test ./internal/watchdog/... -v`
Expected: PASS

- [ ] **Step 5: Write test for DecideAction**

```go
func TestWatchdogDecideAction(t *testing.T) {
    s := watchdog.DefaultStrategy()
    w := watchdog.New(nil, s)

    // Auto-approved action
    action := w.DecideAction(watchdog.HealthAlert{Reason: "heartbeat_timeout", Action: "drain"})
    if action.ApprovalPath != "auto" {
        t.Errorf("drain should be auto-approved, got %s", action.ApprovalPath)
    }

    // Human-required action
    action = w.DecideAction(watchdog.HealthAlert{Reason: "health_degraded", Action: "replace"})
    if action.ApprovalPath != "human" {
        t.Errorf("replace should require human approval, got %s", action.ApprovalPath)
    }
}
```

- [ ] **Step 6: Implement DecideAction**

Add to `watchdog.go`:

```go
type DecidedAction struct {
    Alert        HealthAlert
    ApprovalPath string // "auto" | "human" | "emergency"
    Emergency    bool
}

func (w *Watchdog) DecideAction(alert HealthAlert) DecidedAction {
    if w.strategy.ShouldAutoApprove(alert.Action) {
        return DecidedAction{Alert: alert, ApprovalPath: "auto"}
    }
    if w.strategy.EmergencyActions.Enabled && alert.Reason == "node_unresponsive" {
        return DecidedAction{Alert: alert, ApprovalPath: "emergency", Emergency: true}
    }
    return DecidedAction{Alert: alert, ApprovalPath: "human"}
}
```

- [ ] **Step 7: Run tests**

Run: `cd ec_framework/runtime_go && go test ./internal/watchdog/... -v`
Expected: PASS

- [ ] **Step 8: Commit**

```bash
cd ec_framework/runtime_go
git add internal/watchdog/watchdog.go internal/watchdog/watchdog_test.go
git commit -m "feat: implement Watchdog health monitor with strategy-driven approval"
```

---

### Task 4: Register Watchdog API routes and meta-member config endpoints

**Files:**
- Modify: `api/live_runtime.go`

- [ ] **Step 1: Add meta-member config routes**

In `api/live_runtime.go`, add a `registerMetaMemberRoutes` function:

```go
func registerMetaMemberRoutes(mux *http.ServeMux, stateStore internalstore.StateStore) {
    mux.HandleFunc("/meta-members", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodGet {
            w.WriteHeader(http.StatusMethodNotAllowed)
            return
        }
        roles := []string{"watchdog", "curator", "architect"}
        type memberStatus struct {
            Role   string         `json:"role"`
            Config map[string]any `json:"config,omitempty"`
        }
        var result []memberStatus
        for _, role := range roles {
            config, _ := stateStore.GetMetaMemberConfig(r.Context(), role)
            result = append(result, memberStatus{Role: role, Config: config})
        }
        w.Header().Set("Content-Type", "application/json")
        _ = json.NewEncoder(w).Encode(result)
    })

    mux.HandleFunc("/meta-members/", func(w http.ResponseWriter, r *http.Request) {
        remainder := strings.TrimPrefix(r.URL.Path, "/meta-members/")
        parts := strings.SplitN(remainder, "/", 2)
        if len(parts) != 2 || parts[1] != "config" {
            w.WriteHeader(http.StatusNotFound)
            return
        }
        role := parts[0]
        if !meta.IsValidRole(role) {
            w.WriteHeader(http.StatusBadRequest)
            return
        }
        if r.Method == http.MethodGet {
            config, err := stateStore.GetMetaMemberConfig(r.Context(), role)
            if err != nil {
                w.WriteHeader(http.StatusNotFound)
                return
            }
            w.Header().Set("Content-Type", "application/json")
            _ = json.NewEncoder(w).Encode(config)
            return
        }
        if r.Method == http.MethodPut {
            var config map[string]any
            if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
                w.WriteHeader(http.StatusBadRequest)
                return
            }
            if err := stateStore.SaveMetaMemberConfig(r.Context(), role, config); err != nil {
                w.WriteHeader(http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusNoContent)
            return
        }
        w.WriteHeader(http.StatusMethodNotAllowed)
    })
}
```

Call `registerMetaMemberRoutes(mux, stateStore)` in `NewMuxWithManagers`.

- [ ] **Step 2: Run all tests**

Run: `cd ec_framework/runtime_go && go test ./...`
Expected: ALL PASS

- [ ] **Step 3: Commit**

```bash
cd ec_framework/runtime_go
git add api/live_runtime.go
git commit -m "feat: add meta-member config API routes (GET/PUT /meta-members/{role}/config)"
```

---

### Task 5: Phase 4.1 milestone review

- [ ] **Run full test suite**

Run: `cd ec_framework/runtime_go && go test -race ./...`
Expected: ALL PASS

- [ ] **Run PostgreSQL integration tests**

Run: `cd ec_framework/runtime_go && go test -tags=postgres_integration ./internal/store/...`
Expected: ALL PASS

- [ ] **Run code review via code-reviewer agent**

Dispatch code-reviewer agent to review all changes since Phase 4.1 start. Verify:
- No CRITICAL or HIGH issues
- Watchdog strategy defaults are safe
- Emergency path is disabled by default
- All governance actions go through standard pipeline

---

## Phase 4.2: Architect Workflow Baseline

### Task 6: Add workflow contract types

**Files:**
- Create: `contracts/workflow/workflow_template.go`
- Test: `contracts/workflow/workflow_template_test.go`

- [ ] **Step 1: Write the failing test**

```go
package workflow_test

import (
    "testing"
    "ec-framework/ec_framework/runtime_go/contracts/workflow"
)

func TestWorkflowStepFallbackStrategies(t *testing.T) {
    if workflow.FallbackCapabilityMatch != "capability_match" {
        t.Error("unexpected fallback constant")
    }
    if workflow.FallbackManual != "manual" {
        t.Error("unexpected fallback constant")
    }
    if workflow.FallbackFail != "fail" {
        t.Error("unexpected fallback constant")
    }
}

func TestWorkflowTemplateStatusTransitions(t *testing.T) {
    if !workflow.TemplateStatusDraft.CanTransitionTo(workflow.TemplateStatusActive) {
        t.Error("draft should transition to active")
    }
    if workflow.TemplateStatusDraft.CanTransitionTo(workflow.TemplateStatusDeprecated) {
        t.Error("draft should NOT transition directly to deprecated")
    }
    if !workflow.TemplateStatusActive.CanTransitionTo(workflow.TemplateStatusDeprecated) {
        t.Error("active should transition to deprecated")
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd ec_framework/runtime_go && go test ./contracts/workflow/... -v`
Expected: FAIL

- [ ] **Step 3: Write implementation**

```go
package workflow

import "time"

type TemplateStatus string

const (
    TemplateStatusDraft      TemplateStatus = "draft"
    TemplateStatusActive     TemplateStatus = "active"
    TemplateStatusDeprecated TemplateStatus = "deprecated"
)

func (s TemplateStatus) CanTransitionTo(next TemplateStatus) bool {
    switch s {
    case TemplateStatusDraft:
        return next == TemplateStatusActive
    case TemplateStatusActive:
        return next == TemplateStatusDeprecated
    default:
        return false
    }
}

type FallbackStrategy string

const (
    FallbackCapabilityMatch FallbackStrategy = "capability_match"
    FallbackManual          FallbackStrategy = "manual"
    FallbackFail            FallbackStrategy = "fail"
)

type WorkflowStep struct {
    ID                 string            `json:"id"`
    Name               string            `json:"name"`
    CapabilityRequired string            `json:"capability_required"`
    PreferredAgent     *string           `json:"preferred_agent,omitempty"`
    FallbackStrategy   FallbackStrategy  `json:"fallback_strategy"`
    InputMapping       map[string]string `json:"input_mapping,omitempty"`
    OutputMapping      map[string]string `json:"output_mapping,omitempty"`
}

type ErrorHandling struct {
    OnStepFailure     string `json:"on_step_failure"`
    MaxRetries        int    `json:"max_retries"`
    OnWorkflowFailure string `json:"on_workflow_failure"`
}

type WorkflowTemplate struct {
    ID            string          `json:"id"`
    Name          string          `json:"name"`
    Version       string          `json:"version"`
    Description   string          `json:"description,omitempty"`
    Steps         []WorkflowStep  `json:"steps"`
    ErrorHandling ErrorHandling   `json:"error_handling,omitempty"`
    CreatedBy     string          `json:"created_by"`
    Status        TemplateStatus  `json:"status"`
    CreatedAt     time.Time       `json:"created_at"`
    UpdatedAt     time.Time       `json:"updated_at"`
}

type InstanceStatus string

const (
    InstanceStatusRunning   InstanceStatus = "running"
    InstanceStatusCompleted InstanceStatus = "completed"
    InstanceStatusFailed    InstanceStatus = "failed"
    InstanceStatusCancelled InstanceStatus = "cancelled"
)

type StepResult struct {
    StepID    string         `json:"step_id"`
    AgentID   string         `json:"agent_id"`
    TaskID    string         `json:"task_id"`
    Status    string         `json:"status"`
    Output    map[string]any `json:"output,omitempty"`
    StartedAt time.Time      `json:"started_at"`
    EndedAt   *time.Time     `json:"ended_at,omitempty"`
}

type WorkflowInstance struct {
    ID             string        `json:"id"`
    TemplateID     string        `json:"template_id"`
    TemplateVer    string        `json:"template_version"`
    Status         InstanceStatus `json:"status"`
    CurrentStep    int           `json:"current_step"`
    StepResults    []StepResult  `json:"step_results,omitempty"`
    TaskID         string        `json:"task_id,omitempty"`
    CreatedAt      time.Time     `json:"created_at"`
    CompletedAt    *time.Time    `json:"completed_at,omitempty"`
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd ec_framework/runtime_go && go test ./contracts/workflow/... -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
cd ec_framework/runtime_go
git add contracts/workflow/
git commit -m "feat: add workflow template and instance contract types"
```

---

### Task 7: Extend StateStore with workflow operations

**Files:**
- Modify: `internal/store/store.go`
- Modify: `internal/store/memory_store.go`
- Modify: `internal/store/postgres_store.go`
- Modify: `internal/store/schema.sql`
- Test: `internal/store/memory_store_test.go` (extend)

- [ ] **Step 1: Add methods to StateStore interface**

```go
    // Workflow template operations
    SaveWorkflowTemplate(ctx context.Context, tpl workflow.WorkflowTemplate) error
    GetWorkflowTemplate(ctx context.Context, id string) (workflow.WorkflowTemplate, error)
    ListWorkflowTemplates(ctx context.Context) ([]workflow.WorkflowTemplate, error)
    ListWorkflowTemplatesFiltered(ctx context.Context, status string) ([]workflow.WorkflowTemplate, error)

    // Workflow instance operations
    SaveWorkflowInstance(ctx context.Context, inst workflow.WorkflowInstance) error
    GetWorkflowInstance(ctx context.Context, id string) (workflow.WorkflowInstance, error)
    ListWorkflowInstances(ctx context.Context) ([]workflow.WorkflowInstance, error)
```

- [ ] **Step 2: Implement in MemoryStore**

Add `workflowTemplates map[string]workflow.WorkflowTemplate` and `workflowInstances map[string]workflow.WorkflowInstance` fields. Implement all 7 methods following existing patterns (SaveNode/GetNode/ListNodes as template).

- [ ] **Step 3: Implement in PostgresStore**

Implement all 7 methods using JSONB for Steps/StepResults/ErrorHandling, following the pattern of existing `SaveGovernanceRecord`/`GetGovernanceRecord`.

- [ ] **Step 4: Add tables to schema.sql**

```sql
CREATE TABLE IF NOT EXISTS workflow_templates (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(128) NOT NULL,
    version VARCHAR(32) NOT NULL,
    description TEXT,
    steps JSONB NOT NULL,
    error_handling JSONB,
    created_by VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'draft',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(name, version)
);

CREATE TABLE IF NOT EXISTS workflow_instances (
    id VARCHAR(64) PRIMARY KEY,
    template_id VARCHAR(64) NOT NULL REFERENCES workflow_templates(id),
    template_version VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'running',
    current_step INT NOT NULL DEFAULT 0,
    step_results JSONB,
    task_id VARCHAR(64),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);
```

- [ ] **Step 5: Write and run tests**

Write tests for SaveWorkflowTemplate/GetWorkflowTemplate/ListWorkflowTemplatesFiltered and SaveWorkflowInstance/GetWorkflowInstance in `internal/store/memory_store_test.go`.

Run: `cd ec_framework/runtime_go && go test ./internal/store/... -v`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
cd ec_framework/runtime_go
git add internal/store/ contracts/workflow/
git commit -m "feat: extend StateStore with workflow template and instance operations"
```

---

### Task 8: Implement WorkflowEngine

**Files:**
- Create: `internal/workflow/store_backed_engine.go`
- Test: `internal/workflow/store_backed_engine_test.go`

- [ ] **Step 1: Write the failing test**

```go
package workflow_test

import (
    "context"
    "testing"

    "ec-framework/ec_framework/runtime_go/contracts/workflow"
    "ec-framework/ec_framework/runtime_go/internal/store"
    "ec-framework/ec_framework/runtime_go/internal/workflow"
)

func TestCreateWorkflowTemplate(t *testing.T) {
    s := store.NewMemoryStateStore()
    ctx := context.Background()
    engine := workflow.NewEngine(s)

    agent := "hermes"
    tpl := workflow.WorkflowTemplate{
        ID:      "wf-1",
        Name:    "code-review",
        Version: "1.0.0",
        Steps: []workflow.WorkflowStep{
            {ID: "s1", Name: "generate", CapabilityRequired: "code_generation", PreferredAgent: &agent, FallbackStrategy: workflow.FallbackCapabilityMatch},
        },
        CreatedBy: "human",
        Status:    workflow.TemplateStatusDraft,
    }

    err := engine.CreateTemplate(ctx, tpl)
    if err != nil {
        t.Fatalf("CreateTemplate failed: %v", err)
    }

    got, err := engine.GetTemplate(ctx, "wf-1")
    if err != nil {
        t.Fatalf("GetTemplate failed: %v", err)
    }
    if got.Name != "code-review" {
        t.Errorf("expected code-review, got %s", got.Name)
    }
    if got.Status != workflow.TemplateStatusDraft {
        t.Errorf("expected draft, got %s", got.Status)
    }
}

func TestActivateTemplate(t *testing.T) {
    s := store.NewMemoryStateStore()
    ctx := context.Background()
    engine := workflow.NewEngine(s)

    tpl := workflow.WorkflowTemplate{ID: "wf-2", Name: "test", Version: "1.0.0", CreatedBy: "human", Status: workflow.TemplateStatusDraft}
    engine.CreateTemplate(ctx, tpl)

    err := engine.ActivateTemplate(ctx, "wf-2")
    if err != nil {
        t.Fatalf("ActivateTemplate failed: %v", err)
    }

    got, _ := engine.GetTemplate(ctx, "wf-2")
    if got.Status != workflow.TemplateStatusActive {
        t.Errorf("expected active, got %s", got.Status)
    }
}

func TestCannotActivateDeprecatedTemplate(t *testing.T) {
    s := store.NewMemoryStateStore()
    ctx := context.Background()
    engine := workflow.NewEngine(s)

    tpl := workflow.WorkflowTemplate{ID: "wf-3", Name: "test", Version: "1.0.0", CreatedBy: "human", Status: workflow.TemplateStatusDeprecated}
    engine.CreateTemplate(ctx, tpl)

    err := engine.ActivateTemplate(ctx, "wf-3")
    if err == nil {
        t.Error("expected error activating deprecated template")
    }
}

func TestInstantiateWorkflow(t *testing.T) {
    s := store.NewMemoryStateStore()
    ctx := context.Background()
    engine := workflow.NewEngine(s)

    tpl := workflow.WorkflowTemplate{ID: "wf-4", Name: "test", Version: "1.0.0", Steps: []workflow.WorkflowStep{{ID: "s1", Name: "step1"}}, CreatedBy: "human", Status: workflow.TemplateStatusActive}
    engine.CreateTemplate(ctx, tpl)

    inst, err := engine.Instantiate(ctx, "wf-4", map[string]any{"input": "test"})
    if err != nil {
        t.Fatalf("Instantiate failed: %v", err)
    }
    if inst.TemplateID != "wf-4" {
        t.Errorf("expected template wf-4, got %s", inst.TemplateID)
    }
    if inst.Status != workflow.InstanceStatusRunning {
        t.Errorf("expected running, got %s", inst.Status)
    }
}

func TestCannotInstantiateDraftTemplate(t *testing.T) {
    s := store.NewMemoryStateStore()
    ctx := context.Background()
    engine := workflow.NewEngine(s)

    tpl := workflow.WorkflowTemplate{ID: "wf-5", Name: "test", Version: "1.0.0", CreatedBy: "human", Status: workflow.TemplateStatusDraft}
    engine.CreateTemplate(ctx, tpl)

    _, err := engine.Instantiate(ctx, "wf-5", nil)
    if err == nil {
        t.Error("expected error instantiating draft template")
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd ec_framework/runtime_go && go test ./internal/workflow/... -v`
Expected: FAIL

- [ ] **Step 3: Write implementation**

```go
package workflow

import (
    "context"
    "fmt"
    "time"

    "ec-framework/ec_framework/runtime_go/contracts/workflow"
    "ec-framework/ec_framework/runtime_go/internal/store"
)

type Engine struct {
    store store.StateStore
}

func NewEngine(s store.StateStore) *Engine {
    return &Engine{store: s}
}

func (e *Engine) CreateTemplate(ctx context.Context, tpl workflow.WorkflowTemplate) error {
    now := time.Now()
    tpl.CreatedAt = now
    tpl.UpdatedAt = now
    return e.store.SaveWorkflowTemplate(ctx, tpl)
}

func (e *Engine) GetTemplate(ctx context.Context, id string) (workflow.WorkflowTemplate, error) {
    return e.store.GetWorkflowTemplate(ctx, id)
}

func (e *Engine) ListTemplates(ctx context.Context, status string) ([]workflow.WorkflowTemplate, error) {
    return e.store.ListWorkflowTemplatesFiltered(ctx, status)
}

func (e *Engine) ActivateTemplate(ctx context.Context, id string) error {
    tpl, err := e.store.GetWorkflowTemplate(ctx, id)
    if err != nil {
        return err
    }
    if !tpl.Status.CanTransitionTo(workflow.TemplateStatusActive) {
        return fmt.Errorf("cannot activate template in status %s", tpl.Status)
    }
    tpl.Status = workflow.TemplateStatusActive
    tpl.UpdatedAt = time.Now()
    return e.store.SaveWorkflowTemplate(ctx, tpl)
}

func (e *Engine) DeprecateTemplate(ctx context.Context, id string) error {
    tpl, err := e.store.GetWorkflowTemplate(ctx, id)
    if err != nil {
        return err
    }
    if !tpl.Status.CanTransitionTo(workflow.TemplateStatusDeprecated) {
        return fmt.Errorf("cannot deprecate template in status %s", tpl.Status)
    }
    tpl.Status = workflow.TemplateStatusDeprecated
    tpl.UpdatedAt = time.Now()
    return e.store.SaveWorkflowTemplate(ctx, tpl)
}

func (e *Engine) Instantiate(ctx context.Context, templateID string, input map[string]any) (*workflow.WorkflowInstance, error) {
    tpl, err := e.store.GetWorkflowTemplate(ctx, templateID)
    if err != nil {
        return nil, err
    }
    if tpl.Status != workflow.TemplateStatusActive {
        return nil, fmt.Errorf("cannot instantiate template in status %s", tpl.Status)
    }
    inst := &workflow.WorkflowInstance{
        ID:          fmt.Sprintf("wfi-%d", time.Now().UnixNano()),
        TemplateID:  templateID,
        TemplateVer: tpl.Version,
        Status:      workflow.InstanceStatusRunning,
        CurrentStep: 0,
        CreatedAt:   time.Now(),
    }
    if err := e.store.SaveWorkflowInstance(ctx, *inst); err != nil {
        return nil, err
    }
    return inst, nil
}

func (e *Engine) GetInstance(ctx context.Context, id string) (workflow.WorkflowInstance, error) {
    return e.store.GetWorkflowInstance(ctx, id)
}

func (e *Engine) ListInstances(ctx context.Context) ([]workflow.WorkflowInstance, error) {
    return e.store.ListWorkflowInstances(ctx)
}
```

- [ ] **Step 4: Run tests**

Run: `cd ec_framework/runtime_go && go test ./internal/workflow/... -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
cd ec_framework/runtime_go
git add internal/workflow/
git commit -m "feat: implement WorkflowEngine with template CRUD and instantiation"
```

---

### Task 9: Register workflow API routes

**Files:**
- Modify: `api/live_runtime.go`

- [ ] **Step 1: Add registerWorkflowRoutes function**

```go
func registerWorkflowRoutes(mux *http.ServeMux, stateStore internalstore.StateStore) {
    engine := internalworkflow.NewEngine(stateStore)

    mux.HandleFunc("/workflows", func(w http.ResponseWriter, r *http.Request) {
        if r.Method == http.MethodPost {
            var tpl internalworkflow.WorkflowTemplate
            if err := json.NewDecoder(r.Body).Decode(&tpl); err != nil {
                w.WriteHeader(http.StatusBadRequest)
                return
            }
            if tpl.Name == "" || tpl.Version == "" {
                w.WriteHeader(http.StatusBadRequest)
                return
            }
            tpl.ID = fmt.Sprintf("wf-%d", time.Now().UnixNano())
            if tpl.CreatedBy == "" {
                tpl.CreatedBy = "human"
            }
            if tpl.Status == "" {
                tpl.Status = internalworkflow.TemplateStatusDraft
            }
            if err := engine.CreateTemplate(r.Context(), tpl); err != nil {
                w.WriteHeader(http.StatusInternalServerError)
                return
            }
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusCreated)
            _ = json.NewEncoder(w).Encode(tpl)
            return
        }
        if r.Method == http.MethodGet {
            status := r.URL.Query().Get("status")
            templates, err := engine.ListTemplates(r.Context(), status)
            if err != nil {
                w.WriteHeader(http.StatusInternalServerError)
                return
            }
            w.Header().Set("Content-Type", "application/json")
            _ = json.NewEncoder(w).Encode(templates)
            return
        }
        w.WriteHeader(http.StatusMethodNotAllowed)
    })

    mux.HandleFunc("/workflows/", func(w http.ResponseWriter, r *http.Request) {
        remainder := strings.TrimPrefix(r.URL.Path, "/workflows/")

        if strings.HasSuffix(remainder, "/instantiate") {
            if r.Method != http.MethodPost {
                w.WriteHeader(http.StatusMethodNotAllowed)
                return
            }
            id := strings.TrimSuffix(remainder, "/instantiate")
            var input map[string]any
            json.NewDecoder(r.Body).Decode(&input)
            inst, err := engine.Instantiate(r.Context(), id, input)
            if err != nil {
                w.WriteHeader(http.StatusBadRequest)
                _, _ = w.Write([]byte(err.Error()))
                return
            }
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusCreated)
            _ = json.NewEncoder(w).Encode(inst)
            return
        }

        if strings.HasPrefix(remainder, "instances/") {
            instID := strings.TrimPrefix(remainder, "instances/")
            if r.Method == http.MethodGet {
                inst, err := engine.GetInstance(r.Context(), instID)
                if err != nil {
                    w.WriteHeader(http.StatusNotFound)
                    return
                }
                w.Header().Set("Content-Type", "application/json")
                _ = json.NewEncoder(w).Encode(inst)
                return
            }
            w.WriteHeader(http.StatusMethodNotAllowed)
            return
        }

        if remainder == "instances" {
            if r.Method == http.MethodGet {
                instances, err := engine.ListInstances(r.Context())
                if err != nil {
                    w.WriteHeader(http.StatusInternalServerError)
                    return
                }
                w.Header().Set("Content-Type", "application/json")
                _ = json.NewEncoder(w).Encode(instances)
                return
            }
            w.WriteHeader(http.StatusMethodNotAllowed)
            return
        }

        // Single template GET/PUT
        if r.Method == http.MethodGet {
            tpl, err := engine.GetTemplate(r.Context(), remainder)
            if err != nil {
                w.WriteHeader(http.StatusNotFound)
                return
            }
            w.Header().Set("Content-Type", "application/json")
            _ = json.NewEncoder(w).Encode(tpl)
            return
        }
        if r.Method == http.MethodPut {
            var tpl internalworkflow.WorkflowTemplate
            if err := json.NewDecoder(r.Body).Decode(&tpl); err != nil {
                w.WriteHeader(http.StatusBadRequest)
                return
            }
            tpl.ID = remainder
            if err := engine.CreateTemplate(r.Context(), tpl); err != nil {
                w.WriteHeader(http.StatusInternalServerError)
                return
            }
            w.Header().Set("Content-Type", "application/json")
            _ = json.NewEncoder(w).Encode(tpl)
            return
        }
        w.WriteHeader(http.StatusMethodNotAllowed)
    })
}
```

Call `registerWorkflowRoutes(mux, stateStore)` in `NewMuxWithManagers`.

- [ ] **Step 2: Run all tests**

Run: `cd ec_framework/runtime_go && go test ./...`
Expected: ALL PASS

- [ ] **Step 3: Commit**

```bash
cd ec_framework/runtime_go
git add api/live_runtime.go
git commit -m "feat: add workflow API routes (CRUD templates, instantiate, list instances)"
```

---

### Task 10: Phase 4.2 milestone review

- [ ] **Run full test suite with race detection**

Run: `cd ec_framework/runtime_go && go test -race ./...`
Expected: ALL PASS

- [ ] **Run code review via code-reviewer agent**

Verify:
- Workflow template status transitions are enforced
- Draft templates cannot be instantiated
- API routes follow existing patterns
- No CRITICAL or HIGH issues

---

## Phase 4.3: Architect Auto-Refinement

### Task 11: Implement HandoffPattern detector

**Files:**
- Create: `internal/refinement/pattern_detector.go`
- Test: `internal/refinement/pattern_detector_test.go`

- [ ] **Step 1: Write the failing test**

```go
package refinement_test

import (
    "context"
    "testing"

    "ec-framework/ec_framework/runtime_go/contracts/handoff"
    "ec-framework/ec_framework/runtime_go/contracts/runtime"
    "ec-framework/ec_framework/runtime_go/internal/refinement"
    "ec-framework/ec_framework/runtime_go/internal/store"
)

func TestDetectRecurringPattern(t *testing.T) {
    s := store.NewMemoryStateStore()
    ctx := context.Background()

    // Insert 10 identical handoff chains: hermes -> openclaw
    for i := 0; i < 10; i++ {
        taskID := fmt.Sprintf("task-%d", i)
        s.SaveTask(ctx, runtime.RuntimeTask{TaskID: taskID, CurrentState: "completed"})
        s.SaveHandoff(ctx, handoff.HandoffRecord{
            HandoffID:    fmt.Sprintf("ho-%d-a", i),
            ParentTaskID: taskID,
            SourceNodeID: "hermes",
            TargetNodeID: "openclaw",
            HandoffState: "completed",
        })
    }

    detector := refinement.NewPatternDetector(s, refinement.Config{MinOccurrences: 10, MinSuccessRate: 0.8})
    patterns, err := detector.Detect(ctx)
    if err != nil {
        t.Fatalf("Detect failed: %v", err)
    }
    if len(patterns) == 0 {
        t.Fatal("expected at least one pattern")
    }
    if patterns[0].SourceNodeID != "hermes" || patterns[0].TargetNodeID != "openclaw" {
        t.Errorf("unexpected pattern: %v", patterns[0])
    }
    if patterns[0].OccurrenceCount < 10 {
        t.Errorf("expected >= 10 occurrences, got %d", patterns[0].OccurrenceCount)
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd ec_framework/runtime_go && go test ./internal/refinement/... -v`
Expected: FAIL

- [ ] **Step 3: Write implementation**

```go
package refinement

import (
    "context"

    "ec-framework/ec_framework/runtime_go/internal/store"
)

type Config struct {
    MinOccurrences int     `json:"min_occurrences"`
    MinSuccessRate float64 `json:"min_success_rate"`
}

type HandoffPattern struct {
    SourceNodeID    string  `json:"source_node_id"`
    TargetNodeID    string  `json:"target_node_id"`
    OccurrenceCount int     `json:"occurrence_count"`
    SuccessCount    int     `json:"success_count"`
    SuccessRate     float64 `json:"success_rate"`
}

type PatternDetector struct {
    store  store.StateStore
    config Config
}

func NewPatternDetector(s store.StateStore, config Config) *PatternDetector {
    return &PatternDetector{store: s, config: config}
}

func (d *PatternDetector) Detect(ctx context.Context) ([]HandoffPattern, error) {
    handoffs, err := d.store.ListAllHandoffs(ctx)
    if err != nil {
        return nil, err
    }

    type key struct{ src, tgt string }
    counts := map[key]*HandoffPattern{}

    for _, h := range handoffs {
        k := key{h.SourceNodeID, h.TargetNodeID}
        if _, ok := counts[k]; !ok {
            counts[k] = &HandoffPattern{SourceNodeID: h.SourceNodeID, TargetNodeID: h.TargetNodeID}
        }
        counts[k].OccurrenceCount++
        if h.HandoffState == "completed" {
            counts[k].SuccessCount++
        }
    }

    var patterns []HandoffPattern
    for _, p := range counts {
        p.SuccessRate = float64(p.SuccessCount) / float64(p.OccurrenceCount)
        if p.OccurrenceCount >= d.config.MinOccurrences && p.SuccessRate >= d.config.MinSuccessRate {
            patterns = append(patterns, *p)
        }
    }
    return patterns, nil
}
```

Note: This requires adding `ListAllHandoffs(ctx context.Context) ([]handoff.HandoffRecord, error)` to the StateStore interface. Add it in this step.

- [ ] **Step 4: Run test**

Run: `cd ec_framework/runtime_go && go test ./internal/refinement/... -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
cd ec_framework/runtime_go
git add internal/refinement/ internal/store/
git commit -m "feat: implement HandoffPattern detector for workflow auto-refinement"
```

---

### Task 12: Implement refinement proposal generation

**Files:**
- Modify: `internal/refinement/pattern_detector.go`
- Test: `internal/refinement/pattern_detector_test.go`

- [ ] **Step 1: Write test for ProposeWorkflow**

```go
func TestProposeWorkflowFromPatterns(t *testing.T) {
    s := store.NewMemoryStateStore()
    ctx := context.Background()

    for i := 0; i < 12; i++ {
        taskID := fmt.Sprintf("task-%d", i)
        s.SaveTask(ctx, runtime.RuntimeTask{TaskID: taskID, CurrentState: "completed"})
        s.SaveHandoff(ctx, handoff.HandoffRecord{
            HandoffID:    fmt.Sprintf("ho-%d", i),
            ParentTaskID: taskID,
            SourceNodeID: "hermes",
            TargetNodeID: "openclaw",
            HandoffState: "completed",
        })
    }

    detector := refinement.NewPatternDetector(s, refinement.Config{MinOccurrences: 10, MinSuccessRate: 0.8})
    templates, err := detector.ProposeWorkflows(ctx)
    if err != nil {
        t.Fatalf("ProposeWorkflows failed: %v", err)
    }
    if len(templates) == 0 {
        t.Fatal("expected at least one proposed workflow")
    }
    tpl := templates[0]
    if tpl.CreatedBy != "architect_refined" {
        t.Errorf("expected architect_refined, got %s", tpl.CreatedBy)
    }
    if tpl.Status != workflow.TemplateStatusDraft {
        t.Errorf("proposed workflow should be in draft status, got %s", tpl.Status)
    }
    if len(tpl.Steps) != 2 {
        t.Errorf("expected 2 steps, got %d", len(tpl.Steps))
    }
}
```

- [ ] **Step 2: Implement ProposeWorkflows**

Add method to PatternDetector that converts detected patterns into draft WorkflowTemplate proposals, one step per node in the chain. Save them to the store as draft status.

- [ ] **Step 3: Run tests**

Run: `cd ec_framework/runtime_go && go test ./internal/refinement/... -v`
Expected: PASS

- [ ] **Step 4: Commit**

```bash
cd ec_framework/runtime_go
git add internal/refinement/
git commit -m "feat: implement workflow proposal generation from detected handoff patterns"
```

---

### Task 13: Phase 4.3 milestone review

- [ ] **Run full test suite**

Run: `cd ec_framework/runtime_go && go test -race ./...`
Expected: ALL PASS

- [ ] **Code review via code-reviewer agent**

Verify pattern detection thresholds are configurable, proposals are always draft, and no CRITICAL/HIGH issues.

---

## Phase 4.4: Curator Discovery

### Task 14: Add admission contract types

**Files:**
- Create: `contracts/admission/admission_report.go`
- Test: `contracts/admission/admission_report_test.go`

- [ ] **Step 1: Write test**

```go
package admission_test

import (
    "testing"
    "ec-framework/ec_framework/runtime_go/contracts/admission"
)

func TestAdmissionReportStatusTransitions(t *testing.T) {
    if !admission.StatusPending.CanTransitionTo(admission.StatusApproved) {
        t.Error("pending should transition to approved")
    }
    if !admission.StatusPending.CanTransitionTo(admission.StatusRejected) {
        t.Error("pending should transition to rejected")
    }
    if admission.StatusApproved.CanTransitionTo(admission.StatusRejected) {
        t.Error("approved should NOT transition to rejected")
    }
}
```

- [ ] **Step 2: Implement**

```go
package admission

import "time"

type AdmissionStatus string

const (
    StatusPending  AdmissionStatus = "pending"
    StatusApproved AdmissionStatus = "approved"
    StatusRejected AdmissionStatus = "rejected"
)

func (s AdmissionStatus) CanTransitionTo(next AdmissionStatus) bool {
    switch s {
    case StatusPending:
        return next == StatusApproved || next == StatusRejected
    default:
        return false
    }
}

type CompatibilityAssessment struct {
    Protocol          string   `json:"protocol"`
    AuthType          string   `json:"auth_type"`
    APIEndpoints      []string `json:"api_endpoints"`
    AdapterComplexity string   `json:"adapter_complexity"`
}

type SecurityAssessment struct {
    DataExposureRisk string `json:"data_exposure_risk"`
    AuthRequirements string `json:"auth_requirements"`
    NetworkAccess    string `json:"network_access"`
}

type QualityAssessment struct {
    GitHubStars       int    `json:"github_stars"`
    LastUpdated       string `json:"last_updated"`
    TestCoverage      string `json:"test_coverage"`
    CommunityActivity string `json:"community_activity"`
}

type AdmissionReport struct {
    ID              string                   `json:"id"`
    AgentName       string                   `json:"agent_name"`
    Source          string                   `json:"source"`
    Compatibility   CompatibilityAssessment  `json:"compatibility"`
    Security        SecurityAssessment       `json:"security"`
    Quality         QualityAssessment        `json:"quality"`
    Recommendation  string                   `json:"recommendation"`
    AdapterDraft    *string                  `json:"adapter_draft,omitempty"`
    ReviewedBy      *string                  `json:"reviewed_by,omitempty"`
    Status          AdmissionStatus          `json:"status"`
    CreatedAt       time.Time                `json:"created_at"`
}
```

- [ ] **Step 3: Run tests and commit**

Run: `cd ec_framework/runtime_go && go test ./contracts/admission/... -v`

---

### Task 15: Extend StateStore with admission operations

**Files:**
- Modify: `internal/store/store.go`
- Modify: `internal/store/memory_store.go`
- Modify: `internal/store/postgres_store.go`
- Modify: `internal/store/schema.sql`

- [ ] **Step 1: Add methods to StateStore**

```go
    SaveAdmissionReport(ctx context.Context, report admission.AdmissionReport) error
    GetAdmissionReport(ctx context.Context, id string) (admission.AdmissionReport, error)
    ListAdmissionReports(ctx context.Context) ([]admission.AdmissionReport, error)
```

- [ ] **Step 2: Implement in both stores and add admission_reports table to schema.sql**

- [ ] **Step 3: Write tests, run, commit**

```bash
git commit -m "feat: extend StateStore with admission report operations"
```

---

### Task 16: Implement AdmissionService

**Files:**
- Create: `internal/admission/service.go`
- Test: `internal/admission/service_test.go`

- [ ] **Step 1: Write test**

Test that `AdmissionService.Submit` creates a pending report, `AdmissionService.Approve` transitions to approved, `AdmissionService.Reject` transitions to rejected, and that approving/rejecting an already-approved report fails.

- [ ] **Step 2: Implement**

```go
package admission

type Service struct {
    store store.StateStore
}

func NewService(s store.StateStore) *Service { return &Service{store: s} }

func (s *Service) Submit(ctx context.Context, report admission.AdmissionReport) error {
    report.Status = admission.StatusPending
    report.CreatedAt = time.Now()
    return s.store.SaveAdmissionReport(ctx, report)
}

func (s *Service) Approve(ctx context.Context, id string, reviewer string) error {
    report, err := s.store.GetAdmissionReport(ctx, id)
    if err != nil { return err }
    if !report.Status.CanTransitionTo(admission.StatusApproved) {
        return fmt.Errorf("cannot approve report in status %s", report.Status)
    }
    report.Status = admission.StatusApproved
    report.ReviewedBy = &reviewer
    return s.store.SaveAdmissionReport(ctx, report)
}

func (s *Service) Reject(ctx context.Context, id string, reviewer string) error {
    report, err := s.store.GetAdmissionReport(ctx, id)
    if err != nil { return err }
    if !report.Status.CanTransitionTo(admission.StatusRejected) {
        return fmt.Errorf("cannot reject report in status %s", report.Status)
    }
    report.Status = admission.StatusRejected
    report.ReviewedBy = &reviewer
    return s.store.SaveAdmissionReport(ctx, report)
}
```

- [ ] **Step 3: Run tests and commit**

---

### Task 17: Register admission API routes

**Files:**
- Modify: `api/live_runtime.go`

Add `registerAdmissionRoutes` following the pattern of `registerGovernanceRoutes`. Routes:
- `GET /admissions` — list reports
- `GET /admissions/{id}` — get single report
- `POST /admissions/{id}/approve` — approve
- `POST /admissions/{id}/reject` — reject

- [ ] **Run all tests, commit**

---

### Task 18: Phase 4.4 milestone review

- [ ] **Run full test suite with race detection**
- [ ] **Code review via code-reviewer agent**

Verify admission pipeline: submit → approve/reject, status transitions enforced, no CRITICAL/HIGH issues.

---

## Phase 4.5: Curator Auto-Adapt (Far Future Stub)

> Note: Phase 4.5 (full auto-adapt) is explicitly a far-future target. This task creates only the stub/interface that future work will fill.

### Task 19: Add Curator adapter stub and discovery config

**Files:**
- Create: `internal/adapters/curator_adapter.go`
- Test: `internal/adapters/curator_adapter_test.go`

- [ ] **Step 1: Write test for CuratorAdapter stub**

Verify the adapter implements the 7-method Adapter interface and returns reasonable defaults (DescribeNode returns curator role, ProbeHealth returns healthy).

- [ ] **Step 2: Implement stub**

```go
package adapters

type CuratorAdapter struct {
    baseURL string
    token   string
}

func NewCuratorAdapter(baseURL, token string) *CuratorAdapter {
    return &CuratorAdapter{baseURL: baseURL, token: token}
}

// Implement all 7 Adapter methods with curator-specific behavior
```

- [ ] **Step 3: Run tests and commit**

---

### Task 20: Final Phase 4 review and documentation update

- [ ] **Run complete test suite**

Run: `cd ec_framework/runtime_go && go test -race -cover ./...`
Run: `cd ec_framework/runtime_go && go test -tags=postgres_integration ./internal/store/...`
Run: `cd ec_framework/entry_ts && npm test`

- [ ] **Update docs/plans/mvp-progress.md**
  - Add Phase 4 section with completion status
  - Update test coverage table
  - Add new risk items

- [ ] **Update docs/plans/post-mvp-roadmap.md**
  - Mark Phase 4 tasks as completed
  - Add any new tasks discovered during implementation

- [ ] **Run comprehensive code review via code-reviewer agent**

Review ALL changes from Phase 4.1 through 4.4. Verify:
- All governance actions go through standard pipeline
- Emergency path is disabled by default
- Workflow status transitions are enforced
- Admission status transitions are enforced
- No CRITICAL or HIGH issues remain

- [ ] **Final commit**

```bash
git commit -m "docs: update progress board to reflect Phase 4 completion"
```
