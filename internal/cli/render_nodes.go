package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// RenderNodesTable renders `kubelens nodes list`.
func RenderNodesTable(w io.Writer, nodes []diagnostic.NodeInfo, opts FormatOptions) {
	if len(nodes) == 0 {
		fmt.Fprintln(w, "No nodes found.")
		return
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tSTATUS\tROLES\tCPU_ALLOC\tMEM_ALLOC\tPODS\tVERSION")
	for _, n := range nodes {
		roles := strings.Join(n.Roles, ",")
		if roles == "" {
			roles = "<none>"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%dm\t%s\t%d\t%s\n",
			n.Name,
			opts.statusText(n.Status),
			roles,
			n.CPUAllocatableMilli,
			formatMem(n.MemAllocatableBytes),
			n.PodCount,
			fallback(n.KubeletVersion, "-"),
		)
	}
	_ = tw.Flush()
}

// RenderNodeDetail renders `kubelens nodes get <name>`.
func RenderNodeDetail(w io.Writer, n diagnostic.NodeInfo, opts FormatOptions) {
	fmt.Fprintf(w, "%s\n\n", opts.bold("KubeLens  ·  Node Detail"))
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "Name\t%s\n", n.Name)
	fmt.Fprintf(tw, "Status\t%s\n", opts.statusText(n.Status))
	fmt.Fprintf(tw, "CPU\t%dm allocatable / %dm capacity\n", n.CPUAllocatableMilli, n.CPUCapacityMilli)
	fmt.Fprintf(tw, "Memory\t%s allocatable / %s capacity\n", formatMem(n.MemAllocatableBytes), formatMem(n.MemCapacityBytes))
	fmt.Fprintf(tw, "Pods\t%d scheduled\n", n.PodCount)
	if n.KubeletVersion != "" {
		fmt.Fprintf(tw, "Kubelet\t%s\n", n.KubeletVersion)
	}
	_ = tw.Flush()

	if len(n.Conditions) > 0 {
		fmt.Fprintf(w, "\n%s\n", opts.bold("CONDITIONS"))
		for _, c := range n.Conditions {
			fmt.Fprintf(w, "  %-20s %-8s %s\n", c.Type, c.Status, c.Reason)
		}
	}
}

