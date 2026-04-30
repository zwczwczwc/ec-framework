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
	contractsevents "ec-framework/ec_framework/runtime_go/contracts/events"
	contractsingress "ec-framework/ec_framework/runtime_go/contracts/ingress"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	contractsstate "ec-framework/ec_framework/runtime_go/contracts/state"
	internaladapters "ec-framework/ec_framework/runtime_go/internal/adapters"
	"ec-framework/ec_framework/runtime_go/internal/dispatch"
	internalevents "ec-framework/ec_framework/runtime_go/internal/events"
	internalresolver "ec-framework/ec_framework/runtime_go/internal/resolver"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
	internaltasks "ec-framework/ec_framework/runtime_go/internal/tasks"
)

func TestOpenClawFlowPersistsPartialAndCompletedEvents(t *testing.T) {
	state, events := runOpenClawFlow(t)
	if state != "completed" {
		t.Fatalf("expected completed, got %q", state)
	}
	if len(events) != 4 {
		t.Fatalf("expected 4 events, got %d", len(events))
	}
	if events[2] != "partial_output" {
		t.Fatalf("expected partial_output as third event, got %q", events[2])
	}
}

func TestOpenClawFlowPersistsInputRequired(t *testing.T) {
	state, events := runOpenClawInputRequiredFlow(t)
	if state != "input-required" {
		t.Fatalf("expected input-required, got %q", state)
	}
	if events[len(events)-1] != "input_required" {
		t.Fatalf("expected trailing input_required, got %q", events[len(events)-1])
	}
}

func TestOpenClawFlowHandlesFailedCallback(t *testing.T) {
	state, events := runOpenClawFailedFlow(t)
	if state != "failed" {
		t.Fatalf("expected failed, got %q", state)
	}
	if events[len(events)-1] != "task_failed" {
		t.Fatalf("expected trailing task_failed, got %q", events[len(events)-1])
	}
}

func TestConcreteOpenClawAdapterProbeHealthEndToEnd(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			t.Fatalf("expected /healthz, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter := internaladapters.NewOpenClawAdapter(server.URL)
	result, err := adapter.ProbeHealth(context.Background())
	if err != nil {
		t.Fatalf("ProbeHealth returned error: %v", err)
	}
	if result.HealthState != "healthy" {
		t.Fatalf("expected healthy, got %q", result.HealthState)
	}
}

func runOpenClawFlow(t *testing.T) (string, []string) {
	stateStore, mux, consumer, adapter := newOpenClawRuntime(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := consumer.ConsumeNodeEvents(ctx, "openclaw-node", adapter); err != nil {
		t.Fatalf("ConsumeNodeEvents returned error: %v", err)
	}

	taskID := submitIngressTask(t, mux)
	adapter.events <- map[string]any{
		"task_id":    taskID,
		"event_type": contractsevents.EventPartialOutput,
		"payload":    map[string]any{"text": "chunk-1"},
	}
	waitForEventCount(t, stateStore, taskID, 3)
	recordResult(t, mux, taskID, map[string]any{
		"result_type": "completed",
		"summary":     "done",
		"outputs":     []map[string]any{{"text": "ok"}},
		"actor":       "openclaw-node",
	})
	return queryStateAndEvents(t, stateStore, taskID)
}

func runOpenClawInputRequiredFlow(t *testing.T) (string, []string) {
	stateStore, mux, consumer, adapter := newOpenClawRuntime(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := consumer.ConsumeNodeEvents(ctx, "openclaw-node", adapter); err != nil {
		t.Fatalf("ConsumeNodeEvents returned error: %v", err)
	}

	taskID := submitIngressTask(t, mux)
	adapter.events <- map[string]any{
		"task_id":    taskID,
		"event_type": contractsevents.EventInputRequired,
		"payload":    map[string]any{"question": "approve?"},
	}
	waitForEventCount(t, stateStore, taskID, 3)
	return queryStateAndEvents(t, stateStore, taskID)
}

func runOpenClawFailedFlow(t *testing.T) (string, []string) {
	stateStore, mux, _, _ := newOpenClawRuntime(t)
	taskID := submitIngressTask(t, mux)
	recordResult(t, mux, taskID, map[string]any{
		"result_type": "failed",
		"summary":     "boom",
		"actor":       "openclaw-node",
	})
	return queryStateAndEvents(t, stateStore, taskID)
}

type staticResolver struct{}

func (staticResolver) Resolve(context.Context, contractsruntime.TaskContext) (string, error) {
	return "openclaw-node", nil
}

func (staticResolver) ResolveTarget(context.Context, internalresolver.ResolveInput) (internalresolver.ResolutionResult, error) {
	return internalresolver.ResolutionResult{NodeID: "openclaw-node"}, nil
}

type eventingOpenClawAdapter struct {
	events chan map[string]any
}

func (a *eventingOpenClawAdapter) DescribeNode(context.Context) (internaladapters.NodeDescriptorView, error) {
	return internaladapters.NodeDescriptorView{}, nil
}
func (a *eventingOpenClawAdapter) GetDynamicState(context.Context) (internaladapters.NodeDynamicStateView, error) {
	return internaladapters.NodeDynamicStateView{}, nil
}
func (a *eventingOpenClawAdapter) SubmitTask(context.Context, internaladapters.TaskPayload) (internaladapters.TaskSubmissionReceipt, error) {
	return internaladapters.TaskSubmissionReceipt{Accepted: true, ExternalReferenceID: "openclaw-task-1"}, nil
}
func (a *eventingOpenClawAdapter) SubmitHandoff(context.Context, internaladapters.HandoffPayload) (internaladapters.HandoffSubmissionReceipt, error) {
	return internaladapters.HandoffSubmissionReceipt{Accepted: true}, nil
}
func (a *eventingOpenClawAdapter) CancelTask(context.Context, string) (internaladapters.TaskCancelResult, error) {
	return internaladapters.TaskCancelResult{Accepted: true}, nil
}
func (a *eventingOpenClawAdapter) ProbeHealth(context.Context) (internaladapters.HealthProbeResult, error) {
	return internaladapters.HealthProbeResult{HealthState: "healthy"}, nil
}
func (a *eventingOpenClawAdapter) SubscribeEvents(context.Context, internaladapters.SubscriptionConfig) (<-chan map[string]any, error) {
	return a.events, nil
}

func newOpenClawRuntime(t *testing.T) (*internalstore.MemoryStateStore, *http.ServeMux, *dispatch.AdapterEventConsumer, *eventingOpenClawAdapter) {
	t.Helper()
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	bus := internalevents.NewMemoryBus()
	adapter := &eventingOpenClawAdapter{events: make(chan map[string]any, 8)}
	service := dispatch.NewService(
		orchestrator,
		staticResolver{},
		dispatch.NewMapAdapterRegistry(map[string]internaladapters.Adapter{"openclaw-node": adapter}),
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
	consumer := dispatch.NewAdapterEventConsumer(orchestrator)
	return stateStore, mux, consumer, adapter
}

func submitIngressTask(t *testing.T, mux *http.ServeMux) string {
	t.Helper()
	request := contractsingress.IngressRequest{
		RequestID:      "req-1",
		TraceID:        "trace-1",
		SourceType:     "human",
		SourceIdentity: "user-1",
		SubmittedAt:    time.Now().UTC(),
		Payload:        map[string]any{"text": "run command"},
		IntentKind:     "task",
		Context: map[string]any{
			"goal":           "execute local task",
			"source_summary": "human source",
			"normalized_input_payload": map[string]any{
				"text":             "run command",
				"original_payload": map[string]any{"text": "run command"},
			},
		},
	}
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	postRequest := httptest.NewRequest(http.MethodPost, "/ingress", bytes.NewReader(body))
	postResponse := httptest.NewRecorder()
	mux.ServeHTTP(postResponse, postRequest)
	if postResponse.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, postResponse.Code)
	}
	var accepted map[string]any
	if err := json.Unmarshal(postResponse.Body.Bytes(), &accepted); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	taskID, _ := accepted["task_id"].(string)
	if taskID == "" {
		t.Fatal("expected accepted task_id")
	}
	dispatchRequest := httptest.NewRequest(http.MethodPost, "/dispatch/"+taskID, nil)
	dispatchResponse := httptest.NewRecorder()
	mux.ServeHTTP(dispatchResponse, dispatchRequest)
	if dispatchResponse.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, dispatchResponse.Code)
	}
	return taskID
}

func recordResult(t *testing.T, mux *http.ServeMux, taskID string, payload map[string]any) {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/ingress/"+taskID+"/result", bytes.NewReader(body))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, response.Code)
	}
}

func waitForEventCount(t *testing.T, stateStore *internalstore.MemoryStateStore, taskID string, expected int) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		events, err := stateStore.QueryEvents(context.Background(), taskID)
		if err == nil && len(events) >= expected {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %d events", expected)
}

func queryStateAndEvents(t *testing.T, stateStore *internalstore.MemoryStateStore, taskID string) (string, []string) {
	t.Helper()
	task, err := stateStore.GetTask(context.Background(), taskID)
	if err != nil {
		t.Fatalf("GetTask returned error: %v", err)
	}
	events, err := stateStore.QueryEvents(context.Background(), taskID)
	if err != nil {
		t.Fatalf("QueryEvents returned error: %v", err)
	}
	eventTypes := make([]string, 0, len(events))
	for _, event := range events {
		eventTypes = append(eventTypes, event.EventType)
	}
	if task.CurrentState == contractsstate.TaskStateInputRequired.String() {
		return "input-required", eventTypes
	}
	return task.CurrentState, eventTypes
}
