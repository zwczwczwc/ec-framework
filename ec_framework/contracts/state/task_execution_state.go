package state

type TaskExecutionState string

const (
	TaskStateCreated       TaskExecutionState = "created"
	TaskStateInProgress    TaskExecutionState = "in-progress"
	TaskStateInputRequired TaskExecutionState = "input-required"
	TaskStateCompleted     TaskExecutionState = "completed"
	TaskStateCancelled     TaskExecutionState = "cancelled"
	TaskStateFailed        TaskExecutionState = "failed"
)

var taskExecutionTransitions = map[TaskExecutionState]map[TaskExecutionState]bool{
	TaskStateCreated: {
		TaskStateInProgress: true,
		TaskStateCancelled:  true,
		TaskStateFailed:     true,
	},
	TaskStateInProgress: {
		TaskStateInputRequired: true,
		TaskStateCompleted:     true,
		TaskStateCancelled:     true,
		TaskStateFailed:        true,
	},
	TaskStateInputRequired: {
		TaskStateInProgress: true,
		TaskStateCancelled:  true,
		TaskStateFailed:     true,
	},
	TaskStateCompleted: {},
	TaskStateCancelled: {},
	TaskStateFailed:    {},
}

func (s TaskExecutionState) String() string {
	return string(s)
}

func (s TaskExecutionState) CanTransitionTo(next TaskExecutionState) bool {
	allowed, ok := taskExecutionTransitions[s]
	if !ok {
		return false
	}
	return allowed[next]
}
