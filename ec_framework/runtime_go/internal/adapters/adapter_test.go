package adapters

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
)

type compileTimeAdapter struct{}

func (compileTimeAdapter) DescribeNode(context.Context) (NodeDescriptorView, error) {
	return NodeDescriptorView{}, nil
}
func (compileTimeAdapter) GetDynamicState(context.Context) (NodeDynamicStateView, error) {
	return NodeDynamicStateView{}, nil
}
func (compileTimeAdapter) SubmitTask(context.Context, TaskPayload) (TaskSubmissionReceipt, error) {
	return TaskSubmissionReceipt{}, nil
}
func (compileTimeAdapter) SubmitHandoff(context.Context, HandoffPayload) (HandoffSubmissionReceipt, error) {
	return HandoffSubmissionReceipt{}, nil
}
func (compileTimeAdapter) CancelTask(context.Context, string) (TaskCancelResult, error) {
	return TaskCancelResult{}, nil
}
func (compileTimeAdapter) ProbeHealth(context.Context) (HealthProbeResult, error) {
	return HealthProbeResult{}, nil
}
func (compileTimeAdapter) SubscribeEvents(context.Context, SubscriptionConfig) (<-chan map[string]any, error) {
	return nil, nil
}

func TestNodeDescriptorUsesTypedCapabilityProfile(t *testing.T) {
	view := NodeDescriptorView{
		CapabilityProfile: contractsnode.CapabilityProfile{
			CapabilityID:   "cap-1",
			CapabilityKind: "task-execution",
		},
	}

	if view.CapabilityProfile.CapabilityID != "cap-1" {
		t.Fatalf("expected typed capability profile to be available")
	}
}

func TestOpenClawAdapterProbeHealthReadsHealthz(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			t.Fatalf("expected /healthz, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter := NewOpenClawAdapter(server.URL)
	result, err := adapter.ProbeHealth(context.Background())
	if err != nil {
		t.Fatalf("ProbeHealth returned error: %v", err)
	}
	if result.HealthState != "healthy" {
		t.Fatalf("expected healthy, got %q", result.HealthState)
	}
}

func TestOpenClawAdapterProbeHealthMarksUnhealthyOnNonOK(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()

	adapter := NewOpenClawAdapter(server.URL)
	result, err := adapter.ProbeHealth(context.Background())
	if err != nil {
		t.Fatalf("ProbeHealth returned error: %v", err)
	}
	if result.HealthState != "unhealthy" {
		t.Fatalf("expected unhealthy, got %q", result.HealthState)
	}
}

func TestOpenClawAdapterSubmitTaskPostsHookAgentRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/hooks/agent" {
			t.Fatalf("expected /hooks/agent, got %s", r.URL.Path)
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("Decode returned error: %v", err)
		}
		if payload["agentId"] != "runtime" {
			t.Fatalf("expected agentId runtime, got %#v", payload["agentId"])
		}
		if payload["message"] != "execute" {
			t.Fatalf("expected message 'execute', got %#v", payload["message"])
		}
		if payload["wakeMode"] != "now" {
			t.Fatalf("expected wakeMode 'now', got %#v", payload["wakeMode"])
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	adapter := NewOpenClawAdapter(server.URL)
	receipt, err := adapter.SubmitTask(context.Background(), TaskPayload{"task_id": "task-1", "goal": "execute"})
	if err != nil {
		t.Fatalf("SubmitTask returned error: %v", err)
	}
	if !receipt.Accepted {
		t.Fatal("expected receipt to be accepted")
	}
}

func TestHermesWebhookAdapterSubmitTaskPostsJSONPayload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("Decode returned error: %v", err)
		}
		if payload["task_id"] != "task-1" {
			t.Fatalf("expected task-1, got %#v", payload["task_id"])
		}
		if payload["goal"] != "summarize" {
			t.Fatalf("expected goal summarize, got %#v", payload["goal"])
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	adapter := NewHermesWebhookAdapter(server.URL)
	_, err := adapter.SubmitTask(context.Background(), TaskPayload{"task_id": "task-1", "goal": "summarize", "input": map[string]any{"text": "hello"}})
	if err != nil {
		t.Fatalf("SubmitTask returned error: %v", err)
	}
}

func TestHermesWebhookAdapterWithSecretSendsGitlabTokenHeader(t *testing.T) {
	var receivedToken string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedToken = r.Header.Get("X-Gitlab-Token")
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	adapter := NewHermesWebhookAdapterWithSecret(server.URL, "my-secret")
	_, err := adapter.SubmitTask(context.Background(), TaskPayload{"task_id": "t-1"})
	if err != nil {
		t.Fatalf("SubmitTask returned error: %v", err)
	}
	if receivedToken != "my-secret" {
		t.Fatalf("expected X-Gitlab-Token 'my-secret', got %q", receivedToken)
	}
}

func TestHermesWebhookAdapterWithoutSecretSendsNoTokenHeader(t *testing.T) {
	var receivedToken string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedToken = r.Header.Get("X-Gitlab-Token")
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	adapter := NewHermesWebhookAdapter(server.URL)
	_, err := adapter.SubmitTask(context.Background(), TaskPayload{"task_id": "t-1"})
	if err != nil {
		t.Fatalf("SubmitTask returned error: %v", err)
	}
	if receivedToken != "" {
		t.Fatalf("expected no X-Gitlab-Token header, got %q", receivedToken)
	}
}

func TestOpenClawAdapterWithTokenSendsBearerAuth(t *testing.T) {
	var receivedAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	adapter := NewOpenClawAdapterWithToken(server.URL, "hooks-token-123")
	_, err := adapter.SubmitTask(context.Background(), TaskPayload{"task_id": "t-1", "goal": "test"})
	if err != nil {
		t.Fatalf("SubmitTask returned error: %v", err)
	}
	if receivedAuth != "Bearer hooks-token-123" {
		t.Fatalf("expected Authorization 'Bearer hooks-token-123', got %q", receivedAuth)
	}
}

func TestHermesWebhookAdapterSubmitTaskRejectsNonAcceptedStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()

	adapter := NewHermesWebhookAdapter(server.URL)
	receipt, err := adapter.SubmitTask(context.Background(), TaskPayload{"task_id": "task-1", "input": map[string]any{"text": "hello"}})
	if err != nil {
		t.Fatalf("SubmitTask returned error: %v", err)
	}
	if receipt.Accepted {
		t.Fatal("expected receipt to be rejected on non-202 status")
	}
}

// --- HermesWebhookAdapter: DescribeNode ---

func TestHermesWebhookAdapterDescribeNodeReturnsCorrectDescriptor(t *testing.T) {
	adapter := NewHermesWebhookAdapter("http://unused.example.com")
	desc, err := adapter.DescribeNode(context.Background())
	if err != nil {
		t.Fatalf("DescribeNode returned error: %v", err)
	}

	if desc.ExternalNodeID != "hermes" {
		t.Errorf("ExternalNodeID = %q, want %q", desc.ExternalNodeID, "hermes")
	}
	if desc.NodeKind != "agent" {
		t.Errorf("NodeKind = %q, want %q", desc.NodeKind, "agent")
	}
	if desc.DisplayName != "Hermes Agent" {
		t.Errorf("DisplayName = %q, want %q", desc.DisplayName, "Hermes Agent")
	}
	if desc.CapabilityProfile.CapabilityID != "hermes-conversation" {
		t.Errorf("CapabilityID = %q, want %q", desc.CapabilityProfile.CapabilityID, "hermes-conversation")
	}
	if desc.CapabilityProfile.CapabilityKind != "conversation" {
		t.Errorf("CapabilityKind = %q, want %q", desc.CapabilityProfile.CapabilityKind, "conversation")
	}
}

func TestHermesWebhookAdapterDescriptorIncludesAgents(t *testing.T) {
	adapter := NewHermesWebhookAdapter("http://localhost:8080")
	descriptor, err := adapter.DescribeNode(context.Background())
	if err != nil {
		t.Fatalf("DescribeNode failed: %v", err)
	}
	if len(descriptor.Agents) != 1 {
		t.Fatalf("expected 1 agent, got %d", len(descriptor.Agents))
	}
	if descriptor.Agents[0].AgentID != "hermes-default" {
		t.Fatalf("expected hermes-default agent, got %q", descriptor.Agents[0].AgentID)
	}
	if len(descriptor.Agents[0].DepartmentScope) == 0 {
		t.Fatal("expected non-empty DepartmentScope")
	}
	if !descriptor.Agents[0].Targetable {
		t.Fatal("expected Targetable=true")
	}
}

func TestHermesWebhookAdapterDescribeNodeReturnsConsistentResults(t *testing.T) {
	adapter := NewHermesWebhookAdapter("http://unused.example.com")

	desc1, err1 := adapter.DescribeNode(context.Background())
	desc2, err2 := adapter.DescribeNode(context.Background())

	if err1 != nil || err2 != nil {
		t.Fatalf("DescribeNode returned unexpected error: %v, %v", err1, err2)
	}
	if desc1.ExternalNodeID != desc2.ExternalNodeID {
		t.Errorf("ExternalNodeID inconsistent: %q vs %q", desc1.ExternalNodeID, desc2.ExternalNodeID)
	}
	if desc1.NodeKind != desc2.NodeKind {
		t.Errorf("NodeKind inconsistent: %q vs %q", desc1.NodeKind, desc2.NodeKind)
	}
	if desc1.DisplayName != desc2.DisplayName {
		t.Errorf("DisplayName inconsistent: %q vs %q", desc1.DisplayName, desc2.DisplayName)
	}
	if desc1.CapabilityProfile.CapabilityID != desc2.CapabilityProfile.CapabilityID {
		t.Errorf("CapabilityID inconsistent: %q vs %q", desc1.CapabilityProfile.CapabilityID, desc2.CapabilityProfile.CapabilityID)
	}
	if desc1.CapabilityProfile.CapabilityKind != desc2.CapabilityProfile.CapabilityKind {
		t.Errorf("CapabilityKind inconsistent: %q vs %q", desc1.CapabilityProfile.CapabilityKind, desc2.CapabilityProfile.CapabilityKind)
	}
}

// --- HermesWebhookAdapter: ProbeHealth ---

func TestHermesWebhookAdapterProbeHealthReturnsHealthyOn200(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			t.Errorf("expected request to /healthz, got %s", r.URL.Path)
		}
		if r.Method != http.MethodGet {
			t.Errorf("expected GET method, got %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter := NewHermesWebhookAdapter(server.URL)
	result, err := adapter.ProbeHealth(context.Background())
	if err != nil {
		t.Fatalf("ProbeHealth returned error: %v", err)
	}
	if result.HealthState != "healthy" {
		t.Errorf("HealthState = %q, want %q", result.HealthState, "healthy")
	}
}

func TestHermesWebhookAdapterProbeHealthReturnsUnhealthyOnNon200(t *testing.T) {
	cases := []struct {
		name       string
		statusCode int
	}{
		{"internal server error", http.StatusInternalServerError},
		{"bad gateway", http.StatusBadGateway},
		{"service unavailable", http.StatusServiceUnavailable},
		{"not found", http.StatusNotFound},
		{"forbidden", http.StatusForbidden},
		{"created", http.StatusCreated},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.statusCode)
			}))
			defer server.Close()

			adapter := NewHermesWebhookAdapter(server.URL)
			result, err := adapter.ProbeHealth(context.Background())
			if err != nil {
				t.Fatalf("ProbeHealth returned error: %v", err)
			}
			if result.HealthState != "unhealthy" {
				t.Errorf("HealthState = %q for status %d, want %q", result.HealthState, tc.statusCode, "unhealthy")
			}
		})
	}
}

func TestHermesWebhookAdapterProbeHealthReturnsUnavailableOnConnectionFailure(t *testing.T) {
	// Use a server that is already closed to simulate connection failure.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	server.Close()

	adapter := NewHermesWebhookAdapter(server.URL)
	result, err := adapter.ProbeHealth(context.Background())
	if err != nil {
		t.Fatalf("ProbeHealth returned error on connection failure: %v", err)
	}
	if result.HealthState != "unavailable" {
		t.Errorf("HealthState = %q, want %q", result.HealthState, "unavailable")
	}
	if result.Message != "connection failed" {
		t.Errorf("Message = %q, want %q", result.Message, "connection failed")
	}
}

// --- HermesWebhookAdapter: GetDynamicState ---

func TestHermesWebhookAdapterGetDynamicStateReturnsAvailableWhenHealthy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter := NewHermesWebhookAdapter(server.URL)
	state, err := adapter.GetDynamicState(context.Background())
	if err != nil {
		t.Fatalf("GetDynamicState returned error: %v", err)
	}
	if state.Availability != "available" {
		t.Errorf("Availability = %q, want %q", state.Availability, "available")
	}
	if state.HealthHint != "healthy" {
		t.Errorf("HealthHint = %q, want %q", state.HealthHint, "healthy")
	}
	if state.LastSeenAt == "" {
		t.Error("LastSeenAt should not be empty")
	}
	// Verify LastSeenAt is a valid RFC3339 timestamp.
	if _, parseErr := time.Parse(time.RFC3339, state.LastSeenAt); parseErr != nil {
		t.Errorf("LastSeenAt = %q is not a valid RFC3339 timestamp: %v", state.LastSeenAt, parseErr)
	}
}

func TestHermesWebhookAdapterGetDynamicStateReturnsUnavailableWhenUnhealthy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	adapter := NewHermesWebhookAdapter(server.URL)
	state, err := adapter.GetDynamicState(context.Background())
	if err != nil {
		t.Fatalf("GetDynamicState returned error: %v", err)
	}
	if state.Availability != "unavailable" {
		t.Errorf("Availability = %q, want %q", state.Availability, "unavailable")
	}
	if state.HealthHint != "unhealthy" {
		t.Errorf("HealthHint = %q, want %q", state.HealthHint, "unhealthy")
	}
}

func TestHermesWebhookAdapterGetDynamicStateReturnsUnavailableOnConnectionFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	server.Close()

	adapter := NewHermesWebhookAdapter(server.URL)
	state, err := adapter.GetDynamicState(context.Background())
	if err != nil {
		t.Fatalf("GetDynamicState returned error: %v", err)
	}
	if state.Availability != "unavailable" {
		t.Errorf("Availability = %q, want %q", state.Availability, "unavailable")
	}
	if state.HealthHint != "unavailable" {
		t.Errorf("HealthHint = %q, want %q", state.HealthHint, "unavailable")
	}
}

// --- HermesWebhookAdapter: SubmitHandoff ---

func TestHermesWebhookAdapterSubmitHandoffPostsJSONToHandoffEndpoint(t *testing.T) {
	var receivedMethod string
	var receivedPath string
	var receivedBody map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedMethod = r.Method
		receivedPath = r.URL.Path
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %q, want %q", r.Header.Get("Content-Type"), "application/json")
		}
		if err := json.NewDecoder(r.Body).Decode(&receivedBody); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	adapter := NewHermesWebhookAdapter(server.URL)
	payload := HandoffPayload{
		"task_id":   "handoff-1",
		"target_id": "node-b",
		"context":   map[string]any{"key": "value"},
	}
	receipt, err := adapter.SubmitHandoff(context.Background(), payload)
	if err != nil {
		t.Fatalf("SubmitHandoff returned error: %v", err)
	}

	if receivedMethod != http.MethodPost {
		t.Errorf("request method = %q, want %q", receivedMethod, http.MethodPost)
	}
	if receivedPath != "/handoff" {
		t.Errorf("request path = %q, want %q", receivedPath, "/handoff")
	}
	if receivedBody["task_id"] != "handoff-1" {
		t.Errorf("payload task_id = %v, want %q", receivedBody["task_id"], "handoff-1")
	}
	if receivedBody["target_id"] != "node-b" {
		t.Errorf("payload target_id = %v, want %q", receivedBody["target_id"], "node-b")
	}
	if !receipt.Accepted {
		t.Error("expected receipt to be accepted on 202")
	}
}

func TestHermesWebhookAdapterSubmitHandoffRejectsNon202Status(t *testing.T) {
	cases := []struct {
		name       string
		statusCode int
	}{
		{"200 OK", http.StatusOK},
		{"400 Bad Request", http.StatusBadRequest},
		{"500 Internal Server Error", http.StatusInternalServerError},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.statusCode)
			}))
			defer server.Close()

			adapter := NewHermesWebhookAdapter(server.URL)
			receipt, err := adapter.SubmitHandoff(context.Background(), HandoffPayload{"task_id": "h-1"})
			if err != nil {
				t.Fatalf("SubmitHandoff returned error: %v", err)
			}
			if receipt.Accepted {
				t.Errorf("expected receipt to be rejected for status %d", tc.statusCode)
			}
		})
	}
}

func TestHermesWebhookAdapterSubmitHandoffReturnsErrorOnConnectionFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	server.Close()

	adapter := NewHermesWebhookAdapter(server.URL)
	_, err := adapter.SubmitHandoff(context.Background(), HandoffPayload{"task_id": "h-1"})
	if err == nil {
		t.Fatal("expected error on connection failure, got nil")
	}
}

// --- HermesWebhookAdapter: CancelTask ---

func TestHermesWebhookAdapterCancelTaskDeletesCorrectEndpoint(t *testing.T) {
	var receivedMethod string
	var receivedPath string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedMethod = r.Method
		receivedPath = r.URL.Path
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	adapter := NewHermesWebhookAdapter(server.URL)
	result, err := adapter.CancelTask(context.Background(), "task-42")
	if err != nil {
		t.Fatalf("CancelTask returned error: %v", err)
	}

	if receivedMethod != http.MethodDelete {
		t.Errorf("request method = %q, want %q", receivedMethod, http.MethodDelete)
	}
	if receivedPath != "/tasks/task-42" {
		t.Errorf("request path = %q, want %q", receivedPath, "/tasks/task-42")
	}
	if !result.Accepted {
		t.Error("expected result to be accepted on 202")
	}
}

func TestHermesWebhookAdapterCancelTaskAccepts200And202(t *testing.T) {
	cases := []struct {
		name       string
		statusCode int
		accepted   bool
	}{
		{"202 Accepted", http.StatusAccepted, true},
		{"200 OK", http.StatusOK, true},
		{"204 No Content", http.StatusNoContent, false},
		{"404 Not Found", http.StatusNotFound, false},
		{"500 Internal Server Error", http.StatusInternalServerError, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.statusCode)
			}))
			defer server.Close()

			adapter := NewHermesWebhookAdapter(server.URL)
			result, err := adapter.CancelTask(context.Background(), "task-1")
			if err != nil {
				t.Fatalf("CancelTask returned error: %v", err)
			}
			if result.Accepted != tc.accepted {
				t.Errorf("Accepted = %v for status %d, want %v", result.Accepted, tc.statusCode, tc.accepted)
			}
		})
	}
}

func TestHermesWebhookAdapterCancelTaskReturnsErrorOnConnectionFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	server.Close()

	adapter := NewHermesWebhookAdapter(server.URL)
	_, err := adapter.CancelTask(context.Background(), "task-1")
	if err == nil {
		t.Fatal("expected error on connection failure, got nil")
	}
}

func TestHermesWebhookAdapterCancelTaskUsesTaskIDInURL(t *testing.T) {
	cases := []struct {
		name   string
		taskID string
		want   string
	}{
		{"simple id", "abc-123", "/tasks/abc-123"},
		{"uuid", "550e8400-e29b-41d4-a716-446655440000", "/tasks/550e8400-e29b-41d4-a716-446655440000"},
		{"numeric id", "99", "/tasks/99"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var receivedPath string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				receivedPath = r.URL.Path
				w.WriteHeader(http.StatusAccepted)
			}))
			defer server.Close()

			adapter := NewHermesWebhookAdapter(server.URL)
			_, err := adapter.CancelTask(context.Background(), tc.taskID)
			if err != nil {
				t.Fatalf("CancelTask returned error: %v", err)
			}
			if receivedPath != tc.want {
				t.Errorf("request path = %q, want %q", receivedPath, tc.want)
			}
		})
	}
}

// --- HermesWebhookAdapter: SubscribeEvents ---

func TestHermesWebhookAdapterSubscribeEventsReturnsClosedChannel(t *testing.T) {
	adapter := NewHermesWebhookAdapter("http://unused.example.com")
	ch, err := adapter.SubscribeEvents(context.Background(), SubscriptionConfig{Mode: "poll"})
	if err != nil {
		t.Fatalf("SubscribeEvents returned error: %v", err)
	}

	// Channel should be closed, so a read should return zero value immediately.
	msg, ok := <-ch
	if ok {
		t.Errorf("expected closed channel, but received message: %v", msg)
	}
}

// --- OpenClawAdapter: DescribeNode ---

func TestOpenClawAdapterDescribeNodeReturnsCorrectDescriptor(t *testing.T) {
	adapter := NewOpenClawAdapter("http://unused.example.com")
	desc, err := adapter.DescribeNode(context.Background())
	if err != nil {
		t.Fatalf("DescribeNode returned error: %v", err)
	}
	if desc.ExternalNodeID != "openclaw" {
		t.Errorf("ExternalNodeID = %q, want %q", desc.ExternalNodeID, "openclaw")
	}
	if desc.NodeKind != "agent" {
		t.Errorf("NodeKind = %q, want %q", desc.NodeKind, "agent")
	}
	if desc.DisplayName != "OpenClaw Agent" {
		t.Errorf("DisplayName = %q, want %q", desc.DisplayName, "OpenClaw Agent")
	}
	if desc.CapabilityProfile.CapabilityID != "openclaw-execution" {
		t.Errorf("CapabilityID = %q, want %q", desc.CapabilityProfile.CapabilityID, "openclaw-execution")
	}
	if desc.CapabilityProfile.CapabilityKind != "execution" {
		t.Errorf("CapabilityKind = %q, want %q", desc.CapabilityProfile.CapabilityKind, "execution")
	}
}

func TestOpenClawAdapterDescriptorIncludesAgents(t *testing.T) {
	adapter := NewOpenClawAdapter("http://localhost:9001")
	descriptor, err := adapter.DescribeNode(context.Background())
	if err != nil {
		t.Fatalf("DescribeNode failed: %v", err)
	}
	if len(descriptor.Agents) != 1 {
		t.Fatalf("expected 1 agent, got %d", len(descriptor.Agents))
	}
	if descriptor.Agents[0].AgentID != "code-reviewer" {
		t.Fatalf("expected code-reviewer agent, got %q", descriptor.Agents[0].AgentID)
	}
	if len(descriptor.Agents[0].DepartmentScope) == 0 {
		t.Fatal("expected non-empty DepartmentScope")
	}
	if !descriptor.Agents[0].Targetable {
		t.Fatal("expected Targetable=true")
	}
}

// --- OpenClawAdapter: GetDynamicState ---

func TestOpenClawAdapterGetDynamicStateReturnsAvailableWhenHealthy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter := NewOpenClawAdapter(server.URL)
	state, err := adapter.GetDynamicState(context.Background())
	if err != nil {
		t.Fatalf("GetDynamicState returned error: %v", err)
	}
	if state.Availability != "available" {
		t.Errorf("Availability = %q, want %q", state.Availability, "available")
	}
	if state.HealthHint != "healthy" {
		t.Errorf("HealthHint = %q, want %q", state.HealthHint, "healthy")
	}
	if _, parseErr := time.Parse(time.RFC3339, state.LastSeenAt); parseErr != nil {
		t.Errorf("LastSeenAt = %q is not valid RFC3339: %v", state.LastSeenAt, parseErr)
	}
}

func TestOpenClawAdapterGetDynamicStateReturnsUnavailableWhenUnhealthy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	adapter := NewOpenClawAdapter(server.URL)
	state, err := adapter.GetDynamicState(context.Background())
	if err != nil {
		t.Fatalf("GetDynamicState returned error: %v", err)
	}
	if state.Availability != "unavailable" {
		t.Errorf("Availability = %q, want %q", state.Availability, "unavailable")
	}
}

// --- OpenClawAdapter: SubmitHandoff ---

func TestOpenClawAdapterSubmitHandoffPostsToHandoffEndpoint(t *testing.T) {
	var receivedMethod string
	var receivedPath string
	var receivedBody map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedMethod = r.Method
		receivedPath = r.URL.Path
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %q, want %q", r.Header.Get("Content-Type"), "application/json")
		}
		if err := json.NewDecoder(r.Body).Decode(&receivedBody); err != nil {
			t.Fatalf("failed to decode body: %v", err)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	adapter := NewOpenClawAdapter(server.URL)
	payload := HandoffPayload{
		"task_id":   "handoff-x",
		"target_id": "node-c",
	}
	receipt, err := adapter.SubmitHandoff(context.Background(), payload)
	if err != nil {
		t.Fatalf("SubmitHandoff returned error: %v", err)
	}
	if receivedMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", receivedMethod, http.MethodPost)
	}
	if receivedPath != "/handoff" {
		t.Errorf("path = %q, want %q", receivedPath, "/handoff")
	}
	if receivedBody["agentId"] != "runtime" {
		t.Errorf("agentId = %v, want %q", receivedBody["agentId"], "runtime")
	}
	if !receipt.Accepted {
		t.Error("expected receipt to be accepted on 202")
	}
}

func TestOpenClawAdapterSubmitHandoffRejectsNon202Status(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter := NewOpenClawAdapter(server.URL)
	receipt, err := adapter.SubmitHandoff(context.Background(), HandoffPayload{"task_id": "h-1"})
	if err != nil {
		t.Fatalf("SubmitHandoff returned error: %v", err)
	}
	if receipt.Accepted {
		t.Error("expected receipt to be rejected on non-202 status")
	}
}

func TestOpenClawAdapterSubmitHandoffReturnsErrorOnConnectionFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	server.Close()

	adapter := NewOpenClawAdapter(server.URL)
	_, err := adapter.SubmitHandoff(context.Background(), HandoffPayload{"task_id": "h-1"})
	if err == nil {
		t.Fatal("expected error on connection failure, got nil")
	}
}

// --- OpenClawAdapter: CancelTask ---

func TestOpenClawAdapterCancelTaskDeletesCorrectEndpoint(t *testing.T) {
	var receivedMethod string
	var receivedPath string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedMethod = r.Method
		receivedPath = r.URL.Path
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	adapter := NewOpenClawAdapter(server.URL)
	result, err := adapter.CancelTask(context.Background(), "task-99")
	if err != nil {
		t.Fatalf("CancelTask returned error: %v", err)
	}
	if receivedMethod != http.MethodDelete {
		t.Errorf("method = %q, want %q", receivedMethod, http.MethodDelete)
	}
	if receivedPath != "/hooks/task-99" {
		t.Errorf("path = %q, want %q", receivedPath, "/hooks/task-99")
	}
	if !result.Accepted {
		t.Error("expected result to be accepted on 202")
	}
}

func TestOpenClawAdapterCancelTaskAccepts200And202(t *testing.T) {
	cases := []struct {
		name       string
		statusCode int
		accepted   bool
	}{
		{"202 Accepted", http.StatusAccepted, true},
		{"200 OK", http.StatusOK, true},
		{"404 Not Found", http.StatusNotFound, false},
		{"500 Internal Server Error", http.StatusInternalServerError, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.statusCode)
			}))
			defer server.Close()

			adapter := NewOpenClawAdapter(server.URL)
			result, err := adapter.CancelTask(context.Background(), "task-1")
			if err != nil {
				t.Fatalf("CancelTask returned error: %v", err)
			}
			if result.Accepted != tc.accepted {
				t.Errorf("Accepted = %v for status %d, want %v", result.Accepted, tc.statusCode, tc.accepted)
			}
		})
	}
}

func TestOpenClawAdapterCancelTaskReturnsErrorOnConnectionFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	server.Close()

	adapter := NewOpenClawAdapter(server.URL)
	_, err := adapter.CancelTask(context.Background(), "task-1")
	if err == nil {
		t.Fatal("expected error on connection failure, got nil")
	}
}

// --- OpenClawAdapter: SubscribeEvents ---

func TestOpenClawAdapterSubscribeEventsReturnsClosedChannel(t *testing.T) {
	adapter := NewOpenClawAdapter("http://unused.example.com")
	ch, err := adapter.SubscribeEvents(context.Background(), SubscriptionConfig{Mode: "poll"})
	if err != nil {
		t.Fatalf("SubscribeEvents returned error: %v", err)
	}
	msg, ok := <-ch
	if ok {
		t.Errorf("expected closed channel, but received message: %v", msg)
	}
}

// --- HermesBridgeAdapter ---

func TestHermesBridgeAdapterDescribeNodeReturnsCorrectDescriptor(t *testing.T) {
	adapter := NewHermesBridgeAdapter("http://unused.example.com")
	desc, err := adapter.DescribeNode(context.Background())
	if err != nil {
		t.Fatalf("DescribeNode returned error: %v", err)
	}
	if desc.ExternalNodeID != "hermes-bridge" {
		t.Errorf("ExternalNodeID = %q, want %q", desc.ExternalNodeID, "hermes-bridge")
	}
	if desc.NodeKind != "bridge" {
		t.Errorf("NodeKind = %q, want %q", desc.NodeKind, "bridge")
	}
	if desc.CapabilityProfile.CapabilityKind != "execution" {
		t.Errorf("CapabilityKind = %q, want %q", desc.CapabilityProfile.CapabilityKind, "execution")
	}
}

func TestHermesBridgeAdapterProbeHealthReturnsHealthyOn200(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			t.Errorf("expected /health, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter := NewHermesBridgeAdapter(server.URL)
	result, err := adapter.ProbeHealth(context.Background())
	if err != nil {
		t.Fatalf("ProbeHealth returned error: %v", err)
	}
	if result.HealthState != "healthy" {
		t.Errorf("HealthState = %q, want %q", result.HealthState, "healthy")
	}
}

func TestHermesBridgeAdapterProbeHealthReturnsUnhealthyOnNon200(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	adapter := NewHermesBridgeAdapter(server.URL)
	result, err := adapter.ProbeHealth(context.Background())
	if err != nil {
		t.Fatalf("ProbeHealth returned error: %v", err)
	}
	if result.HealthState != "unhealthy" {
		t.Errorf("HealthState = %q, want %q", result.HealthState, "unhealthy")
	}
}

func TestHermesBridgeAdapterProbeHealthReturnsUnavailableOnConnectionFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	server.Close()

	adapter := NewHermesBridgeAdapter(server.URL)
	result, err := adapter.ProbeHealth(context.Background())
	if err != nil {
		t.Fatalf("ProbeHealth returned error: %v", err)
	}
	if result.HealthState != "unavailable" {
		t.Errorf("HealthState = %q, want %q", result.HealthState, "unavailable")
	}
	if result.Message != "connection failed" {
		t.Errorf("Message = %q, want %q", result.Message, "connection failed")
	}
}

func TestHermesBridgeAdapterGetDynamicStateReturnsAvailableWhenHealthy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter := NewHermesBridgeAdapter(server.URL)
	state, err := adapter.GetDynamicState(context.Background())
	if err != nil {
		t.Fatalf("GetDynamicState returned error: %v", err)
	}
	if state.Availability != "available" {
		t.Errorf("Availability = %q, want %q", state.Availability, "available")
	}
	if state.HealthHint != "healthy" {
		t.Errorf("HealthHint = %q, want %q", state.HealthHint, "healthy")
	}
}

func TestHermesBridgeAdapterSubmitTaskPostsToBridgeTasksEndpoint(t *testing.T) {
	var receivedMethod string
	var receivedPath string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedMethod = r.Method
		receivedPath = r.URL.Path
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	adapter := NewHermesBridgeAdapter(server.URL)
	receipt, err := adapter.SubmitTask(context.Background(), TaskPayload{"task_id": "bt-1"})
	if err != nil {
		t.Fatalf("SubmitTask returned error: %v", err)
	}
	if receivedMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", receivedMethod, http.MethodPost)
	}
	if receivedPath != "/bridge/tasks" {
		t.Errorf("path = %q, want %q", receivedPath, "/bridge/tasks")
	}
	if !receipt.Accepted {
		t.Error("expected receipt to be accepted on 202")
	}
}

func TestHermesBridgeAdapterSubmitHandoffPostsToBridgeTasksEndpoint(t *testing.T) {
	var receivedPath string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedPath = r.URL.Path
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	adapter := NewHermesBridgeAdapter(server.URL)
	receipt, err := adapter.SubmitHandoff(context.Background(), HandoffPayload{"task_id": "bh-1"})
	if err != nil {
		t.Fatalf("SubmitHandoff returned error: %v", err)
	}
	if receivedPath != "/bridge/tasks" {
		t.Errorf("path = %q, want %q", receivedPath, "/bridge/tasks")
	}
	if !receipt.Accepted {
		t.Error("expected receipt to be accepted on 202")
	}
}

func TestHermesBridgeAdapterCancelTaskPostsToCancelEndpoint(t *testing.T) {
	var receivedMethod string
	var receivedPath string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedMethod = r.Method
		receivedPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter := NewHermesBridgeAdapter(server.URL)
	result, err := adapter.CancelTask(context.Background(), "bt-1")
	if err != nil {
		t.Fatalf("CancelTask returned error: %v", err)
	}
	if receivedMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", receivedMethod, http.MethodPost)
	}
	if receivedPath != "/bridge/tasks/bt-1/cancel" {
		t.Errorf("path = %q, want %q", receivedPath, "/bridge/tasks/bt-1/cancel")
	}
	if !result.Accepted {
		t.Error("expected result to be accepted on 200")
	}
}

func TestHermesBridgeAdapterCancelTaskRejectsNon200Non202(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
	}))
	defer server.Close()

	adapter := NewHermesBridgeAdapter(server.URL)
	result, err := adapter.CancelTask(context.Background(), "bt-1")
	if err != nil {
		t.Fatalf("CancelTask returned error: %v", err)
	}
	if result.Accepted {
		t.Error("expected result to be rejected on 409")
	}
}

func TestHermesBridgeAdapterSubscribeEventsReturnsClosedChannel(t *testing.T) {
	adapter := NewHermesBridgeAdapter("http://unused.example.com")
	ch, err := adapter.SubscribeEvents(context.Background(), SubscriptionConfig{Mode: "poll"})
	if err != nil {
		t.Fatalf("SubscribeEvents returned error: %v", err)
	}
	msg, ok := <-ch
	if ok {
		t.Errorf("expected closed channel, but received message: %v", msg)
	}
}
