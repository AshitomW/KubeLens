package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/AshitomW/KubeLens/internal/cli"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

func newWorkloadsCommand(opts *RootOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workloads",
		Short: "List and inspect Kubernetes workloads",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List Deployments, StatefulSets, and DaemonSets",
		RunE: func(cmd *cobra.Command, _ []string) error {
			backend, err := opts.buildBackend()
			if err != nil {
				return err
			}
			wls, err := backend.Workloads(cmd.Context(), opts.effectiveNamespace(), opts.Selector)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			switch opts.Output {
			case "json":
				return cli.RenderJSON(out, wls)
			case "yaml":
				return cli.RenderYAML(out, wls)
			default:
				cli.RenderWorkloadsTable(out, wls, opts.formatOpts(out))
			}
			return nil
		},
	}

	getCmd := &cobra.Command{
		Use:   "get <kind>/<name>",
		Short: "Inspect a single workload with its owned pods and events",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return cli.UsageError{Msg: fmt.Sprintf(errmsg.CLIMissingArgs, "<kind>/<name>")}
			}
			kind, name, err := cli.ParseTarget(args[0])
			if err != nil {
				return err
			}
			backend, err := opts.buildBackend()
			if err != nil {
				return err
			}
			wl, err := backend.WorkloadDetail(cmd.Context(), opts.effectiveNamespace(), kind, name)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			switch opts.Output {
			case "json":
				return cli.RenderJSON(out, wl)
			case "yaml":
				return cli.RenderYAML(out, wl)
			default:
				cli.RenderWorkloadDetail(out, wl, opts.formatOpts(out))
			}
			return nil
		},
	}

	cmd.AddCommand(listCmd, getCmd)
	return cmd
}

