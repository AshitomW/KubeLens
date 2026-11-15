package api

import (
	"github.com/prometheus/client_golang/prometheus"
)

// SelfMetrics exposes KubeLens's own operational metrics at /metrics.
type SelfMetrics struct {
	Registry             *prometheus.Registry
	HTTPRequestsTotal    *prometheus.CounterVec
	HTTPRequestDuration  *prometheus.HistogramVec
	SyncDurationSeconds  prometheus.Histogram
	ActiveInvestigations prometheus.Gauge
	SSEClients           prometheus.Gauge
}

func NewSelfMetrics() *SelfMetrics {
	reg := prometheus.NewRegistry()
	m := &SelfMetrics{
		Registry: reg,
		HTTPRequestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "kubelens_http_requests_total",
			Help: "Total HTTP requests handled by the KubeLens API server.",
		}, []string{"method", "path", "status"}),
		HTTPRequestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "kubelens_http_request_duration_seconds",
			Help:    "HTTP request latency histogram.",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "path"}),
		SyncDurationSeconds: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "kubelens_sync_duration_seconds",
			Help:    "Duration of diagnostic sync and persistence cycles.",
			Buckets: prometheus.DefBuckets,
		}),
		ActiveInvestigations: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "kubelens_active_investigations",
			Help: "Number of open or investigating findings currently stored.",
		}),
		SSEClients: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "kubelens_sse_clients",
			Help: "Number of currently connected SSE stream subscribers.",
		}),
	}
	reg.MustRegister(
		m.HTTPRequestsTotal,
		m.HTTPRequestDuration,
		m.SyncDurationSeconds,
		m.ActiveInvestigations,
		m.SSEClients,
	)
	return m
}

