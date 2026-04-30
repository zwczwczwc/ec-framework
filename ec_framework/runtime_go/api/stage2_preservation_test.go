package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	contractsadmission "ec-framework/ec_framework/runtime_go/contracts/admission"
	contractswf "ec-framework/ec_framework/runtime_go/contracts/workflow"
	internaladapters "ec-framework/ec_framework/runtime_go/internal/adapters"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

// newTestMux creates a fully-wired mux for Stage 2 preservation tests,
// including workflow, admission, and watchdog routes that are only
// registered through NewLiveRuntimeWithAdapters.
func newTestMux(t *testing.T) *http.ServeMux {
	t.Helper()
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntimeWithAdapters returned error: %v", err)
	}
	return liveRuntime.Mux
}

func TestWorkflowsRemainAvailableDuringStage2(t *testing.T) {
	mux := newTestMux(t)

	// Create a workflow template — the server assigns the ID, so we must
	// read it back from the response.
	tpl := contractswf.WorkflowTemplate{
		Name:        "Stage 2 Preservation Test",
		Version:     "1.0.0",
		Description: "Test that workflows remain available",
		Steps: []contractswf.WorkflowStep{
			{ID: "step-1", Name: "test-step", CapabilityRequired: "test"},
		},
		Status: contractswf.TemplateStatusDraft,
	}
	body, _ := json.Marshal(tpl)
	req := httptest.NewRequest(http.MethodPost, "/workflows", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusCreated {
		t.Fatalf("create workflow: expected %d, got %d; body: %s", http.StatusCreated, resp.Code, resp.Body.String())
	}

	// Decode the created template to get the server-assigned ID.
	var created contractswf.WorkflowTemplate
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode created template: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expected server-assigned workflow ID, got empty")
	}

	// Activate the template.
	req = httptest.NewRequest(http.MethodPost, "/workflows/"+created.ID+"/activate", nil)
	resp = httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("activate workflow: expected %d, got %d; body: %s", http.StatusOK, resp.Code, resp.Body.String())
	}

	// Instantiate the template.
	req = httptest.NewRequest(http.MethodPost, "/workflows/"+created.ID+"/instantiate", nil)
	resp = httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusCreated {
		t.Fatalf("instantiate workflow: expected %d, got %d; body: %s", http.StatusCreated, resp.Code, resp.Body.String())
	}
}

func TestAdmissionsRemainRuntimeAuthorityDuringStage2(t *testing.T) {
	mux := newTestMux(t)

	// Create an admission report — agent_name and source are required.
	report := contractsadmission.AdmissionReport{
		AgentName: "test-agent",
		Source:    "test-source",
		Status:    contractsadmission.StatusPending,
	}
	body, _ := json.Marshal(report)
	req := httptest.NewRequest(http.MethodPost, "/admissions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusCreated {
		t.Fatalf("create admission: expected %d, got %d; body: %s", http.StatusCreated, resp.Code, resp.Body.String())
	}

	// Decode the created report to get the server-assigned ID.
	var created contractsadmission.AdmissionReport
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode created report: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expected server-assigned admission ID, got empty")
	}

	// Approve the admission — reviewer is required in the request body.
	approveBody, _ := json.Marshal(map[string]string{"reviewer": "test-reviewer"})
	req = httptest.NewRequest(http.MethodPost, "/admissions/"+created.ID+"/approve", bytes.NewReader(approveBody))
	req.Header.Set("Content-Type", "application/json")
	resp = httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("approve admission: expected %d, got %d; body: %s", http.StatusOK, resp.Code, resp.Body.String())
	}

	// Verify the approved report has the correct status.
	var approved contractsadmission.AdmissionReport
	if err := json.NewDecoder(resp.Body).Decode(&approved); err != nil {
		t.Fatalf("decode approved report: %v", err)
	}
	if approved.Status != contractsadmission.StatusApproved {
		t.Fatalf("expected status approved, got %s", approved.Status)
	}
}

func TestWatchdogStatusEndpoint(t *testing.T) {
	mux := newTestMux(t)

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
	if result["message"] == "" {
		t.Fatal("expected non-empty message")
	}
}
