package node

import "testing"

func TestNodeLifecycleStateValidTransitions(t *testing.T) {
	cases := []struct {
		from NodeLifecycleState
		to   NodeLifecycleState
		want bool
	}{
		{NodeLifecycleRegistered, NodeLifecycleJoining, true},
		{NodeLifecycleRegistered, NodeLifecycleRetired, true},
		{NodeLifecycleJoining, NodeLifecycleActive, true},
		{NodeLifecycleJoining, NodeLifecycleDraining, true},
		{NodeLifecycleActive, NodeLifecycleDraining, true},
		{NodeLifecycleActive, NodeLifecycleReplaced, true},
		{NodeLifecycleDraining, NodeLifecycleLeaving, true},
		{NodeLifecycleLeaving, NodeLifecycleLeft, true},
		{NodeLifecycleLeft, NodeLifecycleActive, false},
		{NodeLifecycleRetired, NodeLifecycleActive, false},
	}

	for _, tc := range cases {
		if got := tc.from.CanTransitionTo(tc.to); got != tc.want {
			t.Fatalf("transition %q -> %q = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}
