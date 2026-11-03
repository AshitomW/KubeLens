package collector

import (
	"context"
	"sort"
	"sync"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/AshitomW/KubeLens/internal/metrics"
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// Scope filters what a collector fetches.
type Scope struct {
	Namespace     string
	LabelSelector string
	Since         time.Duration
	IncludeYAML   bool
}

// SnapshotCollector performs read-only one-shot collection against a Kubernetes API.
// It strictly NEVER reads Secrets.
type SnapshotCollector struct {
	client      kubernetes.Interface
	metrics     metrics.Provider
	clusterName string
	contextName string
	apiServer   string
}

// NewSnapshotCollector builds a one-shot collector for CLI and API fallback usage.
func NewSnapshotCollector(
	client kubernetes.Interface,
	metricsProvider metrics.Provider,
	clusterName, contextName, apiServer string,
) *SnapshotCollector {
	if metricsProvider == nil {
		metricsProvider = metrics.UnavailableProvider{}
	}
	return &SnapshotCollector{
		client:      client,
		metrics:     metricsProvider,
		clusterName: clusterName,
		contextName: contextName,
		apiServer:   apiServer,
	}
}

// Collect fetches Kubernetes resources concurrently and reports any per-resource
// permission or API errors in Freshness.PartialErrors instead of dropping them silently.
func (c *SnapshotCollector) Collect(ctx context.Context, scope Scope) (*diagnostic.ClusterSnapshot, error) {
	listOpts := metav1.ListOptions{LabelSelector: scope.LabelSelector}
	ns := scope.Namespace

	var (
		mu            sync.Mutex
		wg            sync.WaitGroup
		partialErrors []diagnostic.PartialError

		namespaces   []string
		rawNodes     []corev1.Node
		rawPods      []corev1.Pod
		rawDeploys   []appsv1.Deployment
		rawRS        []appsv1.ReplicaSet
		rawSTS       []appsv1.StatefulSet
		rawDS        []appsv1.DaemonSet
		rawServices  []corev1.Service
		rawIngresses []networkingv1.Ingress
		rawHPAs      []autoscalingv2.HorizontalPodAutoscaler
		rawEvents    []corev1.Event
		podMetrics   map[string]map[string]diagnostic.ResourceUsage
		nodeMetrics  map[string]diagnostic.ResourceUsage
		metricsStat  diagnostic.MetricsStatus
	)

	recordErr := func(resource string, err error) {
		if err == nil {
			return
		}
		code := "error"
		if apierrors.IsForbidden(err) {
			code = "forbidden"
		} else if apierrors.IsNotFound(err) {
			code = "not_found"
		}
		mu.Lock()
		partialErrors = append(partialErrors, diagnostic.PartialError{
			Resource: resource,
			Message:  err.Error(),
			Code:     code,
		})
		mu.Unlock()
	}

	run := func(fn func()) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fn()
		}()
	}

	run(func() {
		list, err := c.client.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
		if err != nil {
			recordErr("namespaces", err)
			return
		}
		items := make([]string, 0, len(list.Items))
		for _, n := range list.Items {
			items = append(items, n.Name)
		}
		sort.Strings(items)
		namespaces = items
	})
	run(func() {
		list, err := c.client.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
		if err != nil {
			recordErr("nodes", err)
			return
		}
		rawNodes = list.Items
	})
	run(func() {
		list, err := c.client.CoreV1().Pods(ns).List(ctx, listOpts)
		if err != nil {
			recordErr("pods", err)
			return
		}
		rawPods = list.Items
	})
	run(func() {
		list, err := c.client.AppsV1().Deployments(ns).List(ctx, listOpts)
		if err != nil {
			recordErr("deployments", err)
			return
		}
		rawDeploys = list.Items
	})
	run(func() {
		list, err := c.client.AppsV1().ReplicaSets(ns).List(ctx, listOpts)
		if err != nil {
			recordErr("replicasets", err)
			return
		}
		rawRS = list.Items
	})
	run(func() {
		list, err := c.client.AppsV1().StatefulSets(ns).List(ctx, listOpts)
		if err != nil {
			recordErr("statefulsets", err)
			return
		}
		rawSTS = list.Items
	})
	run(func() {
		list, err := c.client.AppsV1().DaemonSets(ns).List(ctx, listOpts)
		if err != nil {
			recordErr("daemonsets", err)
			return
		}
		rawDS = list.Items
	})
	run(func() {
		list, err := c.client.CoreV1().Services(ns).List(ctx, listOpts)
		if err != nil {
			recordErr("services", err)
			return
		}
		rawServices = list.Items
	})
	run(func() {
		list, err := c.client.NetworkingV1().Ingresses(ns).List(ctx, listOpts)
		if err != nil {
			recordErr("ingresses", err)
			return
		}
		rawIngresses = list.Items
	})
	run(func() {
		list, err := c.client.AutoscalingV2().HorizontalPodAutoscalers(ns).List(ctx, listOpts)
		if err != nil {
			recordErr("horizontalpodautoscalers", err)
			return
		}
		rawHPAs = list.Items
	})
	run(func() {
		list, err := c.client.CoreV1().Events(ns).List(ctx, metav1.ListOptions{})
		if err != nil {
			recordErr("events", err)
			return
		}
		rawEvents = list.Items
	})
	run(func() {
		podMetrics, nodeMetrics, metricsStat = c.metrics.Collect(ctx, ns)
	})

	wg.Wait()

	sort.Slice(partialErrors, func(i, j int) bool {
		return partialErrors[i].Resource < partialErrors[j].Resource
	})

	return BuildSnapshot(
		c.clusterName,
		c.contextName,
		c.apiServer,
		namespaces,
		rawNodes,
		rawPods,
		rawDeploys,
		rawRS,
		rawSTS,
		rawDS,
		rawServices,
		rawIngresses,
		rawHPAs,
		rawEvents,
		podMetrics,
		nodeMetrics,
		metricsStat,
		diagnostic.Freshness{
			SyncedAt:        time.Now().UTC(),
			Stale:           false,
			ConnectionState: diagnostic.ConnectionConnected,
			PartialErrors:   partialErrors,
		},
		scope,
	), nil
}

// BuildSnapshot normalizes raw Kubernetes API objects into a canonical ClusterSnapshot.
// Shared between one-shot CLI collection and the informer watch cache.
func BuildSnapshot(
	clusterName, contextName, apiServer string,
	namespaces []string,
	rawNodes []corev1.Node,
	rawPods []corev1.Pod,
	rawDeploys []appsv1.Deployment,
	rawRS []appsv1.ReplicaSet,
	rawSTS []appsv1.StatefulSet,
	rawDS []appsv1.DaemonSet,
	rawServices []corev1.Service,
	rawIngresses []networkingv1.Ingress,
	rawHPAs []autoscalingv2.HorizontalPodAutoscaler,
	rawEvents []corev1.Event,
	podMetrics map[string]map[string]diagnostic.ResourceUsage,
	nodeMetrics map[string]diagnostic.ResourceUsage,
	metricsStat diagnostic.MetricsStatus,
	freshness diagnostic.Freshness,
	scope Scope,
) *diagnostic.ClusterSnapshot {
	podsPerNode := make(map[string]int, len(rawNodes))
	pods := make([]diagnostic.PodInfo, 0, len(rawPods))
	for i := range rawPods {
		p := &rawPods[i]
		if p.Spec.NodeName != "" {
			podsPerNode[p.Spec.NodeName]++
		}
		pods = append(pods, ConvertPod(p, podMetrics, scope.IncludeYAML))
	}
	sort.Slice(pods, func(i, j int) bool {
		if pods[i].Namespace != pods[j].Namespace {
			return pods[i].Namespace < pods[j].Namespace
		}
		return pods[i].Name < pods[j].Name
	})

	nodes := make([]diagnostic.NodeInfo, 0, len(rawNodes))
	for i := range rawNodes {
		n := &rawNodes[i]
		nodes = append(nodes, ConvertNode(n, podsPerNode[n.Name], nodeMetrics))
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].Name < nodes[j].Name })

	replicaSets := make([]diagnostic.ReplicaSetInfo, 0, len(rawRS))
	for i := range rawRS {
		replicaSets = append(replicaSets, ConvertReplicaSet(&rawRS[i]))
	}

	workloads := make([]diagnostic.WorkloadInfo, 0, len(rawDeploys)+len(rawSTS)+len(rawDS))
	for i := range rawDeploys {
		workloads = append(workloads, ConvertDeployment(&rawDeploys[i], scope.IncludeYAML))
	}
	for i := range rawSTS {
		workloads = append(workloads, ConvertStatefulSet(&rawSTS[i], scope.IncludeYAML))
	}
	for i := range rawDS {
		workloads = append(workloads, ConvertDaemonSet(&rawDS[i], scope.IncludeYAML))
	}
	sort.Slice(workloads, func(i, j int) bool {
		if workloads[i].Namespace != workloads[j].Namespace {
			return workloads[i].Namespace < workloads[j].Namespace
		}
		if workloads[i].Kind != workloads[j].Kind {
			return workloads[i].Kind < workloads[j].Kind
		}
		return workloads[i].Name < workloads[j].Name
	})

	services := ConvertServices(rawServices)
	ingresses := ConvertIngresses(rawIngresses)
	hpas := ConvertHPAs(rawHPAs)

	var cutoff time.Time
	if scope.Since > 0 {
		cutoff = time.Now().UTC().Add(-scope.Since)
	}
	events := make([]diagnostic.EventInfo, 0, len(rawEvents))
	for i := range rawEvents {
		ev := ConvertEvent(&rawEvents[i])
		if !cutoff.IsZero() && !ev.LastTimestamp.IsZero() && ev.LastTimestamp.Before(cutoff) {
			continue
		}
		events = append(events, ev)
	}
	sort.Slice(events, func(i, j int) bool {
		return events[i].LastTimestamp.After(events[j].LastTimestamp)
	})

	return &diagnostic.ClusterSnapshot{
		ClusterName:   clusterName,
		ContextName:   contextName,
		APIServer:     apiServer,
		Namespaces:    namespaces,
		Nodes:         nodes,
		Workloads:     workloads,
		ReplicaSets:   replicaSets,
		Pods:          pods,
		Services:      services,
		Ingresses:     ingresses,
		HPAs:          hpas,
		Events:        events,
		PodMetrics:    podMetrics,
		NodeMetrics:   nodeMetrics,
		MetricsStatus: metricsStat,
		Freshness:     freshness,
	}
}
