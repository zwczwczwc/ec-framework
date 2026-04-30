package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	contractshandoff "ec-framework/ec_framework/runtime_go/contracts/handoff"
	contractsingress "ec-framework/ec_framework/runtime_go/contracts/ingress"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	internaladapters "ec-framework/ec_framework/runtime_go/internal/adapters"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

type acceptingAdapter struct{}

func (acceptingAdapter) DescribeNode(context.Context) (internaladapters.NodeDescriptorView, error) {
	return internaladapters.NodeDescriptorView{}, nil
}
func (acceptingAdapter) GetDynamicState(context.Context) (internaladapters.NodeDynamicStateView, error) {
	return internaladapters.NodeDynamicStateView{}, nil
}
func (acceptingAdapter) SubmitTask(context.Context, internaladapters.TaskPayload) (internaladapters.TaskSubmissionReceipt, error) {
	return internaladapters.TaskSubmissionReceipt{Accepted: true}, nil
}
func (acceptingAdapter) SubmitHandoff(context.Context, internaladapters.HandoffPayload) (internaladapters.HandoffSubmissionReceipt, error) {
	return internaladapters.HandoffSubmissionReceipt{Accepted: true}, nil
}
func (acceptingAdapter) CancelTask(context.Context, string) (internaladapters.TaskCancelResult, error) {
	return internaladapters.TaskCancelResult{Accepted: true}, nil
}
func (acceptingAdapter) ProbeHealth(context.Context) (internaladapters.HealthProbeResult, error) {
	return internaladapters.HealthProbeResult{HealthState: "healthy"}, nil
}
func (acceptingAdapter) SubscribeEvents(context.Context, internaladapters.SubscriptionConfig) (<-chan map[string]any, error) {
	return nil, nil
}

func TestNewLiveRuntimeBuildsDispatchComposition(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntime returned error: %v", err)
	}
	if liveRuntime.Dispatch == nil {
		t.Fatal("expected dispatch service to be initialized")
	}
	if liveRuntime.EventConsumer == nil {
		t.Fatal("expected event consumer to be initialized")
	}
	if liveRuntime.Mux == nil {
		t.Fatal("expected HTTP mux to be initialized")
	}
	if _, ok := liveRuntime.AdapterMap["hermes-node"]; !ok {
		t.Fatal("expected Hermes adapter to be registered")
	}
	if _, ok := liveRuntime.AdapterMap["openclaw-node"]; !ok {
		t.Fatal("expected OpenClaw adapter to be registered")
	}
}

func TestLiveRuntimeCallbackResultRecordsAndReturnsCompletedTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntime returned error: %v", err)
	}
	now := time.Now().UTC()
	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		TaskContext: contractsruntime.TaskContext{
			Goal: "delegate task",
		},
		CurrentState: "in-progress",
		OwnerNodeID:  "openclaw-node",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := stateStore.SaveTask(context.Background(), task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}
	if err := stateStore.SaveHandoff(context.Background(), contractshandoff.HandoffRecord{
		HandoffID:    "handoff-task-1-1",
		ParentTaskID: "task-1",
		SourceNodeID: "hermes-node",
		TargetNodeID: "openclaw-node",
		HandoffState: "submitted",
		CreatedAt:    now,
	}); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}
	body, err := json.Marshal(map[string]any{
		"actor":       "openclaw-node",
		"result_type": "completed",
		"summary":     "done",
	})
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/callbacks/result/task-1", bytes.NewReader(body))
	response := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, response.Code)
	}
}

func TestLiveRuntimeInitializesLifecycleAndHealthManagers(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntime returned error: %v", err)
	}
	if liveRuntime.LifecycleManager == nil {
		t.Fatal("expected LifecycleManager to be initialized")
	}
	if liveRuntime.HealthManager == nil {
		t.Fatal("expected HealthManager to be initialized")
	}
}

func TestLiveRuntimeDispatchRouteRejectsGetMethod(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntime returned error: %v", err)
	}
	request := httptest.NewRequest(http.MethodGet, "/dispatch/task-1", nil)
	response := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(response, request)
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, response.Code)
	}
}

func TestLiveRuntimeDispatchRouteRejectsEmptyTaskID(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntime returned error: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/dispatch/", nil)
	response := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestLiveRuntimeDispatchRouteReturnsConflictForMissingTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntime returned error: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/dispatch/nonexistent-task", nil)
	response := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(response, request)
	if response.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, response.Code)
	}
}

func TestLiveRuntimeCallbackResultRejectsGetMethod(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntime returned error: %v", err)
	}
	request := httptest.NewRequest(http.MethodGet, "/callbacks/result/task-1", nil)
	response := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(response, request)
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, response.Code)
	}
}

func TestLiveRuntimeCallbackResultRejectsEmptyTaskID(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntime returned error: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/callbacks/result/", nil)
	response := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestLiveRuntimeCallbackResultRejectsInvalidJSON(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntime returned error: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/callbacks/result/task-1", bytes.NewBufferString(`{invalid`))
	response := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestLiveRuntimeCallbackResultInputRequiredPath(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntime returned error: %v", err)
	}
	now := time.Now().UTC()
	task := contractsruntime.RuntimeTask{
		TaskID:          "task-ir-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		TaskContext: contractsruntime.TaskContext{
			Goal: "delegate task",
		},
		CurrentState: "in-progress",
		OwnerNodeID:  "openclaw-node",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := stateStore.SaveTask(context.Background(), task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}
	if err := stateStore.SaveHandoff(context.Background(), contractshandoff.HandoffRecord{
		HandoffID:    "handoff-task-ir-1-1",
		ParentTaskID: "task-ir-1",
		SourceNodeID: "hermes-node",
		TargetNodeID: "openclaw-node",
		HandoffState: "submitted",
		CreatedAt:    now,
	}); err != nil {
		t.Fatalf("SaveHandoff returned error: %v", err)
	}
	body, _ := json.Marshal(map[string]any{
		"actor":       "openclaw-node",
		"result_type": "input_required",
		"summary":     "need more info",
	})
	request := httptest.NewRequest(http.MethodPost, "/callbacks/result/task-ir-1", bytes.NewReader(body))
	response := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, response.Code)
	}
}

func TestLiveRuntimeCallbackResultInputRequiredMissingTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntime returned error: %v", err)
	}
	body, _ := json.Marshal(map[string]any{
		"actor":       "openclaw-node",
		"result_type": "input_required",
		"summary":     "need more info",
	})
	request := httptest.NewRequest(http.MethodPost, "/callbacks/result/nonexistent", bytes.NewReader(body))
	response := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, response.Code)
	}
}

func TestBuildTaskFromIngressWithoutContext(t *testing.T) {
	request := contractsingress.IngressRequest{
		RequestID:  "req-1",
		TraceID:    "trace-1",
		SourceType: "human",
		IntentKind: "task",
		Payload:    map[string]any{"text": "hello"},
	}
	task := buildTaskFromIngress(request)
	if task.OriginRequestID != "req-1" {
		t.Fatalf("expected origin request id req-1, got %q", task.OriginRequestID)
	}
	// When Context is nil, normalizedInputPayload only has original_payload;
	// the text-copying logic only runs inside the request.Context != nil block.
	if task.TaskContext.InputPayload["original_payload"] == nil {
		t.Fatal("expected original_payload to be set in input payload")
	}
}

func TestBuildTaskFromIngressWithContextGoal(t *testing.T) {
	request := contractsingress.IngressRequest{
		RequestID:  "req-1",
		TraceID:    "trace-1",
		SourceType: "human",
		IntentKind: "task",
		Payload:    map[string]any{"text": "hello"},
		Context: map[string]any{
			"goal":           "custom goal",
			"source_summary": "custom source",
		},
	}
	task := buildTaskFromIngress(request)
	if task.TaskContext.Goal != "custom goal" {
		t.Fatalf("expected goal 'custom goal', got %q", task.TaskContext.Goal)
	}
	if task.TaskContext.SourceSummary != "custom source" {
		t.Fatalf("expected source_summary 'custom source', got %q", task.TaskContext.SourceSummary)
	}
}

func TestBuildTaskFromIngressWithNormalizedInputPayload(t *testing.T) {
	request := contractsingress.IngressRequest{
		RequestID:  "req-1",
		TraceID:    "trace-1",
		SourceType: "human",
		IntentKind: "task",
		Payload:    map[string]any{"text": "original"},
		Context: map[string]any{
			"normalized_input_payload": map[string]any{
				"text":             "normalized",
				"original_payload": map[string]any{"text": "original"},
			},
		},
	}
	task := buildTaskFromIngress(request)
	if task.TaskContext.InputPayload["text"] != "normalized" {
		t.Fatalf("expected normalized text, got %v", task.TaskContext.InputPayload["text"])
	}
}

func TestBuildTaskFromIngressWithNilContext(t *testing.T) {
	request := contractsingress.IngressRequest{
		RequestID:  "req-1",
		TraceID:    "trace-1",
		SourceType: "human",
		IntentKind: "task",
		Payload:    map[string]any{"text": "hello"},
		Context:    nil,
	}
	task := buildTaskFromIngress(request)
	// When Context is nil, only original_payload is set; text is not copied
	if task.TaskContext.InputPayload["original_payload"] == nil {
		t.Fatal("expected original_payload to be set in input payload")
	}
}

func TestBuildTaskFromIngressWithConstraints(t *testing.T) {
	request := contractsingress.IngressRequest{
		RequestID:   "req-1",
		TraceID:     "trace-1",
		SourceType:  "human",
		IntentKind:  "task",
		Payload:     map[string]any{"text": "hello"},
		Constraints: map[string]string{"timeout": "30s"},
	}
	task := buildTaskFromIngress(request)
	if task.Constraints["timeout"] != "30s" {
		t.Fatalf("expected constraint timeout '30s', got %q", task.Constraints["timeout"])
	}
	if task.TaskContext.Constraints["timeout"] != "30s" {
		t.Fatalf("expected task context constraint timeout '30s', got %q", task.TaskContext.Constraints["timeout"])
	}
}
func TestLiveRuntimeInstallRollback(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntime returned error: %v", err)
	}

	// First install a package
	body, _ := json.Marshal(map[string]any{
		"manifest": map[string]any{
			"name":    "rollback-test-pkg",
			"version": "1.0.0",
		},
		"target_node_id": "hermes-node",
	})
	request := httptest.NewRequest(http.MethodPost, "/installs", bytes.NewReader(body))
	response := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("install: expected status %d, got %d", http.StatusAccepted, response.Code)
	}
	var installResp struct {
		InstallID string `json:"install_id"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &installResp); err != nil {
		t.Fatalf("unmarshal install response: %v", err)
	}

	// Now rollback
	rbRequest := httptest.NewRequest(http.MethodPost, "/installs/"+installResp.InstallID+"/rollback", nil)
	rbResponse := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(rbResponse, rbRequest)
	if rbResponse.Code != http.StatusOK {
		t.Fatalf("rollback: expected status %d, got %d", http.StatusOK, rbResponse.Code)
	}
	var rbResp struct {
		ExecutionState string `json:"execution_state"`
	}
	if err := json.Unmarshal(rbResponse.Body.Bytes(), &rbResp); err != nil {
		t.Fatalf("unmarshal rollback response: %v", err)
	}
	if rbResp.ExecutionState != "rolled_back" {
		t.Fatalf("expected execution_state 'rolled_back', got %q", rbResp.ExecutionState)
	}
}

func TestLiveRuntimeInstallRollbackRejectsGet(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntime returned error: %v", err)
	}

	request := httptest.NewRequest(http.MethodGet, "/installs/some-id/rollback", nil)
	response := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(response, request)
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, response.Code)
	}
}

func TestLiveRuntimeInstallRollbackAlreadyRolledBack(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntime returned error: %v", err)
	}

	// Install
	body, _ := json.Marshal(map[string]any{
		"manifest": map[string]any{
			"name":    "double-rollback-pkg",
			"version": "1.0.0",
		},
		"target_node_id": "hermes-node",
	})
	req := httptest.NewRequest(http.MethodPost, "/installs", bytes.NewReader(body))
	resp := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(resp, req)
	var installResp struct {
		InstallID string `json:"install_id"`
	}
	_ = json.Unmarshal(resp.Body.Bytes(), &installResp)

	// First rollback
	rbReq := httptest.NewRequest(http.MethodPost, "/installs/"+installResp.InstallID+"/rollback", nil)
	rbResp := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(rbResp, rbReq)
	if rbResp.Code != http.StatusOK {
		t.Fatalf("first rollback: expected status %d, got %d", http.StatusOK, rbResp.Code)
	}

	// Second rollback should fail
	rbReq2 := httptest.NewRequest(http.MethodPost, "/installs/"+installResp.InstallID+"/rollback", nil)
	rbResp2 := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(rbResp2, rbReq2)
	if rbResp2.Code != http.StatusConflict {
		t.Fatalf("second rollback: expected status %d, got %d", http.StatusConflict, rbResp2.Code)
	}
}

func TestLiveRuntimeInstallsListWithNodeFilter(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntime returned error: %v", err)
	}

	// Install packages to different nodes
	for _, node := range []string{"hermes-node", "openclaw-node", "hermes-node"} {
		body, _ := json.Marshal(map[string]any{
			"manifest":       map[string]any{"name": "filter-pkg", "version": "1.0.0"},
			"target_node_id": node,
		})
		req := httptest.NewRequest(http.MethodPost, "/installs", bytes.NewReader(body))
		resp := httptest.NewRecorder()
		liveRuntime.Mux.ServeHTTP(resp, req)
		if resp.Code != http.StatusAccepted {
			t.Fatalf("install: expected status %d, got %d", http.StatusAccepted, resp.Code)
		}
	}

	// Filter by node_id=hermes-node (should return 2)
	req := httptest.NewRequest(http.MethodGet, "/installs/?node_id=hermes-node", nil)
	resp := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("list: expected status %d, got %d", http.StatusOK, resp.Code)
	}
	var records []map[string]any
	if err := json.Unmarshal(resp.Body.Bytes(), &records); err != nil {
		t.Fatalf("unmarshal records: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("expected 2 records for hermes-node, got %d", len(records))
	}
	for _, rec := range records {
		if rec["target_node_id"] != "hermes-node" {
			t.Fatalf("expected target_node_id hermes-node, got %v", rec["target_node_id"])
		}
	}

	// Filter by node_id=openclaw-node (should return 1)
	req2 := httptest.NewRequest(http.MethodGet, "/installs/?node_id=openclaw-node", nil)
	resp2 := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(resp2, req2)
	var records2 []map[string]any
	_ = json.Unmarshal(resp2.Body.Bytes(), &records2)
	if len(records2) != 1 {
		t.Fatalf("expected 1 record for openclaw-node, got %d", len(records2))
	}
}
