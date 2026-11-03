package rules

import (
	"context"
	"fmt"
	"strings"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// SchedulingRule detects Pending pods that cannot be scheduled onto a node.
type SchedulingRule struct{}

func (r SchedulingRule) ID() string   { return "workload.scheduling_failed" }
func (r SchedulingRule) Name() string { return "Pod Scheduling Failed" }

func (r SchedulingRule) Evaluate(_ context.Context, snap *diagnostic.ClusterSnapshot, scope diagnostic.ScopeContext) ([]diagnostic.Finding, []diagnostic.EvidenceRef) {
	var findings []diagnostic.Finding
	var evidence []diagnostic.EvidenceRef

	for _, pod := range scope.Pods {
		if pod.Phase != "Pending" {
			continue
		}
		var unsched *diagnostic.ConditionInfo
		for i := range pod.Conditions {
			c := &pod.Conditions[i]
			if c.Type == "PodScheduled" && c.Status == "False" && c.Reason == "Unschedulable" {
				unsched = c
				break
			}
		}
		if unsched == nil {
			continue
		}

		podRef := diagnostic.ResourceRef{Kind: "Pod", Namespace: pod.Namespace, Name: pod.Name, UID: pod.UID}
		cause := classifySchedulingCause(unsched.Message)
		ts := unsched.LastTransitionTime
		if ts.IsZero() {
			ts = snap.Freshness.SyncedAt
		}

		evID := fmt.Sprintf("pod-unsched-%s", pod.Name)
		facts := map[string]any{
			"pod":     pod.Name,
			"cause":   cause,
			"message": unsched.Message,
		}
		summary := fmt.Sprintf("Pod %s cannot be scheduled: %s.", pod.Name, cause)
		if unsched.Message != "" {
			summary = fmt.Sprintf("Pod %s is Unschedulable (%s): %s", pod.Name, cause, unsched.Message)
		}

		evIDs := []string{evID}
		evidence = append(evidence, diagnostic.EvidenceRef{
			ID:        evID,
			Type:      "pod_state",
			Resource:  podRef,
			Timestamp: ts,
			Summary:   summary,
			Source:    "kubernetes-pod-condition",
			Details:   copyAnyMap(facts),
		})

		for _, ev := range scope.Events {
			if ev.InvolvedObject.Namespace == pod.Namespace && ev.InvolvedObject.Name == pod.Name && ev.Reason == "FailedScheduling" {
				evRefID := "event-" + ev.ID
				evIDs = append(evIDs, evRefID)
				evidence = append(evidence, diagnostic.EvidenceRef{
					ID:        evRefID,
					Type:      "event",
					Resource:  podRef,
					Timestamp: ev.LastTimestamp,
					Summary:   fmt.Sprintf("%s: %s", ev.Reason, ev.Message),
					Source:    "kubernetes-event",
				})
			}
		}

		findings = append(findings, diagnostic.Finding{
			RuleID:      r.ID(),
			Severity:    diagnostic.SeverityCritical,
			Title:       "Pod failed to schedule",
			Summary:     summary,
			Resource:    podRef,
			Facts:       facts,
			ObservedAt:  ts,
			EvidenceIDs: evIDs,
		})
	}

	return findings, evidence
}

func classifySchedulingCause(msg string) string {
	lower := strings.ToLower(msg)
	switch {
	case strings.Contains(lower, "insufficient cpu"):
		return "insufficient CPU"
	case strings.Contains(lower, "insufficient memory"):
		return "insufficient memory"
	case strings.Contains(lower, "taint") || strings.Contains(lower, "toleration"):
		return "node taints/tolerations"
	case strings.Contains(lower, "affinity") || strings.Contains(lower, "nodeselector"):
		return "node affinity or selector mismatch"
	case strings.Contains(lower, "persistentvolumeclaim"):
		return "unbound PersistentVolumeClaim"
	default:
		return "unschedulable constraints"
	}
}

