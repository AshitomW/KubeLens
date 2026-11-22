package commands

import (
	"github.com/spf13/cobra"

	"github.com/AshitomW/KubeLens/internal/cli"
)

func newEventsCommand(opts *RootOptions) *cobra.Command {
	var eventType, reason, kind string

	cmd := &cobra.Command{
		Use:   "events",
		Short: "Inspect and filter Kubernetes infrastructure events",
		RunE: func(cmd *cobra.Command, _ []string) error {
			backend, err := opts.buildBackend()
			if err != nil {
				return err
			}
			events, err := backend.Events(cmd.Context(), opts.effectiveNamespace(), opts.Since, eventType, reason, kind)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			switch opts.Output {
			case "json":
				return cli.RenderJSON(out, events)
			case "yaml":
				return cli.RenderYAML(out, events)
			default:
				cli.RenderEventsTable(out, events, opts.formatOpts(out))
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&eventType, "type", "", "Filter by event type (Normal | Warning)")
	cmd.Flags().StringVar(&reason, "reason", "", "Filter by event reason (e.g. OOMKilled, FailedScheduling)")
	cmd.Flags().StringVar(&kind, "kind", "", "Filter by involved object kind (e.g. Pod, Deployment)")
	return cmd
}

