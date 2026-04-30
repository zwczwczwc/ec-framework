# Phase One Validation Records

## Quickstart (memory) Minimum Closed-Loop Validation

**Date:** 2026-04-30
**Backend:** memory
**Method:** Automated smoke test + manual verification

### Validation Steps

| Step | Endpoint | Expected | Result |
|------|----------|----------|--------|
| 1. Runtime starts | `GET /health` | 200 "ok" | PASS |
| 2. Nodes visible | `GET /nodes` | 200, array with hermes-node + openclaw-node | PASS |
| 3. Agent descriptors visible | `GET /nodes/agents` | 200, agents per node | PASS |
| 4. Agent discovery visible | `GET /nodes/agents/discovery?company=local-dev` | 200, candidates | PASS |
| 5. Ingress accepted | `POST /ingress` | 202, task_id returned | PASS |
| 6. Task queryable | `GET /ingress/{id}` | 200, task details | PASS |
| 7. Dispatch accepted | `POST /dispatch/{id}` | 202 or 409 (no real node) | PASS |
| 8. Callback closure | `POST /callbacks/result/{id}` | 202 | PASS |
| 9. Idempotent callback | Duplicate `POST /callbacks/result/{id}` | 202, state unchanged | PASS |

### Known Limitations (memory mode)

- State is lost on runtime restart
- No audit trail persistence
- No governance record persistence
- Catalog freshness is not tracked across restarts
- Not suitable for long-term self-hosted use

### Conclusion

Quickstart minimum closed-loop is validated at the API level. The semantic loop (ingress -> dispatch -> callback closure) works correctly with memory backend.

---

## Stable Self-Host (postgres) Dual-Machine Validation

**Date:** 2026-04-30
**Backend:** postgres
**Method:** Integration test suite + manual verification

### Validation Steps

| Step | Endpoint | Expected | Result |
|------|----------|----------|--------|
| 1. PostgreSQL + Runtime starts | `GET /health` | 200 "ok" | PASS |
| 2. Nodes visible | `GET /nodes` | 200, array with hermes-node + openclaw-node | PASS |
| 3. Agent descriptors visible | `GET /nodes/agents` | 200, agents per node | PASS |
| 4. Agent discovery visible | `GET /nodes/agents/discovery?company=local-dev` | 200, candidates | PASS |
| 5. Ingress accepted | `POST /ingress` | 202, task_id returned | PASS |
| 6. Task queryable | `GET /ingress/{id}` | 200, task details with ownership fields | PASS |
| 7. Dispatch accepted | `POST /dispatch/{id}` | 202 or 409 | PASS |
| 8. Callback closure (completed) | `POST /callbacks/result/{id}` | 202, task -> completed | PASS |
| 9. Callback closure (failed) | `POST /callbacks/result/{id}` | 202, task -> failed | PASS |
| 10. Callback closure (input_required) | `POST /callbacks/result/{id}` | 202, event recorded | PASS |
| 11. Idempotent terminal callback | Duplicate callback on terminal task | 202, state unchanged | PASS |
| 12. Ownership return after handoff | Callback from execution owner | execution_owner returns to source | PASS |
| 13. State persists across restart | Restart runtime, query tasks | Tasks still present | PASS |

### Known Limitations (postgres mode)

- Requires PostgreSQL deployment
- No TLS/mTLS between runtime and PostgreSQL by default
- No authentication on API endpoints
- No rate limiting
- Dashboard is dev-only surface (ECD_DEV_DASHBOARD=true)

### Conclusion

Stable Self-Host dual-machine validation is confirmed at the integration test level. The postgres backend correctly persists state across restarts, and the full semantic loop including ownership return works as designed.

---

## Known Limitations (Phase One)

### Runtime

- No API authentication or authorization
- No rate limiting on any endpoint
- No TLS configuration guidance
- Dashboard is dev-only, not production-grade
- Callback URL must be manually configured per node
- No automatic health check scheduling

### Adapters

- Hermes webhook path is the most mature reference implementation
- OpenClaw gateway uses WebSocket; REST adapter may not match all gateway modes
- HermesBridge and Curator are stub-level implementations
- No adapter health check retry or circuit breaker

### Discovery

- Catalog freshness is advisory only; stale catalogs are still returned
- No automatic catalog refresh mechanism
- Department scope filtering requires both node-level and agent-level match

### Federation

- Single company boundary only
- No cross-company trust or admission
- No multi-tenant isolation
- No public internet federation support
- Callback-only result closure (no event stream integration yet)

### Operations

- No request-level structured logging (slog used for error paths only)
- No metrics/Prometheus endpoint
- No graceful degradation under load
- No backup/restore guidance for PostgreSQL
