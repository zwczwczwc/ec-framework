package resolver

import contractsruntime "ec-framework/ec_framework/runtime_go/contracts/runtime"

type RouteInput struct {
	SourceNodeID   string
	TaskType       string
	Hints          map[string]any
	CapabilityHint string
}

type RoutingRules struct{}

func DefaultRoutingRules() RoutingRules {
	return RoutingRules{}
}

func (RoutingRules) Resolve(input RouteInput) string {
	if input.CapabilityHint != "" {
		return input.CapabilityHint
	}
	if input.Hints != nil {
		if requiresExecution, ok := input.Hints["requires_execution"].(bool); ok && requiresExecution {
			return "execution"
		}
	}
	return "conversation"
}

func RouteInputFromTaskContext(taskContext contractsruntime.TaskContext, taskType string) RouteInput {
	hints := map[string]any{}
	if taskContext.InputPayload != nil {
		if requiresExecution, ok := taskContext.InputPayload["requires_execution"].(bool); ok {
			hints["requires_execution"] = requiresExecution
		}
	}
	if taskContext.Constraints["requires_execution"] == "true" {
		hints["requires_execution"] = true
	}
	return RouteInput{
		TaskType: taskType,
		Hints:    hints,
	}
}
