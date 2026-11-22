package commands

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/AshitomW/KubeLens/internal/cli"
	"github.com/AshitomW/KubeLens/internal/kubernetes"
)

func newClusterCommand(opts *RootOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cluster",
		Short: "Inspect cluster status and connection details",
	}

	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Display cluster health, node counts, workload distribution, and active findings",
		RunE: func(cmd *cobra.Command, _ []string) error {
			backend, err := opts.buildBackend()
			if err != nil {
				return err
			}
			ov, err := backend.Overview(cmd.Context(), opts.effectiveNamespace(), opts.Since)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			switch opts.Output {
			case "json":
				return cli.RenderJSON(out, ov)
			case "yaml":
				return cli.RenderYAML(out, ov)
			default:
				cli.RenderClusterStatus(out, ov, opts.formatOpts(out))
			}
			return opts.checkFailOn(ov.ActiveInvestigations)
		},
	}

	infoCmd := &cobra.Command{
		Use:   "info",
		Short: "Display active kubeconfig cluster metadata (no credentials)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			bundle, err := kubernetes.NewClient(opts.Kubeconfig, opts.Context)
			if err != nil {
				return err
			}
			info := map[string]any{
				"cluster":   bundle.ClusterName,
				"context":   bundle.ContextName,
				"apiServer": bundle.APIServer,
				"inCluster": bundle.InCluster,
			}
			out := cmd.OutOrStdout()
			switch opts.Output {
			case "json":
				return cli.RenderJSON(out, info)
			case "yaml":
				return cli.RenderYAML(out, info)
			default:
				tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
				fmt.Fprintf(tw, "CLUSTER\t%s\n", bundle.ClusterName)
				fmt.Fprintf(tw, "CONTEXT\t%s\n", bundle.ContextName)
				fmt.Fprintf(tw, "API SERVER\t%s\n", bundle.APIServer)
				fmt.Fprintf(tw, "IN-CLUSTER\t%t\n", bundle.InCluster)
				return tw.Flush()
			}
		},
	}

	cmd.AddCommand(statusCmd, infoCmd)
	return cmd
}

