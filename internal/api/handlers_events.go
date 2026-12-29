package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/AshitomW/KubeLens/internal/storage"
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

func (s *Server) handleListEvents(w http.ResponseWriter, r *http.Request) {
	snap := s.snapshot.Latest()
	if snap == nil {
		writeError(w, http.StatusServiceUnavailable, "snapshot_unavailable", errmsg.APISnapshotUnavailable, "")
		return
	}

	ns := normalizeNS(r.URL.Query().Get("namespace"))
	eventType := strings.TrimSpace(r.URL.Query().Get("type"))
	kind := diagnostic.NormalizeKind(r.URL.Query().Get("kind"))
	reason := strings.TrimSpace(r.URL.Query().Get("reason"))
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	since := parseSinceParam(r.URL.Query().Get("since"), 0)

	var items []diagnostic.EventInfo
	var meta diagnostic.RetentionMeta
	if s.store != nil {
		var err error
		items, meta, err = s.store.QueryEvents(r.Context(), storage.EventFilter{
			Cluster:   snap.ClusterName,
			Namespace: ns,
			Type:      eventType,
			Kind:      kind,
			Reason:    reason,
			Query:     q,
			Since:     since,
			Limit:     500,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "storage_error", errmsg.APIEventQueryFailed, err.Error())
			return
		}
	} else {
		var cutoff time.Time
		if since > 0 {
			cutoff = time.Now().UTC().Add(-since)
		}
		for _, ev := range snap.Events {
			if ns != "" && ev.Namespace != ns {
				continue
			}
			if eventType != "" && !strings.EqualFold(ev.Type, eventType) {
				continue
			}
			if kind != "" && !strings.EqualFold(ev.InvolvedObject.Kind, kind) {
				continue
			}
			if reason != "" && !strings.EqualFold(ev.Reason, reason) {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(ev.Message+" "+ev.Reason+" "+ev.InvolvedObject.Name), strings.ToLower(q)) {
				continue
			}
			if !cutoff.IsZero() && ev.LastTimestamp.Before(cutoff) {
				continue
			}
			items = append(items, ev)
		}
		meta = diagnostic.RetentionMeta{
			RetentionWindow: "in-memory (~1h Kubernetes Event TTL)",
			Note:            "Enable persistent SQLite storage to retain events beyond Kubernetes garbage collection.",
		}
	}

	if items == nil {
		items = []diagnostic.EventInfo{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":     items,
		"retention": meta,
		"freshness": snap.Freshness,
	})
}

