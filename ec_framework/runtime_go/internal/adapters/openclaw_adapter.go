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

type OpenClawAdapter struct {
	baseURL    string
	hooksToken string
	client     *http.Client
	descriptor NodeDescriptorView
}

func NewOpenClawAdapter(baseURL string) *OpenClawAdapter {
	return NewOpenClawAdapterWithToken(baseURL, "")
}

func NewOpenClawAdapterWithToken(baseURL, token string) *OpenClawAdapter {
	return &OpenClawAdapter{
		baseURL:    baseURL,
		hooksToken: token,
		client:     &http.Client{Timeout: 30 * time.Second},
		descriptor: NodeDescriptorView{
			ExternalNodeID: "openclaw",
			NodeKind:       "agent",
			DisplayName:    "OpenClaw Agent",
			CapabilityProfile: contractsnode.CapabilityProfile{
				CapabilityID:   "openclaw-execution",
				CapabilityKind: "execution",
			},
			Agents: []AgentInfo{{
				AgentID:         "code-reviewer",
				DisplayName:     "Code Reviewer",
				Description:     "OpenClaw code review worker",
				DepartmentScope: []string{"code-review"},
				Capabilities:    []string{"code_review", "static_analysis"},
				Targetable:      true,
			}},
		},
	}
}

func (a *OpenClawAdapter) DescribeNode(context.Context) (NodeDescriptorView, error) {
	return a.descriptor, nil
}

func (a *OpenClawAdapter) GetDynamicState(ctx context.Context) (NodeDynamicStateView, error) {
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

func (a *OpenClawAdapter) SubmitTask(ctx context.Context, payload TaskPayload) (TaskSubmissionReceipt, error) {
	message, _ := payload["goal"].(string)
	if message == "" {
		if input, ok := payload["input"].(map[string]any); ok {
			if m, ok := input["message"].(string); ok {
				message = m
			}
		}
	}
	if message == "" {
		message = fmt.Sprintf("Task %v", payload["task_id"])
	}
	body, err := json.Marshal(map[string]any{
		"message":  message,
		"agentId":  "runtime",
		"wakeMode": "now",
	})
	if err != nil {
		return TaskSubmissionReceipt{}, fmt.Errorf("marshal task payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/hooks/agent", bytes.NewReader(body))
	if err != nil {
		return TaskSubmissionReceipt{}, fmt.Errorf("create task request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if a.hooksToken != "" {
		req.Header.Set("Authorization", "Bearer "+a.hooksToken)
	}
	res, err := a.client.Do(req)
	if err != nil {
		return TaskSubmissionReceipt{}, fmt.Errorf("submit task: %w", err)
	}
	defer res.Body.Close()
	accepted := res.StatusCode == http.StatusAccepted || res.StatusCode == http.StatusOK
	return TaskSubmissionReceipt{Accepted: accepted}, nil
}

func (a *OpenClawAdapter) SubmitHandoff(ctx context.Context, payload HandoffPayload) (HandoffSubmissionReceipt, error) {
	body, err := json.Marshal(map[string]any{
		"agentId": "runtime",
		"payload": payload,
	})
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

func (a *OpenClawAdapter) CancelTask(ctx context.Context, taskID string) (TaskCancelResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, a.baseURL+"/hooks/"+taskID, nil)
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

func (a *OpenClawAdapter) ProbeHealth(ctx context.Context) (HealthProbeResult, error) {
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

func (a *OpenClawAdapter) SubscribeEvents(ctx context.Context, _ SubscriptionConfig) (<-chan map[string]any, error) {
	ch := make(chan map[string]any)
	close(ch)
	return ch, nil
}
