package api

import (
	"net/http"
	"time"

	"github.com/AshitomW/KubeLens/internal/storage"
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	snap := s.snapshot.Latest()
	if snap == nil {
		writeError(w, http.StatusServiceUnavailable, "snapshot_unavailable", errmsg.APISnapshotUnavailable, "")
		return
	}

	ns := normalizeNS(r.URL.Query().Get("namespace"))
	filtered := filterSnapshotByNS(snap, ns)

	var invs []diagnostic.Investigation
	if s.store != nil {
		stored, err := s.store.ListInvestigations(r.Context(), storage.InvestigationFilter{
			Cluster:   snap.ClusterName,
			Namespace: ns,
		})
		if err == nil {
			for _, inv := range stored {
				if inv.Status == diagnostic.StatusOpen || inv.Status == diagnostic.StatusInvestigating {
					invs = append(invs, inv)
				}
			}
		}
	}
	if len(invs) == 0 && s.engine != nil {
		invs, _ = s.engine.InvestigateAll(r.Context(), filtered)
	}

	ov := s.engine.BuildOverview(r.Context(), filtered, invs, ns)

	// Attach Prometheus time series only when configured and reachable.
	if s.timeSeries != nil {
		window := parseSinceParam(r.URL.Query().Get("since"), time.Hour)
		cpuSeries, memSeries, ms := s.timeSeries.TimeSeries(r.Context(), ns, window)
		if ms.Available {
			ov.CPUSeries = cpuSeries
			ov.MemorySeries = memSeries
			ov.MetricsStatus = ms
		}
	}

	writeJSON(w, http.StatusOK, ov)
}

func filterSnapshotByNS(snap *diagnostic.ClusterSnapshot, ns string) *diagnostic.ClusterSnapshot {
	if ns == "" {
		return snap
	}
	cp := *snap
	cp.Workloads = nil
	for _, w := range snap.Workloads {
		if w.Namespace == ns {
			cp.Workloads = append(cp.Workloads, w)
		}
	}
	cp.Pods = nil
	for _, p := range snap.Pods {
		if p.Namespace == ns {
			cp.Pods = append(cp.Pods, p)
		}
	}
	cp.ReplicaSets = nil
	for _, rs := range snap.ReplicaSets {
		if rs.Namespace == ns {
			cp.ReplicaSets = append(cp.ReplicaSets, rs)
		}
	}
	cp.Services = nil
	for _, svc := range snap.Services {
		if svc.Namespace == ns {
			cp.Services = append(cp.Services, svc)
		}
	}
	cp.Ingresses = nil
	for _, ing := range snap.Ingresses {
		if ing.Namespace == ns {
			cp.Ingresses = append(cp.Ingresses, ing)
		}
	}
	cp.HPAs = nil
	for _, h := range snap.HPAs {
		if h.Namespace == ns {
			cp.HPAs = append(cp.HPAs, h)
		}
	}
	cp.Events = nil
	for _, ev := range snap.Events {
		if ev.Namespace == ns {
			cp.Events = append(cp.Events, ev)
		}
	}
	return &cp
}

