package node

type NodeHealthState string

const (
	NodeHealthHealthy     NodeHealthState = "healthy"
	NodeHealthDegraded    NodeHealthState = "degraded"
	NodeHealthUnavailable NodeHealthState = "unavailable"
	NodeHealthIsolated    NodeHealthState = "isolated"
	NodeHealthUnknown     NodeHealthState = "unknown"
)

func (s NodeHealthState) String() string {
	return string(s)
}

var nodeHealthTransitions = map[NodeHealthState]map[NodeHealthState]bool{
	NodeHealthHealthy: {
		NodeHealthDegraded:    true,
		NodeHealthUnavailable: true,
		NodeHealthIsolated:    true,
	},
	NodeHealthDegraded: {
		NodeHealthHealthy:     true,
		NodeHealthUnavailable: true,
		NodeHealthIsolated:    true,
	},
	NodeHealthUnavailable: {
		NodeHealthHealthy:  true,
		NodeHealthDegraded: true,
		NodeHealthIsolated: true,
	},
	NodeHealthIsolated: {
		NodeHealthHealthy:     true,
		NodeHealthDegraded:    true,
		NodeHealthUnavailable: true,
	},
	NodeHealthUnknown: {
		NodeHealthHealthy:     true,
		NodeHealthDegraded:    true,
		NodeHealthUnavailable: true,
		NodeHealthIsolated:    true,
	},
}

func (s NodeHealthState) CanTransitionTo(next NodeHealthState) bool {
	allowed, ok := nodeHealthTransitions[s]
	if !ok {
		return false
	}
	return allowed[next]
}
