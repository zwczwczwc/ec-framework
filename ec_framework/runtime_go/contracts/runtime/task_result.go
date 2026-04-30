package runtime

type TaskResult struct {
	ResultType     string         `json:"result_type"`
	Summary        string         `json:"summary"`
	Outputs        []map[string]any `json:"outputs,omitempty"`
	ErrorInfo      map[string]any `json:"error_info,omitempty"`
	PartialOutputs []map[string]any `json:"partial_outputs,omitempty"`
}
