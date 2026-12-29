package api

import (
	"encoding/json"
	"net/http"

	"github.com/AshitomW/KubeLens/internal/kubernetes"
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

func (s *Server) handleListClusters(w http.ResponseWriter, _ *http.Request) {
	var contexts []kubernetes.ContextInfo
	current := ""
	if s.switcher != nil {
		contexts, current, _ = s.switcher.ListContexts()
	} else if c, cur, err := kubernetes.ListContexts(s.kubeconfig); err == nil {
		contexts, current = c, cur
	}

	snap := s.snapshot.Latest()
	activeCluster := ""
	apiServer := ""
	var namespaces []string
	var freshness diagnostic.Freshness
	var metricsStatus diagnostic.MetricsStatus
	if snap != nil {
		activeCluster = snap.ClusterName
		apiServer = snap.APIServer
		namespaces = snap.Namespaces
		freshness = snap.Freshness
		metricsStatus = snap.MetricsStatus
		if current == "" {
			current = snap.ContextName
		}
	}

	if contexts == nil {
		contexts = []kubernetes.ContextInfo{}
	}
	if namespaces == nil {
		namespaces = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"activeContext":  current,
		"activeCluster":  activeCluster,
		"apiServer":      apiServer,
		"contexts":       contexts,
		"namespaces":     namespaces,
		"freshness":      freshness,
		"metricsStatus":  metricsStatus,
		"eventRetention": s.retention.String(),
		"readOnly":       true,
	})
}

func (s *Server) handleSelectCluster(w http.ResponseWriter, r *http.Request) {
	if s.switcher == nil {
		writeError(w, http.StatusNotImplemented, "switcher_disabled", errmsg.APIClusterSelectDisabled, "")
		return
	}
	var body struct {
		Context string `json:"context"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", errmsg.APIBadJSONBody, err.Error())
		return
	}
	if body.Context == "" {
		writeError(w, http.StatusBadRequest, "missing_context", errmsg.APIMissingContextName, "")
		return
	}
	if err := s.switcher.SelectContext(r.Context(), body.Context); err != nil {
		writeError(w, http.StatusBadRequest, "cluster_select_failed", errmsg.APIClusterSelectFailed, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"activeContext": body.Context})
}

