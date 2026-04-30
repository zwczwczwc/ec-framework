package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
)

// HermesBridgeAdapter bridges the Hermes Agent and OpenClaw nodes via HTTP.
// It acts as a gateway that translates federation requests into OpenClaw
// subprocess invocations through the bridge's HTTP API.
type HermesBridgeAdapter struct {
	bridgeURL  string
	client     *http.Client
	descriptor NodeDescriptorView
}

func NewHermesBridgeAdapter(bridgeURL string) *HermesBridgeAdapter {
	return &HermesBridgeAdapter{
		bridgeURL: bridgeURL,
		client:    &http.Client{Timeout: 30 * time.Second},
		descriptor: NodeDescriptorView{
			ExternalNodeID: "hermes-bridge",
			NodeKind:       "bridge",
			DisplayName:    "Hermes Bridge",
			CapabilityProfile: contractsnode.CapabilityProfile{
				CapabilityID:   "hermes-bridge-routing",
				CapabilityKind: "execution",
			},
			Agents: []AgentInfo{
				{
					AgentID:         "bridge-router",
					DisplayName:     "Bridge Router",
					DepartmentScope: []string{"routing"},
					Capabilities:    []string{"task-routing", "handoff-forwarding"},
					Targetable:      true,
				},
			},
		},
	}
}

func (a *HermesBridgeAdapter) DescribeNode(context.Context) (NodeDescriptorView, error) {
	return a.descriptor, nil
}

func (a *HermesBridgeAdapter) GetDynamicState(ctx context.Context) (NodeDynamicStateView, error) {
	result, err := a.ProbeHealth(ctx)
	if err != nil {
		return NodeDynamicStateView{}, fmt.Errorf("probe health for dynamic state: %w", err)
	}
	availability := "available"
	if result.HealthState != "healthy" {
		availability = "unavailable"
	}
	return NodeDynamicStateView{
		Availability: availability,
		HealthHint:   result.HealthState,
		LastSeenAt:   time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func (a *HermesBridgeAdapter) SubmitTask(ctx context.Context, payload TaskPayload) (TaskSubmissionReceipt, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return TaskSubmissionReceipt{}, fmt.Errorf("marshal task payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.bridgeURL+"/bridge/tasks", bytes.NewReader(body))
	if err != nil {
		return TaskSubmissionReceipt{}, fmt.Errorf("create task request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := a.client.Do(req)
	if err != nil {
		return TaskSubmissionReceipt{}, fmt.Errorf("submit task to bridge: %w", err)
	}
	defer res.Body.Close()
	return TaskSubmissionReceipt{Accepted: res.StatusCode == http.StatusAccepted}, nil
}

func (a *HermesBridgeAdapter) SubmitHandoff(ctx context.Context, payload HandoffPayload) (HandoffSubmissionReceipt, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return HandoffSubmissionReceipt{}, fmt.Errorf("marshal handoff payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.bridgeURL+"/bridge/tasks", bytes.NewReader(body))
	if err != nil {
		return HandoffSubmissionReceipt{}, fmt.Errorf("create handoff request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := a.client.Do(req)
	if err != nil {
		return HandoffSubmissionReceipt{}, fmt.Errorf("submit handoff to bridge: %w", err)
	}
	defer res.Body.Close()
	return HandoffSubmissionReceipt{Accepted: res.StatusCode == http.StatusAccepted}, nil
}

func (a *HermesBridgeAdapter) CancelTask(ctx context.Context, taskID string) (TaskCancelResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.bridgeURL+"/bridge/tasks/"+taskID+"/cancel", nil)
	if err != nil {
		return TaskCancelResult{}, fmt.Errorf("create cancel request: %w", err)
	}
	res, err := a.client.Do(req)
	if err != nil {
		return TaskCancelResult{}, fmt.Errorf("cancel task via bridge: %w", err)
	}
	defer res.Body.Close()
	accepted := res.StatusCode == http.StatusOK || res.StatusCode == http.StatusAccepted
	return TaskCancelResult{Accepted: accepted}, nil
}

func (a *HermesBridgeAdapter) ProbeHealth(ctx context.Context) (HealthProbeResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.bridgeURL+"/health", nil)
	if err != nil {
		return HealthProbeResult{}, fmt.Errorf("create health probe: %w", err)
	}
	res, err := a.client.Do(req)
	if err != nil {
		return HealthProbeResult{HealthState: "unavailable", Message: "connection failed"}, nil
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return HealthProbeResult{HealthState: "unhealthy"}, nil
	}
	return HealthProbeResult{HealthState: "healthy"}, nil
}

func (a *HermesBridgeAdapter) SubscribeEvents(ctx context.Context, _ SubscriptionConfig) (<-chan map[string]any, error) {
	ch := make(chan map[string]any)
	close(ch)
	return ch, nil
}
