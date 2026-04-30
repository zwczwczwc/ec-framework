package ingress

type IngressResultType string

const (
	IngressResultAccepted      IngressResultType = "accepted"
	IngressResultCompleted     IngressResultType = "completed"
	IngressResultInputRequired IngressResultType = "input-required"
	IngressResultRejected      IngressResultType = "rejected"
	IngressResultFailed        IngressResultType = "failed"
)

type IngressResult struct {
	Type    IngressResultType `json:"type"`
	TaskID  string            `json:"task_id,omitempty"`
	Message string            `json:"message,omitempty"`
}
