package errmsg

// Diagnostic engine and snapshot evaluation error messages.
const (
	DiagSnapshotNil        = "cluster snapshot is nil"
	DiagTargetNotFound     = "%s/%s not found in namespace %q"
	DiagNodeNotFound       = "node %q not found"
	DiagWorkloadNotFound   = "%s/%s not found in namespace %q"
	DiagInvalidTargetKind  = "unsupported target kind %q"
	DiagCollectorNotReady  = "cluster snapshot collector is not ready"
)

