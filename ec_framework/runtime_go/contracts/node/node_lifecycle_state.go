package node

type NodeLifecycleState string

const (
	NodeLifecycleRegistered NodeLifecycleState = "registered"
	NodeLifecycleJoining    NodeLifecycleState = "joining"
	NodeLifecycleActive     NodeLifecycleState = "active"
	NodeLifecycleDraining   NodeLifecycleState = "draining"
	NodeLifecycleLeaving    NodeLifecycleState = "leaving"
	NodeLifecycleLeft       NodeLifecycleState = "left"
	NodeLifecycleReplaced   NodeLifecycleState = "replaced"
	NodeLifecycleRetired    NodeLifecycleState = "retired"
)

var nodeLifecycleTransitions = map[NodeLifecycleState]map[NodeLifecycleState]bool{
	NodeLifecycleRegistered: {
		NodeLifecycleJoining: true,
		NodeLifecycleRetired: true,
	},
	NodeLifecycleJoining: {
		NodeLifecycleActive:   true,
		NodeLifecycleDraining: true,
		NodeLifecycleRetired:  true,
	},
	NodeLifecycleActive: {
		NodeLifecycleDraining: true,
		NodeLifecycleReplaced: true,
		NodeLifecycleRetired:  true,
	},
	NodeLifecycleDraining: {
		NodeLifecycleLeaving:  true,
		NodeLifecycleReplaced: true,
		NodeLifecycleRetired:  true,
	},
	NodeLifecycleLeaving: {
		NodeLifecycleLeft: true,
	},
	NodeLifecycleLeft:     {},
	NodeLifecycleReplaced: {},
	NodeLifecycleRetired:  {},
}

func (s NodeLifecycleState) String() string {
	return string(s)
}

func (s NodeLifecycleState) CanTransitionTo(next NodeLifecycleState) bool {
	allowed, ok := nodeLifecycleTransitions[s]
	if !ok {
		return false
	}
	return allowed[next]
}
