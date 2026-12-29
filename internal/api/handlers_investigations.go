package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/AshitomW/KubeLens/internal/collector"
	"github.com/AshitomW/KubeLens/internal/storage"
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

func (s *Server) handleListInvestigations(w http.ResponseWriter, r *http.Request) {
	snap := s.snapshot.Latest()
	if snap == nil {
		writeError(w, http.StatusServiceUnavailable, "snapshot_unavailable", errmsg.APISnapshotUnavailable, "")
		return
	}

	filter := storage.InvestigationFilter{
		Cluster:   snap.ClusterName,
		Namespace: normalizeNS(r.URL.Query().Get("namespace")),
		Severity:  r.URL.Query().Get("severity"),
		Status:    r.URL.Query().Get("status"),
		Kind:      diagnostic.NormalizeKind(r.URL.Query().Get("kind")),
		Since:     parseSinceParam(r.URL.Query().Get("since"), 0),
	}

	var items []diagnostic.Investigation
	if s.store != nil {
		var err error
		items, err = s.store.ListInvestigations(r.Context(), filter)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "storage_error", errmsg.APIInvestigationListFailed, err.Error())
			return
		}
	} else if s.engine != nil {
		filtered := filterSnapshotByNS(snap, filter.Namespace)
		items, _ = s.engine.InvestigateAll(r.Context(), filtered)
	}

	if items == nil {
		items = []diagnostic.Investigation{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":         items,
		"metricsStatus": snap.MetricsStatus,
		"freshness":     snap.Freshness,
	})
}

func (s *Server) handleGetInvestigation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if s.store != nil {
		inv, err := s.store.GetInvestigation(r.Context(), id)
		if err == nil {
			writeJSON(w, http.StatusOK, inv)
			return
		}
	}

	if snap := s.snapshot.Latest(); snap != nil && s.engine != nil {
		invs, _ := s.engine.InvestigateAll(r.Context(), snap)
		for _, inv := range invs {
			if inv.ID == id {
				writeJSON(w, http.StatusOK, inv)
				return
			}
		}
	}

	writeError(w, http.StatusNotFound, "not_found", errmsg.APINotFound, id)
}

func (s *Server) handleRunInvestigation(w http.ResponseWriter, r *http.Request) {
	snap := s.snapshot.Latest()
	if snap == nil {
		writeError(w, http.StatusServiceUnavailable, "snapshot_unavailable", errmsg.APISnapshotUnavailable, "")
		return
	}
	var req struct {
		Kind      string `json:"kind"`
		Namespace string `json:"namespace"`
		Name      string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", errmsg.APIBadJSONBody, err.Error())
		return
	}
	if req.Kind == "" || req.Name == "" {
		writeError(w, http.StatusBadRequest, "invalid_target", errmsg.APIMissingTargetFields, "")
		return
	}

	inv, err := s.engine.InvestigateTarget(r.Context(), snap, diagnostic.ResourceRef{
		Kind:      diagnostic.NormalizeKind(req.Kind),
		Namespace: req.Namespace,
		Name:      req.Name,
	})
	if err != nil {
		writeError(w, http.StatusNotFound, "target_not_found", errmsg.APIInvestigationRunFailed, err.Error())
		return
	}

	if s.store != nil && len(inv.Findings) > 0 {
		if saved, err := s.store.UpsertInvestigation(r.Context(), *inv); err == nil {
			*inv = saved
			s.hub.Publish(collector.DeltaEvent{
				Type:      "investigation_updated",
				Timestamp: time.Now().UTC().Format(time.RFC3339),
				Payload:   inv,
			})
		}
	}

	writeJSON(w, http.StatusOK, inv)
}

func (s *Server) handleUpdateInvestigationStatus(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, http.StatusNotImplemented, "storage_disabled", errmsg.APIStatusUpdateFailed, "")
		return
	}
	id := chi.URLParam(r, "id")
	var req struct {
		Status string `json:"status"`
		Actor  string `json:"actor"`
		Note   string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", errmsg.APIBadJSONBody, err.Error())
		return
	}
	to := diagnostic.InvestigationStatus(req.Status)
	if !diagnostic.ValidInvestigationStatus(to) {
		writeError(w, http.StatusBadRequest, "invalid_status", errmsg.APIInvalidStatus, "")
		return
	}
	actor := req.Actor
	if actor == "" {
		actor = "engineer"
	}

	updated, err := s.store.TransitionStatus(r.Context(), id, to, actor, req.Note)
	if err != nil {
		writeError(w, http.StatusNotFound, "update_failed", errmsg.APIStatusUpdateFailed, err.Error())
		return
	}
	s.hub.Publish(collector.DeltaEvent{
		Type:      "investigation_updated",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload:   updated,
	})
	writeJSON(w, http.StatusOK, updated)
}

