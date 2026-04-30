package runtime

import "time"

type TaskEvent struct {
	EventID   string         `json:"event_id"`
	TraceID   string         `json:"trace_id"`
	TaskID    string         `json:"task_id"`
	HandoffID string         `json:"handoff_id,omitempty"`
	NodeID    string         `json:"node_id,omitempty"`
	EventType string         `json:"event_type"`
	EventTime time.Time      `json:"event_time"`
	Payload   map[string]any `json:"payload"`
	Actor     string         `json:"actor,omitempty"`
}
