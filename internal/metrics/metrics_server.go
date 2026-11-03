package metrics

import (
	"context"
	"fmt"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	metricsv "k8s.io/metrics/pkg/client/clientset/versioned"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

// MetricsServerProvider reads point-in-time usage from metrics.k8s.io/v1beta1.
// If metrics-server is absent or inaccessible, it reports Available=false without returning zeros.
type MetricsServerProvider struct {
	client metricsv.Interface
}

// NewMetricsServerProvider constructs a provider backed by k8s.io/metrics.
func NewMetricsServerProvider(client metricsv.Interface) *MetricsServerProvider {
	return &MetricsServerProvider{client: client}
}

func (m *MetricsServerProvider) Name() string { return "metrics-server" }

func (m *MetricsServerProvider) Collect(ctx context.Context, namespace string) (
	map[string]map[string]diagnostic.ResourceUsage,
	map[string]diagnostic.ResourceUsage,
	diagnostic.MetricsStatus,
) {
	if m == nil || m.client == nil {
		return nil, nil, diagnostic.MetricsStatus{
			Available: false,
			Source:    "metrics-server",
			Message:   errmsg.MetricsServerNotInitialized,
		}
	}

	podMetricsList, err := m.client.MetricsV1beta1().PodMetricses(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		msg := errmsg.MetricsServerUnavailable
		lower := strings.ToLower(err.Error())
		if strings.Contains(lower, "could not find the requested resource") || strings.Contains(lower, "the server could not find") {
			msg = errmsg.MetricsServerNotInstalled
		} else {
			msg = fmt.Sprintf(errmsg.MetricsServerUnreachable, err.Error())
		}
		return nil, nil, diagnostic.MetricsStatus{
			Available: false,
			Source:    "metrics-server",
			Message:   msg,
		}
	}

	podMap := make(map[string]map[string]diagnostic.ResourceUsage, len(podMetricsList.Items))
	for _, pm := range podMetricsList.Items {
		key := pm.Namespace + "/" + pm.Name
		containers := make(map[string]diagnostic.ResourceUsage, len(pm.Containers))
		for _, c := range pm.Containers {
			containers[c.Name] = diagnostic.ResourceUsage{
				CPUMilli:    c.Usage.Cpu().MilliValue(),
				MemoryBytes: c.Usage.Memory().Value(),
				Timestamp:   pm.Timestamp.Time,
			}
		}
		podMap[key] = containers
	}

	nodeMap := make(map[string]diagnostic.ResourceUsage)
	nodeMetricsList, nodeErr := m.client.MetricsV1beta1().NodeMetricses().List(ctx, metav1.ListOptions{})
	if nodeErr == nil {
		for _, nm := range nodeMetricsList.Items {
			nodeMap[nm.Name] = diagnostic.ResourceUsage{
				CPUMilli:    nm.Usage.Cpu().MilliValue(),
				MemoryBytes: nm.Usage.Memory().Value(),
				Timestamp:   nm.Timestamp.Time,
			}
		}
	}

	return podMap, nodeMap, diagnostic.MetricsStatus{
		Available: true,
		Source:    "metrics-server",
	}
}
