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

func TestHermesWebhookFlowCreatesTaskAndReceivesCallback(t *testing.T) {
	state, callbacks := runHermesWebhookFlow(t)
	if state != "completed" {
		t.Fatalf("expected completed, got %q", state)
	}
	if callbacks != 1 {
		t.Fatalf("expected 1 callback, got %d", callbacks)
	}
}

func TestHermesWebhookFlowCarriesInputRequiredBackToRuntime(t *testing.T) {
	state, callbacks := runHermesWebhookInputRequiredFlow(t)
	if state != "input-required" {
		t.Fatalf("expected input-required, got %q", state)
	}
	if callbacks != 1 {
		t.Fatalf("expected 1 callback, got %d", callbacks)
	}
}

func runHermesWebhookFlow(t *testing.T) (string, int) {
	stateStore, runtimeMux, consumer, adapter, callbackCounter, lastPayload := newHermesRuntime(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := consumer.ConsumeNodeEvents(ctx, "hermes-node", adapter); err != nil {
		t.Fatalf("ConsumeNodeEvents returned error: %v", err)
	}
	_ = lastPayload
	taskID := submitHermesIngressTask(t, runtimeMux)
	if (*lastPayload)["task_id"] != taskID {
		t.Fatalf("expected webhook payload task_id %q, got %#v", taskID, (*lastPayload)["task_id"])
	}
	if (*lastPayload)["goal"] != "handle hermes request" {
		t.Fatalf("expected webhook payload goal, got %#v", (*lastPayload)["goal"])
	}
	recordResult(t, runtimeMux, taskID, map[string]any{
		"result_type": "completed",
		"summary":     "done",
		"outputs":     []map[string]any{{"text": "ok"}},
		"actor":       "hermes-node",
	})
	state, _ := queryStateAndEvents(t, stateStore, taskID)
	return state, *callbackCounter
}

func runHermesWebhookInputRequiredFlow(t *testing.T) (string, int) {
	stateStore, runtimeMux, consumer, adapter, callbackCounter, _ := newHermesRuntime(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := consumer.ConsumeNodeEvents(ctx, "hermes-node", adapter); err != nil {
		t.Fatalf("ConsumeNodeEvents returned error: %v", err)
	}
	taskID := submitHermesIngressTask(t, runtimeMux)
	adapter.events <- map[string]any{
		"task_id":    taskID,
		"event_type": "input_required",
		"payload":    map[string]any{"question": "need more info"},
	}
	waitForEventCount(t, stateStore, taskID, 3)
	state, _ := queryStateAndEvents(t, stateStore, taskID)
	return state, *callbackCounter
}

func newHermesRuntime(t *testing.T) (*internalstore.MemoryStateStore, *http.ServeMux, *dispatch.AdapterEventConsumer, *eventingHermesAdapter, *int, *map[string]any) {
	t.Helper()
	stateStore := internalstore.NewMemoryStateStore()
	orchestrator := internaltasks.NewStoreBackedOrchestrator(stateStore)
	bus := internalevents.NewMemoryBus()
	callbackCount := 0
	lastPayload := map[string]any{}
	hermesServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callbackCount++
		defer r.Body.Close()
		if err := json.NewDecoder(r.Body).Decode(&lastPayload); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	t.Cleanup(hermesServer.Close)
	adapter := &eventingHermesAdapter{
		HermesWebhookAdapter: internaladapters.NewHermesWebhookAdapter(hermesServer.URL),
		events:               make(chan map[string]any, 8),
	}
	service := dispatch.NewService(
		orchestrator,
		hermesResolver{},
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
	consumer := dispatch.NewAdapterEventConsumer(orchestrator)
	return stateStore, mux, consumer, adapter, &callbackCount, &lastPayload
}

type eventingHermesAdapter struct {
	*internaladapters.HermesWebhookAdapter
	events chan map[string]any
}

func (a *eventingHermesAdapter) SubscribeEvents(context.Context, internaladapters.SubscriptionConfig) (<-chan map[string]any, error) {
	return a.events, nil
}

type hermesResolver struct{}

func (hermesResolver) Resolve(context.Context, contractsruntime.TaskContext) (string, error) {
	return "hermes-node", nil
}

func (hermesResolver) ResolveTarget(context.Context, internalresolver.ResolveInput) (internalresolver.ResolutionResult, error) {
	return internalresolver.ResolutionResult{NodeID: "hermes-node"}, nil
}

func submitHermesIngressTask(t *testing.T, mux *http.ServeMux) string {
	t.Helper()
	request := contractsingress.IngressRequest{
		RequestID:      "req-hermes-1",
		TraceID:        "trace-hermes-1",
		SourceType:     "agent",
		SourceIdentity: "hermes-user",
		SubmittedAt:    time.Now().UTC(),
		Payload:        map[string]any{"text": "summarize this"},
		IntentKind:     "task",
		Context: map[string]any{
			"goal":           "handle hermes request",
			"source_summary": "hermes source",
			"normalized_input_payload": map[string]any{
				"text":             "summarize this",
				"original_payload": map[string]any{"text": "summarize this"},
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
