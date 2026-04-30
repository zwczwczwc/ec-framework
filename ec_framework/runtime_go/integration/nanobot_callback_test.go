package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ec-framework/ec_framework/runtime_go/api"
	contractsingress "ec-framework/ec_framework/runtime_go/contracts/ingress"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
	internaltasks "ec-framework/ec_framework/runtime_go/internal/tasks"
)

func TestResultCallbackIsIdempotent(t *testing.T) {
	stateStore, orchestrator, mux := newCallbackTestRuntime(t)

	// Create a task in created state, then advance to in_progress
	task := contractsruntime.RuntimeTask{
		TaskID:       "task-idem-1",
		TraceID:      "trace-idem-1",
		TaskType:     "test",
		CurrentState: "created",
		TaskContext: contractsruntime.TaskContext{
			Goal:         "test idempotency",
			InputPayload: map[string]any{"text": "hello"},
		},
	}
	if _, err := orchestrator.CreateTask(context.Background(), task); err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if err := orchestrator.AdvanceState(context.Background(), task.TaskID, "in-progress"); err != nil {
		t.Fatalf("AdvanceState to in-progress: %v", err)
	}

	callbackBody := map[string]any{
		"result_type": "completed",
		"summary":     "done",
		"outputs":     []map[string]any{{"text": "ok"}},
		"actor":       "nanobot-node",
	}

	// First callback should succeed
	postCallback(t, mux, task.TaskID, callbackBody, http.StatusAccepted)

	// Second identical callback should be accepted (idempotent — no state corruption)
	postCallback(t, mux, task.TaskID, callbackBody, http.StatusAccepted)

	stored, err := stateStore.GetTask(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if stored.CurrentState != "completed" {
		t.Fatalf("expected completed, got %q", stored.CurrentState)
	}
}

func TestResultCallbackIdempotencyDoesNotBlockFailedTransition(t *testing.T) {
	stateStore, orchestrator, mux := newCallbackTestRuntime(t)

	// Create a task in created state, then advance to in_progress
	task := contractsruntime.RuntimeTask{
		TaskID:       "task-idem-2",
		TraceID:      "trace-idem-2",
		TaskType:     "test",
		CurrentState: "created",
		TaskContext: contractsruntime.TaskContext{
			Goal:         "test failed idempotency",
			InputPayload: map[string]any{"text": "hello"},
		},
	}
	if _, err := orchestrator.CreateTask(context.Background(), task); err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if err := orchestrator.AdvanceState(context.Background(), task.TaskID, "in-progress"); err != nil {
		t.Fatalf("AdvanceState to in-progress: %v", err)
	}

	// First callback: task fails
	failBody := map[string]any{
		"result_type": "failed",
		"summary":     "error occurred",
		"error_info":  map[string]any{"code": "ERR"},
		"actor":       "nanobot-node",
	}
	postCallback(t, mux, task.TaskID, failBody, http.StatusAccepted)

	// Second callback with same result type should be idempotent
	postCallback(t, mux, task.TaskID, failBody, http.StatusAccepted)

	stored, err := stateStore.GetTask(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if stored.CurrentState != "failed" {
		t.Fatalf("expected failed, got %q", stored.CurrentState)
	}
}

func TestNanobotSoftCancelRecordsEvent(t *testing.T) {
	stateStore, orchestrator, mux := newCallbackTestRuntime(t)

	// Create a task in accepted state via ingress
	request := contractsingress.IngressRequest{
		RequestID:      "req-soft-cancel-1",
		TraceID:        "trace-soft-cancel-1",
		SourceType:     "agent",
		SourceIdentity: "test-user",
		SubmittedAt:    time.Now().UTC(),
		Payload:        map[string]any{"text": "test"},
		IntentKind:     "task",
		Context: map[string]any{
			"goal": "test soft cancel",
		},
	}
	body, _ := json.Marshal(request)
	req := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusAccepted {
		t.Fatalf("ingress: expected %d, got %d", http.StatusAccepted, resp.Code)
	}
	var ingressResult map[string]any
	json.NewDecoder(resp.Body).Decode(&ingressResult)
	taskID, _ := ingressResult["task_id"].(string)

	// Simulate dispatch: set OwnerNodeID so the cancel handler records a soft-cancel event
	task, err := stateStore.GetTask(context.Background(), taskID)
	if err != nil {
		t.Fatalf("GetTask after ingress: %v", err)
	}
	task.OwnerNodeID = "nanobot-node"
	if err := orchestrator.SaveTask(context.Background(), task); err != nil {
		t.Fatalf("SaveTask with OwnerNodeID: %v", err)
	}

	// Cancel the task
	cancelReq := httptest.NewRequest(http.MethodPost, "/ingress/"+taskID+"/cancel", nil)
	cancelResp := httptest.NewRecorder()
	mux.ServeHTTP(cancelResp, cancelReq)
	if cancelResp.Code != http.StatusAccepted {
		t.Fatalf("cancel: expected %d, got %d", http.StatusAccepted, cancelResp.Code)
	}

	// Task should be cancelled
	stored, err := stateStore.GetTask(context.Background(), taskID)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if stored.CurrentState != "cancelled" {
		t.Fatalf("expected cancelled, got %q", stored.CurrentState)
	}

	// A soft-cancel-rejected event should be recorded (since nanobot doesn't accept cancel)
	events, err := stateStore.QueryEvents(context.Background(), taskID)
	if err != nil {
		t.Fatalf("QueryEvents: %v", err)
	}
	found := false
	for _, e := range events {
		if e.EventType == "task_cancel_soft_rejected" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected task_cancel_soft_rejected event in %d events", len(events))
	}
}

func TestSoftCancelNotRecordedForUndispatchedTask(t *testing.T) {
	stateStore, orchestrator, mux := newCallbackTestRuntime(t)

	// Create a task directly (no dispatch, no OwnerNodeID)
	task := contractsruntime.RuntimeTask{
		TaskID:       "task-no-owner",
		TraceID:      "trace-no-owner",
		TaskType:     "test",
		CurrentState: "created",
		TaskContext: contractsruntime.TaskContext{
			Goal:         "test no soft cancel",
			InputPayload: map[string]any{"text": "hello"},
		},
	}
	if _, err := orchestrator.CreateTask(context.Background(), task); err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	// Cancel the task
	cancelReq := httptest.NewRequest(http.MethodPost, "/ingress/"+task.TaskID+"/cancel", nil)
	cancelResp := httptest.NewRecorder()
	mux.ServeHTTP(cancelResp, cancelReq)
	if cancelResp.Code != http.StatusAccepted {
		t.Fatalf("cancel: expected %d, got %d", http.StatusAccepted, cancelResp.Code)
	}

	// Task should be cancelled
	stored, err := stateStore.GetTask(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if stored.CurrentState != "cancelled" {
		t.Fatalf("expected cancelled, got %q", stored.CurrentState)
	}

	// No soft-cancel-rejected event should be recorded (no OwnerNodeID)
	events, err := stateStore.QueryEvents(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("QueryEvents: %v", err)
	}
	for _, e := range events {
		if e.EventType == "task_cancel_soft_rejected" {
			t.Fatalf("unexpected task_cancel_soft_rejected event for undispatched task")
		}
	}
}

// newCallbackTestRuntime creates a store, orchestrator, and mux with the
// /callbacks/result/ route registered, matching the production handler.
func newCallbackTestRuntime(t *testing.T) (*internalstore.MemoryStateStore, *internaltasks.StoreBackedOrchestrator, *http.ServeMux) {
	t.Helper()
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	mux := api.NewMuxWithOrchestrator(stateStore, orchestrator)

	// Register the /callbacks/result/ handler (same as production live_runtime.go)
	mux.HandleFunc("/callbacks/result/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		taskID := r.URL.Path[len("/callbacks/result/"):]
		if taskID == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var payload struct {
			Actor      string           `json:"actor"`
			ResultType string           `json:"result_type"`
			Summary    string           `json:"summary"`
			Outputs    []map[string]any `json:"outputs"`
			ErrorInfo  map[string]any   `json:"error_info"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		// Idempotency guard: if task is already in a terminal state, accept silently
		existingTask, err := orchestrator.GetTask(r.Context(), taskID)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if isTerminalState(existingTask.CurrentState) && payload.ResultType != "input_required" {
			w.WriteHeader(http.StatusAccepted)
			return
		}

		result := contractsruntime.TaskResult{
			ResultType: payload.ResultType,
			Summary:    payload.Summary,
			Outputs:    payload.Outputs,
			ErrorInfo:  payload.ErrorInfo,
		}
		if payload.ResultType == "input_required" {
			if err := orchestrator.RecordAdapterEvent(r.Context(), taskID, "input_required", map[string]any{"summary": payload.Summary}, payload.Actor); err != nil {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(err.Error()))
				return
			}
			w.WriteHeader(http.StatusAccepted)
			return
		}
		if err := orchestrator.RecordTaskResult(r.Context(), taskID, result, payload.Actor); err != nil {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(err.Error()))
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})

	return stateStore, orchestrator, mux
}

func isTerminalState(state string) bool {
	return state == "completed" || state == "failed" || state == "cancelled"
}

func postCallback(t *testing.T, mux *http.ServeMux, taskID string, body map[string]any, expectedStatus int) {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal callback: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/callbacks/result/"+taskID, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	if resp.Code != expectedStatus {
		t.Fatalf("callback: expected status %d, got %d; body: %s", expectedStatus, resp.Code, resp.Body.String())
	}
}
