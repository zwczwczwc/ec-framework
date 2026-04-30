#!/usr/bin/env bash
#
# smoke-test.sh — Half-automated smoke validation for ec-framework
#
# Validates the Quickstart checklist against a running runtime.
# For Stable Self-Host, also verify restart persistence manually.
#
# Usage:
#   ./scripts/smoke-test.sh [BASE_URL]
#
# Defaults to http://localhost:8080

set -euo pipefail

BASE_URL="${1:-http://localhost:8080}"
PASS=0
FAIL=0
SKIP=0

log_pass() { PASS=$((PASS + 1)); echo "  [PASS] $1"; }
log_fail() { FAIL=$((FAIL + 1)); echo "  [FAIL] $1"; }
log_skip() { SKIP=$((SKIP + 1)); echo "  [SKIP] $1"; }

echo "=== ec-framework Smoke Test ==="
echo "Target: ${BASE_URL}"
echo ""

# --- 1. Health Check ---
echo "--- Health Check ---"
STATUS=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/health" 2>/dev/null || echo "000")
if [ "$STATUS" = "200" ]; then
  log_pass "GET /health returned 200"
else
  log_fail "GET /health returned ${STATUS} (expected 200)"
  echo "  Runtime may not be running. Aborting."
  exit 1
fi

# --- 2. List Nodes ---
echo "--- Node Visibility ---"
NODES_STATUS=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/nodes" 2>/dev/null || echo "000")
if [ "$NODES_STATUS" = "200" ]; then
  log_pass "GET /nodes returned 200"
else
  log_fail "GET /nodes returned ${NODES_STATUS}"
fi

# --- 3. Agent Descriptors ---
echo "--- Agent Descriptors ---"
AGENTS_STATUS=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/nodes/agents" 2>/dev/null || echo "000")
if [ "$AGENTS_STATUS" = "200" ]; then
  log_pass "GET /nodes/agents returned 200"
else
  log_fail "GET /nodes/agents returned ${AGENTS_STATUS}"
fi

# --- 4. Agent Discovery ---
echo "--- Agent Discovery ---"
DISCOVERY_STATUS=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/nodes/agents/discovery?company=local-dev" 2>/dev/null || echo "000")
if [ "$DISCOVERY_STATUS" = "200" ]; then
  log_pass "GET /nodes/agents/discovery returned 200"
else
  log_fail "GET /nodes/agents/discovery returned ${DISCOVERY_STATUS}"
fi

# --- 5. Submit Ingress ---
echo "--- Ingress Submit ---"
INGRESS_RESP=$(curl -s -X POST "${BASE_URL}/ingress" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": "smoke-req-001",
    "trace_id": "smoke-trace-001",
    "source_type": "smoke-test",
    "source_identity": "smoke@test",
    "submitted_at": "2026-04-30T12:00:00Z",
    "payload": {"text": "smoke test task"},
    "intent_kind": "conversation",
    "constraints": {"company": "local-dev"}
  }' 2>/dev/null || echo "")

INGRESS_STATUS=$(echo "$INGRESS_RESP" | python3 -c "import sys,json; print(json.load(sys.stdin).get('type',''))" 2>/dev/null || echo "")
TASK_ID=$(echo "$INGRESS_RESP" | python3 -c "import sys,json; print(json.load(sys.stdin).get('task_id',''))" 2>/dev/null || echo "")

if [ "$INGRESS_STATUS" = "accepted" ] && [ -n "$TASK_ID" ]; then
  log_pass "POST /ingress accepted, task_id=${TASK_ID}"
else
  log_fail "POST /ingress did not return accepted (response: ${INGRESS_RESP:0:100})"
fi

# --- 6. Query Task ---
echo "--- Task Query ---"
if [ -n "$TASK_ID" ]; then
  TASK_STATUS=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/ingress/${TASK_ID}" 2>/dev/null || echo "000")
  if [ "$TASK_STATUS" = "200" ]; then
    log_pass "GET /ingress/${TASK_ID} returned 200"
  else
    log_fail "GET /ingress/${TASK_ID} returned ${TASK_STATUS}"
  fi
else
  log_skip "Task query (no task_id from ingress)"
fi

# --- 7. Dispatch ---
echo "--- Dispatch ---"
if [ -n "$TASK_ID" ]; then
  DISPATCH_STATUS=$(curl -s -o /dev/null -w "%{http_code}" -X POST "${BASE_URL}/dispatch/${TASK_ID}" 2>/dev/null || echo "000")
  if [ "$DISPATCH_STATUS" = "202" ]; then
    log_pass "POST /dispatch/${TASK_ID} returned 202"
  elif [ "$DISPATCH_STATUS" = "409" ]; then
    log_pass "POST /dispatch/${TASK_ID} returned 409 (no reachable adapter — expected if no real node is running)"
  else
    log_fail "POST /dispatch/${TASK_ID} returned ${DISPATCH_STATUS}"
  fi
else
  log_skip "Dispatch (no task_id from ingress)"
fi

# --- 8. Callback Closure ---
echo "--- Callback Closure ---"
if [ -n "$TASK_ID" ]; then
  CALLBACK_RESP=$(curl -s -o /dev/null -w "%{http_code}" -X POST "${BASE_URL}/callbacks/result/${TASK_ID}" \
    -H "Content-Type: application/json" \
    -d '{
      "actor": "hermes-node",
      "result_type": "completed",
      "summary": "smoke test callback",
      "outputs": [{"text": "ok"}]
    }' 2>/dev/null || echo "000")
  if [ "$CALLBACK_RESP" = "202" ]; then
    log_pass "POST /callbacks/result/${TASK_ID} returned 202"
  else
    log_fail "POST /callbacks/result/${TASK_ID} returned ${CALLBACK_RESP}"
  fi
else
  log_skip "Callback closure (no task_id from ingress)"
fi

# --- 9. Idempotent Callback ---
echo "--- Idempotent Callback ---"
if [ -n "$TASK_ID" ]; then
  IDEM_RESP=$(curl -s -o /dev/null -w "%{http_code}" -X POST "${BASE_URL}/callbacks/result/${TASK_ID}" \
    -H "Content-Type: application/json" \
    -d '{
      "actor": "hermes-node",
      "result_type": "completed",
      "summary": "duplicate callback",
      "outputs": [{"text": "ok"}]
    }' 2>/dev/null || echo "000")
  if [ "$IDEM_RESP" = "202" ]; then
    log_pass "Duplicate callback accepted (idempotent)"
  else
    log_fail "Duplicate callback returned ${IDEM_RESP} (expected 202)"
  fi
else
  log_skip "Idempotent callback (no task_id from ingress)"
fi

# --- Summary ---
echo ""
echo "=== Results ==="
echo "  PASS: ${PASS}"
echo "  FAIL: ${FAIL}"
echo "  SKIP: ${SKIP}"
echo ""

if [ "$FAIL" -gt 0 ]; then
  echo "Some checks failed. Review output above."
  exit 1
else
  echo "All checks passed."
  exit 0
fi
