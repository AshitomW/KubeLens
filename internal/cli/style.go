package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"sigs.k8s.io/yaml"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// FormatOptions controls terminal styling and output format.
type FormatOptions struct {
	Output  string // table | json | yaml
	NoColor bool
	IsTTY   bool
}

func (o FormatOptions) useColor() bool {
	if o.NoColor || o.Output == "json" || o.Output == "yaml" {
		return false
	}
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	return o.IsTTY
}

func (o FormatOptions) colorize(code, s string) string {
	if !o.useColor() {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
}

func (o FormatOptions) bold(s string) string { return o.colorize("1", s) }
func (o FormatOptions) dim(s string) string  { return o.colorize("2", s) }

func (o FormatOptions) statusText(st diagnostic.HealthStatus) string {
	label := strings.ToUpper(string(st))
	switch st {
	case diagnostic.HealthHealthy:
		return o.colorize("32", label)
	case diagnostic.HealthDegraded:
		return o.colorize("33", label)
	case diagnostic.HealthFailing:
		return o.colorize("31", label)
	default:
		return o.colorize("90", label)
	}
}

func (o FormatOptions) severityTag(sev diagnostic.Severity) string {
	switch sev {
	case diagnostic.SeverityCritical:
		return o.colorize("31", "[CRITICAL]")
	case diagnostic.SeverityWarning:
		return o.colorize("33", "[WARNING]")
	case diagnostic.SeverityInfo:
		return o.colorize("34", "[INFO]")
	default:
		return o.colorize("90", "[UNKNOWN]")
	}
}

// RenderJSON emits clean, formatted JSON with zero ANSI codes.
func RenderJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// RenderYAML emits clean YAML with zero ANSI codes.
func RenderYAML(w io.Writer, v any) error {
	b, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	_, err = w.Write(b)
	return err
}

func fallback(s, d string) string {
	if strings.TrimSpace(s) == "" {
		return d
	}
	return s
}

func formatMem(b int64) string {
	if b <= 0 {
		return "0"
	}
	const mib = 1024 * 1024
	const gib = 1024 * mib
	if b >= gib {
		return fmt.Sprintf("%.1fGi", float64(b)/float64(gib))
	}
	return fmt.Sprintf("%dMi", b/mib)
}

func relativeAge(t time.Time) string {
	d := time.Since(t)
	if d < time.Minute {
		return fmt.Sprintf("%ds ago", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	}
	return fmt.Sprintf("%dh ago", int(d.Hours()))
}

func shortAge(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	d := time.Since(t)
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

