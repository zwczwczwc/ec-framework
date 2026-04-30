# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository overview

This is the `ec-framework` ecosystem — a multi-agent federation platform with a documentation-first design that has active Go and TypeScript implementations. MVP (Stages 0-6, Milestones M1-M5) is complete. The repo contains standards, product docs, and runnable code for the federation runtime.

## Build and test commands

### Go runtime (`ec_framework/runtime_go/`)

```bash
cd ec_framework/runtime_go

# Build the runtime server binary
go build -o ecd ./cmd/ecd

# Run all tests
go test ./...

# Run tests with race detection
go test -race ./...

# Run a single package's tests
go test ./internal/store/...

# Run a specific test
go test -run TestMemoryStore ./internal/store/...

# Run integration tests
go test ./integration/...

# Coverage
go test -cover ./...
```

The Go runtime uses Go 1.24 with a single external dependency: `github.com/lib/pq` (PostgreSQL driver). Module: `ec-framework/ec_framework/runtime_go`.

### TypeScript entry layer (`ec_framework/entry_ts/`)

```bash
cd ec_framework/entry_ts

# Install dependencies
npm install

# Build
npm run build

# Run tests
npm test

# Development mode
NODE_ENV=dev npx tsx src/index.ts

# CLI
npx tsx cli.ts submit '{"text":"hello"}'
npx tsx cli.ts query <task-id>
npx tsx cli.ts cancel <task-id>
```

Uses Express + Zod for HTTP ingress normalization, Vitest for testing.

### Docker Compose (full stack)

```bash
cd deploy
docker-compose up
```

Starts PostgreSQL 15, Go runtime on `:8080`, and Node entry API on `:3000`. Configure via `.env` (see `deploy/.env.example`).

### Shared Go contracts (`ec_framework/contracts/`)

Contains shared enum/state types (`handoff_state`, `node_lifecycle_state`, `task_execution_state`) used across Go packages. No separate build — consumed as a Go package by `runtime_go`.

## Code architecture

### Go runtime structure (`ec_framework/runtime_go/`)

The runtime is the semantic core of the system. Key packages:

- **`cmd/ecd/`** — Server entry point. Reads `ECD_LISTEN_ADDR` (default `:8080`), `RUNTIME_STORE_BACKEND` (`memory` or `postgres`), and adapter env vars. Signal-aware graceful shutdown.
- **`api/`** — HTTP layer. `LiveRuntime` wires everything together: store, orchestrator, adapters, dispatch, install. Routes are split across `routes.go`, `server.go`, and `live_runtime.go`. Also includes embedded `/dashboard` (7-tab UI via `dashboard.go` + `dashboard.html`).
- **`contracts/`** — Domain types organized by subdomain: `node/`, `handoff/`, `ingress/`, `install/`, `runtime/`, `events/`, `errors/`, `state/`, `admission/`, `audit/`, `governance/`, `pkg/`, `meta/`, `workflow/`.
- **`internal/store/`** — `StateStore` interface (~35 methods) with `MemoryStore` and `PostgresStore` implementations. Schema in `schema.sql` (10 tables).
- **`internal/adapters/`** — `Adapter` interface for external nodes. Implementations: `HermesWebhookAdapter`, `OpenClawAdapter`, `HermesBridgeAdapter`, `CuratorAdapter`.
- **`internal/dispatch/`** — Task dispatch to adapters via `Service` + `AdapterRegistry` + `AdapterEventConsumer`.
- **`internal/registry/`** — Node registration (store-backed).
- **`internal/discovery/`** — Node discovery (store-backed).
- **`internal/resolver/`** — Resolves tasks to target nodes using discovery + routing rules.
- **`internal/lifecycle/`** — Node join/leave lifecycle management.
- **`internal/health/`** — Node health tracking.
- **`internal/handoff/`** — Task handoff routing between nodes.
- **`internal/tasks/`** — `Orchestrator` interface for task CRUD, state transitions, and event recording.
- **`internal/governance/`** — Governance hooks (logging + audit persist hooks).
- **`internal/install/`** — Department package install with compatibility validation and rollback.
- **`internal/events/`** — In-memory event bus (`MemoryBus`).
- **`internal/logging/`** — Structured logging context and middleware.
- **`internal/admission/`** — Admission service with approve/reject lifecycle.
- **`internal/refinement/`** — Pattern detector and strategy engine.
- **`internal/watchdog/`** — Watchdog engine (store-backed).
- **`internal/workflow/`** — Workflow engine (store-backed templates and instances).
- **`internal/testutil/`** — Test utilities.
- **`integration/`** — End-to-end flow tests (Hermes webhook, OpenClaw, install, error scenarios).

### Key interfaces

- **`StateStore`** (`internal/store/store.go`) — Central persistence interface for nodes, tasks, handoffs, events, install records, governance, audit, packages, meta config, workflow templates/instances, admission reports.
- **`Adapter`** (`internal/adapters/adapter.go`) — Contract for external node integration: describe, submit task/handoff, cancel, health probe, subscribe events.
- **`Orchestrator`** (`internal/tasks/orchestrator.go`) — Task lifecycle management.

### TypeScript entry layer structure (`ec_framework/entry_ts/`)

- **`http/`** — Express server and route handlers
- **`normalization/`** — Ingress request normalization (basic + full normalizer)
- **`dispatch/`** — HTTP dispatch client to forward requests to the Go runtime
- **`identity/`** — Identity resolution
- **`adapters/`** — Entry adapter interface and registry
- **`cli/`** — CLI for submit/query/cancel operations

### HTTP API routes (Go runtime)

| Route | Method | Purpose |
|-------|--------|---------|
| `/health` | GET | Health check |
| `/ingress` | POST | Submit new ingress request |
| `/ingress/{id}` | GET | Get task status |
| `/ingress/{id}/supplemental` | POST | Add supplemental input |
| `/ingress/{id}/cancel` | POST | Cancel a task |
| `/tasks` | GET | List all tasks (optional ?state=&limit=&offset=) |
| `/tasks/stats` | GET | Task statistics by state |
| `/tasks/{id}` | GET | Get specific task |
| `/tasks/{id}/events` | GET | Get task event history |
| `/tasks/{id}/handoffs` | GET | List handoffs for a task |
| `/dispatch/{id}` | POST | Dispatch task to adapter |
| `/callbacks/result/{id}` | POST | Adapter result callback |
| `/nodes` | GET | List all nodes (optional ?lifecycle_state=&health_state=) |
| `/nodes/stats` | GET | Node statistics by lifecycle state |
| `/nodes/agents` | GET | List agents grouped by node |
| `/nodes/agents/discovery` | GET | Search agent candidates (optional ?company=&department=) |
| `/nodes/{id}` | GET | Get specific node |
| `/nodes/{id}/join` | POST | Join a node |
| `/nodes/{id}/leave` | POST | Leave a node |
| `/nodes/{id}/health` | GET | Get node health |
| `/nodes/{id}/health` | POST | Update node health |
| `/nodes/{id}/drain` | POST | Drain a node |
| `/nodes/{id}/replace` | POST | Replace a node |
| `/nodes/{id}/retire` | POST | Retire a node |
| `/handoffs/{id}` | GET | Get handoff record |
| `/health/aggregate` | GET | Aggregate health summary |
| `/installs` | POST | Install a department package |
| `/installs/{id}` | GET | Get install record |
| `/installs/{id}/rollback` | POST | Rollback an install |
| `/governance/records` | GET | List governance records (optional ?action=&status=) |
| `/governance/records` | POST | Create governance record |
| `/governance/records/{id}` | GET | Get governance record |
| `/governance/records/{id}/approve` | POST | Approve governance record |
| `/governance/records/{id}/reject` | POST | Reject governance record |
| `/governance/records/{id}/execute` | POST | Execute governance record |
| `/audit/events` | GET | List audit events |
| `/audit/events/{id}` | GET | Get audit event |
| `/packages` | GET | List packages |
| `/packages` | POST | Create package |
| `/packages/{name}` | GET | Get package by name |
| `/packages/{name}/versions` | GET | List package versions |
| `/packages/{name}/versions` | POST | Create package version |
| `/meta-members` | GET | List meta-member roles and configs |
| `/meta-members/{role}/config` | GET | Get meta-member config |
| `/meta-members/{role}/config` | PUT | Update meta-member config |
| `/workflows` | GET | List workflow templates (optional ?status=) |
| `/workflows` | POST | Create workflow template |
| `/workflows/{id}` | GET | Get workflow template |
| `/workflows/{id}` | PUT | Update workflow template |
| `/workflows/{id}/activate` | POST | Activate workflow template |
| `/workflows/{id}/deprecate` | POST | Deprecate workflow template |
| `/workflows/{id}/instantiate` | POST | Instantiate workflow |
| `/workflows/instances` | GET | List workflow instances |
| `/workflows/instances/{id}` | GET | Get workflow instance |
| `/admissions` | GET | List admissions |
| `/admissions` | POST | Create admission |
| `/admissions/{id}` | GET | Get admission |
| `/admissions/{id}/approve` | POST | Approve admission |
| `/admissions/{id}/reject` | POST | Reject admission |
| `/watchdog/status` | GET | Watchdog subsystem status |
| `/dashboard` | GET | Embedded dev dashboard UI (dev-only) |

### Environment variables

| Variable | Default | Purpose |
|----------|---------|---------|
| `ECD_LISTEN_ADDR` | `:8080` | Runtime server listen address |
| `RUNTIME_STORE_BACKEND` | `memory` | Store backend (`memory` or `postgres`) |
| `POSTGRES_DSN` | `postgres://ec:ec@postgres:5432/ec_framework?sslmode=disable` | PostgreSQL connection string |
| `HERMES_WEBHOOK_URL` | `http://127.0.0.1:18080/webhooks/runtime` | Hermes adapter endpoint |
| `HERMES_WEBHOOK_SECRET` | (empty) | Hermes webhook secret |
| `OPENCLAW_BASE_URL` | `http://127.0.0.1:19001` | OpenClaw adapter endpoint |
| `OPENCLAW_HOOKS_TOKEN` | (empty) | OpenClaw auth token |

## Authoritative document hierarchy

`README-当前文档说明.md` defines what is current vs archived.

Current authoritative sources:

- `docs/Agent联邦架构文档总领.md`
- `docs/standards/` — Standards layer (semantic model, protocols, governance, lifecycle, observability)
- `docs/design/` — Product layer (how ec-framework implements the standards)
- `docs/plans/implementation-plan.md` — Master execution plan
- `docs/plans/mvp-progress.md` — Current progress status

Everything under `archive/` is historical reference only.

## Core conceptual boundaries

- **Standards vs Product**: `docs/standards/` defines the abstract model; `docs/design/` describes the concrete implementation. Product docs implement standards; they do not redefine them.
- **Main Agent** is an abstract role. **Hermes** is a concrete node/adapter target, not the platform itself.
- **Dashboard / Control Plane**: The embedded `/dashboard` exists in the Go runtime. `ec_framework/control_plane_ts/` is a separate planned control plane — do not generate code for it unless explicitly asked.

## Five-layer product architecture

1. **Entry Layer** — Accepts and normalizes external inputs (TypeScript)
2. **Runtime / Federation Layer** — Semantic core: registration, discovery, lifecycle, health, task state, handoff, governance (Go)
3. **Adapter Layer** — Connects heterogeneous nodes (Hermes, OpenClaw, Hermes Bridge, Curator)
4. **Department Package / Install Layer** — Installable assets with compatibility validation and rollback
5. **Control Plane** — Governance/ops/audit layer (embedded dashboard exists; full control plane planned)

## Implementation status

- **MVP scope**: All Stages 0-6 complete. Milestones M1-M5 achieved.
- **Review remediation**: All CRITICAL/HIGH issues closed.
- **PostgreSQL integration**: Complete with 22 integration tests across 10 tables.
- **Adapters**: Hermes (E2E verified), OpenClaw (partial — gateway uses WebSocket), Hermes Bridge, Curator.
- **Dashboard**: Embedded 7-tab UI available at `/dashboard`.
- **Current phase**: Phase 4 complete. Ready for Phase 5 planning or continued stabilization.

## Repo-specific constraints

- Treat `README-当前文档说明.md` as the arbiter of which docs are current.
- Treat `archive/` as historical context only.
- When writing new product docs, preserve the standards/product split.
- When discussing Hermes, write about it as a concrete node/process or adapter target, not as the abstract platform core.
- The existing implementation plan at `docs/plans/implementation-plan.md` is the execution plan — extend it rather than creating competing plans.
- `ec_framework/control_plane_ts/` exists but is empty — do not generate code for it unless explicitly asked.
- Do not invert implementation priorities by proposing dashboard-first changes. Runtime + adapters + install baseline come first.
