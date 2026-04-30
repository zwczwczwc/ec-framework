package events

const (
	EventTaskAccepted                  = "task_accepted"
	EventTaskDispatched                = "task_dispatched"
	EventTaskSupplementalInputReceived = "task_supplemental_input_received"
	EventPartialOutput                 = "partial_output"
	EventInputRequired                 = "input_required"
	EventTaskCompleted                 = "task_completed"
	EventTaskFailed                    = "task_failed"
	EventTaskCancelled                 = "task_cancelled"
	EventHealthChanged                 = "health_changed"

	// Handoff events
	EventHandoffSubmitted = "handoff_submitted"
	EventHandoffAccepted  = "handoff_accepted"
	EventHandoffRejected  = "handoff_rejected"
	EventHandoffCompleted = "handoff_completed"

	// Node lifecycle events
	EventNodeJoined   = "node_joined"
	EventNodeLeft     = "node_left"
	EventNodeDraining = "node_draining"
	EventNodeReplaced = "node_replaced"
	EventNodeRetired  = "node_retired"

	// Node health events
	EventNodeHealthChanged = "node_health_changed"
)
