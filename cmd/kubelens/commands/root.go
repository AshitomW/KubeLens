package commands

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/AshitomW/KubeLens/internal/cli"
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

// RootOptions holds persistent CLI flags shared across subcommands.
type RootOptions struct {
	Kubeconfig    string
	Context       string
	Namespace     string
	AllNamespaces bool
	Output        string
	SinceStr      string
	Since         time.Duration
	Selector      string
	Watch         bool
	NoColor       bool
	Debug         bool
	ServerURL     string
	FailOn        string
}

func (o *RootOptions) effectiveNamespace() string {
	if o.AllNamespaces {
		return ""
	}
	return o.Namespace
}

func (o *RootOptions) formatOpts(out io.Writer) cli.FormatOptions {
	isTTY := false
	if f, ok := out.(*os.File); ok {
		if fi, err := f.Stat(); err == nil {
			isTTY = (fi.Mode() & os.ModeCharDevice) != 0
		}
	}
	return cli.FormatOptions{
		Output:  strings.ToLower(o.Output),
		NoColor: o.NoColor,
		IsTTY:   isTTY,
	}
}

func (o *RootOptions) buildBackend() (cli.Backend, error) {
	if o.ServerURL != "" {
		return cli.NewHTTPBackend(o.ServerURL), nil
	}
	return cli.NewDirectBackend(o.Kubeconfig, o.Context)
}

func (o *RootOptions) validate() error {
	outFmt := strings.ToLower(o.Output)
	if outFmt != "table" && outFmt != "json" && outFmt != "yaml" {
		return cli.UsageError{Msg: fmt.Sprintf(errmsg.CLIInvalidOutputFormat, o.Output)}
	}
	if o.FailOn != "" {
		f := strings.ToLower(o.FailOn)
		if f != "critical" && f != "warning" {
			return cli.UsageError{Msg: fmt.Sprintf(errmsg.CLIInvalidFailOn, o.FailOn)}
		}
	}
	if o.SinceStr != "" {
		d, err := time.ParseDuration(o.SinceStr)
		if err != nil {
			return cli.UsageError{Msg: fmt.Sprintf(errmsg.CLIInvalidDuration, o.SinceStr, err)}
		}
		o.Since = d
	}
	return nil
}

func (o *RootOptions) checkFailOn(invs []diagnostic.Investigation) error {
	if o.FailOn == "" {
		return nil
	}
	threshold := diagnostic.SeverityCritical
	if strings.EqualFold(o.FailOn, "warning") {
		threshold = diagnostic.SeverityWarning
	}
	for _, inv := range invs {
		for _, f := range inv.Findings {
			if f.Severity.Rank() >= threshold.Rank() {
				return cli.ThresholdError{Msg: fmt.Sprintf(errmsg.CLIThresholdExceeded, strings.ToLower(o.FailOn))}
			}
		}
	}
	return nil
}

// NewRootCommand constructs the root `kubelens` Cobra command.
func NewRootCommand() (*cobra.Command, *RootOptions) {
	opts := &RootOptions{
		Output:        "table",
		AllNamespaces: true,
		SinceStr:      "1h",
		Since:         time.Hour,
		NoColor:       os.Getenv("NO_COLOR") != "",
	}

	root := &cobra.Command{
		Use:           "kubelens",
		Short:         "Kubernetes observability and root cause investigation platform",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Changed("namespace") && !cmd.Flags().Changed("all-namespaces") {
				opts.AllNamespaces = false
			}
			return opts.validate()
		},
	}

	pf := root.PersistentFlags()
	pf.StringVar(&opts.Kubeconfig, "kubeconfig", "", "Path to kubeconfig file")
	pf.StringVar(&opts.Context, "context", "", "Kubernetes context to inspect (never silently switched)")
	pf.StringVarP(&opts.Namespace, "namespace", "n", "", "Target Kubernetes namespace")
	pf.BoolVarP(&opts.AllNamespaces, "all-namespaces", "A", true, "Query all namespaces")
	pf.StringVarP(&opts.Output, "output", "o", "table", "Output format: table | json | yaml")
	pf.StringVar(&opts.SinceStr, "since", "1h", "Time window for events and correlation (e.g. 15m, 1h, 24h)")
	pf.StringVar(&opts.Selector, "selector", "", "Label selector filter")
	pf.BoolVar(&opts.Watch, "watch", false, "Stream updates until interrupted")
	pf.BoolVar(&opts.NoColor, "no-color", opts.NoColor, "Disable colored terminal output")
	pf.BoolVar(&opts.Debug, "debug", false, "Enable detailed diagnostic error output")
	pf.StringVar(&opts.ServerURL, "server", "", "Remote KubeLens API server URL (e.g. http://localhost:8080)")
	pf.StringVar(&opts.FailOn, "fail-on", "", "Exit with code 3 if findings meet threshold: critical | warning")

	root.AddCommand(
		newClusterCommand(opts),
		newWorkloadsCommand(opts),
		newInvestigateCommand(opts),
		newEventsCommand(opts),
		newNodesCommand(opts),
		newResourcesCommand(opts),
		newConfigCommand(opts),
		newServeCommand(opts),
		newVersionCommand(opts),
		newCompletionCommand(root),
	)

	return root, opts
}
