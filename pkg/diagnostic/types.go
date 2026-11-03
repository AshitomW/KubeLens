package diagnostic

import "time"

const SchemaVersion = "v1alpha1"

// Severity uses the shared vocabulary across CLI and Web UI.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityWarning  Severity = "warning"
	SeverityInfo     Severity = "info"
	SeverityUnknown  Severity = "unknown"
)

// Rank returns a numeric sort rank (higher = more severe).
func (s Severity) Rank() int {
	switch s {
	case SeverityCritical:
		return 3
	case SeverityWarning:
		return 2
	case SeverityInfo:
		return 1
	default:
		return 0
	}
}

// HealthStatus distinguishes unknown from healthy (unknown is never green).
type HealthStatus string

const (
	HealthHealthy  HealthStatus = "healthy"
	HealthDegraded HealthStatus = "degraded"
	HealthFailing  HealthStatus = "failing"
	HealthUnknown  HealthStatus = "unknown"
)

// InvestigationStatus represents the explicit lifecycle state of an investigation.
type InvestigationStatus string

const (
	StatusOpen          InvestigationStatus = "open"
	StatusInvestigating InvestigationStatus = "investigating"
	StatusResolved      InvestigationStatus = "resolved"
	StatusSuppressed    InvestigationStatus = "suppressed"
)

// ValidInvestigationStatus checks whether s is an allowed investigation lifecycle status.
func ValidInvestigationStatus(s InvestigationStatus) bool {
	switch s {
	case StatusOpen, StatusInvestigating, StatusResolved, StatusSuppressed:
		return true
	default:
		return false
	}
}

// Confidence describes how well-supported an assessment is.
type Confidence string

const (
	ConfidenceHigh   Confidence = "high"
	ConfidenceMedium Confidence = "medium"
	ConfidenceLow    Confidence = "low"
	ConfidenceNone   Confidence = "none"
)

// ConnectionState reflects the health of the Kubernetes API connection.
type ConnectionState string

const (
	ConnectionConnected    ConnectionState = "connected"
	ConnectionReconnecting ConnectionState = "reconnecting"
	ConnectionDisconnected ConnectionState = "disconnected"
)

// ResourceRef uniquely identifies a Kubernetes resource.
type ResourceRef struct {
	Kind      string `json:"kind"`
	Namespace string `json:"namespace,omitempty"`
	Name      string `json:"name"`
	UID       string `json:"uid,omitempty"`
}

// PartialError reports a scoped collection failure without silently hiding missing resources.
type PartialError struct {
	Resource string `json:"resource"`
	Message  string `json:"message"`
	Code     string `json:"code,omitempty"`
}

// Freshness describes how current a snapshot or API response is.
type Freshness struct {
	SyncedAt        time.Time       `json:"syncedAt"`
	Stale           bool            `json:"stale"`
	ConnectionState ConnectionState `json:"connectionState"`
	PartialErrors   []PartialError  `json:"partialErrors,omitempty"`
}

// MetricsStatus explicitly communicates whether real metrics were collected.
// Callers must never substitute zero values when Available is false.
type MetricsStatus struct {
	Available bool   `json:"available"`
	Source    string `json:"source"`
	Message   string `json:"message,omitempty"`
}

// OwnerRef mirrors Kubernetes metadata.ownerReferences.
type OwnerRef struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	UID  string `json:"uid"`
}

// ConditionInfo represents a normalized Kubernetes resource condition.
type ConditionInfo struct {
	Type               string    `json:"type"`
	Status             string    `json:"status"`
	Reason             string    `json:"reason,omitempty"`
	Message            string    `json:"message,omitempty"`
	LastTransitionTime time.Time `json:"lastTransitionTime,omitempty"`
}

