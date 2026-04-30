package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	contractsingress "ec-framework/ec_framework/runtime_go/contracts/ingress"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	internaladapters "ec-framework/ec_framework/runtime_go/internal/adapters"
	"ec-framework/ec_framework/runtime_go/internal/dispatch"
	internalevents "ec-framework/ec_framework/runtime_go/internal/events"
	internalresolver "ec-framework/ec_framework/runtime_go/internal/resolver"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
	internaltasks "ec-framework/ec_framework/runtime_go/internal/tasks"
)

func TestAdapterUnhealthyReturnsError(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	bus := internalevents.NewMemoryBus()

	unhealthyServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer unhealthyServer.Close()

	adapter := internaladapters.NewHermesWebhookAdapter(unhealthyServer.URL)
	service := dispatch.NewService(
		orchestrator,
		unhealthyResolver{},
		dispatch.NewMapAdapterRegistry(map[string]internaladapters.Adapter{
			"hermes-node": adapter,
		}),
		bus,
		stateStore,
	)

	task := contractsruntime.RuntimeTask{
		TaskID:          "task-unhealthy-1",
		TraceID:         "trace-unhealthy-1",
		OriginRequestID: "req-unhealthy-1",
		TaskType:        "task",
		TaskContext: contractsruntime.TaskContext{
			Goal:         "test unhealthy",
			InputPayload: map[string]any{"text": "test"},
		},
		CurrentState: "created",
	}
	if _, err := orchestrator.CreateTask(context.Background(), task); err != nil {
		t.Fatalf("CreateTask returned error: %v", err)
	}

	err := service.DispatchTask(context.Background(), task.TaskID)
	if err == nil {
		t.Fatal("expected error for unhealthy adapter")
	}
}

func TestMalformedCallbackReturnsBadRequest(t *testing.T) {
	_, mux := newInstallRuntime(t)

	taskID := submitIngressTaskForError(t, mux)

	req := httptest.NewRequest(http.MethodPost, "/callbacks/result/"+taskID, bytes.NewReader([]byte("not json")))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d for malformed callback, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestCallbackForNonexistentTaskReturnsNotFound(t *testing.T) {
	_, mux := newInstallRuntime(t)

	payload, _ := json.Marshal(map[string]any{
		"actor":       "hermes-node",
		"result_type": "completed",
		"summary":     "done",
	})
	req := httptest.NewRequest(http.MethodPost, "/callbacks/result/nonexistent-task", bytes.NewReader(payload))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status %d for nonexistent task callback, got %d", http.StatusNotFound, w.Code)
	}
}

func TestCallbackWithWrongActorReturnsConflict(t *testing.T) {
	_, mux := newInstallRuntime(t)

	taskID := submitIngressTaskForError(t, mux)

	payload, _ := json.Marshal(map[string]any{
		"actor":       "wrong-node",
		"result_type": "completed",
		"summary":     "done",
	})
	req := httptest.NewRequest(http.MethodPost, "/ingress/"+taskID+"/result", bytes.NewReader(payload))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Errorf("expected status %d for wrong actor, got %d", http.StatusConflict, w.Code)
	}
}

func TestCancelTaskIntegration(t *testing.T) {
	_, mux := newInstallRuntime(t)

	taskID := submitIngressTaskForError(t, mux)

	req := httptest.NewRequest(http.MethodPost, "/ingress/"+taskID+"/cancel", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusAccepted {
		t.Fatalf("expected status %d for cancel, got %d", http.StatusAccepted, w.Code)
	}

	var result map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if result["current_state"] != "cancelled" {
		t.Errorf("expected cancelled state, got %v", result["current_state"])
	}
}

func TestFailedResultIntegration(t *testing.T) {
	_, mux := newInstallRuntime(t)

	taskID := submitIngressTaskForError(t, mux)

	payload, _ := json.Marshal(map[string]any{
		"actor":       "hermes-node",
		"result_type": "failed",
		"summary":     "something went wrong",
	})
	req := httptest.NewRequest(http.MethodPost, "/ingress/"+taskID+"/result", bytes.NewReader(payload))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusAccepted {
		t.Fatalf("expected status %d for failed result, got %d", http.StatusAccepted, w.Code)
	}

	var result map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if result["current_state"] != "failed" {
		t.Errorf("expected failed state, got %v", result["current_state"])
	}
}

type unhealthyResolver struct{}

func (unhealthyResolver) Resolve(context.Context, contractsruntime.TaskContext) (string, error) {
	return "hermes-node", nil
}

func (unhealthyResolver) ResolveTarget(context.Context, internalresolver.ResolveInput) (internalresolver.ResolutionResult, error) {
	return internalresolver.ResolutionResult{NodeID: "hermes-node"}, nil
}

func submitIngressTaskForError(t *testing.T, mux *http.ServeMux) string {
	t.Helper()
	request := contractsingress.IngressRequest{
		RequestID:      "req-err-1",
		TraceID:        "trace-err-1",
		SourceType:     "agent",
		SourceIdentity: "test-user",
		SubmittedAt:    time.Now().UTC(),
		Payload:        map[string]any{"text": "test"},
		IntentKind:     "task",
		Context: map[string]any{
			"goal":           "error scenario test",
			"source_summary": "test source",
			"normalized_input_payload": map[string]any{
				"text": "test",
			},
		},
	}
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, w.Code)
	}
	var accepted map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &accepted); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	taskID, _ := accepted["task_id"].(string)
	if taskID == "" {
		t.Fatal("expected accepted task_id")
	}
	return taskID
}
