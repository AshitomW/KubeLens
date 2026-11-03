package metrics

import (
	"context"
	"time"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

// Provider abstracts optional metrics sources (metrics-server, Prometheus, or unavailable).
type Provider interface {
	Name() string
	Collect(ctx context.Context, namespace string) (
		podMetrics map[string]map[string]diagnostic.ResourceUsage,
		nodeMetrics map[string]diagnostic.ResourceUsage,
		status diagnostic.MetricsStatus,
	)
}

// TimeSeriesProvider is implemented by backends (e.g. Prometheus) that supply historical series.
type TimeSeriesProvider interface {
	TimeSeries(ctx context.Context, namespace string, window time.Duration) (
		cpu *diagnostic.ResourceSeries,
		mem *diagnostic.ResourceSeries,
		status diagnostic.MetricsStatus,
	)
}

// UnavailableProvider explicitly reports that metrics are not configured.
type UnavailableProvider struct {
	Reason string
}

func (u UnavailableProvider) Name() string { return "none" }

func (u UnavailableProvider) Collect(_ context.Context, _ string) (
	map[string]map[string]diagnostic.ResourceUsage,
	map[string]diagnostic.ResourceUsage,
	diagnostic.MetricsStatus,
) {
	msg := u.Reason
	if msg == "" {
		msg = errmsg.MetricsNotConfigured
	}
	return nil, nil, diagnostic.MetricsStatus{
		Available: false,
		Source:    "none",
		Message:   msg,
	}
}
