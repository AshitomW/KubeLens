package rules

import (
	"context"
	"fmt"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// CrashLoopRule detects containers repeatedly crashing into CrashLoopBackOff.
type CrashLoopRule struct{}

func (r CrashLoopRule) ID() string   { return "workload.crash_loop" }
func (r CrashLoopRule) Name() string { return "Container CrashLoopBackOff" }

func (r CrashLoopRule) Evaluate(_ context.Context, snap *diagnostic.ClusterSnapshot, scope diagnostic.ScopeContext) ([]diagnostic.Finding, []diagnostic.EvidenceRef) {
	var findings []diagnostic.Finding
	var evidence []diagnostic.EvidenceRef

	for _, pod := range scope.Pods {
		podRef := diagnostic.ResourceRef{Kind: "Pod", Namespace: pod.Namespace, Name: pod.Name, UID: pod.UID}
		for _, c := range pod.Containers {
			inBackOff := c.WaitingReason == "CrashLoopBackOff"
			highRestartsUnready := !c.Ready && c.RestartCount >= 3 && c.LastTerminationReason != "" && c.LastTerminationReason != "OOMKilled"
			if !inBackOff && !highRestartsUnready {
				continue
			}

			ts := c.LastTerminatedAt
			if ts.IsZero() {
				ts = snap.Freshness.SyncedAt
			}
			evID := fmt.Sprintf("pod-crash-%s-%s", pod.Name, c.Name)
			facts := map[string]any{
				"pod":          pod.Name,
				"container":    c.Name,
				"restartCount": c.RestartCount,
			}
			if c.WaitingReason != "" {
				facts["waitingReason"] = c.WaitingReason
			}
			if c.LastTerminationReason != "" {
				facts["lastTerminationReason"] = c.LastTerminationReason
			}
			if c.LastTerminationExitCode != 0 {
				facts["lastExitCode"] = c.LastTerminationExitCode
			}
			if c.WaitingMessage != "" {
				facts["waitingMessage"] = c.WaitingMessage
			}

			summary := fmt.Sprintf("Container %s in pod %s is in CrashLoopBackOff (%d restarts).", c.Name, pod.Name, c.RestartCount)
			if !inBackOff {
				summary = fmt.Sprintf("Container %s in pod %s has restarted %d times (last reason: %s).", c.Name, pod.Name, c.RestartCount, c.LastTerminationReason)
			}

			evIDs := []string{evID}
			evidence = append(evidence, diagnostic.EvidenceRef{
				ID:        evID,
				Type:      "pod_state",
				Resource:  podRef,
				Timestamp: ts,
				Summary:   summary,
				Source:    "kubernetes-pod-status",
				Details:   copyAnyMap(facts),
			})

			for _, ev := range scope.Events {
				if ev.InvolvedObject.Namespace == pod.Namespace && ev.InvolvedObject.Name == pod.Name && ev.Reason == "BackOff" {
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
				Title:       "Container in CrashLoopBackOff",
				Summary:     summary,
				Resource:    podRef,
				Facts:       facts,
				ObservedAt:  ts,
				EvidenceIDs: evIDs,
			})
		}
	}

	return findings, evidence
}

