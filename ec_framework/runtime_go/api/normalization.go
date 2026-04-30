package api

import (
	"crypto/rand"
	"fmt"
	"time"

	contractsingress "ec-framework/ec_framework/runtime_go/contracts/ingress"
	contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"
	contractsstate "ec-framework/ec_framework/runtime_go/contracts/state"
)

func generateTaskID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("task-%x", b)
}

func newEventID(now time.Time) string {
	return fmt.Sprintf("event-%d", now.UTC().UnixNano())
}

func buildTaskFromIngress(request contractsingress.IngressRequest) contractsruntime.RuntimeTask {
	now := time.Now().UTC()
	taskID := generateTaskID()
	goal := fmt.Sprintf("handle %s ingress", request.IntentKind)
	sourceSummary := fmt.Sprintf("%s source", request.SourceType)

	normalizedInputPayload := map[string]any{
		"original_payload": request.Payload,
	}
	if request.Context != nil {
		if contextPayload, ok := request.Context["normalized_input_payload"].(map[string]any); ok {
			normalizedInputPayload = contextPayload
		}
		if text, ok := normalizedInputPayload["text"]; !ok || text == nil {
			if payloadText, ok := request.Payload["text"]; ok {
				normalizedInputPayload["text"] = payloadText
			}
		}
		if _, ok := normalizedInputPayload["original_payload"]; !ok {
			normalizedInputPayload["original_payload"] = request.Payload
		}
	}
	if contextGoal, ok := request.Context["goal"].(string); ok && contextGoal != "" {
		goal = contextGoal
	}
	if contextSourceSummary, ok := request.Context["source_summary"].(string); ok && contextSourceSummary != "" {
		sourceSummary = contextSourceSummary
	}

	task := contractsruntime.RuntimeTask{
		TaskID:          taskID,
		TraceID:         request.TraceID,
		OriginRequestID: request.RequestID,
		TaskType:        request.IntentKind,
		TaskContext: contractsruntime.TaskContext{
			Goal:          goal,
			InputPayload:  normalizedInputPayload,
			SourceSummary: sourceSummary,
			Constraints:   request.Constraints,
		},
		Constraints:  request.Constraints,
		CurrentState: contractsstate.TaskStateCreated.String(),
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	return task
}
