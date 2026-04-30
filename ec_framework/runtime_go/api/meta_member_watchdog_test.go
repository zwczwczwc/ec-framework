package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	internaladapters "ec-framework/ec_framework/runtime_go/internal/adapters"
	internalstore "ec-framework/ec_framework/runtime_go/internal/store"
)

func TestMetaMembersReturnsWatchdogPrimaryView(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntimeWithAdapters returned error: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/meta-members", nil)
	resp := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, resp.Code)
	}

	var result []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if len(result) == 0 {
		t.Fatal("expected at least one meta-member")
	}

	// First entry should be watchdog (primary)
	if result[0]["role"] != "watchdog" {
		t.Fatalf("expected first role to be watchdog, got %v", result[0]["role"])
	}

	// Watchdog should NOT be marked as legacy
	if legacy, _ := result[0]["legacy"].(bool); legacy {
		t.Fatal("watchdog should not be marked as legacy")
	}

	// Find curator and architect entries — they should be marked as legacy
	for _, entry := range result {
		role, _ := entry["role"].(string)
		if role == "curator" || role == "architect" {
			if legacy, _ := entry["legacy"].(bool); !legacy {
				t.Fatalf("%s should be marked as legacy", role)
			}
		}
	}
}

func TestMetaMembersWatchdogConfigIsPrimary(t *testing.T) {
	stateStore := internalstore.NewMemoryStateStore()
	liveRuntime, err := NewLiveRuntimeWithAdapters(context.Background(), stateStore, map[string]internaladapters.Adapter{
		"hermes-node":   acceptingAdapter{},
		"openclaw-node": acceptingAdapter{},
	})
	if err != nil {
		t.Fatalf("NewLiveRuntimeWithAdapters returned error: %v", err)
	}

	// Save a watchdog config
	config := map[string]any{"heartbeat_timeout": "30s", "auto_approve": true}
	if err := stateStore.SaveMetaMemberConfig(context.Background(), "watchdog", config); err != nil {
		t.Fatalf("SaveMetaMemberConfig: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/meta-members", nil)
	resp := httptest.NewRecorder()
	liveRuntime.Mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, resp.Code)
	}

	var result []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode: %v", err)
	}

	// Watchdog config should be populated
	for _, entry := range result {
		if entry["role"] == "watchdog" {
			cfg, _ := entry["config"].(map[string]any)
			if cfg == nil || cfg["heartbeat_timeout"] != "30s" {
				t.Fatalf("watchdog config not populated correctly: %v", cfg)
			}
			return
		}
	}
	t.Fatal("watchdog entry not found")
}
