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

type HermesWebhookAdapter struct {
	baseURL       string
	webhookSecret string
	client        *http.Client
	descriptor    NodeDescriptorView
}

func NewHermesWebhookAdapter(baseURL string) *HermesWebhookAdapter {
	return NewHermesWebhookAdapterWithSecret(baseURL, "")
}

func NewHermesWebhookAdapterWithSecret(baseURL, secret string) *HermesWebhookAdapter {
	return &HermesWebhookAdapter{
		baseURL:       baseURL,
		webhookSecret: secret,
		client:        &http.Client{Timeout: 30 * time.Second},
		descriptor: NodeDescriptorView{
			ExternalNodeID: "hermes",
			NodeKind:       "agent",
			DisplayName:    "Hermes Agent",
			CapabilityProfile: contractsnode.CapabilityProfile{
				CapabilityID:   "hermes-conversation",
				CapabilityKind: "conversation",
			},
			Agents: []AgentInfo{{
				AgentID:         "hermes-default",
				DisplayName:     "Hermes Default",
				Description:     "Primary high-capability coordinator",
				DepartmentScope: []string{"conversation", "coordination"},
				Capabilities:    []string{"conversation", "coordination"},
				Targetable:      true,
			}},
		},
	}
}

func (a *HermesWebhookAdapter) DescribeNode(context.Context) (NodeDescriptorView, error) {
	return a.descriptor, nil
}

func (a *HermesWebhookAdapter) GetDynamicState(ctx context.Context) (NodeDynamicStateView, error) {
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

func (a *HermesWebhookAdapter) SubmitTask(ctx context.Context, payload TaskPayload) (TaskSubmissionReceipt, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return TaskSubmissionReceipt{}, fmt.Errorf("marshal task payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL, bytes.NewReader(body))
	if err != nil {
		return TaskSubmissionReceipt{}, fmt.Errorf("create task request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if a.webhookSecret != "" {
		req.Header.Set("X-Gitlab-Token", a.webhookSecret)
	}
	res, err := a.client.Do(req)
	if err != nil {
		return TaskSubmissionReceipt{}, fmt.Errorf("submit task: %w", err)
	}
	defer res.Body.Close()
	accepted := res.StatusCode == http.StatusAccepted || res.StatusCode == http.StatusOK
	return TaskSubmissionReceipt{Accepted: accepted}, nil
}

func (a *HermesWebhookAdapter) SubmitHandoff(ctx context.Context, payload HandoffPayload) (HandoffSubmissionReceipt, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return HandoffSubmissionReceipt{}, fmt.Errorf("marshal handoff payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/handoff", bytes.NewReader(body))
	if err != nil {
		return HandoffSubmissionReceipt{}, fmt.Errorf("create handoff request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := a.client.Do(req)
	if err != nil {
		return HandoffSubmissionReceipt{}, fmt.Errorf("submit handoff: %w", err)
	}
	defer res.Body.Close()
	return HandoffSubmissionReceipt{Accepted: res.StatusCode == http.StatusAccepted}, nil
}

func (a *HermesWebhookAdapter) CancelTask(ctx context.Context, taskID string) (TaskCancelResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, a.baseURL+"/tasks/"+taskID, nil)
	if err != nil {
		return TaskCancelResult{}, fmt.Errorf("create cancel request: %w", err)
	}
	res, err := a.client.Do(req)
	if err != nil {
		return TaskCancelResult{}, fmt.Errorf("cancel task: %w", err)
	}
	defer res.Body.Close()
	accepted := res.StatusCode == http.StatusAccepted || res.StatusCode == http.StatusOK
	return TaskCancelResult{Accepted: accepted}, nil
}

func (a *HermesWebhookAdapter) ProbeHealth(ctx context.Context) (HealthProbeResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+"/healthz", nil)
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

func (a *HermesWebhookAdapter) SubscribeEvents(ctx context.Context, _ SubscriptionConfig) (<-chan map[string]any, error) {
	ch := make(chan map[string]any)
	close(ch)
	return ch, nil
}
