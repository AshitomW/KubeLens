package rules

import (
	"context"
	"fmt"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// ResourceLimitsRule flags non-system workloads missing CPU or memory limits (v0.2).
type ResourceLimitsRule struct{}

func (r ResourceLimitsRule) ID() string   { return "resources.missing_limits" }
func (r ResourceLimitsRule) Name() string { return "Missing Resource Limits" }

func (r ResourceLimitsRule) Evaluate(_ context.Context, snap *diagnostic.ClusterSnapshot, scope diagnostic.ScopeContext) ([]diagnostic.Finding, []diagnostic.EvidenceRef) {
	if scope.Workload == nil {
		return nil, nil
	}
	w := scope.Workload
	if w.Namespace == "kube-system" || w.Namespace == "kube-public" || w.Namespace == "kube-node-lease" {
		return nil, nil
	}
	if w.Resources.CPULimitMilli > 0 && w.Resources.MemoryLimitBytes > 0 {
		return nil, nil
	}

	wRef := diagnostic.ResourceRef{Kind: w.Kind, Namespace: w.Namespace, Name: w.Name, UID: w.UID}
	missing := "CPU and memory"
	if w.Resources.CPULimitMilli > 0 {
		missing = "memory"
	} else if w.Resources.MemoryLimitBytes > 0 {
		missing = "CPU"
	}
	evID := fmt.Sprintf("res-limits-%s-%s", w.Kind, w.Name)
	summary := fmt.Sprintf("%s %s does not define %s limits.", w.Kind, w.Name, missing)

	return []diagnostic.Finding{
			{
				RuleID:      r.ID(),
				Severity:    diagnostic.SeverityInfo,
				Title:       fmt.Sprintf("Missing %s resource limit", missing),
				Summary:     summary,
				Resource:    wRef,
				Facts:       map[string]any{"missing": missing},
				ObservedAt:  snap.Freshness.SyncedAt,
				EvidenceIDs: []string{evID},
			},
		}, []diagnostic.EvidenceRef{
			{
				ID:        evID,
				Type:      "workload_state",
				Resource:  wRef,
				Timestamp: snap.Freshness.SyncedAt,
				Summary:   summary,
				Source:    "kubernetes-workload-spec",
			},
		}
}

