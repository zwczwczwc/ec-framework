package ingress

import "time"

type IngressRequest struct {
	RequestID         string            `json:"request_id"`
	TraceID           string            `json:"trace_id"`
	SourceType        string            `json:"source_type"`
	SourceIdentity    string            `json:"source_identity"`
	SubmittedAt       time.Time         `json:"submitted_at"`
	Payload           map[string]any    `json:"payload"`
	Context           map[string]any    `json:"context,omitempty"`
	Constraints       map[string]string `json:"constraints,omitempty"`
	IntentKind        string            `json:"intent_kind"`
	GovernanceContext map[string]any    `json:"governance_context,omitempty"`
}
