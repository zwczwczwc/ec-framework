package handoff

import "testing"

func TestHandoffStateValidTransitions(t *testing.T) {
	cases := []struct {
		from HandoffState
		to   HandoffState
		want bool
	}{
		{HandoffStateCreated, HandoffStateSubmitted, true},
		{HandoffStateCreated, HandoffStateFailed, true},
		{HandoffStateSubmitted, HandoffStateAccepted, true},
		{HandoffStateSubmitted, HandoffStateRejected, true},
		{HandoffStateAccepted, HandoffStateInProgress, true},
		{HandoffStateInProgress, HandoffStateCompleted, true},
		{HandoffStateInProgress, HandoffStateCancelled, true},
		{HandoffStateCompleted, HandoffStateSubmitted, false},
	}

	for _, tc := range cases {
		if got := tc.from.CanTransitionTo(tc.to); got != tc.want {
			t.Fatalf("transition %q -> %q = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}
