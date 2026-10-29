package kubernetes

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const testKubeconfig = `apiVersion: v1
kind: Config
current-context: dev-cluster
clusters:
- name: dev
  cluster:
    server: https://127.0.0.1:6443
- name: prod
  cluster:
    server: https://prod.example.invalid:6443
contexts:
- name: dev-cluster
  context:
    cluster: dev
    namespace: default
    user: dev-user
- name: prod-cluster
  context:
    cluster: prod
    namespace: production
    user: prod-user
users:
- name: dev-user
  user:
    token: dev-secret-token
- name: prod-user
  user:
    token: prod-secret-token
`

func writeTempKubeconfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp kubeconfig: %v", err)
	}
	return path
}

func TestListContexts_DoesNotExposeCredentials(t *testing.T) {
	path := writeTempKubeconfig(t, testKubeconfig)
	contexts, current, err := ListContexts(path)
	if err != nil {
		t.Fatalf("ListContexts failed: %v", err)
	}
	if current != "dev-cluster" {
		t.Fatalf("expected current=dev-cluster, got %q", current)
	}
	if len(contexts) != 2 {
		t.Fatalf("expected 2 contexts, got %d", len(contexts))
	}
}

func TestNewClient_ExplicitContextSelectionAndMissingError(t *testing.T) {
	path := writeTempKubeconfig(t, testKubeconfig)

	bundle, err := NewClient(path, "prod-cluster")
	if err != nil {
		t.Fatalf("expected prod-cluster to load, got %v", err)
	}
	if bundle.ContextName != "prod-cluster" || bundle.ClusterName != "prod" {
		t.Fatalf("unexpected bundle metadata: ctx=%q cluster=%q", bundle.ContextName, bundle.ClusterName)
	}
	if bundle.DefaultNS != "production" {
		t.Fatalf("expected default namespace production, got %q", bundle.DefaultNS)
	}

	_, err = NewClient(path, "does-not-exist")
	if err == nil {
		t.Fatal("expected error when explicit context does not exist")
	}
	var ce *ClusterError
	if !errors.As(err, &ce) {
		t.Fatalf("expected *ClusterError, got %T", err)
	}
	if !strings.Contains(ce.Hint, "never silently switches") {
		t.Fatalf("expected non-silent switch hint, got %q", ce.Hint)
	}
}

func TestClassifyError(t *testing.T) {
	cases := []struct {
		name      string
		err       error
		wantCause string
		wantCheck string
	}{
		{
			name:      "timeout",
			err:       context.DeadlineExceeded,
			wantCause: "timed out",
			wantCheck: "VPN",
		},
		{
			name:      "forbidden",
			err:       apierrors.NewForbidden(schema.GroupResource{Resource: "pods"}, "", errors.New("denied")),
			wantCause: "RBAC",
			wantCheck: "read-only",
		},
		{
			name:      "connection refused",
			err:       errors.New("dial tcp 127.0.0.1:6443: connect: connection refused"),
			wantCause: "connection refused",
			wantCheck: "cluster is running",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out := ClassifyError("production", tc.err)
			var ce *ClusterError
			if !errors.As(out, &ce) {
				t.Fatalf("expected *ClusterError, got %T", out)
			}
			if ce.Context != "production" {
				t.Fatalf("expected context production, got %q", ce.Context)
			}
			if !strings.Contains(ce.Cause, tc.wantCause) {
				t.Fatalf("expected cause containing %q, got %q", tc.wantCause, ce.Cause)
			}
			joined := strings.Join(ce.Checks, " ")
			if !strings.Contains(joined, tc.wantCheck) {
				t.Fatalf("expected checks containing %q, got %q", tc.wantCheck, joined)
			}
		})
	}
}

