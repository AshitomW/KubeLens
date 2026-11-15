package api

import (
	"net/http"

	"github.com/AshitomW/KubeLens/internal/topology"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

func (s *Server) handleTopology(w http.ResponseWriter, r *http.Request) {
	snap := s.snapshot.Latest()
	if snap == nil {
		writeError(w, http.StatusServiceUnavailable, "snapshot_unavailable", errmsg.APISnapshotUnavailable, "")
		return
	}
	ns := normalizeNS(r.URL.Query().Get("namespace"))
	kind := r.URL.Query().Get("kind")
	graph := topology.Build(snap, ns, kind)
	writeJSON(w, http.StatusOK, graph)
}

