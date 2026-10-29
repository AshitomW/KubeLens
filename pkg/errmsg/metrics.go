package errmsg

// Metrics provider availability and query error messages.
const (
	MetricsNotConfigured           = "Metrics provider is not configured."
	MetricsServerNotInitialized    = "metrics-server client is not initialized."
	MetricsServerUnavailable       = "metrics-server is unavailable; usage metrics are omitted."
	MetricsServerNotInstalled      = "metrics-server (metrics.k8s.io/v1beta1) is not installed in this cluster."
	MetricsServerUnreachable       = "unable to reach metrics-server: %s"
	PrometheusNotConfigured        = "Prometheus URL is not configured."
	PrometheusQueryFailed          = "unable to query Prometheus: %s"
	PrometheusUnexpectedStatus     = "Prometheus returned HTTP %d."
	PrometheusInvalidResponse      = "unable to decode Prometheus response: %s"
)

