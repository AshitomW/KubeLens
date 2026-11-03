package rules

import (
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// DefaultRegistry returns a Registry populated with all built-in diagnostic rules.
func DefaultRegistry() *diagnostic.Registry {
	reg := diagnostic.NewRegistry()
	reg.Register(OOMKilledRule{})
	reg.Register(CrashLoopRule{})
	reg.Register(ImagePullRule{})
	reg.Register(SchedulingRule{})
	reg.Register(DeploymentDegradedRule{})
	reg.Register(ReadinessProbeRule{})
	reg.Register(NodeHealthRule{})
	reg.Register(RolloutRegressionRule{})
	reg.Register(ResourceLimitsRule{})
	reg.Register(ServiceEndpointsRule{})
	return reg
}

