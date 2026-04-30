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

type NanobotAdapter struct {
	baseURL string
	token   string
	client  *http.Client
}

func NewNanobotAdapter(baseURL, token string) *NanobotAdapter {
	return &NanobotAdapter{
		baseURL: baseURL,
		token:   token,
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

func (a *NanobotAdapter) DescribeNode(context.Context) (NodeDescriptorView, error) {
	return NodeDescriptorView{
		ExternalNodeID: "nanobot",
		NodeKind:       "agent",
		DisplayName:    "nanobot",
		CapabilityProfile: contractsnode.CapabilityProfile{
			CapabilityID:   "nanobot-execution",
			CapabilityKind: "execution",
		},
		Agents: []AgentInfo{{
			AgentID:         "py-runner",
			DisplayName:     "Python Runner",
			Description:     "Single-process Python task execution",
			DepartmentScope: []string{"automation"},
			Capabilities:    []string{"python", "automation"},
			Targetable:      true,
		}},
	}, nil
}

func (a *NanobotAdapter) GetDynamicState(ctx context.Context) (NodeDynamicStateView, error) {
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

func (a *NanobotAdapter) SubmitTask(ctx context.Context, payload TaskPayload) (TaskSubmissionReceipt, error) {
	goal, _ := payload["goal"].(string)
	if goal == "" {
		goal = fmt.Sprintf("Task %v", payload["task_id"])
	}
	body, err := json.Marshal(map[string]any{
		"model":    "nanobot",
		"messages": []map[string]any{{"role": "user", "content": goal}},
	})
	if err != nil {
		return TaskSubmissionReceipt{}, fmt.Errorf("marshal task payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return TaskSubmissionReceipt{}, fmt.Errorf("create task request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if a.token != "" {
		req.Header.Set("Authorization", "Bearer "+a.token)
	}
	res, err := a.client.Do(req)
	if err != nil {
		return TaskSubmissionReceipt{}, fmt.Errorf("submit task: %w", err)
	}
	defer res.Body.Close()
	accepted := res.StatusCode == http.StatusOK || res.StatusCode == http.StatusAccepted
	return TaskSubmissionReceipt{Accepted: accepted}, nil
}

func (a *NanobotAdapter) SubmitHandoff(ctx context.Context, payload HandoffPayload) (HandoffSubmissionReceipt, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return HandoffSubmissionReceipt{}, fmt.Errorf("marshal handoff payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return HandoffSubmissionReceipt{}, fmt.Errorf("create handoff request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := a.client.Do(req)
	if err != nil {
		return HandoffSubmissionReceipt{}, fmt.Errorf("submit handoff: %w", err)
	}
	defer res.Body.Close()
	return HandoffSubmissionReceipt{Accepted: res.StatusCode == http.StatusOK}, nil
}

func (a *NanobotAdapter) CancelTask(ctx context.Context, taskID string) (TaskCancelResult, error) {
	return TaskCancelResult{Accepted: false, Message: "nanobot does not support cancel"}, nil
}

func (a *NanobotAdapter) ProbeHealth(ctx context.Context) (HealthProbeResult, error) {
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

func (a *NanobotAdapter) SubscribeEvents(ctx context.Context, _ SubscriptionConfig) (<-chan map[string]any, error) {
	ch := make(chan map[string]any)
	close(ch)
	return ch, nil
}
