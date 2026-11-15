package topology

import (
	"testing"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

func TestBuild_VerifiedEdgesOnly(t *testing.T) {
	snap := &diagnostic.ClusterSnapshot{
		ClusterName: "prod",
		Ingresses: []diagnostic.IngressInfo{
			{UID: "ing-1", Name: "api-ing", Namespace: "prod", BackendServices: []string{"api-svc"}},
		},
		Services: []diagnostic.ServiceInfo{
			{UID: "svc-1", Name: "api-svc", Namespace: "prod", Type: "ClusterIP", Selector: map[string]string{"app": "api"}},
			{UID: "svc-orphan", Name: "orphan-svc", Namespace: "prod", Type: "ClusterIP", Selector: map[string]string{"app": "missing"}},
		},
		Workloads: []diagnostic.WorkloadInfo{
			{UID: "dep-1", Kind: "Deployment", Name: "api-deploy", Namespace: "prod", Desired: 1, Ready: 1, Status: diagnostic.HealthHealthy, Selector: map[string]string{"app": "api"}},
		},
		ReplicaSets: []diagnostic.ReplicaSetInfo{
			{UID: "rs-1", Name: "api-deploy-abc", Namespace: "prod", OwnerRefs: []diagnostic.OwnerRef{{Kind: "Deployment", Name: "api-deploy", UID: "dep-1"}}},
		},
		Pods: []diagnostic.PodInfo{
			{
				UID: "pod-1", Name: "api-deploy-abc-xyz", Namespace: "prod", NodeName: "worker-01",
				Phase: "Running", Status: diagnostic.HealthHealthy, Labels: map[string]string{"app": "api"},
				OwnerRefs: []diagnostic.OwnerRef{{Kind: "ReplicaSet", Name: "api-deploy-abc", UID: "rs-1"}},
			},
		},
		Nodes: []diagnostic.NodeInfo{
			{UID: "node-1", Name: "worker-01", Ready: true, Status: diagnostic.HealthHealthy, PodCount: 1},
		},
	}

	g := Build(snap, "prod", "")
	reasons := map[string]int{}
	for _, e := range g.Edges {
		reasons[e.Reason]++
		if e.Evidence == "" {
			t.Fatalf("edge %s is missing evidence", e.ID)
		}
	}
	for _, want := range []string{"ingress_backend", "selector_match", "owner_reference", "scheduled_on"} {
		if reasons[want] != 1 {
			t.Errorf("expected 1 edge for reason %q, got %d (all=%v)", want, reasons[want], reasons)
		}
	}
}

