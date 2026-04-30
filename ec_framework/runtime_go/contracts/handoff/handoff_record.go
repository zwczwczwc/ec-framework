package handoff

import "time"

type HandoffRecord struct {
	HandoffID              string         `json:"handoff_id"`
	ParentTaskID           string         `json:"parent_task_id"`
	ChildTaskID            string         `json:"child_task_id,omitempty"`
	SourceNodeID           string         `json:"source_node_id"`
	SourceAgentID          string         `json:"source_agent_id,omitempty"`
	TargetNodeID           string         `json:"target_node_id"`
	TargetAgentID          string         `json:"target_agent_id,omitempty"`
	HandoffPackage         map[string]any `json:"handoff_package"`
	HandoffState           string         `json:"handoff_state"`
	DownstreamExternalRef  string         `json:"downstream_external_ref,omitempty"`
	CreatedAt              time.Time      `json:"created_at"`
	CompletedAt            *time.Time     `json:"completed_at,omitempty"`
	ResultSummary          string         `json:"result_summary,omitempty"`
	TimeoutDetectedAt      *time.Time     `json:"timeout_detected_at,omitempty"`
	RecoveryAction         string         `json:"recovery_action,omitempty"`
}
