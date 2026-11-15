package api

import (
	"net/http"

	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

func (s *Server) handleResourceAnalysis(w http.ResponseWriter, r *http.Request) {
	snap := s.snapshot.Latest()
	if snap == nil {
		writeError(w, http.StatusServiceUnavailable, "snapshot_unavailable", errmsg.APISnapshotUnavailable, "")
		return
	}
	ns := normalizeNS(r.URL.Query().Get("namespace"))
	analysis := s.engine.AnalyzeResources(snap, ns)
	writeJSON(w, http.StatusOK, analysis)
}

