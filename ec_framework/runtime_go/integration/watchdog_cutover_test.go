package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ec-framework/ec_framework/runtime_go/api"
	internaladapters "ec-framework/ec_framework/runtime_go/internal/adapters"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

func TestWatchdogUnavailableSurfacesDegradedStatus(t *testing.T) {
	mux := newWatchdogTestMux(t)

	req := httptest.NewRequest(http.MethodGet, "/watchdog/status", nil)
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, resp.Code)
	}

	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if result["state"] != "degraded" {
		t.Fatalf("expected state degraded, got %v", result["state"])
	}
}

func TestWatchdogStatusRejectsNonGet(t *testing.T) {
	mux := newWatchdogTestMux(t)

	req := httptest.NewRequest(http.MethodPost, "/watchdog/status", nil)
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d, got %d", http.StatusMethodNotAllowed, resp.Code)
	}
}

func TestWorkflowsPersistDuringWatchdogDegradation(t *testing.T) {
	mux := newWatchdogTestMux(t)

	// Verify watchdog is degraded
	req := httptest.NewRequest(http.MethodGet, "/watchdog/status", nil)
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	var status map[string]any
	json.NewDecoder(resp.Body).Decode(&status)
	if status["state"] != "degraded" {
		t.Fatalf("expected degraded, got %v", status["state"])
	}

	// Verify workflows still work despite degraded watchdog
	// List workflows should return empty array (not error)
	req = httptest.NewRequest(http.MethodGet, "/workflows", nil)
	resp = httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("workflows: expected %d, got %d", http.StatusOK, resp.Code)
	}
}

// newWatchdogTestMux creates a fully-wired mux that includes the /watchdog/status
// route (only registered through NewLiveRuntimeWithAdapters).
func newWatchdogTestMux(t *testing.T) *http.ServeMux {
	t.Helper()
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := api.NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingTestAdapter{},
		"openclaw-node": acceptingTestAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntimeWithAdapters returned error: %v", err)
	}
	return liveRuntime.Mux
}

// acceptingTestAdapter is a minimal adapter that accepts all operations.
type acceptingTestAdapter struct{}

func (acceptingTestAdapter) DescribeNode(context.Context) (internaladapters.NodeDescriptorView, error) {
	return internaladapters.NodeDescriptorView{}, nil
}
func (acceptingTestAdapter) GetDynamicState(context.Context) (internaladapters.NodeDynamicStateView, error) {
	return internaladapters.NodeDynamicStateView{}, nil
}
func (acceptingTestAdapter) SubmitTask(context.Context, internaladapters.TaskPayload) (internaladapters.TaskSubmissionReceipt, error) {
	return internaladapters.TaskSubmissionReceipt{Accepted: true, ExternalReferenceID: "ref-1"}, nil
}
func (acceptingTestAdapter) SubmitHandoff(context.Context, internaladapters.HandoffPayload) (internaladapters.HandoffSubmissionReceipt, error) {
	return internaladapters.HandoffSubmissionReceipt{Accepted: true}, nil
}
func (acceptingTestAdapter) CancelTask(context.Context, string) (internaladapters.TaskCancelResult, error) {
	return internaladapters.TaskCancelResult{Accepted: true}, nil
}
func (acceptingTestAdapter) ProbeHealth(context.Context) (internaladapters.HealthProbeResult, error) {
	return internaladapters.HealthProbeResult{HealthState: "healthy"}, nil
}
func (acceptingTestAdapter) SubscribeEvents(context.Context, internaladapters.SubscriptionConfig) (<-chan map[string]any, error) {
	ch := make(chan map[string]any)
	close(ch)
	return ch, nil
}
