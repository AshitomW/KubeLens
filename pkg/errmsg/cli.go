package errmsg

// CLI argument validation, output formatting, and HTTP backend error messages.
const (
	CLIInvalidTarget         = "invalid target %q: expected <kind>/<name>, e.g. deployment/api-service"
	CLIInvalidOutputFormat   = "invalid --output %q: expected table, json, or yaml"
	CLIInvalidFailOn         = "invalid --fail-on %q: expected critical or warning"
	CLITargetOrActiveReq     = "specify a target (<kind>/<name>) or pass --active"
	CLIThresholdExceeded     = "findings met or exceeded --fail-on %s threshold"
	CLIErrorPrefix           = "Error: %s.\n\n"
	CLIErrorSimple           = "Error: %s\n"
	CLIErrorContextLine      = "Context: %s\n"
	CLIErrorChecksHeader     = "\nChecks:\n"
	CLIErrorCheckItem        = "  - %s\n"
	CLIErrorHintLine         = "\n%s\n"
	CLIErrorDebugLine        = "\nDebug detail: %v\n"
	CLIHTTPRequestFailed     = "request to KubeLens API server %s failed: %w"
	CLIHTTPUnexpectedStatus  = "KubeLens API server returned HTTP %d: %s"
	CLIHTTPDecodeFailed      = "unable to decode KubeLens API response: %w"
	CLIInvalidDuration       = "invalid --since duration %q: %v"
	CLIMissingArgs           = "missing required argument: %s"
	CLICompletionShellErr    = "unsupported shell %q: expected bash, zsh, or fish"
)

