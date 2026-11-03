package diagnostic

import "context"

// ScopeContext holds pre-resolved ownership relations for a target investigation
// so rules do not duplicate graph traversal logic.
type ScopeContext struct {
	Target   *ResourceRef
	Workload *WorkloadInfo
	Pods     []PodInfo
	Events   []EventInfo
	Nodes    []NodeInfo
	HPAs     []HPAInfo
}

// Rule evaluates a single deterministic diagnostic condition against a cluster snapshot.
type Rule interface {
	ID() string
	Name() string
	Evaluate(ctx context.Context, snap *ClusterSnapshot, scope ScopeContext) ([]Finding, []EvidenceRef)
}

// Registry maintains an ordered list of diagnostic rules.
type Registry struct {
	rules []Rule
}

// NewRegistry creates an empty rule registry.
func NewRegistry() *Registry {
	return &Registry{}
}

// Register appends a rule to the registry.
func (r *Registry) Register(rule Rule) {
	if rule == nil {
		return
	}
	r.rules = append(r.rules, rule)
}

// Rules returns a copy of registered rules in execution order.
func (r *Registry) Rules() []Rule {
	out := make([]Rule, len(r.rules))
	copy(out, r.rules)
	return out
}

