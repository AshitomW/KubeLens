package timeline

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// Build reconstructs a deduplicated, strictly chronological incident timeline
// from observed evidence, pod lifecycle transitions, ReplicaSets, HPAs, and events.
func Build(
	scope diagnostic.ScopeContext,
	evidence []diagnostic.EvidenceRef,
	window diagnostic.CorrelationWindow,
) []diagnostic.TimelineEvent {
	out := make([]diagnostic.TimelineEvent, 0)
	seen := make(map[string]struct{})

	add := func(ev diagnostic.TimelineEvent) {
		if ev.Timestamp.IsZero() {
			return
		}
		if !window.Start.IsZero() && ev.Timestamp.Before(window.Start) {
			return
		}
		if !window.End.IsZero() && ev.Timestamp.After(window.End.Add(2*time.Minute)) {
			return
		}
		key := fmt.Sprintf("%s|%s|%s|%s", ev.Timestamp.UTC().Format(time.RFC3339), ev.Kind, ev.Resource.Name, ev.Summary)
		if _, dup := seen[key]; dup {
			return
		}
		seen[key] = struct{}{}
		out = append(out, ev)
	}

	for _, e := range evidence {
		sev := diagnostic.SeverityInfo
		lower := strings.ToLower(e.Summary)
		if strings.Contains(lower, "oom") || strings.Contains(lower, "crashloop") || strings.Contains(lower, "failed") || strings.Contains(lower, "unschedulable") {
			sev = diagnostic.SeverityCritical
		} else if strings.Contains(lower, "unhealthy") || strings.Contains(lower, "degraded") || strings.Contains(lower, "reduced") || strings.Contains(lower, "backoff") {
			sev = diagnostic.SeverityWarning
		}
		add(diagnostic.TimelineEvent{
			Timestamp:  e.Timestamp,
			Kind:       e.Type,
			Severity:   sev,
			Summary:    e.Summary,
			Resource:   e.Resource,
			EvidenceID: e.ID,
		})
	}

	for _, pod := range scope.Pods {
		podRef := diagnostic.ResourceRef{Kind: "Pod", Namespace: pod.Namespace, Name: pod.Name, UID: pod.UID}
		for _, c := range pod.Containers {
			if !c.LastTerminatedAt.IsZero() && c.LastTerminationReason != "" {
				sev := diagnostic.SeverityWarning
				if c.LastTerminationReason == "OOMKilled" || c.LastTerminationExitCode != 0 {
					sev = diagnostic.SeverityCritical
				}
				add(diagnostic.TimelineEvent{
					Timestamp: c.LastTerminatedAt,
					Kind:      "container_terminated",
					Severity:  sev,
					Summary:   fmt.Sprintf("Pod %s container %s terminated: %s (exit %d)", pod.Name, c.Name, c.LastTerminationReason, c.LastTerminationExitCode),
					Resource:  podRef,
				})
			}
		}
	}

	for _, ev := range scope.Events {
		sev := diagnostic.SeverityInfo
		if ev.Type == "Warning" {
			sev = diagnostic.SeverityWarning
		}
		if ev.Reason == "OOMKilled" || ev.Reason == "FailedScheduling" || ev.Reason == "Failed" {
			sev = diagnostic.SeverityCritical
		}
		add(diagnostic.TimelineEvent{
			Timestamp:  ev.LastTimestamp,
			Kind:       "event",
			Severity:   sev,
			Summary:    fmt.Sprintf("%s: %s", ev.Reason, ev.Message),
			Resource:   ev.InvolvedObject,
			EvidenceID: "event-" + ev.ID,
		})
	}

	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].Timestamp.Equal(out[j].Timestamp) {
			return out[i].Timestamp.Before(out[j].Timestamp)
		}
		return out[i].Summary < out[j].Summary
	})

	return out
}

