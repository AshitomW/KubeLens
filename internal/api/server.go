package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/AshitomW/KubeLens/internal/collector"
	"github.com/AshitomW/KubeLens/internal/kubernetes"
	"github.com/AshitomW/KubeLens/internal/metrics"
	"github.com/AshitomW/KubeLens/internal/storage"
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// SnapshotSource decouples the API server from live informer watches for testing.
type SnapshotSource interface {
	Latest() *diagnostic.ClusterSnapshot
	Refresh(ctx context.Context) (*diagnostic.ClusterSnapshot, error)
}

// ClusterSwitcher handles explicit user-triggered cluster context switches.
type ClusterSwitcher interface {
	ListContexts() ([]kubernetes.ContextInfo, string, error)
	SelectContext(ctx context.Context, contextName string) error
}

// Options configures the KubeLens HTTP REST & SSE API server.
type Options struct {
	Snapshot      SnapshotSource
	Engine        *diagnostic.Engine
	Store         storage.Store
	Hub           *collector.Hub
	Switcher      ClusterSwitcher
	TimeSeries    metrics.TimeSeriesProvider
	Logger        *slog.Logger
	EventRetention time.Duration
	Kubeconfig    string
}

// Server serves KubeLens REST endpoints, SSE live updates, probes, and /metrics.
type Server struct {
	router     chi.Router
	snapshot   SnapshotSource
	engine     *diagnostic.Engine
	store      storage.Store
	hub        *collector.Hub
	switcher   ClusterSwitcher
	timeSeries metrics.TimeSeriesProvider
	metrics    *SelfMetrics
	logger     *slog.Logger
	retention  time.Duration
	kubeconfig string
}

func NewServer(opts Options) *Server {
	hub := opts.Hub
	if hub == nil {
		hub = collector.NewHub()
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.Default()
	}
	ret := opts.EventRetention
	if ret <= 0 {
		ret = 7 * 24 * time.Hour
	}

	s := &Server{
		snapshot:   opts.Snapshot,
		engine:     opts.Engine,
		store:      opts.Store,
		hub:        hub,
		switcher:   opts.Switcher,
		timeSeries: opts.TimeSeries,
		metrics:    NewSelfMetrics(),
		logger:     logger,
		retention:  ret,
		kubeconfig: opts.Kubeconfig,
	}

	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	r.Use(corsMiddleware)
	r.Use(s.instrumentMiddleware)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/readyz", func(w http.ResponseWriter, _ *http.Request) {
		if s.snapshot == nil || s.snapshot.Latest() == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	r.Handle("/metrics", promhttp.HandlerFor(s.metrics.Registry, promhttp.HandlerOpts{}))

	r.Route("/api/v1", func(api chi.Router) {
		api.Get("/clusters", s.handleListClusters)
		api.Post("/clusters/select", s.handleSelectCluster)
		api.Get("/overview", s.handleOverview)
		api.Get("/workloads", s.handleListWorkloads)
		api.Get("/workloads/{namespace}/{kind}/{name}", s.handleGetWorkload)
		api.Get("/investigations", s.handleListInvestigations)
		api.Get("/investigations/{id}", s.handleGetInvestigation)
		api.Post("/investigations/run", s.handleRunInvestigation)
		api.Patch("/investigations/{id}/status", s.handleUpdateInvestigationStatus)
		api.Get("/events", s.handleListEvents)
		api.Get("/nodes", s.handleListNodes)
		api.Get("/nodes/{name}", s.handleGetNode)
		api.Get("/resources/analyze", s.handleResourceAnalysis)
		api.Get("/topology", s.handleTopology)
		api.Get("/search", s.handleSearch)
		api.Get("/stream", s.handleStream)
	})

	s.router = r
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}

func (s *Server) instrumentMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		dur := time.Since(start).Seconds()
		path := r.URL.Path
		if r.URL.Path != "/stream" && r.URL.Path != "/api/v1/stream" {
			s.metrics.HTTPRequestDuration.WithLabelValues(r.Method, path).Observe(dur)
		}
		s.metrics.HTTPRequestsTotal.WithLabelValues(r.Method, path, strconv.Itoa(ww.Status())).Inc()
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type apiErrorBody struct {
	Error struct {
		Code    string   `json:"code"`
		Message string   `json:"message"`
		Cause   string   `json:"cause,omitempty"`
		Checks  []string `json:"checks,omitempty"`
	} `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, msg, cause string, checks ...string) {
	var body apiErrorBody
	body.Error.Code = code
	body.Error.Message = msg
	body.Error.Cause = cause
	body.Error.Checks = checks
	writeJSON(w, status, body)
}

func parseSinceParam(raw string, fallback time.Duration) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback
	}
	if d, err := time.ParseDuration(raw); err == nil && d > 0 {
		return d
	}
	return fallback
}

func normalizeNS(ns string) string {
	ns = strings.TrimSpace(ns)
	if ns == "" || strings.EqualFold(ns, "all") {
		return ""
	}
	return ns
}

