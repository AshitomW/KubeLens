package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/AshitomW/KubeLens/internal/cli"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

func newNodesCommand(opts *RootOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nodes",
		Short: "List and inspect cluster nodes",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List nodes with status, allocatable capacity, and pod counts",
		RunE: func(cmd *cobra.Command, _ []string) error {
			backend, err := opts.buildBackend()
			if err != nil {
				return err
			}
			nodes, err := backend.Nodes(cmd.Context())
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			switch opts.Output {
			case "json":
				return cli.RenderJSON(out, nodes)
			case "yaml":
				return cli.RenderYAML(out, nodes)
			default:
				cli.RenderNodesTable(out, nodes, opts.formatOpts(out))
			}
			return nil
		},
	}

	getCmd := &cobra.Command{
		Use:   "get <name>",
		Short: "Inspect a single node's conditions, capacity, and scheduled pods",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return cli.UsageError{Msg: fmt.Sprintf(errmsg.CLIMissingArgs, "<name>")}
			}
			backend, err := opts.buildBackend()
			if err != nil {
				return err
			}
			node, err := backend.NodeDetail(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			switch opts.Output {
			case "json":
				return cli.RenderJSON(out, node)
			case "yaml":
				return cli.RenderYAML(out, node)
			default:
				cli.RenderNodeDetail(out, node, opts.formatOpts(out))
			}
			return nil
		},
	}

	cmd.AddCommand(listCmd, getCmd)
	return cmd
}

