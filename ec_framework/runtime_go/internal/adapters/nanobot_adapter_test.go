package adapters

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNanobotAdapterDescribeNode(t *testing.T) {
	adapter := NewNanobotAdapter("http://127.0.0.1:18081", "")
	descriptor, err := adapter.DescribeNode(context.Background())
	if err != nil {
		t.Fatalf("DescribeNode failed: %v", err)
	}
	if descriptor.ExternalNodeID != "nanobot" {
		t.Fatalf("expected external node id nanobot, got %q", descriptor.ExternalNodeID)
	}
	if len(descriptor.Agents) != 1 {
		t.Fatalf("expected 1 agent, got %d", len(descriptor.Agents))
	}
	if descriptor.Agents[0].AgentID != "py-runner" {
		t.Fatalf("expected py-runner agent, got %q", descriptor.Agents[0].AgentID)
	}
	if len(descriptor.Agents[0].DepartmentScope) == 0 {
		t.Fatal("expected non-empty DepartmentScope")
	}
	if !descriptor.Agents[0].Targetable {
		t.Fatal("expected Targetable=true")
	}
}

func TestNanobotAdapterSubmitTaskUsesChatCompletions(t *testing.T) {
	var gotPath string
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"chatcmpl-1"}`))
	}))
	defer server.Close()

	adapter := NewNanobotAdapter(server.URL, "")
	_, err := adapter.SubmitTask(context.Background(), TaskPayload{
		"task_id": "task-1",
		"goal":    "say hello",
	})
	if err != nil {
		t.Fatalf("SubmitTask failed: %v", err)
	}
	if gotPath != "/v1/chat/completions" {
		t.Fatalf("expected /v1/chat/completions, got %q", gotPath)
	}
	if gotBody["model"] == nil {
		t.Fatalf("expected model field in request body")
	}
}

func TestNanobotAdapterCancelTaskIsBestEffort(t *testing.T) {
	adapter := NewNanobotAdapter("http://127.0.0.1:18081", "")
	result, err := adapter.CancelTask(context.Background(), "task-1")
	if err != nil {
		t.Fatalf("CancelTask failed: %v", err)
	}
	if result.Accepted {
		t.Fatal("expected cancel to not be accepted for nanobot")
	}
}

func TestNanobotAdapterSubscribeEventsReturnsClosedChannel(t *testing.T) {
	adapter := NewNanobotAdapter("http://127.0.0.1:18081", "")
	ch, err := adapter.SubscribeEvents(context.Background(), SubscriptionConfig{Mode: "callback"})
	if err != nil {
		t.Fatalf("SubscribeEvents failed: %v", err)
	}
	_, ok := <-ch
	if ok {
		t.Fatal("expected closed channel from SubscribeEvents")
	}
}

func TestNanobotAdapterProbeHealthUnavailable(t *testing.T) {
	adapter := NewNanobotAdapter("http://127.0.0.1:1", "")
	result, err := adapter.ProbeHealth(context.Background())
	if err != nil {
		t.Fatalf("ProbeHealth failed: %v", err)
	}
	if result.HealthState != "unavailable" {
		t.Fatalf("expected unavailable, got %q", result.HealthState)
	}
}
