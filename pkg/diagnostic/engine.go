package diagnostic

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

// TimelineBuilderFunc decouples the timeline subpackage from the root package.
type TimelineBuilderFunc func(scope ScopeContext, evidence []EvidenceRef, window CorrelationWindow) []TimelineEvent

// Engine orchestrates deterministic rule evaluation, ownership correlation,
// timeline reconstruction, and structured investigation report synthesis.
type Engine struct {
	registry        *Registry
	window          time.Duration
	timelineBuilder TimelineBuilderFunc
}

// NewEngine constructs a diagnostic Engine with the given rule registry and correlation window.
func NewEngine(registry *Registry, window time.Duration, tb TimelineBuilderFunc) *Engine {
	if registry == nil {
		registry = NewRegistry()
	}
	if window <= 0 {
		window = 15 * time.Minute
	}
	if tb == nil {
		tb = defaultTimelineBuilder
	}
	return &Engine{
		registry:        registry,
		window:          window,
		timelineBuilder: tb,
	}
}

func defaultTimelineBuilder(_ ScopeContext, evidence []EvidenceRef, window CorrelationWindow) []TimelineEvent {
	out := make([]TimelineEvent, 0)
	for _, e := range evidence {
		if !e.Timestamp.IsZero() && (window.Start.IsZero() || !e.Timestamp.Before(window.Start)) {
			out = append(out, TimelineEvent{
				Timestamp:  e.Timestamp,
				Kind:       e.Type,
				Severity:   SeverityInfo,
				Summary:    e.Summary,
				Resource:   e.Resource,
				EvidenceID: e.ID,
			})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Timestamp.Before(out[j].Timestamp) })
	return out
}

// InvestigateTarget produces a canonical Investigation report for a specific resource.
func (e *Engine) InvestigateTarget(ctx context.Context, snap *ClusterSnapshot, target ResourceRef) (*Investigation, error) {
	if snap == nil {
		return nil, fmt.Errorf(errmsg.DiagSnapshotNil)
	}
	target.Kind = NormalizeKind(target.Kind)
	scope := ResolveScope(snap, target)
	if scope.Target == nil {
		return nil, fmt.Errorf(errmsg.DiagTargetNotFound, target.Kind, target.Name, target.Namespace)
	}

	allFindings := make([]Finding, 0)
	allEvidence := make([]EvidenceRef, 0)
	for _, rule := range e.registry.Rules() {
		f, ev := rule.Evaluate(ctx, snap, scope)
		allFindings = append(allFindings, f...)
		allEvidence = append(allEvidence, ev...)
	}

	evidence := dedupeEvidence(allEvidence)
	sort.SliceStable(allFindings, func(i, j int) bool {
		if allFindings[i].Severity.Rank() != allFindings[j].Severity.Rank() {
			return allFindings[i].Severity.Rank() > allFindings[j].Severity.Rank()
		}
		return allFindings[i].ObservedAt.Before(allFindings[j].ObservedAt)
	})

	refTime := snap.Freshness.SyncedAt
	if refTime.IsZero() {
		refTime = time.Now().UTC()
	}
	detectedAt := refTime
	if len(allFindings) > 0 {
		earliest := allFindings[0].ObservedAt
		for _, f := range allFindings {
			if !f.ObservedAt.IsZero() && (earliest.IsZero() || f.ObservedAt.Before(earliest)) {
				earliest = f.ObservedAt
			}
		}
		if !earliest.IsZero() {
			detectedAt = earliest
		}
	}

	window := CorrelationWindow{
		Start: detectedAt.Add(-e.window),
		End:   refTime,
	}
	tl := e.timelineBuilder(scope, evidence, window)
	if tl == nil {
		tl = []TimelineEvent{}
	}

	sev := SeverityInfo
	if len(allFindings) > 0 {
		sev = SeverityUnknown
		for _, f := range allFindings {
			if f.Severity.Rank() > sev.Rank() {
				sev = f.Severity
			}
		}
	}

	health := HealthHealthy
	if scope.Workload != nil {
		health = scope.Workload.Status
	} else if len(scope.Pods) == 1 && scope.Target.Kind == "Pod" {
		health = scope.Pods[0].Status
	} else if len(scope.Nodes) == 1 && scope.Target.Kind == "Node" {
		health = scope.Nodes[0].Status
	}
	if len(allFindings) > 0 && health == HealthHealthy {
		if sev == SeverityCritical {
			health = HealthFailing
		} else if sev == SeverityWarning {
			health = HealthDegraded
		}
	}

	related := collectRelatedResources(scope)
	if related == nil {
		related = []ResourceRef{}
	}
	title, summary := synthesizeSummary(*scope.Target, allFindings, scope.Workload, snap.MetricsStatus)
	assessment := synthesizeAssessment(allFindings, evidence, snap.MetricsStatus)
	checks := synthesizeRecommendedChecks(allFindings)
	if checks == nil {
		checks = []string{}
	}
	fp := computeFingerprint(snap.ClusterName, *scope.Target, allFindings)

	return &Investigation{
		SchemaVersion:     SchemaVersion,
		ID:                "INV-" + strings.ToUpper(fp[:8]),
		Fingerprint:       fp,
		Cluster:           snap.ClusterName,
		Target:            *scope.Target,
		Status:            StatusOpen,
		HealthStatus:      health,
		Severity:          sev,
		Title:             title,
		Summary:           summary,
		DetectedAt:        detectedAt,
		UpdatedAt:         refTime,
		CorrelationWindow: window,
		Findings:          allFindings,
		Evidence:          evidence,
		Timeline:          tl,
		RelatedResources:  related,
		Assessment:        assessment,
		RecommendedChecks: checks,
		MetricsStatus:     snap.MetricsStatus,
		Freshness:         snap.Freshness,
	}, nil
}

// InvestigateAll evaluates all workloads, standalone pods, and unhealthy nodes in snap
// and returns active investigations ordered by severity then recency.
func (e *Engine) InvestigateAll(ctx context.Context, snap *ClusterSnapshot) ([]Investigation, error) {
	if snap == nil {
		return nil, nil
	}

	ownedPods := make(map[string]bool)
	var targets []ResourceRef
	for _, w := range snap.Workloads {
		targets = append(targets, ResourceRef{Kind: w.Kind, Namespace: w.Namespace, Name: w.Name, UID: w.UID})
		scope := ResolveScope(snap, ResourceRef{Kind: w.Kind, Namespace: w.Namespace, Name: w.Name, UID: w.UID})
		for _, p := range scope.Pods {
			ownedPods[p.Namespace+"/"+p.Name] = true
		}
	}
	for _, p := range snap.Pods {
		if !ownedPods[p.Namespace+"/"+p.Name] && p.Status != HealthHealthy {
			targets = append(targets, ResourceRef{Kind: "Pod", Namespace: p.Namespace, Name: p.Name, UID: p.UID})
		}
	}
	for _, n := range snap.Nodes {
		if n.Status != HealthHealthy {
			targets = append(targets, ResourceRef{Kind: "Node", Name: n.Name, UID: n.UID})
		}
	}

	results := make([]Investigation, 0)
	for _, t := range targets {
		inv, err := e.InvestigateTarget(ctx, snap, t)
		if err != nil {
			continue
		}
		if len(inv.Findings) > 0 {
			results = append(results, *inv)
		}
	}

	sort.SliceStable(results, func(i, j int) bool {
		if results[i].Severity.Rank() != results[j].Severity.Rank() {
			return results[i].Severity.Rank() > results[j].Severity.Rank()
		}
		return results[i].UpdatedAt.After(results[j].UpdatedAt)
	})
	return results, nil
}
