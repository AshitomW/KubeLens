package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

// Backend abstracts direct in-process diagnostic execution vs. remote --server HTTP API.
// Both paths produce identical canonical domain types.
type Backend interface {
	Overview(ctx context.Context, namespace string, since time.Duration) (diagnostic.ClusterOverview, error)
	Workloads(ctx context.Context, namespace, selector string) ([]diagnostic.WorkloadInfo, error)
	WorkloadDetail(ctx context.Context, namespace, kind, name string) (diagnostic.WorkloadInfo, error)
	Investigate(ctx context.Context, namespace, kind, name string, since time.Duration) (diagnostic.Investigation, error)
	ActiveInvestigations(ctx context.Context, namespace, selector string, since time.Duration) ([]diagnostic.Investigation, error)
	Events(ctx context.Context, namespace string, since time.Duration, eventType, reason, kind string) ([]diagnostic.EventInfo, error)
	Nodes(ctx context.Context) ([]diagnostic.NodeInfo, error)
	NodeDetail(ctx context.Context, name string) (diagnostic.NodeInfo, error)
	ResourceAnalysis(ctx context.Context, namespace string) (diagnostic.ResourceAnalysis, error)
}

// ParseTarget splits "deployment/api-service" into ("Deployment", "api-service").
func ParseTarget(arg string) (string, string, error) {
	parts := strings.SplitN(strings.TrimSpace(arg), "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", UsageError{Msg: fmt.Sprintf(errmsg.CLIInvalidTarget, arg)}
	}
	return diagnostic.NormalizeKind(parts[0]), parts[1], nil
}

