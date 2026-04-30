package handoff

import (
	"fmt"
	"time"

	contractshandoff "ec-framework/ec_framework/runtime_go/contracts/handoff"
)

type BuildInput struct {
	TaskID         string
	SourceNodeID   string
	TargetNodeID   string
	RoutingHint    string
	TaskContext    map[string]any
	Constraints    map[string]any
	IterationIndex int
}

func BuildHandoffRecord(input BuildInput) contractshandoff.HandoffRecord {
	return contractshandoff.HandoffRecord{
		HandoffID:    fmt.Sprintf("handoff-%s-%d", input.TaskID, input.IterationIndex),
		ParentTaskID: input.TaskID,
		SourceNodeID: input.SourceNodeID,
		TargetNodeID: input.TargetNodeID,
		HandoffPackage: map[string]any{
			"routing_suggestion": input.RoutingHint,
			"task_context":       input.TaskContext,
			"constraints":        input.Constraints,
			"iteration":          input.IterationIndex,
		},
		HandoffState: contractshandoff.HandoffStateSubmitted.String(),
		CreatedAt:    time.Now().UTC(),
	}
}
