package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AshitomW/KubeLens/internal/collector"
	"github.com/AshitomW/KubeLens/internal/storage"
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/diagnostic/rules"
	"github.com/AshitomW/KubeLens/pkg/diagnostic/timeline"
)

type fakeSnapshotSource struct {
	snap *diagnostic.ClusterSnapshot
}

func (f fakeSnapshotSource) Latest() *diagnostic.ClusterSnapshot { return f.snap }
func (f fakeSnapshotSource) Refresh(_ context.Context) (*diagnostic.ClusterSnapshot, error) {
	return f.snap, nil
}

func newTestServer(t *testing.T) (*Server, *storage.SQLiteStore) {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Second)
	store, err := storage.OpenSQLite(":memory:", 24*time.Hour)
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	snap := &diagnostic.ClusterSnapshot{
		ClusterName: "production",
		ContextName: "prod-ctx",
		Namespaces:  []string{"production"},
		Freshness:   diagnostic.Freshness{SyncedAt: now, ConnectionState: diagnostic.ConnectionConnected},
		MetricsStatus: diagnostic.MetricsStatus{
			Available: false, Source: "metrics-server", Message: "not installed",
		},
		Nodes: []diagnostic.NodeInfo{
			{UID: "n-1", Name: "worker-01", Ready: true, Status: diagnostic.HealthHealthy, PodCount: 1},
		},
		Workloads: []diagnostic.WorkloadInfo{
			{
				UID: "d-1", Kind: "Deployment", Name: "api-service", Namespace: "production",
				Desired: 3, Ready: 1, Available: 1, Status: diagnostic.HealthDegraded,
				Selector: map[string]string{"app": "api"},
			},
		},
		Pods: []diagnostic.PodInfo{
			{
				UID: "p-1", Name: "api-service-abc", Namespace: "production", NodeName: "worker-01",
				Phase: "Running", Ready: false, RestartCount: 2, Status: diagnostic.HealthFailing,
				Labels:    map[string]string{"app": "api"},
				OwnerRefs: []diagnostic.OwnerRef{{Kind: "Deployment", Name: "api-service", UID: "d-1"}},
				Containers: []diagnostic.ContainerState{
					{Name: "api", State: "waiting", LastTerminationReason: "OOMKilled", LastTerminationExitCode: 137, LastTerminatedAt: now.Add(-time.Minute)},
				},
			},
		},
		Events: []diagnostic.EventInfo{
			{
				ID: "ev-1", Namespace: "production", Type: "Warning", Reason: "OOMKilled",
				Message:        "Container api terminated due to OOM",
				InvolvedObject: diagnostic.ResourceRef{Kind: "Pod", Namespace: "production", Name: "api-service-abc"},
				Count:          2, FirstTimestamp: now.Add(-time.Minute), LastTimestamp: now,
			},
		},
	}

	eng := diagnostic.NewEngine(rules.DefaultRegistry(), 15*time.Minute, timeline.Build)
	invs, _ := eng.InvestigateAll(context.Background(), snap)
	for _, inv := range invs {
		_, _ = store.UpsertInvestigation(context.Background(), inv)
	}
	_ = store.UpsertEvents(context.Background(), snap.ClusterName, snap.Events)

	srv := NewServer(Options{
		Snapshot: fakeSnapshotSource{snap: snap},
		Engine:   eng,
		Store:    store,
		Hub:      collector.NewHub(),
	})
	return srv, store
}

func TestServer_EndpointsAndStatusTransition(t *testing.T) {
	srv, _ := newTestServer(t)

	// Health & Readiness
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /healthz, got %d", rec.Code)
	}

	// Overview
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/overview?namespace=production", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/v1/overview, got %d: %s", rec.Code, rec.Body.String())
	}
	var ov diagnostic.ClusterOverview
	if err := json.Unmarshal(rec.Body.Bytes(), &ov); err != nil {
		t.Fatalf("decode overview: %v", err)
	}
	if ov.MetricsStatus.Available {
		t.Fatal("expected unavailable metrics status")
	}
	if len(ov.ActiveInvestigations) != 1 {
		t.Fatalf("expected 1 active investigation, got %d", len(ov.ActiveInvestigations))
	}
	invID := ov.ActiveInvestigations[0].ID

	// Status transition
	body := bytes.NewBufferString(`{"status":"investigating","actor":"bob","note":"profiling memory"}`)
	patchReq := httptest.NewRequest(http.MethodPatch, "/api/v1/investigations/"+invID+"/status", body)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, patchReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on PATCH status, got %d: %s", rec.Code, rec.Body.String())
	}
	var updated diagnostic.Investigation
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode updated investigation: %v", err)
	}
	if updated.Status != diagnostic.StatusInvestigating || len(updated.StatusHistory) != 1 {
		t.Fatalf("unexpected updated investigation: status=%s history=%d", updated.Status, len(updated.StatusHistory))
	}

	// Structured Search (Cmd+K)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/search?q=namespace:production+event:OOMKilled", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/v1/search, got %d", rec.Code)
	}
	var search diagnostic.SearchResult
	if err := json.Unmarshal(rec.Body.Bytes(), &search); err != nil {
		t.Fatalf("decode search: %v", err)
	}
	if len(search.Events) != 1 {
		t.Fatalf("expected 1 OOMKilled event in search, got %d", len(search.Events))
	}

	// Topology
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/topology?namespace=production", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/v1/topology, got %d", rec.Code)
	}

	// Prometheus self-metrics
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "kubelens_http_requests_total") {
		t.Fatalf("expected kubelens metrics, got code=%d", rec.Code)
	}
}

func TestServer_EmptySlicesSerializeAsJSONArrays(t *testing.T) {
	srv, _ := newTestServer(t)

	cases := []struct {
		path   string
		fields []string
	}{
		{"/api/v1/overview?namespace=empty-ns", []string{"workloads", "activeInvestigations", "recentActivity"}},
		{"/api/v1/investigations?namespace=empty-ns", []string{"items"}},
		{"/api/v1/events?namespace=empty-ns", []string{"items"}},
		{"/api/v1/topology?namespace=empty-ns", []string{"nodes", "edges"}},
	}

	for _, tc := range cases {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s returned status %d: %s", tc.path, rec.Code, rec.Body.String())
		}
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatalf("%s decode failed: %v", tc.path, err)
		}
		for _, field := range tc.fields {
			val := strings.TrimSpace(string(raw[field]))
			if val == "null" || val == "" {
				t.Errorf("%s field %q serialized as %q, want JSON array []", tc.path, field, val)
			}
		}
	}
}

