package rules_test

import (
	"context"
	"testing"
	"time"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/diagnostic/rules"
)

func TestV02Rules(t *testing.T) {
	now := time.Now().UTC()
	snap := &diagnostic.ClusterSnapshot{
		ClusterName: "prod",
		Freshness:   diagnostic.Freshness{SyncedAt: now, ConnectionState: diagnostic.ConnectionConnected},
		Nodes: []diagnostic.NodeInfo{
			{
				UID: "n-1", Name: "worker-02", Ready: true, Status: diagnostic.HealthDegraded,
				Conditions: []diagnostic.ConditionInfo{{Type: "MemoryPressure", Status: "True", Reason: "KubeletHasInsufficientMemory"}},
			},
		},
		Workloads: []diagnostic.WorkloadInfo{
			{
				UID: "w-1", Kind: "Deployment", Name: "payments", Namespace: "prod",
				Desired: 2, Ready: 0, Available: 0, Status: diagnostic.HealthFailing,
				Selector: map[string]string{"app": "payments"},
			},
		},
		ReplicaSets: []diagnostic.ReplicaSetInfo{
			{UID: "rs-1", Name: "payments-v1", Namespace: "prod", Revision: "1", CreatedAt: now.Add(-24 * time.Hour), OwnerRefs: []diagnostic.OwnerRef{{Kind: "Deployment", Name: "payments", UID: "w-1"}}},
			{UID: "rs-2", Name: "payments-v2", Namespace: "prod", Revision: "2", CreatedAt: now.Add(-10 * time.Minute), OwnerRefs: []diagnostic.OwnerRef{{Kind: "Deployment", Name: "payments", UID: "w-1"}}},
		},
		Pods: []diagnostic.PodInfo{
			{
				UID: "p-1", Name: "payments-v2-abc", Namespace: "prod", Phase: "Running", Ready: false, Status: diagnostic.HealthFailing,
				Labels:    map[string]string{"app": "payments"},
				OwnerRefs: []diagnostic.OwnerRef{{Kind: "ReplicaSet", Name: "payments-v2", UID: "rs-2"}},
			},
		},
		Services: []diagnostic.ServiceInfo{
			{UID: "s-1", Name: "payments-svc", Namespace: "prod", Selector: map[string]string{"app": "payments"}},
		},
	}

	reg := diagnostic.NewRegistry()
	reg.Register(rules.NodeHealthRule{})
	reg.Register(rules.RolloutRegressionRule{})
	reg.Register(rules.ResourceLimitsRule{})
	reg.Register(rules.ServiceEndpointsRule{})

	eng := diagnostic.NewEngine(reg, 15*time.Minute, nil)
	invs, err := eng.InvestigateAll(context.Background(), snap)
	if err != nil {
		t.Fatalf("InvestigateAll failed: %v", err)
	}

	got := map[string]bool{}
	for _, inv := range invs {
		for _, f := range inv.Findings {
			got[f.RuleID] = true
		}
	}
	for _, want := range []string{
		"node.not_ready_or_pressure",
		"workload.rollout_regression",
		"resources.missing_limits",
		"network.service_zero_endpoints",
	} {
		if !got[want] {
			t.Errorf("expected v0.2 rule %q to trigger, got %v", want, got)
		}
	}
}

