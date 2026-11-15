package metrics

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

// PrometheusProvider queries a Prometheus HTTP API for time-series CPU and memory utilization.
type PrometheusProvider struct {
	baseURL string
	client  *http.Client
}

// NewPrometheusProvider constructs a Prometheus time-series metrics provider.
func NewPrometheusProvider(baseURL string) *PrometheusProvider {
	return &PrometheusProvider{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (p *PrometheusProvider) Name() string { return "prometheus" }

func (p *PrometheusProvider) Collect(_ context.Context, _ string) (
	map[string]map[string]diagnostic.ResourceUsage,
	map[string]diagnostic.ResourceUsage,
	diagnostic.MetricsStatus,
) {
	if p == nil || p.baseURL == "" {
		return nil, nil, diagnostic.MetricsStatus{
			Available: false,
			Source:    "prometheus",
			Message:   errmsg.PrometheusNotConfigured,
		}
	}
	return nil, nil, diagnostic.MetricsStatus{
		Available: true,
		Source:    "prometheus",
	}
}

type promRangeResponse struct {
	Status string `json:"status"`
	Data   struct {
		ResultType string `json:"resultType"`
		Result     []struct {
			Values [][]any `json:"values"`
		} `json:"result"`
	} `json:"data"`
}

func (p *PrometheusProvider) TimeSeries(ctx context.Context, namespace string, window time.Duration) (
	*diagnostic.ResourceSeries,
	*diagnostic.ResourceSeries,
	diagnostic.MetricsStatus,
) {
	if p == nil || p.baseURL == "" {
		return nil, nil, diagnostic.MetricsStatus{
			Available: false,
			Source:    "prometheus",
			Message:   errmsg.PrometheusNotConfigured,
		}
	}
	if window <= 0 {
		window = time.Hour
	}

	nsFilter := ""
	if namespace != "" && namespace != "all" {
		nsFilter = fmt.Sprintf(`namespace="%s",`, namespace)
	}
	cpuQuery := fmt.Sprintf(`sum(rate(container_cpu_usage_seconds_total{%scontainer!=""}[5m])) * 1000`, nsFilter)
	memQuery := fmt.Sprintf(`sum(container_memory_working_set_bytes{%scontainer!=""})`, nsFilter)

	end := time.Now().UTC()
	start := end.Add(-window)
	step := "60s"
	if window > 6*time.Hour {
		step = "300s"
	}

	cpuPoints, err := p.queryRange(ctx, cpuQuery, start, end, step)
	if err != nil {
		return nil, nil, diagnostic.MetricsStatus{
			Available: false,
			Source:    "prometheus",
			Message:   err.Error(),
		}
	}
	memPoints, err := p.queryRange(ctx, memQuery, start, end, step)
	if err != nil {
		return nil, nil, diagnostic.MetricsStatus{
			Available: false,
			Source:    "prometheus",
			Message:   err.Error(),
		}
	}

	cpuSeries := buildSeries("millicores", window.String(), cpuPoints)
	memSeries := buildSeries("bytes", window.String(), memPoints)

	return cpuSeries, memSeries, diagnostic.MetricsStatus{
		Available: true,
		Source:    "prometheus",
	}
}

func (p *PrometheusProvider) queryRange(ctx context.Context, promQL string, start, end time.Time, step string) ([]diagnostic.MetricPoint, error) {
	q := url.Values{}
	q.Set("query", promQL)
	q.Set("start", strconv.FormatInt(start.Unix(), 10))
	q.Set("end", strconv.FormatInt(end.Unix(), 10))
	q.Set("step", step)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+"/api/v1/query_range?"+q.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf(errmsg.PrometheusQueryFailed, err.Error())
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf(errmsg.PrometheusQueryFailed, err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(errmsg.PrometheusUnexpectedStatus, resp.StatusCode)
	}

	var decoded promRangeResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, fmt.Errorf(errmsg.PrometheusInvalidResponse, err.Error())
	}

	if len(decoded.Data.Result) == 0 {
		return nil, nil
	}
	points := make([]diagnostic.MetricPoint, 0, len(decoded.Data.Result[0].Values))
	for _, pair := range decoded.Data.Result[0].Values {
		if len(pair) != 2 {
			continue
		}
		tsFloat, ok1 := pair[0].(float64)
		valStr, ok2 := pair[1].(string)
		if !ok1 || !ok2 {
			continue
		}
		val, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			continue
		}
		points = append(points, diagnostic.MetricPoint{
			Timestamp: time.Unix(int64(tsFloat), 0).UTC(),
			Value:     val,
		})
	}
	return points, nil
}

func buildSeries(unit, window string, points []diagnostic.MetricPoint) *diagnostic.ResourceSeries {
	s := &diagnostic.ResourceSeries{
		Unit:   unit,
		Source: "prometheus",
		Window: window,
		Points: points,
	}
	if len(points) > 0 {
		cur := points[len(points)-1].Value
		s.Current = &cur
	}
	return s
}

