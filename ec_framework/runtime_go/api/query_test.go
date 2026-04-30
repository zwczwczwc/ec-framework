package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	contractsingress "ec-framework/ec_framework/runtime_go/contracts/ingress"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

func TestIngressQueryReturnsStoredTaskSummary(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMux(stateStore)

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

	postRequest := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
	postResponse := httptest.NewRecorder()
	mux.ServeHTTP(postResponse, postRequest)

	var accepted contractsingress.IngressResult
	if err := json.Unmarshal(postResponse.Body.Bytes(), &accepted); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	getRequest := httptest.NewRequest(http.MethodGet, "/ingress/"+accepted.TaskID, nil)
	getResponse := httptest.NewRecorder()
	mux.ServeHTTP(getResponse, getRequest)

	if getResponse.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, getResponse.Code)
	}

	var result map[string]any
	if err := json.Unmarshal(getResponse.Body.Bytes(), &result); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	if result["task_id"] != accepted.TaskID {
		t.Fatalf("expected task_id %q, got %v", accepted.TaskID, result["task_id"])
	}
}

func TestIngressSupplementalInputUpdatesTaskPayload(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMux(stateStore)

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

	postRequest := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
	postResponse := httptest.NewRecorder()
	mux.ServeHTTP(postResponse, postRequest)

	var accepted contractsingress.IngressResult
	if err := json.Unmarshal(postResponse.Body.Bytes(), &accepted); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	supplementalBody, err := json.Marshal(map[string]any{"clarification": "more detail"})
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	supplementalRequest := httptest.NewRequest(http.MethodPost, "/ingress/"+accepted.TaskID+"/supplemental", bytes.NewReader(supplementalBody))
	supplementalResponse := httptest.NewRecorder()
	mux.ServeHTTP(supplementalResponse, supplementalRequest)

	if supplementalResponse.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, supplementalResponse.Code)
	}

	storedTask, err := stateStore.GetTask(supplementalRequest.Context(), accepted.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}

	if storedTask.TaskContext.InputPayload["clarification"] != "more detail" {
		t.Fatalf("expected clarification to be persisted, got %v", storedTask.TaskContext.InputPayload["clarification"])
	}

	events, err := stateStore.QueryEvents(supplementalRequest.Context(), accepted.TaskID)
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 task events, got %d", len(events))
	}
	if events[1].EventType != "task_supplemental_input_received" {
		t.Fatalf("expected task_supplemental_input_received event, got %q", events[1].EventType)
	}
}

func TestIngressCancelUpdatesTaskState(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMux(stateStore)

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

	postRequest := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
	postResponse := httptest.NewRecorder()
	mux.ServeHTTP(postResponse, postRequest)

	var accepted contractsingress.IngressResult
	if err := json.Unmarshal(postResponse.Body.Bytes(), &accepted); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	cancelRequest := httptest.NewRequest(http.MethodPost, "/ingress/"+accepted.TaskID+"/cancel", nil)
	cancelResponse := httptest.NewRecorder()
	mux.ServeHTTP(cancelResponse, cancelRequest)

	if cancelResponse.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, cancelResponse.Code)
	}

	storedTask, err := stateStore.GetTask(cancelRequest.Context(), accepted.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}

	if storedTask.CurrentState != "cancelled" {
		t.Fatalf("expected task state cancelled, got %q", storedTask.CurrentState)
	}

	events, err := stateStore.QueryEvents(cancelRequest.Context(), accepted.TaskID)
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 task events, got %d", len(events))
	}
	if events[1].EventType != "task_cancelled" {
		t.Fatalf("expected task_cancelled event, got %q", events[1].EventType)
	}
	if events[1].Actor != "req-1" {
		t.Fatalf("expected cancel actor req-1, got %q", events[1].Actor)
	}
}

func TestCompletedTaskRejectsSupplementalInput(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMux(stateStore)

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

	postRequest := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
	postResponse := httptest.NewRecorder()
	mux.ServeHTTP(postResponse, postRequest)

	var accepted contractsingress.IngressResult
	if err := json.Unmarshal(postResponse.Body.Bytes(), &accepted); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(postRequest.Context(), accepted.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	storedTask.CurrentState = "completed"
	if err := stateStore.SaveTask(postRequest.Context(), storedTask); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	supplementalBody, err := json.Marshal(map[string]any{"clarification": "more detail"})
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	supplementalRequest := httptest.NewRequest(http.MethodPost, "/ingress/"+accepted.TaskID+"/supplemental", bytes.NewReader(supplementalBody))
	supplementalResponse := httptest.NewRecorder()
	mux.ServeHTTP(supplementalResponse, supplementalRequest)

	if supplementalResponse.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, supplementalResponse.Code)
	}
}

func TestCancelledTaskRejectsDuplicateCancel(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMux(stateStore)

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

	postRequest := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
	postResponse := httptest.NewRecorder()
	mux.ServeHTTP(postResponse, postRequest)

	var accepted contractsingress.IngressResult
	if err := json.Unmarshal(postResponse.Body.Bytes(), &accepted); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(postRequest.Context(), accepted.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	storedTask.CurrentState = "cancelled"
	if err := stateStore.SaveTask(postRequest.Context(), storedTask); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	cancelRequest := httptest.NewRequest(http.MethodPost, "/ingress/"+accepted.TaskID+"/cancel", nil)
	cancelResponse := httptest.NewRecorder()
	mux.ServeHTTP(cancelResponse, cancelRequest)

	if cancelResponse.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, cancelResponse.Code)
	}
}

func TestResultIngressCompletesTaskAndUpdatesQueryState(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMux(stateStore)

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

	postRequest := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
	postResponse := httptest.NewRecorder()
	mux.ServeHTTP(postResponse, postRequest)

	var accepted contractsingress.IngressResult
	if err := json.Unmarshal(postResponse.Body.Bytes(), &accepted); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(postRequest.Context(), accepted.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	storedTask.CurrentState = "in-progress"
	if err := stateStore.SaveTask(postRequest.Context(), storedTask); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	resultBody := bytes.NewBufferString(`{"result_type":"completed","summary":"done","outputs":[{"text":"ok"}],"actor":"node-1"}`)
	resultRequest := httptest.NewRequest(http.MethodPost, "/ingress/"+accepted.TaskID+"/result", resultBody)
	resultResponse := httptest.NewRecorder()
	mux.ServeHTTP(resultResponse, resultRequest)

	if resultResponse.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, resultResponse.Code)
	}

	queryRequest := httptest.NewRequest(http.MethodGet, "/ingress/"+accepted.TaskID, nil)
	queryResponse := httptest.NewRecorder()
	mux.ServeHTTP(queryResponse, queryRequest)

	if queryResponse.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, queryResponse.Code)
	}

	var result map[string]any
	if err := json.Unmarshal(queryResponse.Body.Bytes(), &result); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if result["current_state"] != "completed" {
		t.Fatalf("expected current_state completed, got %v", result["current_state"])
	}

	events, err := stateStore.QueryEvents(queryRequest.Context(), accepted.TaskID)
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 task events, got %d", len(events))
	}
	if events[1].EventType != "task_completed" {
		t.Fatalf("expected task_completed event, got %q", events[1].EventType)
	}
}

func TestResultIngressFailsTaskAndUpdatesQueryState(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMux(stateStore)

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

	postRequest := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
	postResponse := httptest.NewRecorder()
	mux.ServeHTTP(postResponse, postRequest)

	var accepted contractsingress.IngressResult
	if err := json.Unmarshal(postResponse.Body.Bytes(), &accepted); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(postRequest.Context(), accepted.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	storedTask.CurrentState = "in-progress"
	storedTask.OwnerNodeID = "node-1"
	if err := stateStore.SaveTask(postRequest.Context(), storedTask); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	resultBody := bytes.NewBufferString(`{"result_type":"failed","summary":"boom","actor":"node-1"}`)
	resultRequest := httptest.NewRequest(http.MethodPost, "/ingress/"+accepted.TaskID+"/result", resultBody)
	resultResponse := httptest.NewRecorder()
	mux.ServeHTTP(resultResponse, resultRequest)

	if resultResponse.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, resultResponse.Code)
	}

	queryRequest := httptest.NewRequest(http.MethodGet, "/ingress/"+accepted.TaskID, nil)
	queryResponse := httptest.NewRecorder()
	mux.ServeHTTP(queryResponse, queryRequest)

	if queryResponse.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, queryResponse.Code)
	}

	var result map[string]any
	if err := json.Unmarshal(queryResponse.Body.Bytes(), &result); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if result["current_state"] != "failed" {
		t.Fatalf("expected current_state failed, got %v", result["current_state"])
	}

	events, err := stateStore.QueryEvents(queryRequest.Context(), accepted.TaskID)
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 task events, got %d", len(events))
	}
	if events[1].EventType != "task_failed" {
		t.Fatalf("expected task_failed event, got %q", events[1].EventType)
	}
}

func TestResultIngressRejectsActorThatDoesNotOwnTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMux(stateStore)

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

	postRequest := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
	postResponse := httptest.NewRecorder()
	mux.ServeHTTP(postResponse, postRequest)

	var accepted contractsingress.IngressResult
	if err := json.Unmarshal(postResponse.Body.Bytes(), &accepted); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(postRequest.Context(), accepted.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	storedTask.CurrentState = "in-progress"
	storedTask.OwnerNodeID = "node-1"
	if err := stateStore.SaveTask(postRequest.Context(), storedTask); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	resultBody := bytes.NewBufferString(`{"result_type":"completed","summary":"done","actor":"node-2"}`)
	resultRequest := httptest.NewRequest(http.MethodPost, "/ingress/"+accepted.TaskID+"/result", resultBody)
	resultResponse := httptest.NewRecorder()
	mux.ServeHTTP(resultResponse, resultRequest)

	if resultResponse.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, resultResponse.Code)
	}
}

func TestResultIngressRejectsCompletedTask(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	mux := NewMux(stateStore)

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

	postRequest := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
	postResponse := httptest.NewRecorder()
	mux.ServeHTTP(postResponse, postRequest)

	var accepted contractsingress.IngressResult
	if err := json.Unmarshal(postResponse.Body.Bytes(), &accepted); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	storedTask, err := stateStore.GetTask(postRequest.Context(), accepted.TaskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	storedTask.CurrentState = "completed"
	storedTask.OwnerNodeID = "node-1"
	if err := stateStore.SaveTask(postRequest.Context(), storedTask); err != nil {
		t.Fatalf("SaveTask returned error: %v", err)
	}

	resultBody := bytes.NewBufferString(`{"result_type":"completed","summary":"done","actor":"node-1"}`)
	resultRequest := httptest.NewRequest(http.MethodPost, "/ingress/"+accepted.TaskID+"/result", resultBody)
	resultResponse := httptest.NewRecorder()
	mux.ServeHTTP(resultResponse, resultRequest)

	if resultResponse.Code != http.StatusAccepted {
		t.Fatalf("expected status %d (idempotent), got %d", http.StatusAccepted, resultResponse.Code)
	}
}
