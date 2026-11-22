package cli

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// RenderClusterStatus renders `kubelens cluster status`.
func RenderClusterStatus(w io.Writer, ov diagnostic.ClusterOverview, opts FormatOptions) {
	fmt.Fprintf(w, "%s\n\n", opts.bold("KubeLens  ·  Cluster Status"))

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "CLUSTER\t%s\n", fallback(ov.Cluster, "unknown"))
	if ov.Context != "" {
		fmt.Fprintf(tw, "CONTEXT\t%s\n", ov.Context)
	}
	ns := ov.Namespace
	if ns == "" || ns == "all" {
		ns = "all namespaces"
	}
	fmt.Fprintf(tw, "NAMESPACE\t%s\n", ns)
	conn := "Connected"
	if !ov.APIServerReachable {
		conn = "Disconnected"
	} else if ov.Freshness.Stale {
		conn = "Stale"
	}
	fmt.Fprintf(tw, "CONNECTION\t%s\n", conn)
	fmt.Fprintf(tw, "HEALTH\t%s\n", opts.statusText(ov.Summary.HealthStatus))
	if !ov.Freshness.SyncedAt.IsZero() {
		fmt.Fprintf(tw, "LAST SYNC\t%s\n", relativeAge(ov.Freshness.SyncedAt))
	}
	_ = tw.Flush()

	fmt.Fprintf(w, "\n%s\n", opts.bold("NODES"))
	fmt.Fprintf(w, "  Ready       %d / %d\n", ov.Summary.NodesReady, ov.Summary.NodesTotal)
	fmt.Fprintf(w, "  NotReady    %d\n", ov.Summary.NodesNotReady)

	fmt.Fprintf(w, "\n%s\n", opts.bold("WORKLOADS"))
	fmt.Fprintf(w, "  Healthy     %d\n", ov.Summary.WorkloadsHealthy)
	fmt.Fprintf(w, "  Degraded    %d\n", ov.Summary.WorkloadsDegraded)
	fmt.Fprintf(w, "  Failing     %d\n", ov.Summary.WorkloadsFailing)
	fmt.Fprintf(w, "  Unknown     %d\n", ov.Summary.WorkloadsUnknown)

	fmt.Fprintf(w, "\n%s\n", opts.bold("ACTIVE FINDINGS"))
	fmt.Fprintf(w, "  CRITICAL    %d\n", ov.Summary.CriticalFindings)
	fmt.Fprintf(w, "  WARNING     %d\n", ov.Summary.WarningFindings)
	fmt.Fprintf(w, "  INFO        %d\n", ov.Summary.InfoFindings)

	if !ov.MetricsStatus.Available {
		fmt.Fprintf(w, "\n%s %s\n", opts.dim("METRICS:"), fallback(ov.MetricsStatus.Message, "unavailable"))
	}
	if len(ov.Freshness.PartialErrors) > 0 {
		fmt.Fprintf(w, "\n%s\n", opts.bold("PARTIAL COLLECTION WARNINGS"))
		for _, pe := range ov.Freshness.PartialErrors {
			fmt.Fprintf(w, "  - %s: %s\n", pe.Resource, pe.Message)
		}
	}
	if len(ov.ActiveInvestigations) > 0 {
		fmt.Fprintf(w, "\nRun `kubelens investigate --active` to inspect active findings.\n")
	}
}

