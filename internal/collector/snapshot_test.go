package collector

import (
	"context"
	"errors"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"github.com/AshitomW/KubeLens/internal/metrics"
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

func int32Ptr(v int32) *int32 { return &v }

func TestSnapshotCollector_CollectsWithoutSecretsAndReportsPartialErrors(t *testing.T) {
	now := time.Now().UTC()
	cs := fake.NewSimpleClientset(
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "production"}},
		&corev1.Node{
			ObjectMeta: metav1.ObjectMeta{
				Name:   "worker-01",
				Labels: map[string]string{"node-role.kubernetes.io/worker": ""},
			},
			Status: corev1.NodeStatus{
				Capacity:    corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("4"), corev1.ResourceMemory: resource.MustParse("8Gi")},
				Allocatable: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("3800m"), corev1.ResourceMemory: resource.MustParse("7Gi")},
				Conditions:  []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionTrue}},
			},
		},
		&appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "api-service",
				Namespace: "production",
				UID:       "deploy-uid-1",
				Annotations: map[string]string{
					"deployment.kubernetes.io/revision":             "3",
					"kubectl.kubernetes.io/last-applied-configuration": `{"secret":"should-be-stripped"}`,
				},
			},
			Spec: appsv1.DeploymentSpec{
				Replicas: int32Ptr(3),
				Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "api"}},
				Template: corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "api"}},
					Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "api", Image: "api:v2"}}},
				},
			},
			Status: appsv1.DeploymentStatus{ReadyReplicas: 1, AvailableReplicas: 1, UpdatedReplicas: 3},
		},
		&corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: "api-service-abc", Namespace: "production"},
			Spec:       corev1.PodSpec{NodeName: "worker-01", Containers: []corev1.Container{{Name: "api", Image: "api:v2"}}},
			Status:     corev1.PodStatus{Phase: corev1.PodRunning},
		},
		&corev1.Event{
			ObjectMeta:     metav1.ObjectMeta{Name: "ev-1", Namespace: "production", UID: "ev-uid-1"},
			Type:           corev1.EventTypeWarning,
			Reason:         "OOMKilled",
			Message:        "Container api terminated due to OOM",
			InvolvedObject: corev1.ObjectReference{Kind: "Pod", Namespace: "production", Name: "api-service-abc"},
			LastTimestamp:  metav1.NewTime(now),
		},
	)

	// Fail loudly if collector ever tries to list/get secrets.
	cs.PrependReactor("*", "secrets", func(action k8stesting.Action) (bool, runtime.Object, error) {
		t.Fatalf("collector must never access secrets (action=%s)", action.GetVerb())
		return true, nil, errors.New("forbidden")
	})

	// Simulate partial RBAC denial on ingresses.
	cs.PrependReactor("list", "ingresses", func(action k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Group: "networking.k8s.io", Resource: "ingresses"}, "", errors.New("forbidden"))
	})

	col := NewSnapshotCollector(cs, metrics.UnavailableProvider{Reason: "not configured"}, "prod", "prod-ctx", "https://api.example")
	snap, err := col.Collect(context.Background(), Scope{Namespace: "production", IncludeYAML: true})
	if err != nil {
		t.Fatalf("Collect failed: %v", err)
	}

	if snap.MetricsStatus.Available {
		t.Fatal("expected MetricsStatus.Available=false")
	}
	if len(snap.Workloads) != 1 || snap.Workloads[0].Status != diagnostic.HealthDegraded {
		t.Fatalf("expected 1 degraded deployment, got %+v", snap.Workloads)
	}
	if _, leaked := snap.Workloads[0].Annotations["kubectl.kubernetes.io/last-applied-configuration"]; leaked {
		t.Fatal("expected last-applied-configuration annotation to be stripped")
	}
	if len(snap.Freshness.PartialErrors) != 1 || snap.Freshness.PartialErrors[0].Resource != "ingresses" {
		t.Fatalf("expected partial error for ingresses, got %+v", snap.Freshness.PartialErrors)
	}
	if snap.Freshness.PartialErrors[0].Code != "forbidden" {
		t.Fatalf("expected code=forbidden, got %q", snap.Freshness.PartialErrors[0].Code)
	}
	if len(snap.Nodes) != 1 || snap.Nodes[0].PodCount != 1 {
		t.Fatalf("expected node worker-01 with podCount=1, got %+v", snap.Nodes)
	}
}

