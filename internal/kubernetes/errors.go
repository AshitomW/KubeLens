package kubernetes

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

// ClusterError describes a Kubernetes connectivity, auth, or configuration error
// with actionable checks suitable for both CLI and API responses.
type ClusterError struct {
	Context string   `json:"context,omitempty"`
	Cause   string   `json:"cause"`
	Checks  []string `json:"checks,omitempty"`
	Hint    string   `json:"hint,omitempty"`
	Err     error    `json:"-"`
}

func (e *ClusterError) Error() string {
	return e.Cause
}

func (e *ClusterError) Unwrap() error {
	return e.Err
}

// ClassifyError converts raw client-go/network errors into structured ClusterError values.
func ClassifyError(contextName string, err error) error {
	if err == nil {
		return nil
	}
	var ce *ClusterError
	if errors.As(err, &ce) {
		return err
	}

	msg := err.Error()
	lower := strings.ToLower(msg)

	switch {
	case apierrors.IsForbidden(err):
		return &ClusterError{
			Context: contextName,
			Cause:   fmt.Sprintf(errmsg.K8sRBACForbidden, msg),
			Checks: []string{
				errmsg.K8sCheckRBACPermissions,
				errmsg.K8sCheckRoleBindings,
			},
			Hint: errmsg.K8sHintAuthCanI,
			Err:  err,
		}
	case apierrors.IsUnauthorized(err):
		return &ClusterError{
			Context: contextName,
			Cause:   fmt.Sprintf(errmsg.K8sUnauthorized, msg),
			Checks: []string{
				errmsg.K8sCheckRefreshAuth,
				errmsg.K8sCheckClientCerts,
			},
			Hint: errmsg.K8sHintClusterInfoAuth,
			Err:  err,
		}
	case errors.Is(err, context.DeadlineExceeded) || isTimeout(err) || strings.Contains(lower, "timeout"):
		return &ClusterError{
			Context: contextName,
			Cause:   errmsg.K8sConnectionTimedOut,
			Checks: []string{
				errmsg.K8sCheckKubeconfigCtx,
				errmsg.K8sCheckAPIServerReach,
				errmsg.K8sCheckNetworkVPN,
			},
			Hint: errmsg.K8sHintClusterInfoTest,
			Err:  err,
		}
	case strings.Contains(lower, "connection refused") || strings.Contains(lower, "no such host") || strings.Contains(lower, "eof"):
		return &ClusterError{
			Context: contextName,
			Cause:   msg,
			Checks: []string{
				errmsg.K8sCheckClusterRunning,
				errmsg.K8sCheckCtxAndNetwork,
			},
			Hint: errmsg.K8sHintClusterInfoTest,
			Err:  err,
		}
	case strings.Contains(lower, "context") && strings.Contains(lower, "does not exist"):
		return &ClusterError{
			Context: contextName,
			Cause:   msg,
			Checks: []string{
				errmsg.K8sCheckListContexts,
				errmsg.K8sCheckVerifyCtxFlag,
			},
			Hint: errmsg.K8sHintNoSilentSwitch,
			Err:  err,
		}
	default:
		return &ClusterError{
			Context: contextName,
			Cause:   msg,
			Checks: []string{
				errmsg.K8sCheckKubeconfigFile,
				errmsg.K8sCheckReachAndPerms,
			},
			Hint: errmsg.K8sHintDebugDiagnostics,
			Err:  err,
		}
	}
}

func isTimeout(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}
