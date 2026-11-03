package diagnostic

import "time"

// MetricPoint represents a single timestamped data point for resource charts.
type MetricPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
}

// ResourceSeries holds time-series utilization alongside capacity/request/limit baselines.
type ResourceSeries struct {
	Unit        string        `json:"unit"` // millicores | bytes
	Source      string        `json:"source"`
	Window      string        `json:"window"`
	Current     *float64      `json:"current,omitempty"`
	Requests    *float64      `json:"requests,omitempty"`
	Limits      *float64      `json:"limits,omitempty"`
	Allocatable *float64      `json:"allocatable,omitempty"`
	Points      []MetricPoint `json:"points,omitempty"`
}

// OverviewSummary holds cluster-wide counters for the Overview strip and CLI status.
type OverviewSummary struct {
	HealthStatus      HealthStatus `json:"healthStatus"`
	NodesReady        int          `json:"nodesReady"`
	NodesNotReady     int          `json:"nodesNotReady"`
	NodesTotal        int          `json:"nodesTotal"`
	WorkloadsHealthy  int          `json:"workloadsHealthy"`
	WorkloadsDegraded int          `json:"workloadsDegraded"`
	WorkloadsFailing  int          `json:"workloadsFailing"`
	WorkloadsUnknown  int          `json:"workloadsUnknown"`
	CriticalFindings  int          `json:"criticalFindings"`
	WarningFindings   int          `json:"warningFindings"`
	InfoFindings      int          `json:"infoFindings"`
	UnknownDataCount  int          `json:"unknownDataCount"`
}

// ClusterOverview backs both `kubelens cluster status` and `/api/v1/overview`.
type ClusterOverview struct {
	Cluster              string          `json:"cluster"`
	Context              string          `json:"context,omitempty"`
	Namespace            string          `json:"namespace"` // "all" or specific namespace
	APIServerReachable   bool            `json:"apiServerReachable"`
	Summary              OverviewSummary `json:"summary"`
	MetricsStatus        MetricsStatus   `json:"metricsStatus"`
	CPUSeries            *ResourceSeries `json:"cpuSeries,omitempty"`
	MemorySeries         *ResourceSeries `json:"memorySeries,omitempty"`
	Workloads            []WorkloadInfo  `json:"workloads"`
	ActiveInvestigations []Investigation `json:"activeInvestigations"`
	RecentActivity       []EventInfo     `json:"recentActivity"`
	Freshness            Freshness       `json:"freshness"`
}

// ResourcePressureItem summarizes requests, limits, and optional usage for a workload or node.
type ResourcePressureItem struct {
	Resource          ResourceRef          `json:"resource"`
	Requirements      ResourceRequirements `json:"requirements"`
	Usage             *ResourceUsage       `json:"usage,omitempty"`
	CPUPercentOfLimit *float64             `json:"cpuPercentOfLimit,omitempty"`
	MemPercentOfLimit *float64             `json:"memPercentOfLimit,omitempty"`
	MissingCPULimit   bool                 `json:"missingCpuLimit,omitempty"`
	MissingMemLimit   bool                 `json:"missingMemLimit,omitempty"`
	Notes             []string             `json:"notes,omitempty"`
}

// ResourceAnalysis backs `kubelens resources analyze` and `/api/v1/resources/analyze`.
type ResourceAnalysis struct {
	Cluster       string                 `json:"cluster"`
	Namespace     string                 `json:"namespace"`
	MetricsStatus MetricsStatus          `json:"metricsStatus"`
	Items         []ResourcePressureItem `json:"items"`
	Freshness     Freshness              `json:"freshness"`
}

// TopologyNode represents a Kubernetes resource node in the verified relationship graph.
type TopologyNode struct {
	ID       string       `json:"id"`
	Resource ResourceRef  `json:"resource"`
	Status   HealthStatus `json:"status"`
	Label    string       `json:"label"`
	Subtitle string       `json:"subtitle,omitempty"`
}

// TopologyEdge represents a relationship verified directly from Kubernetes metadata.
type TopologyEdge struct {
	ID       string `json:"id"`
	Source   string `json:"source"`
	Target   string `json:"target"`
	Reason   string `json:"reason"` // owner_reference | selector_match | ingress_backend | scheduled_on
	Evidence string `json:"evidence"`
}

// TopologyGraph holds both graph nodes/edges and metadata freshness.
type TopologyGraph struct {
	Cluster   string         `json:"cluster"`
	Namespace string         `json:"namespace"`
	Nodes     []TopologyNode `json:"nodes"`
	Edges     []TopologyEdge `json:"edges"`
	Freshness Freshness      `json:"freshness"`
}

// SearchResult groups Cmd/Ctrl+K search hits across resources, investigations, and events.
type SearchResult struct {
	Query          string          `json:"query"`
	Resources      []ResourceRef   `json:"resources"`
	Investigations []Investigation `json:"investigations"`
	Events         []EventInfo     `json:"events"`
}

