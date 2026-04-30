package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	internaladapters "ec-framework/ec_framework/runtime_go/internal/adapters"
	internaldiscovery "ec-framework/ec_framework/runtime_go/internal/discovery"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
	internaltasks "ec-framework/ec_framework/runtime_go/internal/tasks"
)

func TestNodesAgentsReturnsAgentInfo(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	// Register a test adapter with agents
	testAdapter := internaladapters.NewNanobotAdapter("http://127.0.0.1:18081", "")
	RegisterAgentAwareRoutes(mux, map[string]internaladapters.Adapter{
		"nanobot-node": testAdapter,
	})

	req := httptest.NewRequest(http.MethodGet, "/nodes/agents", nil)
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d; body: %s", http.StatusOK, resp.Code, resp.Body.String())
	}

	var result []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if len(result) == 0 {
		t.Fatal("expected at least one node with agents")
	}

	// Find the nanobot node entry
	var nanobotEntry map[string]any
	for _, entry := range result {
		if entry["node_id"] == "nanobot-node" {
			nanobotEntry = entry
			break
		}
	}
	if nanobotEntry == nil {
		t.Fatal("expected nanobot-node entry")
	}

	agents, ok := nanobotEntry["agents"].([]any)
	if !ok || len(agents) == 0 {
		t.Fatalf("expected agents array, got %v", nanobotEntry["agents"])
	}

	firstAgent, ok := agents[0].(map[string]any)
	if !ok {
		t.Fatal("expected agent to be a map")
	}
	if firstAgent["agent_id"] != "py-runner" {
		t.Fatalf("expected py-runner agent, got %v", firstAgent["agent_id"])
	}
}

func TestNodesAgentsReturnsEnhancedFields(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	testAdapter := internaladapters.NewNanobotAdapter("http://127.0.0.1:18081", "")
	RegisterAgentAwareRoutes(mux, map[string]internaladapters.Adapter{
		"nanobot-node": testAdapter,
	})

	req := httptest.NewRequest(http.MethodGet, "/nodes/agents", nil)
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)

	var result []map[string]any
	json.NewDecoder(resp.Body).Decode(&result)

	var nanobotEntry map[string]any
	for _, entry := range result {
		if entry["node_id"] == "nanobot-node" {
			nanobotEntry = entry
			break
		}
	}
	if nanobotEntry == nil {
		t.Fatal("expected nanobot-node entry")
	}

	agents := nanobotEntry["agents"].([]any)
	firstAgent := agents[0].(map[string]any)

	// Verify department_scope is present and contains expected values
	deps, ok := firstAgent["department_scope"].([]any)
	if !ok {
		t.Fatal("expected department_scope to be an array")
	}
	if len(deps) == 0 {
		t.Fatal("expected non-empty department_scope")
	}

	// Verify targetable is present and true
	targetable, ok := firstAgent["targetable"].(bool)
	if !ok || !targetable {
		t.Fatalf("expected targetable to be true, got %v", firstAgent["targetable"])
	}
}

func TestNodesAgentsReturnsEmptyForNoAdapters(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	RegisterAgentAwareRoutes(mux, map[string]internaladapters.Adapter{})

	req := httptest.NewRequest(http.MethodGet, "/nodes/agents", nil)
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, resp.Code)
	}

	var result []map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	if len(result) != 0 {
		t.Fatalf("expected empty array, got %d entries", len(result))
	}
}

func TestNodesAgentsDiscoveryReturnsCatalogBackedCandidates(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	ctx := context.Background()

	now := time.Now().UTC()
	node := contractsnode.NodeRecord{
		NodeID:          "openclaw-node",
		CompanyID:       "local-dev",
		NodeKind:        "worker",
		HealthState:     "healthy",
		LifecycleState:  "active",
		DepartmentScope: []string{"code-review", "analysis"},
		LastHeartbeatAt: &now,
		LastSeenAt:      &now,
	}
	if err := stateStore.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode failed: %v", err)
	}
	if err := stateStore.SaveNodeAgentCatalog(ctx, "openclaw-node", "v1", []contractsnode.AgentAdvertisement{{
		AgentID:         "reviewer-alpha",
		DisplayName:     "Reviewer Alpha",
		DepartmentScope: []string{"code-review"},
		Targetable:      true,
	}}); err != nil {
		t.Fatalf("SaveNodeAgentCatalog failed: %v", err)
	}

	discoverySvc := internaldiscovery.NewStoreBackedService(stateStore)
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)
	RegisterDiscoveryBackedAgentRoutes(mux, discoverySvc)

	req := httptest.NewRequest(http.MethodGet, "/nodes/agents/discovery?company=local-dev&department=code-review", nil)
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d; body: %s", http.StatusOK, resp.Code, resp.Body.String())
	}

	var candidates []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&candidates); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(candidates) != 1 {
		t.Fatalf("expected 1 candidate, got %d", len(candidates))
	}

	c := candidates[0]
	if c["node_id"] != "openclaw-node" {
		t.Fatalf("expected openclaw-node, got %v", c["node_id"])
	}
	if c["agent_id"] != "reviewer-alpha" {
		t.Fatalf("expected reviewer-alpha, got %v", c["agent_id"])
	}
	if c["targetable"] != true {
		t.Fatalf("expected targetable true, got %v", c["targetable"])
	}
}

func TestNodesAgentsDiscoveryHandlesEmptyResult(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	discoverySvc := internaldiscovery.NewStoreBackedService(stateStore)
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)
	RegisterDiscoveryBackedAgentRoutes(mux, discoverySvc)

	req := httptest.NewRequest(http.MethodGet, "/nodes/agents/discovery?department=nonexistent", nil)
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, resp.Code)
	}

	var candidates []map[string]any
	json.NewDecoder(resp.Body).Decode(&candidates)
	if len(candidates) != 0 {
		t.Fatalf("expected 0 candidates, got %d", len(candidates))
	}
}

func TestNodesAgentsDiscoveryRejectsGetMethod(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	discoverySvc := internaldiscovery.NewStoreBackedService(stateStore)
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)
	RegisterDiscoveryBackedAgentRoutes(mux, discoverySvc)

	req := httptest.NewRequest(http.MethodPost, "/nodes/agents/discovery", nil)
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d, got %d", http.StatusMethodNotAllowed, resp.Code)
	}
}
