# HTTP Request Examples

All examples assume the runtime is running on `http://localhost:8080`.

## Health Check

```bash
curl -s http://localhost:8080/health
# Expected: "ok" with HTTP 200
```

## Submit Ingress Request

```bash
curl -s -X POST http://localhost:8080/ingress \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": "req-001",
    "trace_id": "trace-001",
    "source_type": "human",
    "source_identity": "user@example.com",
    "submitted_at": "2026-04-30T12:00:00Z",
    "payload": {
      "text": "Hello, I need help with deployment"
    },
    "intent_kind": "conversation",
    "constraints": {
      "company": "local-dev"
    }
  }'
# Expected: HTTP 202 with { "type": "accepted", "task_id": "...", "message": "ingress accepted" }
```

Required fields: `request_id`, `trace_id`, `intent_kind`.

## Query Task Status

```bash
curl -s http://localhost:8080/ingress/{task_id}
# Expected: HTTP 200 with task details including current_state, ownership fields
```

## List All Tasks

```bash
curl -s http://localhost:8080/tasks
# Expected: HTTP 200 with array of tasks

# With filters:
curl -s "http://localhost:8080/tasks?state=dispatched&limit=10&offset=0"
```

## Task Statistics

```bash
curl -s http://localhost:8080/tasks/stats
# Expected: HTTP 200 with { "total": N, "dispatched": N, ... }
```

## Task Events

```bash
curl -s http://localhost:8080/tasks/{task_id}/events
# Expected: HTTP 200 with array of task events
```

## Task Handoffs

```bash
curl -s http://localhost:8080/tasks/{task_id}/handoffs
# Expected: HTTP 200 with array of handoff records for this task
```

## Handoff Record

```bash
curl -s http://localhost:8080/handoffs/{handoff_id}
# Expected: HTTP 200 with handoff record including source, target, state
```

## List Nodes

```bash
curl -s http://localhost:8080/nodes
# Expected: HTTP 200 with array of node records

# With filters:
curl -s "http://localhost:8080/nodes?lifecycle_state=active&health_state=healthy"
```

## Node Statistics

```bash
curl -s http://localhost:8080/nodes/stats
# Expected: HTTP 200 with { "total": N, "active": N, ... }
```

## Get Single Node

```bash
curl -s http://localhost:8080/nodes/hermes-node
# Expected: HTTP 200 with node record
```

## Join a Node

```bash
curl -s -X POST http://localhost:8080/nodes/hermes-node/join \
  -H "Content-Type: application/json" \
  -d '{
    "node_id": "hermes-node",
    "company_id": "local-dev",
    "node_kind": "agent",
    "adapter_type": "hermes-webhook",
    "display_name": "Hermes",
    "capability_profile": {
      "capability_id": "conversation",
      "capability_kind": "conversation"
    },
    "lifecycle_state": "registered",
    "health_state": "healthy"
  }'
# Expected: HTTP 202
```

## Leave a Node

```bash
curl -s -X POST http://localhost:8080/nodes/hermes-node/leave
# Expected: HTTP 202
```

## Drain a Node

```bash
curl -s -X POST http://localhost:8080/nodes/hermes-node/drain
# Expected: HTTP 202 (node drained, active handoffs preserved, governance record created)
```

## Retire a Node

```bash
curl -s -X POST http://localhost:8080/nodes/hermes-node/retire
# Expected: HTTP 202 (node force-left, governance record created)
```

## Node Health

```bash
# Get health
curl -s http://localhost:8080/nodes/hermes-node/health
# Expected: HTTP 200 with { "node_id": "hermes-node", "health_state": "healthy" }

# Update health
curl -s -X POST http://localhost:8080/nodes/hermes-node/health \
  -H "Content-Type: application/json" \
  -d '{"health_state": "degraded"}'
# Expected: HTTP 202
```

## Aggregate Health

```bash
curl -s http://localhost:8080/health/aggregate
# Expected: HTTP 200 with { "total": N, "healthy": N, "degraded": N, "unhealthy": N, "unknown": N }
```

## List Agent Descriptors

```bash
curl -s http://localhost:8080/nodes/agents
# Expected: HTTP 200 with adapter descriptor view of agents per node
```

## Agent Discovery

```bash
curl -s "http://localhost:8080/nodes/agents/discovery?company=local-dev&department=engineering"
# Expected: HTTP 200 with discovery-backed agent candidates
```

## Dispatch Task

```bash
curl -s -X POST http://localhost:8080/dispatch/{task_id}
# Expected: HTTP 202 on success, HTTP 409 if dispatch fails
```

## Callback: Completed Result

```bash
curl -s -X POST http://localhost:8080/callbacks/result/{task_id} \
  -H "Content-Type: application/json" \
  -d '{
    "actor": "hermes-node",
    "result_type": "completed",
    "summary": "Task completed successfully",
    "outputs": [
      {"text": "Deployment finished", "status": "success"}
    ]
  }'
# Expected: HTTP 202
```

## Callback: Failed Result

```bash
curl -s -X POST http://localhost:8080/callbacks/result/{task_id} \
  -H "Content-Type: application/json" \
  -d '{
    "actor": "hermes-node",
    "result_type": "failed",
    "summary": "Task execution failed",
    "error_info": {
      "code": "EXECUTION_ERROR",
      "message": "Adapter returned internal error"
    }
  }'
# Expected: HTTP 202
```

## Callback: Input Required

```bash
curl -s -X POST http://localhost:8080/callbacks/result/{task_id} \
  -H "Content-Type: application/json" \
  -d '{
    "actor": "hermes-node",
    "result_type": "input_required",
    "summary": "Need additional information to proceed"
  }'
# Expected: HTTP 202
```

## Callback: Idempotency

If a task is already in a terminal state (`completed`, `failed`, `cancelled`), a duplicate callback with `result_type` other than `input_required` will be accepted silently (HTTP 202) without changing the task state.

## Supplemental Input

```bash
curl -s -X POST http://localhost:8080/ingress/{task_id}/supplemental \
  -H "Content-Type: application/json" \
  -d '{
    "additional_context": "The deployment target is staging"
  }'
# Expected: HTTP 202 with { "task_id": "...", "current_state": "..." }
```

## Cancel Task

```bash
curl -s -X POST http://localhost:8080/ingress/{task_id}/cancel
# Expected: HTTP 202 with { "task_id": "...", "current_state": "cancelled" }
```

## Governance Records

```bash
curl -s http://localhost:8080/governance/records
# Expected: HTTP 200 with array of governance records
```

## Audit Events

```bash
curl -s http://localhost:8080/audit/events
# Expected: HTTP 200 with array of audit events
```

## Install Package

```bash
curl -s -X POST http://localhost:8080/installs \
  -H "Content-Type: application/json" \
  -d '{
    "manifest": {
      "package_id": "pkg-monitoring",
      "version": "1.0.0",
      "display_name": "Monitoring Tools",
      "department_scope": "engineering",
      "capabilities": ["metrics", "alerting"]
    },
    "target_node_id": "hermes-node"
  }'
# Expected: HTTP 202 with install record
```

## Dashboard

```bash
# Enable dashboard by setting ECD_DEV_DASHBOARD=true before starting runtime
# Then open in browser:
open http://localhost:8080/dashboard
```
