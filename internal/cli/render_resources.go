package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// RenderResourceAnalysis renders `kubelens resources analyze`.
func RenderResourceAnalysis(w io.Writer, ra diagnostic.ResourceAnalysis, opts FormatOptions) {
	fmt.Fprintf(w, "%s\n\n", opts.bold("KubeLens  ·  Resource Analysis"))
	if !ra.MetricsStatus.Available {
		fmt.Fprintf(w, "Metrics: unavailable (%s)\n\n", fallback(ra.MetricsStatus.Message, "not configured"))
	}
	if len(ra.Items) == 0 {
		fmt.Fprintln(w, "No workloads found in the selected scope.")
		return
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NAMESPACE\tRESOURCE\tCPU_REQ\tCPU_LIM\tMEM_REQ\tMEM_LIM\tUSAGE\tNOTES")
	for _, it := range ra.Items {
		usageStr := "unavailable"
		if it.Usage != nil {
			usageStr = fmt.Sprintf("%dm / %s", it.Usage.CPUMilli, formatMem(it.Usage.MemoryBytes))
		}
		fmt.Fprintf(tw, "%s\t%s/%s\t%dm\t%dm\t%s\t%s\t%s\t%s\n",
			it.Resource.Namespace,
			it.Resource.Kind, it.Resource.Name,
			it.Requirements.CPURequestMilli,
			it.Requirements.CPULimitMilli,
			formatMem(it.Requirements.MemoryRequestBytes),
			formatMem(it.Requirements.MemoryLimitBytes),
			usageStr,
			strings.Join(it.Notes, "; "),
		)
	}
	_ = tw.Flush()
}

