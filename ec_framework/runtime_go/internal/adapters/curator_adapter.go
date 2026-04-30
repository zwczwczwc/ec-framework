// Deprecated: CuratorAdapter is a stub being replaced by the external Curator service in Phase 5.
// This adapter will be removed once the external Curator is verified.
// See docs/superpowers/specs/2026-04-29-phase5-universal-orchestration-design.md section 5.
package adapters

import (
	"context"
	"fmt"

	contractsnode "ec-framework/ec_framework/runtime_go/contracts/node"
)

// CuratorAdapter implements the Adapter interface for the Curator meta-member.
// Currently a stub for Phase 4.5 — full discovery and auto-adapt implementation
// is deferred to a future phase.
type CuratorAdapter struct {
	baseURL string
	token   string
}

func NewCuratorAdapter(baseURL, token string) *CuratorAdapter {
	return &CuratorAdapter{baseURL: baseURL, token: token}
}

func (c *CuratorAdapter) DescribeNode(ctx context.Context) (NodeDescriptorView, error) {
	return NodeDescriptorView{
		ExternalNodeID: "curator",
		NodeKind:       "meta-member",
		DisplayName:    "Curator",
		CapabilityProfile: contractsnode.CapabilityProfile{
			CapabilityID:    "curator",
			CapabilityKind:  "meta-member",
			ProtocolSupport: []string{"asset_discovery", "admission_review", "adapter_generation"},
		},
		Agents: []AgentInfo{
			{
				AgentID:         "curator-agent",
				DisplayName:     "Curator Agent",
				DepartmentScope: []string{"meta-ops"},
				Capabilities:    []string{"asset_discovery", "admission_review", "adapter_generation"},
				Targetable:      true,
			},
		},
	}, nil
}

func (c *CuratorAdapter) GetDynamicState(ctx context.Context) (NodeDynamicStateView, error) {
	return NodeDynamicStateView{
		Availability: "active",
	}, nil
}

func (c *CuratorAdapter) SubmitTask(ctx context.Context, payload TaskPayload) (TaskSubmissionReceipt, error) {
	return TaskSubmissionReceipt{
		Accepted: true,
		Message:  "Curator task submission stub (Phase 4.5 not yet implemented)",
	}, nil
}

func (c *CuratorAdapter) SubmitHandoff(ctx context.Context, payload HandoffPayload) (HandoffSubmissionReceipt, error) {
	return HandoffSubmissionReceipt{
		Accepted: true,
		Message:  "Curator handoff stub (Phase 4.5 not yet implemented)",
	}, nil
}

func (c *CuratorAdapter) CancelTask(ctx context.Context, taskID string) (TaskCancelResult, error) {
	return TaskCancelResult{
		Accepted: true,
		Message:  "Curator cancel stub (Phase 4.5 not yet implemented)",
	}, nil
}

func (c *CuratorAdapter) ProbeHealth(ctx context.Context) (HealthProbeResult, error) {
	return HealthProbeResult{
		HealthState: "healthy",
		Message:     "Curator healthy",
	}, nil
}

func (c *CuratorAdapter) SubscribeEvents(ctx context.Context, config SubscriptionConfig) (<-chan map[string]any, error) {
	return nil, fmt.Errorf("Curator event subscription not yet implemented (Phase 4.5)")
}
