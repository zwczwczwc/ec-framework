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
	internaladapters "ec-framework/ec_framework/runtime_go/internal/adapters"
	"ec-framework/ec_framework/runtime_go/internal/dispatch"
	internalevents "ec-framework/ec_framework/runtime_go/internal/events"
	internalresolver "ec-framework/ec_framework/runtime_go/internal/resolver"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
	internaltasks "ec-framework/ec_framework/runtime_go/internal/tasks"
)

func TestNodeOnlyDispatchRemainsCompatibleWithoutTargetAgentID(t *testing.T) {
	// Legacy task submission without target_agent_id should still work
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	bus := internalevents.NewMemoryBus()

	// Use a test server as the adapter target
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"resp-1"}`))
	}))
	defer server.Close()

	adapter := internaladapters.NewHermesWebhookAdapter(server.URL)
	service := dispatch.NewService(
		orchestrator,
		compatResolver{nodeID: "hermes-node"},
		dispatch.NewMapAdapterRegistry(map[string]internaladapters.Adapter{
			"hermes-node": adapter,
		}),
		bus,
		stateStore,
	)

	mux := api.NewMuxWithOrchestrator(stateStore, orchestrator)
	mux.HandleFunc("/dispatch/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		taskID := r.URL.Path[len("/dispatch/"):]
		if err := service.DispatchTask(r.Context(), taskID); err != nil {
			w.WriteHeader(http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})

	// Submit a task without target_agent_id
	request := contractsingress.IngressRequest{
		RequestID:      "req-compat-1",
		TraceID:        "trace-compat-1",
		SourceType:     "agent",
		SourceIdentity: "test-user",
		SubmittedAt:    time.Now().UTC(),
		Payload:        map[string]any{"text": "legacy task"},
		IntentKind:     "task",
		Context: map[string]any{
			"goal": "test legacy dispatch",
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

	// Dispatch the task
	err := service.DispatchTask(context.Background(), taskID)
	if err != nil {
		t.Fatalf("DispatchTask failed: %v", err)
	}

	// Verify task is in_progress
	task, err := stateStore.GetTask(context.Background(), taskID)
	if err != nil {
		t.Fatalf("GetTask failed: %v", err)
	}
	if task.CurrentState != "in-progress" {
		t.Fatalf("expected in-progress, got %q", task.CurrentState)
	}
}

func TestDispatchWithTargetAgentIDHint(t *testing.T) {
	// Task with target_agent_id should dispatch successfully
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	bus := internalevents.NewMemoryBus()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"resp-2"}`))
	}))
	defer server.Close()

	adapter := internaladapters.NewNanobotAdapter(server.URL, "")
	service := dispatch.NewService(
		orchestrator,
		compatResolver{nodeID: "nanobot-node"},
		dispatch.NewMapAdapterRegistry(map[string]internaladapters.Adapter{
			"nanobot-node": adapter,
		}),
		bus,
		stateStore,
	)

	// Create a task with target_agent_id
	task := contractsruntime.RuntimeTask{
		TaskID:       "task-agent-hint",
		TraceID:      "trace-agent-hint",
		TaskType:     "task",
		CurrentState: "created",
		TaskContext: contractsruntime.TaskContext{
			Goal:         "test agent hint",
			InputPayload: map[string]any{"target_agent_id": "py-runner"},
		},
	}
	if _, err := orchestrator.CreateTask(context.Background(), task); err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	err := service.DispatchTask(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("DispatchTask failed: %v", err)
	}

	stored, err := stateStore.GetTask(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if stored.CurrentState != "in-progress" {
		t.Fatalf("expected in-progress, got %q", stored.CurrentState)
	}
}

// compatResolver resolves all tasks to a configured node ID for compatibility tests.
type compatResolver struct {
	nodeID string
}

func (r compatResolver) Resolve(context.Context, contractsruntime.TaskContext) (string, error) {
	return r.nodeID, nil
}

func (r compatResolver) ResolveTarget(context.Context, internalresolver.ResolveInput) (internalresolver.ResolutionResult, error) {
	return internalresolver.ResolutionResult{NodeID: r.nodeID}, nil
}
