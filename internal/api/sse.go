package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/AshitomW/KubeLens/internal/collector"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming_unsupported", errmsg.APISSENotSupported, "")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch, unsub := s.hub.Subscribe()
	defer unsub()
	s.metrics.SSEClients.Set(float64(s.hub.SubscriberCount()))
	defer s.metrics.SSEClients.Set(float64(s.hub.SubscriberCount()))

	send := func(ev collector.DeltaEvent) {
		data, err := json.Marshal(ev)
		if err != nil {
			return
		}
		_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Type, string(data))
		flusher.Flush()
	}

	send(collector.DeltaEvent{
		Type:      "heartbeat",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case ev, open := <-ch:
			if !open {
				return
			}
			send(ev)
		case <-ticker.C:
			send(collector.DeltaEvent{
				Type:      "heartbeat",
				Timestamp: time.Now().UTC().Format(time.RFC3339),
			})
		}
	}
}

