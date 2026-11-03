package diagnostic

import "time"

// ResourceUsage holds observed CPU and memory usage for a container, pod, or node.
type ResourceUsage struct {
	CPUMilli    int64     `json:"cpuMilli"`
	MemoryBytes int64     `json:"memoryBytes"`
	Timestamp   time.Time `json:"timestamp"`
}

// ResourceRequirements holds configured Kubernetes requests and limits.
type ResourceRequirements struct {
	CPURequestMilli    int64 `json:"cpuRequestMilli,omitempty"`
	CPULimitMilli      int64 `json:"cpuLimitMilli,omitempty"`
	MemoryRequestBytes int64 `json:"memoryRequestBytes,omitempty"`
	MemoryLimitBytes   int64 `json:"memoryLimitBytes,omitempty"`
}

// ContainerState holds current and last termination state for a container.
type ContainerState struct {
	Name                    string               `json:"name"`
	Image                   string               `json:"image"`
	Ready                   bool                 `json:"ready"`
	RestartCount            int32                `json:"restartCount"`
	State                   string               `json:"state"` // waiting | running | terminated | unknown
	WaitingReason           string               `json:"waitingReason,omitempty"`
	WaitingMessage          string               `json:"waitingMessage,omitempty"`
	LastTerminationReason   string               `json:"lastTerminationReason,omitempty"`
	LastTerminationExitCode int32                `json:"lastTerminationExitCode,omitempty"`
	LastTerminationMessage  string               `json:"lastTerminationMessage,omitempty"`
	LastTerminatedAt        time.Time            `json:"lastTerminatedAt,omitempty"`
	StartedAt               time.Time            `json:"startedAt,omitempty"`
	Resources               ResourceRequirements `json:"resources"`
	Usage                   *ResourceUsage       `json:"usage,omitempty"`
}

// PodInfo captures pod status and container state relevant for diagnostics and exploration.
type PodInfo struct {
	UID            string            `json:"uid"`
	Name           string            `json:"name"`
	Namespace      string            `json:"namespace"`
	NodeName       string            `json:"nodeName,omitempty"`
	Phase          string            `json:"phase"`
	Ready          bool              `json:"ready"`
	RestartCount   int32             `json:"restartCount"`
	Status         HealthStatus      `json:"status"`
	StatusReason   string            `json:"statusReason,omitempty"`
	Labels         map[string]string `json:"labels,omitempty"`
	Annotations    map[string]string `json:"annotations,omitempty"`
	OwnerRefs      []OwnerRef        `json:"ownerRefs,omitempty"`
	Conditions     []ConditionInfo   `json:"conditions,omitempty"`
	Containers     []ContainerState  `json:"containers,omitempty"`
	InitContainers []ContainerState  `json:"initContainers,omitempty"`
	CreatedAt      time.Time         `json:"createdAt"`
	StartTime      time.Time         `json:"startTime,omitempty"`
	YAML           string            `json:"yaml,omitempty"`
}

// ReplicaSetInfo tracks rollout revisions owned by Deployments.
type ReplicaSetInfo struct {
	UID       string            `json:"uid"`
	Name      string            `json:"name"`
	Namespace string            `json:"namespace"`
	Revision  string            `json:"revision,omitempty"`
	Replicas  int32             `json:"replicas"`
	Ready     int32             `json:"ready"`
	Available int32             `json:"available"`
	Images    []string          `json:"images,omitempty"`
	Labels    map[string]string `json:"labels,omitempty"`
	OwnerRefs []OwnerRef        `json:"ownerRefs,omitempty"`
	CreatedAt time.Time         `json:"createdAt"`
}

// RolloutSnapshot records an observed workload revision change over time.
type RolloutSnapshot struct {
	ID         int64     `json:"id,omitempty"`
	Namespace  string    `json:"namespace"`
	Kind       string    `json:"kind"`
	Name       string    `json:"name"`
	Revision   string    `json:"revision,omitempty"`
	Images     []string  `json:"images,omitempty"`
	Replicas   int32     `json:"replicas"`
	ObservedAt time.Time `json:"observedAt"`
}

// WorkloadInfo unifies Deployments, StatefulSets, and DaemonSets for CLI and UI exploration.
type WorkloadInfo struct {
	UID            string               `json:"uid"`
	Kind           string               `json:"kind"` // Deployment | StatefulSet | DaemonSet | Pod
	Name           string               `json:"name"`
	Namespace      string               `json:"namespace"`
	Desired        int32                `json:"desired"`
	Ready          int32                `json:"ready"`
	Available      int32                `json:"available"`
	Updated        int32                `json:"updated"`
	Status         HealthStatus         `json:"status"`
	LatestFinding  string               `json:"latestFinding,omitempty"`
	ActiveFindings int                  `json:"activeFindings"`
	Revision       string               `json:"revision,omitempty"`
	Images         []string             `json:"images,omitempty"`
	Selector       map[string]string    `json:"selector,omitempty"`
	Labels         map[string]string    `json:"labels,omitempty"`
	Annotations    map[string]string    `json:"annotations,omitempty"`
	Conditions     []ConditionInfo      `json:"conditions,omitempty"`
	Resources      ResourceRequirements `json:"resources"`
	Usage          *ResourceUsage       `json:"usage,omitempty"`
	CreatedAt      time.Time            `json:"createdAt"`
	Pods           []PodInfo            `json:"pods,omitempty"`
	ReplicaSets    []ReplicaSetInfo     `json:"replicaSets,omitempty"`
	Events         []EventInfo          `json:"events,omitempty"`
	History        []RolloutSnapshot    `json:"history,omitempty"`
	YAML           string               `json:"yaml,omitempty"`
}

// TaintInfo describes a Kubernetes node taint.
type TaintInfo struct {
	Key    string `json:"key"`
	Value  string `json:"value,omitempty"`
	Effect string `json:"effect"`
}

// NodeInfo captures node readiness, capacity, pressure conditions, and usage.
type NodeInfo struct {
	UID                 string            `json:"uid"`
	Name                string            `json:"name"`
	Status              HealthStatus      `json:"status"`
	Ready               bool              `json:"ready"`
	Unschedulable       bool              `json:"unschedulable,omitempty"`
	Roles               []string          `json:"roles,omitempty"`
	KubeletVersion      string            `json:"kubeletVersion,omitempty"`
	CPUCapacityMilli    int64             `json:"cpuCapacityMilli"`
	CPUAllocatableMilli int64             `json:"cpuAllocatableMilli"`
	MemCapacityBytes    int64             `json:"memCapacityBytes"`
	MemAllocatableBytes int64             `json:"memAllocatableBytes"`
	PodCount            int               `json:"podCount"`
	Labels              map[string]string `json:"labels,omitempty"`
	Taints              []TaintInfo       `json:"taints,omitempty"`
	Conditions          []ConditionInfo   `json:"conditions,omitempty"`
	Usage               *ResourceUsage    `json:"usage,omitempty"`
	CreatedAt           time.Time         `json:"createdAt"`
	Events              []EventInfo       `json:"events,omitempty"`
	Pods                []PodInfo         `json:"pods,omitempty"`
}

// ServiceInfo captures Service selector metadata for topology and endpoint diagnostics.
type ServiceInfo struct {
	UID       string            `json:"uid"`
	Name      string            `json:"name"`
	Namespace string            `json:"namespace"`
	Type      string            `json:"type"`
	Selector  map[string]string `json:"selector,omitempty"`
	Ports     []int32           `json:"ports,omitempty"`
	Labels    map[string]string `json:"labels,omitempty"`
	CreatedAt time.Time         `json:"createdAt"`
}

// IngressInfo captures Ingress backend Service links for evidence-backed topology.
type IngressInfo struct {
	UID             string    `json:"uid"`
	Name            string    `json:"name"`
	Namespace       string    `json:"namespace"`
	Hosts           []string  `json:"hosts,omitempty"`
	BackendServices []string  `json:"backendServices,omitempty"`
	CreatedAt       time.Time `json:"createdAt"`
}

// HPAInfo captures autoscaler target metadata for correlation.
type HPAInfo struct {
	UID             string `json:"uid"`
	Name            string `json:"name"`
	Namespace       string `json:"namespace"`
	TargetKind      string `json:"targetKind"`
	TargetName      string `json:"targetName"`
	MinReplicas     int32  `json:"minReplicas"`
	MaxReplicas     int32  `json:"maxReplicas"`
	CurrentReplicas int32  `json:"currentReplicas"`
	DesiredReplicas int32  `json:"desiredReplicas"`
}

// EventInfo normalizes a Kubernetes Event.
type EventInfo struct {
	ID              string      `json:"id"`
	UID             string      `json:"uid,omitempty"`
	Namespace       string      `json:"namespace"`
	Type            string      `json:"type"` // Normal | Warning
	Reason          string      `json:"reason"`
	Message         string      `json:"message"`
	InvolvedObject  ResourceRef `json:"involvedObject"`
	Count           int32       `json:"count"`
	FirstTimestamp  time.Time   `json:"firstTimestamp,omitempty"`
	LastTimestamp   time.Time   `json:"lastTimestamp"`
	Source          string      `json:"source,omitempty"`
	InvestigationID string      `json:"investigationId,omitempty"`
}

// RetentionMeta describes event storage boundaries and gaps.
type RetentionMeta struct {
	OldestStoredAt  *time.Time `json:"oldestStoredAt,omitempty"`
	RetentionWindow string     `json:"retentionWindow"`
	Note            string     `json:"note,omitempty"`
}

// ClusterSnapshot is the immutable diagnostic input produced by collectors.
type ClusterSnapshot struct {
	ClusterName   string                              `json:"clusterName"`
	ContextName   string                              `json:"contextName"`
	APIServer     string                              `json:"apiServer,omitempty"`
	Namespaces    []string                            `json:"namespaces,omitempty"`
	Nodes         []NodeInfo                          `json:"nodes,omitempty"`
	Workloads     []WorkloadInfo                      `json:"workloads,omitempty"`
	ReplicaSets   []ReplicaSetInfo                    `json:"replicaSets,omitempty"`
	Pods          []PodInfo                           `json:"pods,omitempty"`
	Services      []ServiceInfo                       `json:"services,omitempty"`
	Ingresses     []IngressInfo                       `json:"ingresses,omitempty"`
	HPAs          []HPAInfo                           `json:"hpas,omitempty"`
	Events        []EventInfo                         `json:"events,omitempty"`
	PodMetrics    map[string]map[string]ResourceUsage `json:"-"`
	NodeMetrics   map[string]ResourceUsage            `json:"-"`
	MetricsStatus MetricsStatus                       `json:"metricsStatus"`
	Freshness     Freshness                           `json:"freshness"`
}

