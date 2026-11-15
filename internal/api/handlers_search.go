package api

import (
	"net/http"
	"strings"

	"github.com/AshitomW/KubeLens/internal/storage"
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

// handleSearch parses structured tokens (namespace:, kind:, status:, event:, node:)
// plus free text and returns grouped resources, investigations, and events.
func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	snap := s.snapshot.Latest()
	if snap == nil {
		writeError(w, http.StatusServiceUnavailable, "snapshot_unavailable", errmsg.APISnapshotUnavailable, "")
		return
	}

	rawQuery := strings.TrimSpace(r.URL.Query().Get("q"))
	nsFilter, kindFilter, statusFilter, eventFilter, nodeFilter, text := parseSearchQuery(rawQuery)

	res := diagnostic.SearchResult{
		Query:          rawQuery,
		Resources:      []diagnostic.ResourceRef{},
		Investigations: []diagnostic.Investigation{},
		Events:         []diagnostic.EventInfo{},
	}

	matchText := func(fields ...string) bool {
		if text == "" {
			return true
		}
		joined := strings.ToLower(strings.Join(fields, " "))
		return strings.Contains(joined, text)
	}

	for _, wl := range snap.Workloads {
		if nsFilter != "" && !strings.EqualFold(wl.Namespace, nsFilter) {
			continue
		}
		if kindFilter != "" && !strings.EqualFold(wl.Kind, kindFilter) {
			continue
		}
		if statusFilter != "" && !strings.EqualFold(string(wl.Status), statusFilter) {
			continue
		}
		if nodeFilter != "" {
			continue
		}
		if matchText(wl.Name, wl.Namespace, wl.Kind) {
			res.Resources = append(res.Resources, diagnostic.ResourceRef{Kind: wl.Kind, Namespace: wl.Namespace, Name: wl.Name, UID: wl.UID})
		}
	}

	for _, p := range snap.Pods {
		if nsFilter != "" && !strings.EqualFold(p.Namespace, nsFilter) {
			continue
		}
		if kindFilter != "" && !strings.EqualFold("Pod", kindFilter) {
			continue
		}
		if statusFilter != "" && !strings.EqualFold(string(p.Status), statusFilter) && !strings.EqualFold(p.StatusReason, statusFilter) {
			continue
		}
		if nodeFilter != "" && !strings.EqualFold(p.NodeName, nodeFilter) {
			continue
		}
		if matchText(p.Name, p.Namespace, p.StatusReason, p.NodeName) {
			res.Resources = append(res.Resources, diagnostic.ResourceRef{Kind: "Pod", Namespace: p.Namespace, Name: p.Name, UID: p.UID})
		}
	}

	for _, n := range snap.Nodes {
		if kindFilter != "" && !strings.EqualFold("Node", kindFilter) {
			continue
		}
		if nodeFilter != "" && !strings.EqualFold(n.Name, nodeFilter) {
			continue
		}
		if nsFilter != "" {
			continue
		}
		if statusFilter != "" && !strings.EqualFold(string(n.Status), statusFilter) {
			continue
		}
		if matchText(n.Name, "node") {
			res.Resources = append(res.Resources, diagnostic.ResourceRef{Kind: "Node", Name: n.Name, UID: n.UID})
		}
	}
	if len(res.Resources) > 25 {
		res.Resources = res.Resources[:25]
	}

	if s.store != nil {
		if invs, err := s.store.ListInvestigations(r.Context(), storage.InvestigationFilter{Cluster: snap.ClusterName, Namespace: nsFilter}); err == nil {
			for _, inv := range invs {
				if kindFilter != "" && !strings.EqualFold(inv.Target.Kind, kindFilter) {
					continue
				}
				if matchText(inv.ID, inv.Title, inv.Summary, inv.Target.Name, inv.Target.Namespace) {
					res.Investigations = append(res.Investigations, inv)
				}
			}
		}
	}
	if len(res.Investigations) > 10 {
		res.Investigations = res.Investigations[:10]
	}

	for _, ev := range snap.Events {
		if nsFilter != "" && !strings.EqualFold(ev.Namespace, nsFilter) {
			continue
		}
		if kindFilter != "" && !strings.EqualFold(ev.InvolvedObject.Kind, kindFilter) {
			continue
		}
		if eventFilter != "" && !strings.Contains(strings.ToLower(ev.Reason), strings.ToLower(eventFilter)) {
			continue
		}
		if matchText(ev.Reason, ev.Message, ev.InvolvedObject.Name, ev.Namespace) {
			res.Events = append(res.Events, ev)
		}
	}
	if len(res.Events) > 15 {
		res.Events = res.Events[:15]
	}

	writeJSON(w, http.StatusOK, res)
}

func parseSearchQuery(raw string) (ns, kind, status, event, node, text string) {
	var free []string
	for _, tok := range strings.Fields(raw) {
		k, v, ok := strings.Cut(tok, ":")
		if !ok || v == "" {
			free = append(free, tok)
			continue
		}
		switch strings.ToLower(k) {
		case "namespace", "ns":
			ns = v
		case "kind":
			kind = diagnostic.NormalizeKind(v)
		case "status":
			status = v
		case "event":
			event = v
		case "node":
			node = v
		default:
			free = append(free, tok)
		}
	}
	text = strings.ToLower(strings.Join(free, " "))
	return
}

