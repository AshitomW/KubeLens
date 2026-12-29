package api

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

func (s *Server) handleListNodes(w http.ResponseWriter, _ *http.Request) {
	snap := s.snapshot.Latest()
	if snap == nil {
		writeError(w, http.StatusServiceUnavailable, "snapshot_unavailable", errmsg.APISnapshotUnavailable, "")
		return
	}
	nodes := snap.Nodes
	if nodes == nil {
		nodes = []diagnostic.NodeInfo{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":         nodes,
		"metricsStatus": snap.MetricsStatus,
		"freshness":     snap.Freshness,
	})
}

func (s *Server) handleGetNode(w http.ResponseWriter, r *http.Request) {
	snap := s.snapshot.Latest()
	if snap == nil {
		writeError(w, http.StatusServiceUnavailable, "snapshot_unavailable", errmsg.APISnapshotUnavailable, "")
		return
	}
	name := chi.URLParam(r, "name")
	for _, n := range snap.Nodes {
		if n.Name == name {
			scope := diagnostic.ResolveScope(snap, diagnostic.ResourceRef{Kind: "Node", Name: name, UID: n.UID})
			n.Pods = scope.Pods
			n.Events = scope.Events
			writeJSON(w, http.StatusOK, map[string]any{
				"node":          n,
				"metricsStatus": snap.MetricsStatus,
				"freshness":     snap.Freshness,
			})
			return
		}
	}
	writeError(w, http.StatusNotFound, "not_found", fmt.Sprintf(errmsg.DiagNodeNotFound, name), "")
}

