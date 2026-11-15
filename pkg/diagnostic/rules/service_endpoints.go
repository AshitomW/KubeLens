package rules

import (
	"context"
	"fmt"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// ServiceEndpointsRule flags Services targeting a workload whose selector matches zero ready pods (v0.2).
type ServiceEndpointsRule struct{}

func (r ServiceEndpointsRule) ID() string   { return "network.service_zero_endpoints" }
func (r ServiceEndpointsRule) Name() string { return "Service Has Zero Ready Endpoints" }

func (r ServiceEndpointsRule) Evaluate(_ context.Context, snap *diagnostic.ClusterSnapshot, scope diagnostic.ScopeContext) ([]diagnostic.Finding, []diagnostic.EvidenceRef) {
	if scope.Workload == nil {
		return nil, nil
	}
	w := scope.Workload
	var findings []diagnostic.Finding
	var evidence []diagnostic.EvidenceRef

	for _, svc := range snap.Services {
		if svc.Namespace != w.Namespace || len(svc.Selector) == 0 {
			continue
		}
		if !labelsMatch(svc.Selector, w.Selector) {
			continue
		}
		readyCount := 0
		for _, p := range snap.Pods {
			if p.Namespace == svc.Namespace && p.Ready && labelsMatch(svc.Selector, p.Labels) {
				readyCount++
			}
		}
		if readyCount > 0 {
			continue
		}

		svcRef := diagnostic.ResourceRef{Kind: "Service", Namespace: svc.Namespace, Name: svc.Name, UID: svc.UID}
		evID := fmt.Sprintf("svc-zero-%s-%s", svc.Namespace, svc.Name)
		summary := fmt.Sprintf("Service %s matches zero ready pods in namespace %s.", svc.Name, svc.Namespace)

		evidence = append(evidence, diagnostic.EvidenceRef{
			ID:        evID,
			Type:      "workload_state",
			Resource:  svcRef,
			Timestamp: snap.Freshness.SyncedAt,
			Summary:   summary,
			Source:    "kubernetes-service-selector",
		})
		findings = append(findings, diagnostic.Finding{
			RuleID:      r.ID(),
			Severity:    diagnostic.SeverityWarning,
			Title:       "Service has zero ready endpoints",
			Summary:     summary,
			Resource:    svcRef,
			Facts:       map[string]any{"service": svc.Name, "namespace": svc.Namespace, "readyPods": 0},
			ObservedAt:  snap.Freshness.SyncedAt,
			EvidenceIDs: []string{evID},
		})
	}

	return findings, evidence
}

func labelsMatch(selector, labels map[string]string) bool {
	if len(selector) == 0 || len(labels) == 0 {
		return false
	}
	for k, v := range selector {
		if labels[k] != v {
			return false
		}
	}
	return true
}

