package kubernetes

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	metricsv "k8s.io/metrics/pkg/client/clientset/versioned"

	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

// ContextInfo summarizes an available kubeconfig context without exposing credentials.
type ContextInfo struct {
	Name      string `json:"name"`
	Cluster   string `json:"cluster"`
	Namespace string `json:"namespace,omitempty"`
	Current   bool   `json:"current"`
}

// ClientBundle groups read-only Kubernetes clients and resolved cluster metadata.
type ClientBundle struct {
	Clientset     kubernetes.Interface
	MetricsClient metricsv.Interface
	Config        *rest.Config
	ContextName   string
	ClusterName   string
	APIServer     string
	DefaultNS     string
	InCluster     bool
}

// DefaultKubeconfigPath resolves KUBECONFIG or ~/.kube/config without checking existence.
func DefaultKubeconfigPath(explicit string) string {
	if explicit != "" {
		return explicit
	}
	if env := os.Getenv("KUBECONFIG"); env != "" {
		return env
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".kube", "config")
	}
	return ""
}

// NewClient creates a read-only Kubernetes client bundle using kubeconfig or in-cluster config.
// When contextName is explicitly specified and does not exist, it returns a ClusterError
// rather than silently falling back to another cluster.
func NewClient(kubeconfigPath, contextName string) (*ClientBundle, error) {
	resolvedPath := DefaultKubeconfigPath(kubeconfigPath)

	// Only attempt in-cluster config when no explicit kubeconfig/context was supplied.
	if kubeconfigPath == "" && contextName == "" && os.Getenv("KUBECONFIG") == "" {
		if cfg, err := rest.InClusterConfig(); err == nil {
			return buildBundle(cfg, "in-cluster", "in-cluster", "default", true)
		}
	}

	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	if resolvedPath != "" {
		rules.ExplicitPath = resolvedPath
	}

	overrides := &clientcmd.ConfigOverrides{}
	if contextName != "" {
		overrides.CurrentContext = contextName
	}

	rawCfg, err := rules.Load()
	if err != nil {
		return nil, ClassifyError(contextName, fmt.Errorf(errmsg.K8sLoadKubeconfigFailed, err))
	}

	activeCtx := rawCfg.CurrentContext
	if contextName != "" {
		if _, ok := rawCfg.Contexts[contextName]; !ok {
			return nil, &ClusterError{
				Context: contextName,
				Cause:   fmt.Sprintf(errmsg.K8sContextNotFound, contextName),
				Checks: []string{
					errmsg.K8sCheckListContexts,
					errmsg.K8sCheckVerifyCtxFlag,
				},
				Hint: errmsg.K8sHintNoSilentSwitch,
			}
		}
		activeCtx = contextName
	}

	if activeCtx == "" {
		return nil, &ClusterError{
			Cause: errmsg.K8sNoActiveContext,
			Checks: []string{
				errmsg.K8sCheckSetContext,
				errmsg.K8sCheckValidKubeconfig,
			},
			Hint: errmsg.K8sHintInspectContexts,
		}
	}

	clientCfg := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(rules, overrides)
	restCfg, err := clientCfg.ClientConfig()
	if err != nil {
		return nil, ClassifyError(activeCtx, err)
	}

	clusterName := activeCtx
	defaultNS := "default"
	if ctxEntry, ok := rawCfg.Contexts[activeCtx]; ok && ctxEntry != nil {
		if ctxEntry.Cluster != "" {
			clusterName = ctxEntry.Cluster
		}
		if ctxEntry.Namespace != "" {
			defaultNS = ctxEntry.Namespace
		}
	}

	return buildBundle(restCfg, activeCtx, clusterName, defaultNS, false)
}

func buildBundle(cfg *rest.Config, contextName, clusterName, defaultNS string, inCluster bool) (*ClientBundle, error) {
	// Tune client-side throttling for concurrent read-only watches and snapshots.
	cfgCopy := rest.CopyConfig(cfg)
	if cfgCopy.QPS == 0 {
		cfgCopy.QPS = 25
	}
	if cfgCopy.Burst == 0 {
		cfgCopy.Burst = 50
	}

	clientset, err := kubernetes.NewForConfig(cfgCopy)
	if err != nil {
		return nil, ClassifyError(contextName, err)
	}

	metricsClient, err := metricsv.NewForConfig(cfgCopy)
	if err != nil {
		// Metrics client is optional; callers report MetricsStatus{Available: false}.
		metricsClient = nil
	}

	return &ClientBundle{
		Clientset:     clientset,
		MetricsClient: metricsClient,
		Config:        cfgCopy,
		ContextName:   contextName,
		ClusterName:   clusterName,
		APIServer:     cfgCopy.Host,
		DefaultNS:     defaultNS,
		InCluster:     inCluster,
	}, nil
}

// ListContexts enumerates kubeconfig contexts without exposing tokens, keys, or certificates.
func ListContexts(kubeconfigPath string) ([]ContextInfo, string, error) {
	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	if path := DefaultKubeconfigPath(kubeconfigPath); path != "" {
		rules.ExplicitPath = path
	}

	rawCfg, err := rules.Load()
	if err != nil {
		return nil, "", ClassifyError("", fmt.Errorf(errmsg.K8sLoadKubeconfigFailed, err))
	}

	contexts := make([]ContextInfo, 0, len(rawCfg.Contexts))
	for name, entry := range rawCfg.Contexts {
		if entry == nil {
			continue
		}
		contexts = append(contexts, ContextInfo{
			Name:      name,
			Cluster:   entry.Cluster,
			Namespace: entry.Namespace,
			Current:   name == rawCfg.CurrentContext,
		})
	}
	return contexts, rawCfg.CurrentContext, nil
}

// CheckReachable verifies API server connectivity using a lightweight Discovery call.
func (b *ClientBundle) CheckReachable(ctx context.Context) error {
	if b == nil || b.Clientset == nil {
		return &ClusterError{Cause: errmsg.K8sClientNotInitialized}
	}
	type result struct {
		err error
	}
	ch := make(chan result, 1)
	go func() {
		_, err := b.Clientset.Discovery().ServerVersion()
		ch <- result{err: err}
	}()

	select {
	case <-ctx.Done():
		return ClassifyError(b.ContextName, ctx.Err())
	case res := <-ch:
		return ClassifyError(b.ContextName, res.err)
	}
}
