package errmsg

// Kubernetes client, kubeconfig, context, and API connectivity errors.
const (
	K8sClientNotInitialized  = "Kubernetes client is not initialized"
	K8sLoadKubeconfigFailed  = "unable to load kubeconfig: %w"
	K8sContextNotFound       = "context %q does not exist in kubeconfig"
	K8sNoActiveContext       = "no active Kubernetes context configured"
	K8sRBACForbidden         = "access denied by Kubernetes RBAC: %s"
	K8sUnauthorized          = "authentication failed: %s"
	K8sConnectionTimedOut    = "connection timed out"
	K8sCheckKubeconfigCtx    = "Verify your kubeconfig context."
	K8sCheckAPIServerReach   = "Check API server reachability."
	K8sCheckNetworkVPN       = "Verify network or VPN connectivity."
	K8sCheckRBACPermissions  = "Verify the active user or ServiceAccount has read-only permissions (get, list, watch)."
	K8sCheckRoleBindings     = "Check RoleBinding/ClusterRoleBinding configuration for the target namespace."
	K8sCheckRefreshAuth      = "Refresh your cluster credentials or cloud auth token."
	K8sCheckClientCerts      = "Verify client certificates or bearer tokens in your kubeconfig."
	K8sCheckClusterRunning   = "Confirm the Kubernetes cluster is running and the API server endpoint is correct."
	K8sCheckCtxAndNetwork    = "Verify your kubeconfig context and network connectivity."
	K8sCheckListContexts     = "List available contexts with `kubelens config contexts`."
	K8sCheckVerifyCtxFlag    = "Verify the --context value and KUBECONFIG path."
	K8sCheckSetContext       = "Pass --context <name> or set a current-context in your kubeconfig."
	K8sCheckValidKubeconfig  = "Verify KUBECONFIG points to a valid cluster configuration."
	K8sCheckKubeconfigFile   = "Verify your kubeconfig file and active context."
	K8sCheckReachAndPerms    = "Check API server reachability and permissions."
	K8sHintAuthCanI          = "Run `kubectl auth can-i list pods` to inspect permissions."
	K8sHintClusterInfoAuth   = "Run `kubectl cluster-info` to verify authentication."
	K8sHintClusterInfoTest   = "Run `kubectl cluster-info` to test the active context."
	K8sHintNoSilentSwitch    = "KubeLens never silently switches to another cluster context."
	K8sHintInspectContexts   = "Run `kubelens config contexts` to inspect available contexts."
	K8sHintDebugDiagnostics  = "Run with `--debug` for detailed diagnostics."
)

