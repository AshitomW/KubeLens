package rules

import (
	"context"
	"fmt"
	"strings"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// ReadinessProbeRule detects running pods failing readiness probes.
type ReadinessProbeRule struct{}

func (r ReadinessProbeRule) ID() string   { return "workload.readiness_probe_failed" }
func (r ReadinessProbeRule) Name() string { return "Readiness Probe Failed" }

func (r ReadinessProbeRule) Evaluate(_ context.Context, snap *diagnostic.ClusterSnapshot, scope diagnostic.ScopeContext) ([]diagnostic.Finding, []diagnostic.EvidenceRef) {
	var findings []diagnostic.Finding
	var evidence []diagnostic.EvidenceRef

	for _, pod := range scope.Pods {
		if pod.Phase != "Running" || pod.Ready {
			continue
		}
		// Skip pods already in hard crash/pull failure states to keep findings focused.
		if pod.StatusReason == "CrashLoopBackOff" || pod.StatusReason == "ImagePullBackOff" || pod.StatusReason == "ErrImagePull" {
			continue
		}

		podRef := diagnostic.ResourceRef{Kind: "Pod", Namespace: pod.Namespace, Name: pod.Name, UID: pod.UID}
		var probeEvents []diagnostic.EventInfo
		for _, ev := range scope.Events {
			if ev.InvolvedObject.Namespace == pod.Namespace && ev.InvolvedObject.Name == pod.Name &&
				ev.Reason == "Unhealthy" && strings.Contains(strings.ToLower(ev.Message), "readiness") {
				probeEvents = append(probeEvents, ev)
			}
		}
		if len(probeEvents) == 0 {
			continue
		}

		evIDs := make([]string, 0, len(probeEvents))
		latest := probeEvents[0]
		for _, ev := range probeEvents {
			evRefID := "event-" + ev.ID
			evIDs = append(evIDs, evRefID)
			if ev.LastTimestamp.After(latest.LastTimestamp) {
				latest = ev
			}
			evidence = append(evidence, diagnostic.EvidenceRef{
				ID:        evRefID,
				Type:      "event",
				Resource:  podRef,
				Timestamp: ev.LastTimestamp,
				Summary:   fmt.Sprintf("%s: %s", ev.Reason, ev.Message),
				Source:    "kubernetes-event",
			})
		}

		findings = append(findings, diagnostic.Finding{
			RuleID:   r.ID(),
			Severity: diagnostic.SeverityWarning,
			Title:    "Readiness probe failing",
			Summary:  fmt.Sprintf("Running pod %s is not ready: %s", pod.Name, latest.Message),
			Resource: podRef,
			Facts: map[string]any{
				"pod":          pod.Name,
				"eventCount":   len(probeEvents),
				"probeMessage": latest.Message,
			},
			ObservedAt:  latest.LastTimestamp,
			EvidenceIDs: evIDs,
		})
	}

	return findings, evidence
}

