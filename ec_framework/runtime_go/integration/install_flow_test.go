package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ec-framework/ec_framework/runtime_go/api"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

func TestInstallHappyPathIntegration(t *testing.T) {
	_, mux := newInstallRuntime(t)

	record := submitInstall(t, mux, map[string]any{
		"manifest": map[string]any{
			"name":    "test-pkg",
			"version": "1.0.0",
			"install_steps": []any{
				map[string]any{"name": "copy-files", "type": "copy"},
			},
		},
		"target_node_id": "hermes-node",
	})

	if record["execution_state"] != "completed" {
		t.Fatalf("expected completed, got %v", record["execution_state"])
	}

	result, ok := record["install_result"].(map[string]any)
	if !ok || !result["success"].(bool) {
		t.Fatal("expected successful install_result")
	}

	fetched := getInstallRecord(t, mux, record["install_id"].(string))
	if fetched["package_ref"] != "test-pkg@1.0.0" {
		t.Errorf("package_ref = %v, want test-pkg@1.0.0", fetched["package_ref"])
	}
}

func TestInstallCompatibilityFailIntegration(t *testing.T) {
	stateStore, mux := newInstallRuntime(t)
	_ = stateStore

	record := submitInstall(t, mux, map[string]any{
		"manifest": map[string]any{
			"name":    "incompatible-pkg",
			"version": "1.0.0",
			"target_env": map[string]any{
				"runtime_version": "99.0.0",
			},
		},
		"target_node_id": "hermes-node",
	})

	if record["execution_state"] != "compatibility_failed" {
		t.Fatalf("expected compatibility_failed, got %v", record["execution_state"])
	}

	result, ok := record["install_result"].(map[string]any)
	if !ok || result["success"].(bool) {
		t.Fatal("expected failed install_result for compatibility failure")
	}
}

func TestInstallExecuteFailTriggersRollbackIntegration(t *testing.T) {
	stateStore, mux := newInstallRuntime(t)
	_ = stateStore

	record := submitInstall(t, mux, map[string]any{
		"manifest": map[string]any{
			"name":    "failing-pkg",
			"version": "1.0.0",
			"install_steps": []any{
				map[string]any{"type": "copy"},
			},
		},
		"target_node_id": "hermes-node",
	})

	if record["execution_state"] != "rolled_back" {
		t.Fatalf("expected rolled_back, got %v", record["execution_state"])
	}

	rollbackResult, ok := record["rollback_result"].(map[string]any)
	if !ok || !rollbackResult["success"].(bool) {
		t.Fatal("expected successful rollback_result")
	}
}

func TestInstallListRecordsIntegration(t *testing.T) {
	_, mux := newInstallRuntime(t)

	submitInstall(t, mux, map[string]any{
		"manifest":      map[string]any{"name": "pkg-a", "version": "1.0.0"},
		"target_node_id": "node-1",
	})
	submitInstall(t, mux, map[string]any{
		"manifest":      map[string]any{"name": "pkg-b", "version": "2.0.0"},
		"target_node_id": "node-2",
	})

	records := listInstallRecords(t, mux)
	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(records))
	}
}

func newInstallRuntime(t *testing.T) (*internalstore.MemoryStateStore, *http.ServeMux) {
	t.Helper()
	stateStore := internalstore.NewMemoryStateStore()
	ctx := context.Background()
	liveRuntime, err := api.NewLiveRuntime(ctx, stateStore)
	if err != nil {
		t.Fatalf("NewLiveRuntime returned error: %v", err)
	}
	return stateStore, liveRuntime.Mux
}

func submitInstall(t *testing.T, mux *http.ServeMux, payload map[string]any) map[string]any {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/installs", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusAccepted, w.Code, w.Body.String())
	}
	var record map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &record); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	return record
}

func getInstallRecord(t *testing.T, mux *http.ServeMux, installID string) map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/installs/"+installID, nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	var record map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &record); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	return record
}

func listInstallRecords(t *testing.T, mux *http.ServeMux) []any {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/installs/", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	var records []any
	if err := json.Unmarshal(w.Body.Bytes(), &records); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	return records
}
