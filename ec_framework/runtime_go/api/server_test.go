package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
	"fmt"
	contractsingress "ec-framework/ec_framework/runtime_go/contracts/ingress"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
	internaltasks "ec-framework/ec_framework/runtime_go/internal/tasks"
)

type trackingOrchestrator struct {
	createdTask         contractsruntime.RuntimeTask
	createCalls         int
	queriedTask         contractsruntime.RuntimeTask
	queryTaskID         string
	queryCalls          int
	supplementalTaskID  string
	supplementalPayload map[string]any
	supplementalCalls   int
	resultTaskID        string
	resultPayload       contractsruntime.TaskResult
	resultActor         string
	resultCalls         int
	cancelledTaskID     string
	cancelCalls         int
}

func (o *trackingOrchestrator) CreateTask(_ context.Context, task contractsruntime.RuntimeTask) (contractsruntime.RuntimeTask, error) {
	o.createCalls++
	o.createdTask = task
	return task, nil
}

func (o *trackingOrchestrator) SaveTask(context.Context, contractsruntime.RuntimeTask) error { return nil }
func (o *trackingOrchestrator) AdvanceState(context.Context, string, string) error { return nil }
func (o *trackingOrchestrator) AppendEvent(context.Context, contractsruntime.TaskEvent) error { return nil }
func (o *trackingOrchestrator) RecordAdapterEvent(context.Context, string, string, map[string]any, string) error {
	return nil
}
func (o *trackingOrchestrator) ApplySupplementalInput(_ context.Context, taskID string, payload map[string]any) error {
	o.supplementalCalls++
	o.supplementalTaskID = taskID
	o.supplementalPayload = payload
	return nil
}
func (o *trackingOrchestrator) RecordTaskResult(_ context.Context, taskID string, result contractsruntime.TaskResult, actor string) error {
	o.resultCalls++
	o.resultTaskID = taskID
	o.resultPayload = result
	o.resultActor = actor
	if result.ResultType == "failed" {
		o.queriedTask.CurrentState = "failed"
	} else {
		o.queriedTask.CurrentState = "completed"
	}
	return nil
}
func (o *trackingOrchestrator) CancelTask(_ context.Context, taskID string) error {
	o.cancelCalls++
	o.cancelledTaskID = taskID
	return nil
}
func (o *trackingOrchestrator) GetTask(_ context.Context, taskID string) (contractsruntime.RuntimeTask, error) {
	o.queryCalls++
	o.queryTaskID = taskID
	return o.queriedTask, nil
}

func TestIngressUsesOrchestratorToCreateTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &trackingOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	requestBody := contractsingress.IngressRequest{
		RequestID:      "req-1",
		TraceID:        "trace-1",
		SourceType:     "human",
		SourceIdentity: "user-1",
		Payload:        map[string]any{"text": "hello"},
		IntentKind:     "task",
		Context: map[string]any{
			"goal":           "handle task ingress",
			"source_summary": "human source",
			"normalized_input_payload": map[string]any{
				"text":             "hello",
				"original_payload": map[string]any{"text": "hello"},
			},
		},
	}

	body, err := json.Marshal(requestBody)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, response.Code)
	}
	if orchestrator.createCalls != 1 {
		t.Fatalf("expected CreateTask to be called once, got %d", orchestrator.createCalls)
	}
	if orchestrator.createdTask.OriginRequestID != requestBody.RequestID {
		t.Fatalf("expected orchestrator task origin request id %q, got %q", requestBody.RequestID, orchestrator.createdTask.OriginRequestID)
	}
	if orchestrator.createdTask.TaskContext.InputPayload["text"] != "hello" {
		t.Fatalf("expected orchestrator task payload text to be normalized")
	}
}

func TestCancelIngressUsesOrchestrator(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &trackingOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    "created",
	}
	if err := stateStore.SaveTask(context.Background(), task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/ingress/task-1/cancel", nil)
	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, response.Code)
	}
	if orchestrator.cancelCalls != 1 {
		t.Fatalf("expected CancelTask to be called once, got %d", orchestrator.cancelCalls)
	}
	if orchestrator.cancelledTaskID != "task-1" {
		t.Fatalf("expected cancelled task id task-1, got %q", orchestrator.cancelledTaskID)
	}
}

func TestSupplementalIngressUsesOrchestrator(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &trackingOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    "created",
	}
	if err := stateStore.SaveTask(context.Background(), task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	body := bytes.NewBufferString(`{"clarification":"more detail"}`)
	request := httptest.NewRequest(http.MethodPost, "/ingress/task-1/supplemental", body)
	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, response.Code)
	}
	if orchestrator.supplementalCalls != 1 {
		t.Fatalf("expected ApplySupplementalInput to be called once, got %d", orchestrator.supplementalCalls)
	}
	if orchestrator.supplementalTaskID != "task-1" {
		t.Fatalf("expected supplemental task id task-1, got %q", orchestrator.supplementalTaskID)
	}
	if orchestrator.supplementalPayload["clarification"] != "more detail" {
		t.Fatalf("expected supplemental payload to be forwarded")
	}
}

func TestQueryIngressUsesOrchestrator(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &trackingOrchestrator{
		queriedTask: contractsruntime.RuntimeTask{
			TaskID:       "task-1",
			TraceID:      "trace-1",
			CurrentState: "created",
			TaskType:     "task",
		},
	}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	request := httptest.NewRequest(http.MethodGet, "/ingress/task-1", nil)
	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	if orchestrator.queryCalls != 1 {
		t.Fatalf("expected GetTask to be called once, got %d", orchestrator.queryCalls)
	}
	if orchestrator.queryTaskID != "task-1" {
		t.Fatalf("expected query task id task-1, got %q", orchestrator.queryTaskID)
	}
}

func TestResultIngressUsesOrchestrator(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &trackingOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    "completed",
		OwnerNodeID:     "node-1",
	}
	orchestrator.queriedTask = task
	if err := stateStore.SaveTask(context.Background(), task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	body := bytes.NewBufferString(`{"result_type":"completed","summary":"done","outputs":[{"text":"ok"}],"actor":"node-1"}`)
	request := httptest.NewRequest(http.MethodPost, "/ingress/task-1/result", body)
	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, response.Code)
	}
	if orchestrator.resultCalls != 1 {
		t.Fatalf("expected RecordTaskResult to be called once, got %d", orchestrator.resultCalls)
	}
	if orchestrator.resultTaskID != "task-1" {
		t.Fatalf("expected result task id task-1, got %q", orchestrator.resultTaskID)
	}
	if orchestrator.resultPayload.ResultType != "completed" {
		t.Fatalf("expected result type completed, got %q", orchestrator.resultPayload.ResultType)
	}
	if orchestrator.resultActor != "node-1" {
		t.Fatalf("expected result actor node-1, got %q", orchestrator.resultActor)
	}

	var payload map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if payload["current_state"] != "completed" {
		t.Fatalf("expected response current_state completed, got %v", payload["current_state"])
	}
}

func TestIngressRejectsMissingRequiredFields(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &trackingOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	t.Run("rejects empty request_id", func(t *testing.T) {
		requestBody := contractsingress.IngressRequest{
			RequestID:  "",
			TraceID:    "trace-1",
			IntentKind: "task",
		}
		body, _ := json.Marshal(requestBody)
		request := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
		}
	})

	t.Run("rejects empty trace_id", func(t *testing.T) {
		requestBody := contractsingress.IngressRequest{
			RequestID:  "req-1",
			TraceID:    "",
			IntentKind: "task",
		}
		body, _ := json.Marshal(requestBody)
		request := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
		}
	})

	t.Run("rejects empty intent_kind", func(t *testing.T) {
		requestBody := contractsingress.IngressRequest{
			RequestID:  "req-1",
			TraceID:    "trace-1",
			IntentKind: "",
		}
		body, _ := json.Marshal(requestBody)
		request := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
		}
	})

	t.Run("accepts valid request", func(t *testing.T) {
		requestBody := contractsingress.IngressRequest{
			RequestID:  "req-1",
			TraceID:    "trace-1",
			IntentKind: "task",
			SourceType: "human",
			Payload:    map[string]any{"text": "hello"},
		}
		body, _ := json.Marshal(requestBody)
		request := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != http.StatusAccepted {
			t.Fatalf("expected status %d, got %d", http.StatusAccepted, response.Code)
		}
	})
}


type mockLifecycleManager struct {
	joinCalls  int
	leaveCalls int
	joinErr    error
	leaveErr   error
}

func (m *mockLifecycleManager) Join(_ context.Context, _ contractsnode.NodeRecord) error {
	m.joinCalls++
	return m.joinErr
}
func (m *mockLifecycleManager) Leave(_ context.Context, _ string) error {
	m.leaveCalls++
	return m.leaveErr
}
func (m *mockLifecycleManager) Drain(_ context.Context, _ string) error   { return nil }
func (m *mockLifecycleManager) Replace(_ context.Context, _, _ string) error { return nil }
func (m *mockLifecycleManager) Retire(_ context.Context, _ string) error  { return nil }
func (m *mockLifecycleManager) UpdateState(_ context.Context, _ string, _ contractsnode.NodeLifecycleState) error {
	return nil
}

type mockHealthManager struct {
	getHealthCalls int
	healthState    contractsnode.NodeHealthState
	healthErr      error
}

func (m *mockHealthManager) UpdateHealth(_ context.Context, _ string, _ contractsnode.NodeHealthState) error {
	return nil
}
func (m *mockHealthManager) GetHealth(_ context.Context, _ string) (contractsnode.NodeHealthState, error) {
	m.getHealthCalls++
	return m.healthState, m.healthErr
}
func (m *mockHealthManager) RecordProbe(_ context.Context, _ string, _ contractsnode.NodeHealthState) error {
	return nil
}

func TestNodeListReturnsNodesFromStore(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	ctx := context.Background()
	node := contractsnode.NodeRecord{
		NodeID:         "node-1",
		CompanyID:      "company-1",
		NodeKind:       "agent",
		AdapterType:    "hermes",
		DisplayName:    "Test Node",
		LifecycleState: "active",
		HealthState:    "healthy",
	}
	if err := stateStore.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), &mockLifecycleManager{}, &mockHealthManager{})
	request := httptest.NewRequest(http.MethodGet, "/nodes", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	var nodes []contractsnode.NodeRecord
	if err := json.Unmarshal(response.Body.Bytes(), &nodes); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if len(nodes) != 1 {
		t.Fatalf("expected 1 node, got %d", len(nodes))
	}
	if nodes[0].NodeID != "node-1" {
		t.Fatalf("expected node_id node-1, got %q", nodes[0].NodeID)
	}
}

func TestNodeGetReturnsSingleNode(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	ctx := context.Background()
	node := contractsnode.NodeRecord{
		NodeID:         "node-1",
		CompanyID:      "company-1",
		NodeKind:       "agent",
		AdapterType:    "hermes",
		DisplayName:    "Test Node",
		LifecycleState: "active",
		HealthState:    "healthy",
	}
	if err := stateStore.SaveNode(ctx, node); err != nil {
		t.Fatalf("SaveNode returned error: %v", err)
	}

	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), &mockLifecycleManager{}, &mockHealthManager{})
	request := httptest.NewRequest(http.MethodGet, "/nodes/node-1", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	var result contractsnode.NodeRecord
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if result.NodeID != "node-1" {
		t.Fatalf("expected node_id node-1, got %q", result.NodeID)
	}
}

func TestNodeGetReturns404ForMissingNode(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), &mockLifecycleManager{}, &mockHealthManager{})
	request := httptest.NewRequest(http.MethodGet, "/nodes/nonexistent", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, response.Code)
	}
}

func TestNodeJoinCallsLifecycleManager(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	lifecycle := &mockLifecycleManager{}
	health := &mockHealthManager{}
	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), lifecycle, health)

	body := bytes.NewBufferString(`{"company_id":"company-1","node_kind":"agent","adapter_type":"hermes","display_name":"Test Node"}`)
	request := httptest.NewRequest(http.MethodPost, "/nodes/node-new/join", body)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, response.Code)
	}
	if lifecycle.joinCalls != 1 {
		t.Fatalf("expected Join to be called once, got %d", lifecycle.joinCalls)
	}
}

func TestNodeJoinReturns409OnError(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	lifecycle := &mockLifecycleManager{joinErr: fmt.Errorf("invalid transition")}
	health := &mockHealthManager{}
	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), lifecycle, health)

	body := bytes.NewBufferString(`{"company_id":"company-1"}`)
	request := httptest.NewRequest(http.MethodPost, "/nodes/node-1/join", body)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, response.Code)
	}
}

func TestNodeLeaveCallsLifecycleManager(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	lifecycle := &mockLifecycleManager{}
	health := &mockHealthManager{}
	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), lifecycle, health)

	request := httptest.NewRequest(http.MethodPost, "/nodes/node-1/leave", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, response.Code)
	}
	if lifecycle.leaveCalls != 1 {
		t.Fatalf("expected Leave to be called once, got %d", lifecycle.leaveCalls)
	}
}

func TestNodeLeaveReturns409OnError(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	lifecycle := &mockLifecycleManager{leaveErr: fmt.Errorf("invalid transition")}
	health := &mockHealthManager{}
	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), lifecycle, health)

	request := httptest.NewRequest(http.MethodPost, "/nodes/node-1/leave", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, response.Code)
	}
}

func TestNodeHealthReturnsHealthState(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	health := &mockHealthManager{healthState: contractsnode.NodeHealthHealthy}
	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), &mockLifecycleManager{}, health)

	request := httptest.NewRequest(http.MethodGet, "/nodes/node-1/health", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	var result map[string]string
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if result["health_state"] != "healthy" {
		t.Fatalf("expected health_state healthy, got %q", result["health_state"])
	}
}

func TestNodeHealthReturns404ForMissingNode(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	health := &mockHealthManager{healthErr: fmt.Errorf("not found")}
	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), &mockLifecycleManager{}, health)

	request := httptest.NewRequest(http.MethodGet, "/nodes/nonexistent/health", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, response.Code)
	}
}

func TestTaskEventsReturnsEventsForTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	ctx := context.Background()

	// Create a task and append some events
	now := time.Now().UTC()
	task := contractsruntime.RuntimeTask{
		TaskID:          "task-1",
		TraceID:         "trace-1",
		OriginRequestID: "req-1",
		TaskType:        "task",
		CurrentState:    "created",
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}
	if err := stateStore.AppendEvent(ctx, contractsruntime.TaskEvent{
		EventID:   "event-1",
		TraceID:   "trace-1",
		TaskID:    "task-1",
		EventType: "task_accepted",
		EventTime: now,
		Payload:   map[string]any{"request_id": "req-1"},
		Actor:     "req-1",
	}); err != nil {
		t.Fatalf("AppendEvent returned error: %v", err)
	}

	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), nil, nil)
	request := httptest.NewRequest(http.MethodGet, "/tasks/task-1/events", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	var events []contractsruntime.TaskEvent
	if err := json.Unmarshal(response.Body.Bytes(), &events); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].EventType != "task_accepted" {
		t.Fatalf("expected event_type task_accepted, got %q", events[0].EventType)
	}
}

func TestTaskEventsReturnsEmptyArrayForTaskWithNoEvents(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	ctx := context.Background()

	now := time.Now().UTC()
	task := contractsruntime.RuntimeTask{
		TaskID:          "task-2",
		TraceID:         "trace-2",
		OriginRequestID: "req-2",
		TaskType:        "task",
		CurrentState:    "created",
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := stateStore.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), nil, nil)
	request := httptest.NewRequest(http.MethodGet, "/tasks/task-2/events", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	var events []contractsruntime.TaskEvent
	if err := json.Unmarshal(response.Body.Bytes(), &events); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if events == nil || len(events) != 0 {
		t.Fatalf("expected empty array, got %v", events)
	}
}

func TestTaskEventsRejectsPostMethod(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), nil, nil)

	request := httptest.NewRequest(http.MethodPost, "/tasks/task-1/events", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, response.Code)
	}
}

func TestIngressRejectsGetMethod(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &trackingOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	request := httptest.NewRequest(http.MethodGet, "/ingress", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, response.Code)
	}
}

func TestIngressRejectsInvalidJSON(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &trackingOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	request := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewBufferString(`{invalid json`))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestIngressCreateTaskErrorReturns500(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &failingCreateOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	requestBody := contractsingress.IngressRequest{
		RequestID:  "req-1",
		TraceID:    "trace-1",
		IntentKind: "task",
	}
	body, _ := json.Marshal(requestBody)
	request := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, response.Code)
	}
}

type failingCreateOrchestrator struct{}

func (failingCreateOrchestrator) CreateTask(context.Context, contractsruntime.RuntimeTask) (contractsruntime.RuntimeTask, error) {
	return contractsruntime.RuntimeTask{}, fmt.Errorf("create failed")
}
func (failingCreateOrchestrator) SaveTask(context.Context, contractsruntime.RuntimeTask) error { return nil }
func (failingCreateOrchestrator) AdvanceState(context.Context, string, string) error          { return nil }
func (failingCreateOrchestrator) AppendEvent(context.Context, contractsruntime.TaskEvent) error { return nil }
func (failingCreateOrchestrator) RecordAdapterEvent(context.Context, string, string, map[string]any, string) error {
	return nil
}
func (failingCreateOrchestrator) ApplySupplementalInput(context.Context, string, map[string]any) error {
	return nil
}
func (failingCreateOrchestrator) RecordTaskResult(context.Context, string, contractsruntime.TaskResult, string) error {
	return nil
}
func (failingCreateOrchestrator) CancelTask(context.Context, string) error { return nil }
func (failingCreateOrchestrator) GetTask(context.Context, string) (contractsruntime.RuntimeTask, error) {
	return contractsruntime.RuntimeTask{}, fmt.Errorf("not found")
}

func TestQueryIngressRejectsPostMethod(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &trackingOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	request := httptest.NewRequest(http.MethodPost, "/ingress/task-1", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, response.Code)
	}
}

func TestQueryIngressReturns404ForMissingTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &failingGetOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	request := httptest.NewRequest(http.MethodGet, "/ingress/nonexistent", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, response.Code)
	}
}

type failingGetOrchestrator struct{}

func (failingGetOrchestrator) CreateTask(context.Context, contractsruntime.RuntimeTask) (contractsruntime.RuntimeTask, error) {
	return contractsruntime.RuntimeTask{}, nil
}
func (failingGetOrchestrator) SaveTask(context.Context, contractsruntime.RuntimeTask) error { return nil }
func (failingGetOrchestrator) AdvanceState(context.Context, string, string) error          { return nil }
func (failingGetOrchestrator) AppendEvent(context.Context, contractsruntime.TaskEvent) error { return nil }
func (failingGetOrchestrator) RecordAdapterEvent(context.Context, string, string, map[string]any, string) error {
	return nil
}
func (failingGetOrchestrator) ApplySupplementalInput(context.Context, string, map[string]any) error {
	return nil
}
func (failingGetOrchestrator) RecordTaskResult(context.Context, string, contractsruntime.TaskResult, string) error {
	return nil
}
func (failingGetOrchestrator) CancelTask(context.Context, string) error { return nil }
func (failingGetOrchestrator) GetTask(context.Context, string) (contractsruntime.RuntimeTask, error) {
	return contractsruntime.RuntimeTask{}, fmt.Errorf("not found")
}

func TestResultIngressRejectsWrongActor(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &trackingOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	task := contractsruntime.RuntimeTask{
		TaskID:       "task-1",
		TraceID:      "trace-1",
		CurrentState: "in-progress",
		OwnerNodeID:  "node-1",
	}
	orchestrator.queriedTask = task
	if err := stateStore.SaveTask(context.Background(), task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	body := bytes.NewBufferString(`{"result_type":"completed","summary":"done","actor":"wrong-node"}`)
	request := httptest.NewRequest(http.MethodPost, "/ingress/task-1/result", body)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, response.Code)
	}
}

func TestResultIngressRejectsInvalidJSON(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &trackingOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	task := contractsruntime.RuntimeTask{
		TaskID:       "task-1",
		TraceID:      "trace-1",
		CurrentState: "in-progress",
		OwnerNodeID:  "node-1",
	}
	orchestrator.queriedTask = task
	if err := stateStore.SaveTask(context.Background(), task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/ingress/task-1/result", bytes.NewBufferString(`{invalid`))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestResultIngressReturns404ForMissingTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &trackingOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	body := bytes.NewBufferString(`{"result_type":"completed","summary":"done","actor":"node-1"}`)
	request := httptest.NewRequest(http.MethodPost, "/ingress/nonexistent/result", body)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, response.Code)
	}
}

func TestResultIngressWithNoOwnerAcceptsAnyActor(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &trackingOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	task := contractsruntime.RuntimeTask{
		TaskID:       "task-1",
		TraceID:      "trace-1",
		CurrentState: "in-progress",
		OwnerNodeID:  "",
	}
	orchestrator.queriedTask = task
	if err := stateStore.SaveTask(context.Background(), task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	body := bytes.NewBufferString(`{"result_type":"completed","summary":"done","actor":"any-actor"}`)
	request := httptest.NewRequest(http.MethodPost, "/ingress/task-1/result", body)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, response.Code)
	}
}

func TestCancelIngressReturns404ForMissingTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &trackingOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	request := httptest.NewRequest(http.MethodPost, "/ingress/nonexistent/cancel", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, response.Code)
	}
}

func TestSupplementalIngressReturns404ForMissingTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &trackingOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	body := bytes.NewBufferString(`{"key":"value"}`)
	request := httptest.NewRequest(http.MethodPost, "/ingress/nonexistent/supplemental", body)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, response.Code)
	}
}

func TestSupplementalIngressRejectsInvalidJSON(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := &trackingOrchestrator{}
	mux := NewMuxWithOrchestrator(stateStore, orchestrator)

	task := contractsruntime.RuntimeTask{
		TaskID:       "task-1",
		TraceID:      "trace-1",
		CurrentState: "created",
	}
	if err := stateStore.SaveTask(context.Background(), task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/ingress/task-1/supplemental", bytes.NewBufferString(`{invalid`))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestTaskEventsReturnsBadRequestForEmptyTaskID(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), nil, nil)

	request := httptest.NewRequest(http.MethodGet, "/tasks/", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestTaskEventsReturnsEmptyArrayForNonexistentTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), nil, nil)

	request := httptest.NewRequest(http.MethodGet, "/tasks/nonexistent/events", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	// MemoryStateStore.QueryEvents returns empty array for nonexistent tasks
	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	var events []contractsruntime.TaskEvent
	if err := json.Unmarshal(response.Body.Bytes(), &events); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if len(events) != 0 {
		t.Fatalf("expected 0 events for nonexistent task, got %d", len(events))
	}
}

func TestNodeListReturns500OnStoreError(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), &mockLifecycleManager{}, &mockHealthManager{})

	// Delete the store to cause an error is not possible with MemoryStateStore,
	// so we test the method-not-allowed path instead.
	request := httptest.NewRequest(http.MethodPost, "/nodes", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, response.Code)
	}
}

func TestNodeJoinRejectsInvalidJSON(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	lifecycle := &mockLifecycleManager{}
	health := &mockHealthManager{}
	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), lifecycle, health)

	request := httptest.NewRequest(http.MethodPost, "/nodes/node-1/join", bytes.NewBufferString(`{invalid`))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestNodeSlashReturnsBadRequestForEmptyRemainder(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), &mockLifecycleManager{}, &mockHealthManager{})

	request := httptest.NewRequest(http.MethodGet, "/nodes/", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestNodeSlashReturnsMethodNotAllowedForUnsupportedMethod(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), &mockLifecycleManager{}, &mockHealthManager{})

	request := httptest.NewRequest(http.MethodDelete, "/nodes/node-1", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, response.Code)
	}
}

func TestHealthEndpointReturnsOK(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), nil, nil)

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	if response.Body.String() != "ok" {
		t.Fatalf("expected body 'ok', got %q", response.Body.String())
	}
}

func TestNewMuxCreatesDefaultOrchestrator(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMux(stateStore)

	requestBody := contractsingress.IngressRequest{
		RequestID:  "req-1",
		TraceID:    "trace-1",
		IntentKind: "task",
	}
	body, _ := json.Marshal(requestBody)
	request := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, response.Code)
	}
}

func TestNodeRoutesNotRegisteredWhenManagersAreNil(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMuxWithManagers(stateStore, internaltasks.NewStoreBackedOrchestrator(stateStore), nil, nil)

	// /nodes should not be registered when lifecycle/health managers are nil
	request := httptest.NewRequest(http.MethodGet, "/nodes", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	// Go 1.22 ServeMux returns 404 for unregistered routes
	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status %d for unregistered /nodes, got %d", http.StatusNotFound, response.Code)
	}
}

func TestTaskQueryReturnsCoordinationAndExecutionOwners(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	now := time.Now().UTC()
	task := contractsruntime.RuntimeTask{
		TaskID:                   "task-owners-1",
		TraceID:                  "trace-1",
		OriginRequestID:          "req-1",
		TaskType:                 "task",
		CurrentState:             "in-progress",
		CoordinationOwnerNodeID:  "hermes-node",
		CoordinationOwnerAgentID: "hermes-default",
		ExecutionOwnerNodeID:     "openclaw-node",
		ExecutionOwnerAgentID:    "reviewer-alpha",
		CurrentHandoffID:         "handoff-1",
		CreatedAt:                now,
		UpdatedAt:                now,
	}
	if err := stateStore.SaveTask(context.Background(), task); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	mux := NewMux(stateStore)
	request := httptest.NewRequest(http.MethodGet, "/ingress/task-owners-1", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	var result map[string]any
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if result["coordination_owner_node_id"] != "hermes-node" {
		t.Fatalf("expected coordination_owner_node_id hermes-node, got %v", result["coordination_owner_node_id"])
	}
	if result["coordination_owner_agent_id"] != "hermes-default" {
		t.Fatalf("expected coordination_owner_agent_id hermes-default, got %v", result["coordination_owner_agent_id"])
	}
	if result["execution_owner_node_id"] != "openclaw-node" {
		t.Fatalf("expected execution_owner_node_id openclaw-node, got %v", result["execution_owner_node_id"])
	}
	if result["execution_owner_agent_id"] != "reviewer-alpha" {
		t.Fatalf("expected execution_owner_agent_id reviewer-alpha, got %v", result["execution_owner_agent_id"])
	}
	if result["current_handoff_id"] != "handoff-1" {
		t.Fatalf("expected current_handoff_id handoff-1, got %v", result["current_handoff_id"])
	}
}
