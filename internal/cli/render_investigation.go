package cli

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// RenderInvestigation renders a single canonical Investigation report.
func RenderInvestigation(w io.Writer, inv diagnostic.Investigation, opts FormatOptions) {
	fmt.Fprintf(w, "%s\n\n", opts.bold("KubeLens  ·  Investigation"))
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "ID\t%s\n", inv.ID)
	fmt.Fprintf(tw, "Target\t%s/%s\n", inv.Target.Kind, inv.Target.Name)
	if inv.Target.Namespace != "" {
		fmt.Fprintf(tw, "Namespace\t%s\n", inv.Target.Namespace)
	}
	fmt.Fprintf(tw, "Status\t%s\n", opts.statusText(inv.HealthStatus))
	if !inv.DetectedAt.IsZero() {
		fmt.Fprintf(tw, "Detected\t%s\n", inv.DetectedAt.Local().Format("15:04:05"))
	}
	_ = tw.Flush()

	fmt.Fprintf(w, "\n%s\n", opts.bold("SUMMARY"))
	fmt.Fprintf(w, "  %s\n", inv.Summary)

	fmt.Fprintf(w, "\n%s\n", opts.bold("FINDINGS"))
	if len(inv.Findings) > 0 {
		for _, f := range inv.Findings {
			fmt.Fprintf(w, "\n  %s %s\n", opts.severityTag(f.Severity), f.Title)
			fmt.Fprintf(w, "    Rule: %s\n", f.RuleID)
			fmt.Fprintf(w, "    %s\n", f.Summary)
			if !f.ObservedAt.IsZero() {
				fmt.Fprintf(w, "    Observed: %s\n", f.ObservedAt.Local().Format("15:04:05"))
			}
		}
	} else {
		fmt.Fprintln(w, "  None detected in the selected scope and time window.")
	}

	if len(inv.Timeline) > 0 {
		fmt.Fprintf(w, "\n%s\n", opts.bold("CORRELATED TIMELINE"))
		for _, ev := range inv.Timeline {
			fmt.Fprintf(w, "  %s  %s\n", ev.Timestamp.Local().Format("15:04:05"), ev.Summary)
		}
	}

	fmt.Fprintf(w, "\n%s\n", opts.bold("ASSESSMENT"))
	label := "Analysis"
	if inv.Assessment.IsHypothesis {
		label = "Hypothesis"
	}
	fmt.Fprintf(w, "  [%s · Confidence: %s] %s\n", label, inv.Assessment.Confidence, inv.Assessment.Statement)
	if inv.Assessment.ConfidenceReason != "" {
		fmt.Fprintf(w, "  Basis: %s\n", inv.Assessment.ConfidenceReason)
	}

	if len(inv.RecommendedChecks) > 0 {
		fmt.Fprintf(w, "\n%s\n", opts.bold("RECOMMENDED CHECKS"))
		for i, c := range inv.RecommendedChecks {
			fmt.Fprintf(w, "  %d. %s\n", i+1, c)
		}
	}

	fmt.Fprintf(w, "\n%s\n", opts.bold("EVIDENCE"))
	evCounts := map[string]int{}
	for _, e := range inv.Evidence {
		evCounts[e.Type]++
	}
	fmt.Fprintf(w, "  %d evidence item(s) (%d event, %d pod_state, %d workload_state, %d metrics)\n",
		len(inv.Evidence), evCounts["event"], evCounts["pod_state"], evCounts["workload_state"], evCounts["metrics"])
	if !inv.MetricsStatus.Available {
		fmt.Fprintf(w, "  Metrics: unavailable (%s)\n", fallback(inv.MetricsStatus.Message, "not configured"))
	}
	fmt.Fprintln(w, "\nRun with `--output json` for machine-readable results.")
}

// RenderInvestigationsTable renders `kubelens investigate --active`.
func RenderInvestigationsTable(w io.Writer, invs []diagnostic.Investigation, opts FormatOptions) {
	if len(invs) == 0 {
		fmt.Fprintln(w, "No active investigations detected in the selected scope.")
		return
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tSEVERITY\tTARGET\tNAMESPACE\tSTATUS\tSIGNALS\tTITLE")
	for _, inv := range invs {
		fmt.Fprintf(tw, "%s\t%s\t%s/%s\t%s\t%s\t%d\t%s\n",
			inv.ID,
			opts.severityTag(inv.Severity),
			inv.Target.Kind, inv.Target.Name,
			fallback(inv.Target.Namespace, "-"),
			inv.Status,
			len(inv.Evidence),
			inv.Title,
		)
	}
	_ = tw.Flush()
	fmt.Fprintf(w, "\n%d active investigation(s)\n", len(invs))
}

