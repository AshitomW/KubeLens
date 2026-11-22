package cli

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// RenderEventsTable renders `kubelens events`.
func RenderEventsTable(w io.Writer, events []diagnostic.EventInfo, _ FormatOptions) {
	if len(events) == 0 {
		fmt.Fprintln(w, "No events found in the selected scope and time window.")
		return
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "TIME\tTYPE\tREASON\tOBJECT\tNAMESPACE\tCOUNT\tMESSAGE")
	for _, ev := range events {
		msg := ev.Message
		if len(msg) > 90 {
			msg = msg[:87] + "..."
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s/%s\t%s\t%d\t%s\n",
			ev.LastTimestamp.Local().Format("15:04:05"),
			ev.Type,
			ev.Reason,
			ev.InvolvedObject.Kind, ev.InvolvedObject.Name,
			fallback(ev.Namespace, "-"),
			ev.Count,
			msg,
		)
	}
	_ = tw.Flush()
	fmt.Fprintf(w, "\n%d event(s)\n", len(events))
}

