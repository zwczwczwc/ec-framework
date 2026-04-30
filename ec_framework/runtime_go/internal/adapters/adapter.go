package adapters

import (
	"context"

	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
)

type Adapter interface {
	DescribeNode(ctx context.Context) (NodeDescriptorView, error)
	GetDynamicState(ctx context.Context) (NodeDynamicStateView, error)
	SubmitTask(ctx context.Context, payload TaskPayload) (TaskSubmissionReceipt, error)
	SubmitHandoff(ctx context.Context, payload HandoffPayload) (HandoffSubmissionReceipt, error)
	CancelTask(ctx context.Context, taskID string) (TaskCancelResult, error)
	ProbeHealth(ctx context.Context) (HealthProbeResult, error)
	SubscribeEvents(ctx context.Context, config SubscriptionConfig) (<-chan map[string]any, error)
}

type AgentInfo struct {
	AgentID         string   `json:"agent_id"`
	DisplayName     string   `json:"display_name"`
	Description     string   `json:"description,omitempty"`
	DepartmentScope []string `json:"department_scope,omitempty"`
	Capabilities    []string `json:"capabilities,omitempty"`
	Targetable      bool     `json:"targetable"`
}

type NodeDescriptorView struct {
	ExternalNodeID    string                          `json:"external_node_id"`
	NodeKind          string                          `json:"node_kind"`
	DisplayName       string                          `json:"display_name"`
	CapabilityProfile contractsnode.CapabilityProfile `json:"capability_profile"`
	CompanyScope      string                          `json:"company_scope"`
	Agents            []AgentInfo                     `json:"agents,omitempty"`
	AdapterMetadata   map[string]any                  `json:"adapter_metadata,omitempty"`
}

type NodeDynamicStateView struct {
	Availability    string   `json:"availability"`
	LoadHint        string   `json:"load_hint,omitempty"`
	LastSeenAt      string   `json:"last_seen_at,omitempty"`
	HealthHint      string   `json:"health_hint,omitempty"`
	RuntimeWarnings []string `json:"runtime_warnings,omitempty"`
}

type TaskPayload map[string]any

type HandoffPayload map[string]any

type TaskSubmissionReceipt struct {
	Accepted          bool   `json:"accepted"`
	ExternalReferenceID string `json:"external_reference_id,omitempty"`
	AcceptedAt        string `json:"accepted_at,omitempty"`
	ExecutionMode     string `json:"execution_mode,omitempty"`
	Message           string `json:"message,omitempty"`
}

type HandoffSubmissionReceipt = TaskSubmissionReceipt

type TaskCancelResult struct {
	Accepted bool   `json:"accepted"`
	Message  string `json:"message,omitempty"`
}

type HealthProbeResult struct {
	HealthState string `json:"health_state"`
	Message     string `json:"message,omitempty"`
}

type SubscriptionConfig struct {
	Mode string `json:"mode"`
}
