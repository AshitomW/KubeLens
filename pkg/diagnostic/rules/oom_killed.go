package rules

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// OOMKilledRule detects containers terminated due to memory limit exhaustion.
type OOMKilledRule struct{}

func (r OOMKilledRule) ID() string   { return "workload.oom_killed" }
func (r OOMKilledRule) Name() string { return "Container OOMKilled" }

func (r OOMKilledRule) Evaluate(_ context.Context, snap *diagnostic.ClusterSnapshot, scope diagnostic.ScopeContext) ([]diagnostic.Finding, []diagnostic.EvidenceRef) {
	var findings []diagnostic.Finding
	var evidence []diagnostic.EvidenceRef

	for _, pod := range scope.Pods {
		podRef := diagnostic.ResourceRef{Kind: "Pod", Namespace: pod.Namespace, Name: pod.Name, UID: pod.UID}
		for _, c := range pod.Containers {
			isOOM := c.LastTerminationReason == "OOMKilled"
			if !isOOM && c.LastTerminationExitCode == 137 {
				for _, ev := range scope.Events {
					if ev.InvolvedObject.Name == pod.Name && ev.InvolvedObject.Namespace == pod.Namespace &&
						strings.Contains(strings.ToLower(ev.Reason+" "+ev.Message), "oom") {
						isOOM = true
						break
					}
				}
			}
			if !isOOM {
				continue
			}

			ts := c.LastTerminatedAt
			if ts.IsZero() {
				ts = snap.Freshness.SyncedAt
			}
			evID := fmt.Sprintf("pod-oom-%s-%s", pod.Name, c.Name)
			facts := map[string]any{
				"pod":          pod.Name,
				"container":    c.Name,
				"reason":       c.LastTerminationReason,
				"exitCode":     c.LastTerminationExitCode,
				"restartCount": c.RestartCount,
			}
			if c.Resources.MemoryLimitBytes > 0 {
				facts["memoryLimitBytes"] = c.Resources.MemoryLimitBytes
			}

			evList := []string{evID}
			summary := fmt.Sprintf("Container %s in pod %s terminated with OOMKilled (exit code %d).", c.Name, pod.Name, c.LastTerminationExitCode)

			evidence = append(evidence, diagnostic.EvidenceRef{
				ID:        evID,
				Type:      "pod_state",
				Resource:  podRef,
				Timestamp: ts,
				Summary:   summary,
				Source:    "kubernetes-pod-status",
				Details:   copyAnyMap(facts),
			})

			// Attach matching OOM events if present.
			for _, ev := range scope.Events {
				if ev.InvolvedObject.Namespace == pod.Namespace && ev.InvolvedObject.Name == pod.Name &&
					strings.Contains(strings.ToLower(ev.Reason+" "+ev.Message), "oom") {
					evRefID := "event-" + ev.ID
					evList = append(evList, evRefID)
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
				Title:       "Container terminated with OOMKilled",
				Summary:     summary,
				Resource:    podRef,
				Facts:       facts,
				ObservedAt:  ts,
				EvidenceIDs: evList,
			})

			// Only emit memory usage exceeded finding if real metrics were collected.
			if snap.MetricsStatus.Available && c.Usage != nil && c.Resources.MemoryLimitBytes > 0 && c.Usage.MemoryBytes >= int64(float64(c.Resources.MemoryLimitBytes)*0.9) {
				mEvID := fmt.Sprintf("metrics-mem-%s-%s", pod.Name, c.Name)
				mTS := c.Usage.Timestamp
				if mTS.IsZero() {
					mTS = time.Now().UTC()
				}
				mSummary := fmt.Sprintf("Observed memory %s near/above limit %s (source: %s).",
					formatBytes(c.Usage.MemoryBytes), formatBytes(c.Resources.MemoryLimitBytes), snap.MetricsStatus.Source)
				evidence = append(evidence, diagnostic.EvidenceRef{
					ID:        mEvID,
					Type:      "metrics",
					Resource:  podRef,
					Timestamp: mTS,
					Summary:   mSummary,
					Source:    snap.MetricsStatus.Source,
				})
				findings = append(findings, diagnostic.Finding{
					RuleID:   "workload.memory_limit_pressure",
					Severity: diagnostic.SeverityWarning,
					Title:    "Memory usage approached or exceeded configured limit",
					Summary:  mSummary,
					Resource: podRef,
					Facts: map[string]any{
						"pod":                 pod.Name,
						"container":           c.Name,
						"observedMemoryBytes": c.Usage.MemoryBytes,
						"memoryLimitBytes":    c.Resources.MemoryLimitBytes,
						"source":              snap.MetricsStatus.Source,
					},
					ObservedAt:  mTS,
					EvidenceIDs: []string{mEvID},
				})
			}
		}
	}

	return findings, evidence
}

func formatBytes(b int64) string {
	const mib = 1024 * 1024
	const gib = 1024 * mib
	if b >= gib {
		return fmt.Sprintf("%.2fGi", float64(b)/float64(gib))
	}
	return fmt.Sprintf("%.0fMi", float64(b)/float64(mib))
}

func copyAnyMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

