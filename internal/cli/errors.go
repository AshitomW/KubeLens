package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/AshitomW/KubeLens/internal/kubernetes"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

// Exit codes documented for CI/CD integration and predictable automation.
const (
	ExitOK                = 0 // Command succeeded (even when findings exist unless --fail-on is set)
	ExitRuntimeError      = 1 // Connection, API, or runtime error
	ExitUsageError        = 2 // Invalid flags or arguments
	ExitFindingsThreshold = 3 // --fail-on threshold met or exceeded
)

// UsageError indicates invalid CLI arguments or flags (exit code 2).
type UsageError struct {
	Msg string
}

func (e UsageError) Error() string { return e.Msg }

// ThresholdError indicates --fail-on matched findings (exit code 3).
type ThresholdError struct {
	Msg string
}

func (e ThresholdError) Error() string { return e.Msg }

// ExitCodeForError maps domain errors to documented CLI exit codes.
func ExitCodeForError(err error) int {
	if err == nil {
		return ExitOK
	}
	var ue UsageError
	if errors.As(err, &ue) {
		return ExitUsageError
	}
	var te ThresholdError
	if errors.As(err, &te) {
		return ExitFindingsThreshold
	}
	return ExitRuntimeError
}

// PrintError renders concise, actionable errors without stack traces unless debug is true.
func PrintError(w io.Writer, err error, debug bool) {
	if err == nil {
		return
	}
	var ce *kubernetes.ClusterError
	if errors.As(err, &ce) {
		fmt.Fprintf(w, errmsg.CLIErrorPrefix, ce.Cause)
		if ce.Context != "" {
			fmt.Fprintf(w, errmsg.CLIErrorContextLine, ce.Context)
		}
		if len(ce.Checks) > 0 {
			fmt.Fprint(w, errmsg.CLIErrorChecksHeader)
			for _, c := range ce.Checks {
				fmt.Fprintf(w, errmsg.CLIErrorCheckItem, c)
			}
		}
		if ce.Hint != "" {
			fmt.Fprintf(w, errmsg.CLIErrorHintLine, ce.Hint)
		}
		if debug && ce.Err != nil {
			fmt.Fprintf(w, errmsg.CLIErrorDebugLine, ce.Err)
		}
		return
	}

	fmt.Fprintf(w, errmsg.CLIErrorSimple, err.Error())
}
