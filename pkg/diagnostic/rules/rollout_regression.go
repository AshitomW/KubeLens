package rules

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// RolloutRegressionRule correlates recent ReplicaSet revision creation with unhealthy pods (v0.2).
type RolloutRegressionRule struct{}

func (r RolloutRegressionRule) ID() string   { return "workload.rollout_regression" }
func (r RolloutRegressionRule) Name() string { return "Potential Rollout Regression" }

func (r RolloutRegressionRule) Evaluate(_ context.Context, snap *diagnostic.ClusterSnapshot, scope diagnostic.ScopeContext) ([]diagnostic.Finding, []diagnostic.EvidenceRef) {
	if scope.Workload == nil || scope.Workload.Kind != "Deployment" {
		return nil, nil
	}
	w := scope.Workload
	var ownedRS []diagnostic.ReplicaSetInfo
	for _, rs := range snap.ReplicaSets {
		if rs.Namespace != w.Namespace {
			continue
		}
		for _, o := range rs.OwnerRefs {
			if (w.UID != "" && o.UID == w.UID) || (o.Kind == w.Kind && o.Name == w.Name) {
				ownedRS = append(ownedRS, rs)
				break
			}
		}
	}
	if len(ownedRS) < 2 {
		return nil, nil
	}
	sort.Slice(ownedRS, func(i, j int) bool {
		return ownedRS[i].CreatedAt.After(ownedRS[j].CreatedAt)
	})
	newest := ownedRS[0]
	if newest.CreatedAt.IsZero() || snap.Freshness.SyncedAt.Sub(newest.CreatedAt) > 2*time.Hour {
		return nil, nil
	}

	failingPods := 0
	for _, p := range scope.Pods {
		for _, o := range p.OwnerRefs {
			if o.Name == newest.Name && (p.Status == diagnostic.HealthFailing || p.Status == diagnostic.HealthDegraded) {
				failingPods++
				break
			}
		}
	}
	if failingPods == 0 {
		return nil, nil
	}

	wRef := diagnostic.ResourceRef{Kind: w.Kind, Namespace: w.Namespace, Name: w.Name, UID: w.UID}
	evID := fmt.Sprintf("rollout-%s-%s", w.Name, newest.Name)
	summary := fmt.Sprintf("Newest ReplicaSet %s (revision %s) created at %s has %d unhealthy pod(s).",
		newest.Name, newest.Revision, newest.CreatedAt.UTC().Format(time.RFC3339), failingPods)

	return []diagnostic.Finding{
			{
				RuleID:   r.ID(),
				Severity: diagnostic.SeverityWarning,
				Title:    "Unhealthy pods observed after recent rollout",
				Summary:  summary,
				Resource: wRef,
				Facts: map[string]any{
					"replicaSet":  newest.Name,
					"revision":    newest.Revision,
					"failingPods": failingPods,
					"createdAt":   newest.CreatedAt,
				},
				ObservedAt:  newest.CreatedAt,
				EvidenceIDs: []string{evID},
			},
		}, []diagnostic.EvidenceRef{
			{
				ID:        evID,
				Type:      "rollout",
				Resource:  wRef,
				Timestamp: newest.CreatedAt,
				Summary:   summary,
				Source:    "kubernetes-replicaset",
			},
		}
}

