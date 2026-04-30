package api

import (
	"testing"

	contractsingress "ec-framework/ec_framework/runtime_go/contracts/ingress"
)

func TestBuildTaskFromIngressNormalizesGoalAndSourceSummary(t *testing.T) {
	request := contractsingress.IngressRequest{
		RequestID:      "req-1",
		TraceID:        "trace-1",
		SourceType:     "human",
		SourceIdentity: "user-1",
		Payload:        map[string]any{"text": "hello"},
		IntentKind:     "task",
		Context: map[string]any{
			"goal":           "handle task ingress",
			"source_summary": "human source",
			"normalized_input_payload": map[string]any{
				"text":             "hello",
				"original_payload": map[string]any{"text": "hello"},
			},
		},
	}

	task := buildTaskFromIngress(request)

	if task.TaskContext.Goal == "" {
		t.Fatalf("expected normalized goal to be populated")
	}
	if task.TaskContext.SourceSummary == request.SourceIdentity {
		t.Fatalf("expected source summary to differ from raw source identity")
	}
	if task.TaskContext.InputPayload["original_payload"] == nil {
		t.Fatalf("expected normalized input payload to preserve original payload explicitly")
	}
	if task.TaskContext.InputPayload["text"] != "hello" {
		t.Fatalf("expected normalized input payload to expose text")
	}
}
