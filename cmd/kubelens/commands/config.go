package commands

import (
	"fmt"
	"sort"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/AshitomW/KubeLens/internal/cli"
	"github.com/AshitomW/KubeLens/internal/kubernetes"
)

func newConfigCommand(opts *RootOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Inspect kubeconfig contexts available to KubeLens",
	}

	contextsCmd := &cobra.Command{
		Use:   "contexts",
		Short: "List available Kubernetes contexts (no credentials exposed)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			contexts, _, err := kubernetes.ListContexts(opts.Kubeconfig)
			if err != nil {
				return err
			}
			sort.Slice(contexts, func(i, j int) bool { return contexts[i].Name < contexts[j].Name })
			out := cmd.OutOrStdout()
			switch opts.Output {
			case "json":
				return cli.RenderJSON(out, contexts)
			case "yaml":
				return cli.RenderYAML(out, contexts)
			default:
				tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
				fmt.Fprintln(tw, "CURRENT\tNAME\tCLUSTER\tNAMESPACE")
				for _, c := range contexts {
					cur := ""
					if c.Current {
						cur = "*"
					}
					fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", cur, c.Name, c.Cluster, c.Namespace)
				}
				return tw.Flush()
			}
		},
	}

	currentCmd := &cobra.Command{
		Use:   "current",
		Short: "Print the current kubeconfig context",
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, current, err := kubernetes.ListContexts(opts.Kubeconfig)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), current)
			return err
		},
	}

	cmd.AddCommand(contextsCmd, currentCmd)
	return cmd
}

