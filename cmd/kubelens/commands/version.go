package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/AshitomW/KubeLens/internal/cli"
	"github.com/AshitomW/KubeLens/internal/version"
)

func newVersionCommand(opts *RootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print KubeLens version metadata",
		RunE: func(cmd *cobra.Command, _ []string) error {
			info := version.Get()
			out := cmd.OutOrStdout()
			switch opts.Output {
			case "json":
				return cli.RenderJSON(out, info)
			case "yaml":
				return cli.RenderYAML(out, info)
			default:
				_, err := fmt.Fprintf(out, "kubelens %s (commit %s, built %s)\n", info.Version, info.Commit, info.BuildDate)
				return err
			}
		},
	}
}
