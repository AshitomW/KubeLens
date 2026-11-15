package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/AshitomW/KubeLens/internal/storage"
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

func (s *Server) handleListWorkloads(w http.ResponseWriter, r *http.Request) {
	snap := s.snapshot.Latest()
	if snap == nil {
		writeError(w, http.StatusServiceUnavailable, "snapshot_unavailable", errmsg.APISnapshotUnavailable, "")
		return
	}
	ns := normalizeNS(r.URL.Query().Get("namespace"))
	kindFilter := diagnostic.NormalizeKind(r.URL.Query().Get("kind"))
	statusFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))

	// Annotate workloads with active finding counts from stored investigations.
	findingCount := map[string]int{}
	latestFinding := map[string]string{}
	if s.store != nil {
		if invs, err := s.store.ListInvestigations(r.Context(), storage.InvestigationFilter{Cluster: snap.ClusterName, Namespace: ns}); err == nil {
			for _, inv := range invs {
				if inv.Status != diagnostic.StatusOpen && inv.Status != diagnostic.StatusInvestigating {
					continue
				}
				key := inv.Target.Namespace + "/" + inv.Target.Kind + "/" + inv.Target.Name
				findingCount[key] += len(inv.Findings)
				if len(inv.Findings) > 0 {
					latestFinding[key] = inv.Findings[0].Title
				}
			}
		}
	}

	items := make([]diagnostic.WorkloadInfo, 0, len(snap.Workloads))
	for _, wl := range snap.Workloads {
		if ns != "" && wl.Namespace != ns {
			continue
		}
		if kindFilter != "" && !strings.EqualFold(wl.Kind, kindFilter) {
			continue
		}
		if statusFilter != "" && !strings.EqualFold(string(wl.Status), statusFilter) {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(wl.Name), q) && !strings.Contains(strings.ToLower(wl.Namespace), q) {
			continue
		}
		key := wl.Namespace + "/" + wl.Kind + "/" + wl.Name
		wl.ActiveFindings = findingCount[key]
		wl.LatestFinding = latestFinding[key]
		items = append(items, wl)
	}

	// Include standalone pods when kind=Pod is explicitly requested.
	if strings.EqualFold(kindFilter, "Pod") {
		for _, p := range snap.Pods {
			if ns != "" && p.Namespace != ns {
				continue
			}
			if statusFilter != "" && !strings.EqualFold(string(p.Status), statusFilter) {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(p.Name), q) {
				continue
			}
			var ready int32
			if p.Ready {
				ready = 1
			}
			items = append(items, diagnostic.WorkloadInfo{
				UID:       p.UID,
				Kind:      "Pod",
				Name:      p.Name,
				Namespace: p.Namespace,
				Desired:   1,
				Ready:     ready,
				Available: ready,
				Status:    p.Status,
				CreatedAt: p.CreatedAt,
			})
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items":         items,
		"metricsStatus": snap.MetricsStatus,
		"freshness":     snap.Freshness,
	})
}

func (s *Server) handleGetWorkload(w http.ResponseWriter, r *http.Request) {
	snap := s.snapshot.Latest()
	if snap == nil {
		writeError(w, http.StatusServiceUnavailable, "snapshot_unavailable", errmsg.APISnapshotUnavailable, "")
		return
	}

	ns := chi.URLParam(r, "namespace")
	kind := diagnostic.NormalizeKind(chi.URLParam(r, "kind"))
	name := chi.URLParam(r, "name")

	if kind == "Pod" {
		for _, p := range snap.Pods {
			if p.Namespace == ns && p.Name == name {
				scope := diagnostic.ResolveScope(snap, diagnostic.ResourceRef{Kind: "Pod", Namespace: ns, Name: name, UID: p.UID})
				var ready int32
				if p.Ready {
					ready = 1
				}
				wl := diagnostic.WorkloadInfo{
					UID:         p.UID,
					Kind:        "Pod",
					Name:        p.Name,
					Namespace:   p.Namespace,
					Desired:     1,
					Ready:       ready,
					Available:   ready,
					Status:      p.Status,
					Labels:      p.Labels,
					Annotations: p.Annotations,
					Conditions:  p.Conditions,
					CreatedAt:   p.CreatedAt,
					Pods:        scope.Pods,
					Events:      scope.Events,
					YAML:        p.YAML,
				}
				writeJSON(w, http.StatusOK, map[string]any{
					"workload":      wl,
					"metricsStatus": snap.MetricsStatus,
					"freshness":     snap.Freshness,
				})
				return
			}
		}
		writeError(w, http.StatusNotFound, "not_found", fmt.Sprintf(errmsg.DiagWorkloadNotFound, kind, name, ns), "")
		return
	}

	for _, wl := range snap.Workloads {
		if wl.Namespace == ns && strings.EqualFold(wl.Kind, kind) && wl.Name == name {
			scope := diagnostic.ResolveScope(snap, diagnostic.ResourceRef{Kind: wl.Kind, Namespace: ns, Name: name, UID: wl.UID})
			wl.Pods = scope.Pods
			wl.Events = scope.Events
			for _, rs := range snap.ReplicaSets {
				if rs.Namespace != ns {
					continue
				}
				for _, o := range rs.OwnerRefs {
					if (wl.UID != "" && o.UID == wl.UID) || (o.Kind == wl.Kind && o.Name == wl.Name) {
						wl.ReplicaSets = append(wl.ReplicaSets, rs)
						break
					}
				}
			}
			if s.store != nil {
				if hist, err := s.store.ListRolloutHistory(r.Context(), snap.ClusterName, ns, wl.Kind, name); err == nil {
					wl.History = hist
				}
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"workload":      wl,
				"metricsStatus": snap.MetricsStatus,
				"freshness":     snap.Freshness,
			})
			return
		}
	}

	writeError(w, http.StatusNotFound, "not_found", fmt.Sprintf(errmsg.DiagWorkloadNotFound, kind, name, ns), "")
}

