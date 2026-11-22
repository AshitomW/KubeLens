package commands

import (
	"github.com/spf13/cobra"

	"github.com/AshitomW/KubeLens/internal/cli"
)

func newResourcesCommand(opts *RootOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "resources",
		Short: "Analyze workload resource requests, limits, and utilization",
	}

	analyzeCmd := &cobra.Command{
		Use:   "analyze",
		Short: "Compare configured requests/limits against live usage when available",
		RunE: func(cmd *cobra.Command, _ []string) error {
			backend, err := opts.buildBackend()
			if err != nil {
				return err
			}
			ra, err := backend.ResourceAnalysis(cmd.Context(), opts.effectiveNamespace())
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			switch opts.Output {
			case "json":
				return cli.RenderJSON(out, ra)
			case "yaml":
				return cli.RenderYAML(out, ra)
			default:
				cli.RenderResourceAnalysis(out, ra, opts.formatOpts(out))
			}
			return nil
		},
	}

	cmd.AddCommand(analyzeCmd)
	return cmd
}

