package rules

import (
	"context"
	"fmt"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// NodeHealthRule detects NotReady nodes and resource pressure conditions (v0.2).
type NodeHealthRule struct{}

func (r NodeHealthRule) ID() string   { return "node.not_ready_or_pressure" }
func (r NodeHealthRule) Name() string { return "Node Health or Resource Pressure" }

func (r NodeHealthRule) Evaluate(_ context.Context, snap *diagnostic.ClusterSnapshot, scope diagnostic.ScopeContext) ([]diagnostic.Finding, []diagnostic.EvidenceRef) {
	var findings []diagnostic.Finding
	var evidence []diagnostic.EvidenceRef

	for _, n := range scope.Nodes {
		nodeRef := diagnostic.ResourceRef{Kind: "Node", Name: n.Name, UID: n.UID}
		for _, c := range n.Conditions {
			isNotReady := c.Type == "Ready" && c.Status != "True"
			isPressure := (c.Type == "MemoryPressure" || c.Type == "DiskPressure" || c.Type == "PIDPressure") && c.Status == "True"
			if !isNotReady && !isPressure {
				continue
			}

			sev := diagnostic.SeverityWarning
			title := fmt.Sprintf("Node reports %s", c.Type)
			if isNotReady {
				sev = diagnostic.SeverityCritical
				title = "Node is NotReady"
			}
			ts := c.LastTransitionTime
			if ts.IsZero() {
				ts = snap.Freshness.SyncedAt
			}
			evID := fmt.Sprintf("node-cond-%s-%s", n.Name, c.Type)
			summary := fmt.Sprintf("Node %s condition %s=%s (%s): %s", n.Name, c.Type, c.Status, c.Reason, c.Message)

			evidence = append(evidence, diagnostic.EvidenceRef{
				ID:        evID,
				Type:      "node_condition",
				Resource:  nodeRef,
				Timestamp: ts,
				Summary:   summary,
				Source:    "kubernetes-node-status",
			})
			findings = append(findings, diagnostic.Finding{
				RuleID:   r.ID(),
				Severity: sev,
				Title:    title,
				Summary:  summary,
				Resource: nodeRef,
				Facts: map[string]any{
					"node":      n.Name,
					"condition": c.Type,
					"status":    c.Status,
					"reason":    c.Reason,
				},
				ObservedAt:  ts,
				EvidenceIDs: []string{evID},
			})
		}
	}

	return findings, evidence
}

