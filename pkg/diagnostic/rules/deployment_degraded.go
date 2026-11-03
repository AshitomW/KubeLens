package rules

import (
	"context"
	"fmt"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// DeploymentDegradedRule detects Deployments, StatefulSets, and DaemonSets with reduced availability.
type DeploymentDegradedRule struct{}

func (r DeploymentDegradedRule) ID() string   { return "workload.deployment_degraded" }
func (r DeploymentDegradedRule) Name() string { return "Workload Availability Degraded" }

func (r DeploymentDegradedRule) Evaluate(_ context.Context, snap *diagnostic.ClusterSnapshot, scope diagnostic.ScopeContext) ([]diagnostic.Finding, []diagnostic.EvidenceRef) {
	if scope.Workload == nil {
		return nil, nil
	}
	w := scope.Workload
	wRef := diagnostic.ResourceRef{Kind: w.Kind, Namespace: w.Namespace, Name: w.Name, UID: w.UID}

	var findings []diagnostic.Finding
	var evidence []diagnostic.EvidenceRef

	if w.Desired > 0 && w.Available < w.Desired {
		sev := diagnostic.SeverityWarning
		if w.Available == 0 {
			sev = diagnostic.SeverityCritical
		}
		ts := snap.Freshness.SyncedAt
		for _, c := range w.Conditions {
			if c.Type == "Available" && !c.LastTransitionTime.IsZero() {
				ts = c.LastTransitionTime
				break
			}
		}

		evID := fmt.Sprintf("workload-avail-%s-%s", w.Kind, w.Name)
		facts := map[string]any{
			"kind":      w.Kind,
			"desired":   w.Desired,
			"ready":     w.Ready,
			"available": w.Available,
		}
		summary := fmt.Sprintf("%s %s has %d/%d available replicas.", w.Kind, w.Name, w.Available, w.Desired)
		evidence = append(evidence, diagnostic.EvidenceRef{
			ID:        evID,
			Type:      "workload_state",
			Resource:  wRef,
			Timestamp: ts,
			Summary:   summary,
			Source:    "kubernetes-workload-status",
			Details:   copyAnyMap(facts),
		})

		findings = append(findings, diagnostic.Finding{
			RuleID:      r.ID(),
			Severity:    sev,
			Title:       fmt.Sprintf("%s availability reduced", w.Kind),
			Summary:     summary,
			Resource:    wRef,
			Facts:       facts,
			ObservedAt:  ts,
			EvidenceIDs: []string{evID},
		})
	}

	for _, c := range w.Conditions {
		if (c.Type == "Progressing" && c.Status == "False" && c.Reason == "ProgressDeadlineExceeded") ||
			(c.Type == "ReplicaFailure" && c.Status == "True") {
			evID := fmt.Sprintf("workload-cond-%s-%s-%s", w.Kind, w.Name, c.Type)
			ts := c.LastTransitionTime
			if ts.IsZero() {
				ts = snap.Freshness.SyncedAt
			}
			summary := fmt.Sprintf("%s condition %s=%s (%s): %s", w.Kind, c.Type, c.Status, c.Reason, c.Message)
			evidence = append(evidence, diagnostic.EvidenceRef{
				ID:        evID,
				Type:      "workload_state",
				Resource:  wRef,
				Timestamp: ts,
				Summary:   summary,
				Source:    "kubernetes-workload-condition",
			})
			findings = append(findings, diagnostic.Finding{
				RuleID:      "workload.rollout_stalled",
				Severity:    diagnostic.SeverityCritical,
				Title:       fmt.Sprintf("%s rollout condition %s", w.Kind, c.Reason),
				Summary:     summary,
				Resource:    wRef,
				Facts:       map[string]any{"condition": c.Type, "reason": c.Reason, "message": c.Message},
				ObservedAt:  ts,
				EvidenceIDs: []string{evID},
			})
		}
	}

	return findings, evidence
}

