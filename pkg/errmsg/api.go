package errmsg

// HTTP API server, request validation, handler, and SSE streaming error messages.
const (
	APIBadJSONBody             = "invalid JSON request body"
	APIMissingTargetFields     = "target kind and name are required"
	APIMissingContextName      = "context name is required"
	APIInvalidStatus           = "status must be one of: open, investigating, resolved, suppressed"
	APIClusterSelectFailed     = "unable to switch Kubernetes context"
	APIClusterSelectDisabled   = "cluster switching is not configured on this server"
	APIInternalError           = "internal server error"
	APINotFound                = "resource not found"
	APISSENotSupported         = "streaming is not supported by the underlying response writer"
	APIServerListenFailed      = "API server failed to listen on %s: %w"
	APIInvestigationRunFailed  = "unable to run investigation"
	APIEventQueryFailed        = "unable to query stored events"
	APIInvestigationListFailed = "unable to list investigations"
	APIStatusUpdateFailed      = "unable to update investigation status"
	APISnapshotUnavailable     = "cluster snapshot is currently unavailable"
)

