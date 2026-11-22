package commands

import (
	"github.com/spf13/cobra"

	"github.com/AshitomW/KubeLens/internal/cli"
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

func newInvestigateCommand(opts *RootOptions) *cobra.Command {
	var active bool

	cmd := &cobra.Command{
		Use:   "investigate [<kind>/<name>]",
		Short: "Run deterministic root-cause investigation on a resource or all active findings",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !active && len(args) == 0 {
				return cli.UsageError{Msg: errmsg.CLITargetOrActiveReq}
			}
			backend, err := opts.buildBackend()
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fOpts := opts.formatOpts(out)

			if active {
				invs, err := backend.ActiveInvestigations(cmd.Context(), opts.effectiveNamespace(), opts.Selector, opts.Since)
				if err != nil {
					return err
				}
				switch opts.Output {
				case "json":
					err = cli.RenderJSON(out, invs)
				case "yaml":
					err = cli.RenderYAML(out, invs)
				default:
					cli.RenderInvestigationsTable(out, invs, fOpts)
				}
				if err != nil {
					return err
				}
				return opts.checkFailOn(invs)
			}

			kind, name, err := cli.ParseTarget(args[0])
			if err != nil {
				return err
			}
			inv, err := backend.Investigate(cmd.Context(), opts.effectiveNamespace(), kind, name, opts.Since)
			if err != nil {
				return err
			}
			switch opts.Output {
			case "json":
				err = cli.RenderJSON(out, inv)
			case "yaml":
				err = cli.RenderYAML(out, inv)
			default:
				cli.RenderInvestigation(out, inv, fOpts)
			}
			if err != nil {
				return err
			}
			return opts.checkFailOn([]diagnostic.Investigation{inv})
		},
	}

	cmd.Flags().BoolVar(&active, "active", false, "Investigate all active unhealthy workloads and resources")
	return cmd
}

