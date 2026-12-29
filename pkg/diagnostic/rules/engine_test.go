package rules_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/diagnostic/rules"
	"github.com/AshitomW/KubeLens/pkg/diagnostic/timeline"
)

func newTestEngine() *diagnostic.Engine {
	return diagnostic.NewEngine(rules.DefaultRegistry(), 15*time.Minute, timeline.Build)
}

func TestEngine_OOMKilledWithUnavailableMetrics(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	snap := &diagnostic.ClusterSnapshot{
		ClusterName: "production",
		Freshness:   diagnostic.Freshness{SyncedAt: now, ConnectionState: diagnostic.ConnectionConnected},
		MetricsStatus: diagnostic.MetricsStatus{
			Available: false,
			Source:    "metrics-server",
			Message:   "metrics-server is not installed",
		},
		Workloads: []diagnostic.WorkloadInfo{
			{
				UID: "dep-1", Kind: "Deployment", Name: "api-service", Namespace: "production",
				Desired: 3, Ready: 1, Available: 1, Status: diagnostic.HealthDegraded,
				Selector: map[string]string{"app": "api"},
			},
		},
		ReplicaSets: []diagnostic.ReplicaSetInfo{
			{
				UID: "rs-1", Name: "api-service-7d9c", Namespace: "production",
				OwnerRefs: []diagnostic.OwnerRef{{Kind: "Deployment", Name: "api-service", UID: "dep-1"}},
			},
		},
		Pods: []diagnostic.PodInfo{
			{
				UID: "pod-1", Name: "api-service-7d9c-abc", Namespace: "production", NodeName: "worker-01",
				Phase: "Running", Ready: false, RestartCount: 2, Status: diagnostic.HealthDegraded,
				OwnerRefs: []diagnostic.OwnerRef{{Kind: "ReplicaSet", Name: "api-service-7d9c", UID: "rs-1"}},
				Containers: []diagnostic.ContainerState{
					{
						Name: "api", Image: "api:v2", Ready: false, RestartCount: 2, State: "waiting",
						LastTerminationReason:   "OOMKilled",
						LastTerminationExitCode: 137,
						LastTerminatedAt:        now.Add(-2 * time.Minute),
						Resources:               diagnostic.ResourceRequirements{MemoryLimitBytes: 256 * 1024 * 1024},
					},
				},
			},
		},
		Nodes: []diagnostic.NodeInfo{{UID: "node-1", Name: "worker-01", Ready: true, Status: diagnostic.HealthHealthy}},
		Events: []diagnostic.EventInfo{
			{
				ID: "ev-1", Namespace: "production", Type: "Warning", Reason: "OOMKilled",
				Message:        "Container api killed due to OOM",
				InvolvedObject: diagnostic.ResourceRef{Kind: "Pod", Namespace: "production", Name: "api-service-7d9c-abc"},
				LastTimestamp:  now.Add(-2 * time.Minute),
			},
		},
	}

	eng := newTestEngine()
	inv, err := eng.InvestigateTarget(context.Background(), snap, diagnostic.ResourceRef{
		Kind: "deploy", Namespace: "production", Name: "api-service",
	})
	if err != nil {
		t.Fatalf("InvestigateTarget failed: %v", err)
	}
	if inv.Target.Kind != "Deployment" {
		t.Fatalf("expected normalized kind Deployment, got %q", inv.Target.Kind)
	}
	if inv.Severity != diagnostic.SeverityCritical {
		t.Fatalf("expected critical severity, got %q", inv.Severity)
	}
	if !inv.Assessment.IsHypothesis {
		t.Fatal("expected Assessment.IsHypothesis=true")
	}
	if inv.Assessment.Confidence != diagnostic.ConfidenceHigh {
		t.Fatalf("expected high confidence, got %q (%s)", inv.Assessment.Confidence, inv.Assessment.ConfidenceReason)
	}
	if !strings.Contains(inv.Assessment.ConfidenceReason, "metrics were unavailable") {
		t.Fatalf("expected missing metrics note in confidence reason, got %q", inv.Assessment.ConfidenceReason)
	}
	for _, f := range inv.Findings {
		if f.RuleID == "workload.memory_limit_pressure" {
			t.Fatal("must not emit memory pressure usage finding when metrics are unavailable")
		}
	}
	if len(inv.Timeline) < 2 {
		t.Fatalf("expected correlated timeline entries, got %d", len(inv.Timeline))
	}
	for i := 1; i < len(inv.Timeline); i++ {
		if inv.Timeline[i].Timestamp.Before(inv.Timeline[i-1].Timestamp) {
			t.Fatalf("timeline is not sorted chronologically at index %d", i)
		}
	}
}

func TestEngine_CrashLoopImagePullSchedulingReadiness(t *testing.T) {
	now := time.Now().UTC()
	snap := &diagnostic.ClusterSnapshot{
		ClusterName: "dev",
		Freshness:   diagnostic.Freshness{SyncedAt: now, ConnectionState: diagnostic.ConnectionConnected},
		Pods: []diagnostic.PodInfo{
			{
				UID: "p-crash", Name: "crash-pod", Namespace: "default", Phase: "Running", Status: diagnostic.HealthFailing,
				Containers: []diagnostic.ContainerState{
					{Name: "app", State: "waiting", WaitingReason: "CrashLoopBackOff", RestartCount: 5, LastTerminationExitCode: 1},
				},
			},
			{
				UID: "p-img", Name: "img-pod", Namespace: "default", Phase: "Pending", Status: diagnostic.HealthFailing,
				Containers: []diagnostic.ContainerState{
					{Name: "app", Image: "registry.invalid/nope:v999", State: "waiting", WaitingReason: "ImagePullBackOff"},
				},
			},
			{
				UID: "p-sched", Name: "sched-pod", Namespace: "default", Phase: "Pending", Status: diagnostic.HealthDegraded,
				Conditions: []diagnostic.ConditionInfo{
					{Type: "PodScheduled", Status: "False", Reason: "Unschedulable", Message: "0/1 nodes are available: 1 Insufficient cpu."},
				},
			},
			{
				UID: "p-ready", Name: "ready-pod", Namespace: "default", Phase: "Running", Ready: false, Status: diagnostic.HealthDegraded,
				Containers: []diagnostic.ContainerState{{Name: "app", State: "running", Ready: false}},
			},
		},
		Events: []diagnostic.EventInfo{
			{
				ID: "ev-ready", Namespace: "default", Type: "Warning", Reason: "Unhealthy",
				Message:        "Readiness probe failed: HTTP probe failed with statuscode: 503",
				InvolvedObject: diagnostic.ResourceRef{Kind: "Pod", Namespace: "default", Name: "ready-pod"},
				LastTimestamp:  now.Add(-30 * time.Second),
			},
		},
	}

	eng := newTestEngine()
	invs, err := eng.InvestigateAll(context.Background(), snap)
	if err != nil {
		t.Fatalf("InvestigateAll failed: %v", err)
	}
	foundRules := make(map[string]bool)
	for _, inv := range invs {
		for _, f := range inv.Findings {
			foundRules[f.RuleID] = true
		}
	}
	want := []string{
		"workload.crash_loop",
		"workload.image_pull_failed",
		"workload.scheduling_failed",
		"workload.readiness_probe_failed",
	}
	for _, w := range want {
		if !foundRules[w] {
			t.Errorf("expected rule %q to trigger, got %v", w, foundRules)
		}
	}
}

func TestEngine_HealthyWorkloadNoFalsePositives(t *testing.T) {
	now := time.Now().UTC()
	snap := &diagnostic.ClusterSnapshot{
		ClusterName:   "prod",
		Freshness:     diagnostic.Freshness{SyncedAt: now, ConnectionState: diagnostic.ConnectionConnected},
		MetricsStatus: diagnostic.MetricsStatus{Available: false, Source: "none"},
		Workloads: []diagnostic.WorkloadInfo{
			{
				UID: "w-1", Kind: "Deployment", Name: "web", Namespace: "default",
				Desired: 2, Ready: 2, Available: 2, Status: diagnostic.HealthHealthy,
				Resources: diagnostic.ResourceRequirements{CPULimitMilli: 500, MemoryLimitBytes: 256 * 1024 * 1024},
			},
		},
		Pods: []diagnostic.PodInfo{
			{
				UID: "p-1", Name: "web-1", Namespace: "default", Phase: "Running", Ready: true, Status: diagnostic.HealthHealthy,
				OwnerRefs:  []diagnostic.OwnerRef{{Kind: "Deployment", Name: "web", UID: "w-1"}},
				Containers: []diagnostic.ContainerState{{Name: "web", State: "running", Ready: true}},
			},
		},
	}
	eng := newTestEngine()
	invs, err := eng.InvestigateAll(context.Background(), snap)
	if err != nil {
		t.Fatalf("InvestigateAll failed: %v", err)
	}
	if len(invs) != 0 {
		t.Fatalf("expected 0 investigations for healthy cluster, got %d", len(invs))
	}
	inv, err := eng.InvestigateTarget(context.Background(), snap, diagnostic.ResourceRef{Kind: "Deployment", Namespace: "default", Name: "web"})
	if err != nil {
		t.Fatalf("InvestigateTarget failed: %v", err)
	}
	if !strings.Contains(inv.Assessment.Statement, "does not guarantee") {
		t.Fatalf("expected honest non-guarantee message, got %q", inv.Assessment.Statement)
	}

	// Ensure empty investigation slices always marshal as [] rather than null.
	b, err := json.Marshal(inv)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	for _, field := range []string{"findings", "evidence", "timeline", "relatedResources", "recommendedChecks"} {
		val := strings.TrimSpace(string(raw[field]))
		if val == "null" || val == "" {
			t.Errorf("healthy investigation field %q serialized as %q, want JSON array []", field, val)
		}
	}
}
