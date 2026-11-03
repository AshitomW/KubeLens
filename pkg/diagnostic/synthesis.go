package diagnostic

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

func dedupeEvidence(in []EvidenceRef) []EvidenceRef {
	seen := make(map[string]bool, len(in))
	out := make([]EvidenceRef, 0, len(in))
	for _, e := range in {
		if seen[e.ID] {
			continue
		}
		seen[e.ID] = true
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Timestamp.Before(out[j].Timestamp)
	})
	return out
}

func collectRelatedResources(scope ScopeContext) []ResourceRef {
	seen := make(map[string]bool)
	var out []ResourceRef
	add := func(r ResourceRef) {
		key := r.Kind + "/" + r.Namespace + "/" + r.Name
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, r)
	}
	if scope.Target != nil {
		add(*scope.Target)
	}
	for _, p := range scope.Pods {
		add(ResourceRef{Kind: "Pod", Namespace: p.Namespace, Name: p.Name, UID: p.UID})
	}
	for _, n := range scope.Nodes {
		add(ResourceRef{Kind: "Node", Name: n.Name, UID: n.UID})
	}
	for _, h := range scope.HPAs {
		add(ResourceRef{Kind: "HorizontalPodAutoscaler", Namespace: h.Namespace, Name: h.Name, UID: h.UID})
	}
	return out
}

func synthesizeSummary(target ResourceRef, findings []Finding, wl *WorkloadInfo, ms MetricsStatus) (string, string) {
	if len(findings) == 0 {
		title := fmt.Sprintf("No findings detected for %s/%s", target.Kind, target.Name)
		summary := "No active diagnostic rules matched in the selected scope and time window."
		if !ms.Available {
			summary += " Metrics are unavailable, so resource usage rules could not be evaluated."
		}
		return title, summary
	}

	title := findings[0].Title
	if wl != nil && wl.Desired > 0 && wl.Available < wl.Desired {
		title = fmt.Sprintf("%s %s has reduced availability (%d/%d)", wl.Kind, wl.Name, wl.Available, wl.Desired)
	}

	var parts []string
	if wl != nil && wl.Desired > 0 && wl.Available < wl.Desired {
		parts = append(parts, fmt.Sprintf("Available replicas are %d of %d desired.", wl.Available, wl.Desired))
	}
	maxParts := 2
	if len(findings) < maxParts {
		maxParts = len(findings)
	}
	for i := 0; i < maxParts; i++ {
		if !strings.Contains(strings.Join(parts, " "), findings[i].Summary) {
			parts = append(parts, findings[i].Summary)
		}
	}
	return title, strings.Join(parts, " ")
}

func synthesizeAssessment(findings []Finding, evidence []EvidenceRef, ms MetricsStatus) Assessment {
	if len(findings) == 0 {
		return Assessment{
			Statement:        "No failure patterns were detected in the collected snapshot. This does not guarantee the workload is error-free.",
			Confidence:       ConfidenceNone,
			ConfidenceReason: "No active findings triggered.",
			IsHypothesis:     false,
		}
	}

	ruleSet := make(map[string]bool)
	for _, f := range findings {
		ruleSet[f.RuleID] = true
	}

	statement := "Observed signals indicate an active workload issue; inspect the linked evidence and timeline before making changes."
	switch {
	case ruleSet["workload.oom_killed"]:
		statement = "Memory exhaustion is a likely contributor to container restarts and reduced availability."
	case ruleSet["workload.image_pull_failed"]:
		statement = "Container image retrieval failures are preventing pods from starting."
	case ruleSet["workload.scheduling_failed"]:
		statement = "Scheduler constraints are preventing pods from being placed on a node."
	case ruleSet["workload.crash_loop"]:
		statement = "Application startup or runtime failures are causing repeated container restarts."
	case ruleSet["workload.readiness_probe_failed"]:
		statement = "Failing readiness probes are preventing running pods from serving traffic."
	case ruleSet["node.not_ready_or_pressure"]:
		statement = "Node health or resource pressure conditions may be impacting scheduled workloads."
	case ruleSet["workload.rollout_regression"]:
		statement = "A recent rollout revision change coincides with newly observed pod failures."
	case ruleSet["network.service_zero_endpoints"]:
		statement = "The Service selector does not match any ready pods."
	case ruleSet["workload.deployment_degraded"]:
		statement = "Workload availability is below the desired replica count."
	}

	confidence := ConfidenceLow
	reason := fmt.Sprintf("Derived from %d finding(s) and %d evidence item(s).", len(findings), len(evidence))
	if len(evidence) >= 3 && (ruleSet["workload.oom_killed"] || ruleSet["workload.image_pull_failed"] || ruleSet["workload.scheduling_failed"] || ruleSet["workload.crash_loop"]) {
		confidence = ConfidenceHigh
		reason = fmt.Sprintf("Corroborated by %d evidence items across deterministic Kubernetes state and events.", len(evidence))
	} else if len(evidence) >= 2 {
		confidence = ConfidenceMedium
		reason = fmt.Sprintf("Supported by %d observed evidence items.", len(evidence))
	}
	if !ms.Available {
		reason += " Usage metrics were unavailable."
	}

	return Assessment{
		Statement:        statement,
		Confidence:       confidence,
		ConfidenceReason: reason,
		IsHypothesis:     true,
	}
}

func synthesizeRecommendedChecks(findings []Finding) []string {
	seen := make(map[string]bool)
	var checks []string
	add := func(s string) {
		if !seen[s] {
			seen[s] = true
			checks = append(checks, s)
		}
	}

	for _, f := range findings {
		switch f.RuleID {
		case "workload.oom_killed", "workload.memory_limit_pressure":
			add("Inspect application memory consumption and configured container memory limits.")
			add("Review recent rollout or configuration changes preceding the terminations.")
			add("Check node memory pressure and competing workloads on the same node.")
		case "workload.crash_loop":
			add("Inspect previous container logs (`kubectl logs --previous`) for startup errors or panics.")
			add("Verify environment variables, command arguments, and dependent services.")
			add("Compare the current image tag against the last known healthy revision.")
		case "workload.image_pull_failed":
			add("Verify the container image name, tag, and digest exist in the target registry.")
			add("Check imagePullSecrets references and registry network reachability from the node.")
		case "workload.scheduling_failed":
			add("Compare pod CPU/memory requests against allocatable node capacity.")
			add("Inspect node taints, pod tolerations, nodeSelectors, and affinity rules.")
			add("Verify any referenced PersistentVolumeClaims are bound.")
		case "workload.readiness_probe_failed":
			add("Inspect the readiness probe path, port, and timeout configuration.")
			add("Check application logs and upstream dependency latency on unready pods.")
		case "workload.deployment_degraded", "workload.rollout_stalled", "workload.rollout_regression":
			add("Compare ReplicaSet revisions and inspect events on the newest ReplicaSet.")
			add("Check pod status and container termination reasons for unhealthy replicas.")
		case "node.not_ready_or_pressure":
			add("Inspect node conditions, kubelet logs, and disk/memory utilization.")
		case "network.service_zero_endpoints":
			add("Verify Service selector labels match ready pod template labels.")
		case "resources.missing_limits":
			add("Consider defining explicit CPU and memory requests and limits to prevent contention.")
		}
	}

	if len(checks) == 0 {
		add("Review recent workload events and rollout history if intermittent issues are suspected.")
	}
	return checks
}

func computeFingerprint(cluster string, target ResourceRef, findings []Finding) string {
	ruleIDs := make([]string, 0, len(findings))
	seen := make(map[string]bool)
	for _, f := range findings {
		if !seen[f.RuleID] {
			seen[f.RuleID] = true
			ruleIDs = append(ruleIDs, f.RuleID)
		}
	}
	sort.Strings(ruleIDs)
	raw := fmt.Sprintf("%s|%s|%s|%s|%s", cluster, target.Kind, target.Namespace, target.Name, strings.Join(ruleIDs, ","))
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

