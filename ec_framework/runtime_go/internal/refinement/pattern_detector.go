// Deprecated: The embedded PatternDetector is being externalized in Phase 5.
// This package will be removed once the external Curator service provides workflow proposals.
// See docs/superpowers/specs/2026-04-29-phase5-universal-orchestration-design.md section 5.
package refinement

import (
	"context"
	"fmt"
	"time"

	contractshandoff "ec-framework/ec_framework/runtime_go/contracts/handoff"
	contractswf "ec-framework/ec_framework/runtime_go/contracts/workflow"
	"ec-framework/ec_framework/runtime_go/internal/store"
)

type Config struct {
	MinOccurrences int     `json:"min_occurrences"`
	MinSuccessRate float64 `json:"min_success_rate"`
}

type HandoffPattern struct {
	SourceNodeID    string  `json:"source_node_id"`
	TargetNodeID    string  `json:"target_node_id"`
	OccurrenceCount int     `json:"occurrence_count"`
	SuccessCount    int     `json:"success_count"`
	SuccessRate     float64 `json:"success_rate"`
}

type PatternDetector struct {
	store  store.StateStore
	config Config
}

func NewPatternDetector(s store.StateStore, config Config) *PatternDetector {
	return &PatternDetector{store: s, config: config}
}

func (d *PatternDetector) Detect(ctx context.Context) ([]HandoffPattern, error) {
	handoffs, err := d.store.ListAllHandoffs(ctx)
	if err != nil {
		return nil, err
	}

	type key struct{ src, tgt string }
	counts := map[key]HandoffPattern{}

	for _, h := range handoffs {
		k := key{h.SourceNodeID, h.TargetNodeID}
		p := counts[k]
		p.SourceNodeID = h.SourceNodeID
		p.TargetNodeID = h.TargetNodeID
		p.OccurrenceCount++
		if h.HandoffState == string(contractshandoff.HandoffStateCompleted) {
			p.SuccessCount++
		}
		counts[k] = p
	}

	var patterns []HandoffPattern
	for _, p := range counts {
		p.SuccessRate = float64(p.SuccessCount) / float64(p.OccurrenceCount)
		if p.OccurrenceCount >= d.config.MinOccurrences && p.SuccessRate >= d.config.MinSuccessRate {
			patterns = append(patterns, p)
		}
	}
	return patterns, nil
}

func (d *PatternDetector) ProposeWorkflows(ctx context.Context) ([]contractswf.WorkflowTemplate, error) {
	patterns, err := d.Detect(ctx)
	if err != nil {
		return nil, fmt.Errorf("detect patterns: %w", err)
	}

	if len(patterns) == 0 {
		return nil, nil
	}

	chains := d.buildChains(patterns)
	var proposals []contractswf.WorkflowTemplate
	for _, chain := range chains {
		nodeIDs := d.chainNodeIDs(chain)
		tpl := d.newTemplate(nodeIDs, chain)
		proposals = append(proposals, tpl)
	}
	return proposals, nil
}

func (d *PatternDetector) buildChains(patterns []HandoffPattern) [][]HandoffPattern {
	visited := map[string]bool{}
	var chains [][]HandoffPattern

	for _, p := range patterns {
		key := p.SourceNodeID + "->" + p.TargetNodeID
		if visited[key] {
			continue
		}
		var chain []HandoffPattern
		current := p
		for {
			chain = append(chain, current)
			visited[current.SourceNodeID+"->"+current.TargetNodeID] = true
			found := false
			for _, p2 := range patterns {
				k := p2.SourceNodeID + "->" + p2.TargetNodeID
				if p2.SourceNodeID == current.TargetNodeID && !visited[k] {
					current = p2
					found = true
					break
				}
			}
			if !found {
				break
			}
		}
		if len(chain) > 0 {
			chains = append(chains, chain)
		}
	}
	return chains
}

func (d *PatternDetector) chainNodeIDs(chain []HandoffPattern) []string {
	nodeIDs := []string{chain[0].SourceNodeID}
	for _, c := range chain {
		nodeIDs = append(nodeIDs, c.TargetNodeID)
	}
	return nodeIDs
}

func (d *PatternDetector) newTemplate(nodeIDs []string, chain []HandoffPattern) contractswf.WorkflowTemplate {
	steps := make([]contractswf.WorkflowStep, len(nodeIDs))
	for i, nodeID := range nodeIDs {
		steps[i] = contractswf.WorkflowStep{
			ID:                 fmt.Sprintf("step-%d", i+1),
			Name:               fmt.Sprintf("agent-%s-step", nodeID),
			CapabilityRequired: fmt.Sprintf("capability_%s", nodeID),
			PreferredAgent:     &nodeID,
			FallbackStrategy:   contractswf.FallbackCapabilityMatch,
		}
	}
	return contractswf.WorkflowTemplate{
		ID:          fmt.Sprintf("wf-proposed-%d", time.Now().UnixNano()),
		Name:        fmt.Sprintf("auto-detected-%s-pipeline", chain[0].SourceNodeID),
		Version:     "0.1.0",
		Description: fmt.Sprintf("Auto-detected workflow: %v", nodeIDs),
		Steps:       steps,
		ErrorHandling: contractswf.ErrorHandling{
			OnStepFailure:     "retry_with_fallback",
			MaxRetries:        2,
			OnWorkflowFailure: "notify_human",
		},
		CreatedBy: "architect_refined",
		Status:    contractswf.TemplateStatusDraft,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}
