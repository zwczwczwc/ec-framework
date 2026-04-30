package handoff

type HandoffState string

const (
	HandoffStateCreated    HandoffState = "created"
	HandoffStateSubmitted  HandoffState = "submitted"
	HandoffStateAccepted   HandoffState = "accepted"
	HandoffStateInProgress HandoffState = "in-progress"
	HandoffStateCompleted  HandoffState = "completed"
	HandoffStateRejected   HandoffState = "rejected"
	HandoffStateCancelled  HandoffState = "cancelled"
	HandoffStateFailed     HandoffState = "failed"
)

var handoffTransitions = map[HandoffState]map[HandoffState]bool{
	HandoffStateCreated: {
		HandoffStateSubmitted: true,
		HandoffStateFailed:    true,
	},
	HandoffStateSubmitted: {
		HandoffStateAccepted: true,
		HandoffStateRejected: true,
		HandoffStateFailed:   true,
	},
	HandoffStateAccepted: {
		HandoffStateInProgress: true,
		HandoffStateFailed:     true,
	},
	HandoffStateInProgress: {
		HandoffStateCompleted: true,
		HandoffStateFailed:    true,
		HandoffStateCancelled: true,
	},
	HandoffStateCompleted: {},
	HandoffStateRejected:  {},
	HandoffStateCancelled: {},
	HandoffStateFailed:    {},
}

func (s HandoffState) String() string {
	return string(s)
}

func (s HandoffState) CanTransitionTo(next HandoffState) bool {
	allowed, ok := handoffTransitions[s]
	if !ok {
		return false
	}
	return allowed[next]
}
