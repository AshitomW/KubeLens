package diagnostic

import "time"

// EvidenceRef links a finding or timeline entry back to observed Kubernetes data.
type EvidenceRef struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"` // event | pod_state | workload_state | node_condition | metrics | rollout
	Resource  ResourceRef    `json:"resource"`
	Timestamp time.Time      `json:"timestamp"`
	Summary   string         `json:"summary"`
	Source    string         `json:"source"`
	Details   map[string]any `json:"details,omitempty"`
}

// Finding represents a single deterministic rule evaluation result backed by facts.
type Finding struct {
	RuleID      string         `json:"ruleId"`
	Severity    Severity       `json:"severity"`
	Title       string         `json:"title"`
	Summary     string         `json:"summary"`
	Resource    ResourceRef    `json:"resource"`
	Facts       map[string]any `json:"facts,omitempty"`
	ObservedAt  time.Time      `json:"observedAt"`
	EvidenceIDs []string       `json:"evidenceIds,omitempty"`
}

// TimelineEvent represents a single point in a correlated incident timeline.
type TimelineEvent struct {
	Timestamp  time.Time   `json:"timestamp"`
	Kind       string      `json:"kind"`
	Severity   Severity    `json:"severity"`
	Summary    string      `json:"summary"`
	Resource   ResourceRef `json:"resource"`
	EvidenceID string      `json:"evidenceId,omitempty"`
}

// CorrelationWindow records the time bounds used to correlate evidence.
type CorrelationWindow struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// Assessment clearly distinguishes analytical interpretation/hypotheses from raw facts.
type Assessment struct {
	Statement        string     `json:"statement"`
	Confidence       Confidence `json:"confidence"`
	ConfidenceReason string     `json:"confidenceReason,omitempty"`
	IsHypothesis     bool       `json:"isHypothesis"`
}

// StatusTransition records an explicit audit entry when an engineer updates investigation status.
type StatusTransition struct {
	From      InvestigationStatus `json:"from"`
	To        InvestigationStatus `json:"to"`
	Actor     string              `json:"actor,omitempty"`
	Note      string              `json:"note,omitempty"`
	Timestamp time.Time           `json:"timestamp"`
}

// Investigation is the canonical diagnostic report shared identically by CLI and Web UI.
type Investigation struct {
	SchemaVersion     string              `json:"schemaVersion"`
	ID                string              `json:"id"`
	Fingerprint       string              `json:"fingerprint"`
	Cluster           string              `json:"cluster"`
	Target            ResourceRef         `json:"target"`
	Status            InvestigationStatus `json:"status"`
	HealthStatus      HealthStatus        `json:"healthStatus"`
	Severity          Severity            `json:"severity"`
	Title             string              `json:"title"`
	Summary           string              `json:"summary"`
	DetectedAt        time.Time           `json:"detectedAt"`
	UpdatedAt         time.Time           `json:"updatedAt"`
	SymptomClearedAt  *time.Time          `json:"symptomClearedAt,omitempty"`
	CorrelationWindow CorrelationWindow   `json:"correlationWindow"`
	Findings          []Finding           `json:"findings"`
	Evidence          []EvidenceRef       `json:"evidence"`
	Timeline          []TimelineEvent     `json:"timeline"`
	RelatedResources  []ResourceRef       `json:"relatedResources"`
	Assessment        Assessment          `json:"assessment"`
	RecommendedChecks []string            `json:"recommendedChecks"`
	StatusHistory     []StatusTransition  `json:"statusHistory,omitempty"`
	MetricsStatus     MetricsStatus       `json:"metricsStatus"`
	Freshness         Freshness           `json:"freshness"`
}

