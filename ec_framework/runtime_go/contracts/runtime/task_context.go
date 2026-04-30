package runtime

type TaskContext struct {
	Goal             string            `json:"goal"`
	InputPayload     map[string]any    `json:"input_payload"`
	SourceSummary    string            `json:"source_summary"`
	Constraints      map[string]string `json:"constraints,omitempty"`
	Attachments      []string          `json:"attachments,omitempty"`
	CompletedContext map[string]any    `json:"completed_context,omitempty"`
}
