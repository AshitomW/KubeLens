package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// RenderWorkloadsTable renders `kubelens workloads list`.
func RenderWorkloadsTable(w io.Writer, workloads []diagnostic.WorkloadInfo, opts FormatOptions) {
	if len(workloads) == 0 {
		fmt.Fprintln(w, "No workloads found in the selected scope.")
		return
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NAMESPACE\tKIND\tNAME\tREADY\tSTATUS\tAGE")
	for _, wl := range workloads {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%d/%d\t%s\t%s\n",
			wl.Namespace, wl.Kind, wl.Name, wl.Ready, wl.Desired, opts.statusText(wl.Status), shortAge(wl.CreatedAt))
	}
	_ = tw.Flush()
	fmt.Fprintf(w, "\n%d workloads\n", len(workloads))
}

// RenderWorkloadDetail renders `kubelens workloads get`.
func RenderWorkloadDetail(w io.Writer, wl diagnostic.WorkloadInfo, opts FormatOptions) {
	fmt.Fprintf(w, "%s\n\n", opts.bold("KubeLens  ·  Workload Detail"))
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "Target\t%s/%s\n", wl.Kind, wl.Name)
	fmt.Fprintf(tw, "Namespace\t%s\n", wl.Namespace)
	fmt.Fprintf(tw, "Status\t%s\n", opts.statusText(wl.Status))
	fmt.Fprintf(tw, "Replicas\t%d desired / %d ready / %d available\n", wl.Desired, wl.Ready, wl.Available)
	if wl.Revision != "" {
		fmt.Fprintf(tw, "Revision\t%s\n", wl.Revision)
	}
	if len(wl.Images) > 0 {
		fmt.Fprintf(tw, "Images\t%s\n", strings.Join(wl.Images, ", "))
	}
	_ = tw.Flush()

	if len(wl.Pods) > 0 {
		fmt.Fprintf(w, "\n%s\n", opts.bold("PODS"))
		ptw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		fmt.Fprintln(ptw, "  NAME\tREADY\tRESTARTS\tSTATUS\tNODE")
		for _, p := range wl.Pods {
			readyStr := "false"
			if p.Ready {
				readyStr = "true"
			}
			fmt.Fprintf(ptw, "  %s\t%s\t%d\t%s\t%s\n",
				p.Name, readyStr, p.RestartCount, opts.statusText(p.Status), fallback(p.NodeName, "-"))
		}
		_ = ptw.Flush()
	}
}

