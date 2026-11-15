package collector

import (
	"context"
	"sync"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"

	"github.com/AshitomW/KubeLens/internal/metrics"
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// DeltaEvent notifies SSE subscribers when snapshots, events, or investigations change.
type DeltaEvent struct {
	Type      string `json:"type"` // snapshot_updated | investigation_updated | event_added | heartbeat
	Timestamp string `json:"timestamp"`
	Payload   any    `json:"payload,omitempty"`
}

// Hub broadcasts real-time updates to connected SSE clients without blocking writers.
type Hub struct {
	mu   sync.RWMutex
	subs map[chan DeltaEvent]struct{}
}

func NewHub() *Hub {
	return &Hub{subs: make(map[chan DeltaEvent]struct{})}
}

func (h *Hub) Subscribe() (chan DeltaEvent, func()) {
	ch := make(chan DeltaEvent, 32)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		if _, ok := h.subs[ch]; ok {
			delete(h.subs, ch)
			close(ch)
		}
		h.mu.Unlock()
	}
}

func (h *Hub) Publish(ev DeltaEvent) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.subs {
		select {
		case ch <- ev:
		default:
			// Slow clients drop older frames rather than stalling collection.
		}
	}
}

func (h *Hub) SubscriberCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.subs)
}

// InformerManager maintains a read-only SharedInformerFactory watch cache.
// It strictly NEVER registers a Secret informer.
type InformerManager struct {
	client      kubernetes.Interface
	metrics     metrics.Provider
	clusterName string
	contextName string
	apiServer   string

	mu              sync.RWMutex
	factory         informers.SharedInformerFactory
	latest          *diagnostic.ClusterSnapshot
	connectionState diagnostic.ConnectionState
	syncedAt        time.Time
	partialErrors   []diagnostic.PartialError
	stopCh          chan struct{}
}

// NewInformerManager builds a watch-backed collector for `kubelens serve`.
func NewInformerManager(
	client kubernetes.Interface,
	metricsProvider metrics.Provider,
	clusterName, contextName, apiServer string,
) *InformerManager {
	if metricsProvider == nil {
		metricsProvider = metrics.UnavailableProvider{}
	}
	return &InformerManager{
		client:          client,
		metrics:         metricsProvider,
		clusterName:     clusterName,
		contextName:     contextName,
		apiServer:       apiServer,
		connectionState: diagnostic.ConnectionReconnecting,
	}
}

// Start launches all non-Secret informers and waits briefly for initial cache sync.
func (m *InformerManager) Start(ctx context.Context) error {
	factory := informers.NewSharedInformerFactory(m.client, 30*time.Second)

	// Register read-only informers (NEVER Secrets).
	nsInformer := factory.Core().V1().Namespaces()
	nodeInformer := factory.Core().V1().Nodes()
	podInformer := factory.Core().V1().Pods()
	deployInformer := factory.Apps().V1().Deployments()
	rsInformer := factory.Apps().V1().ReplicaSets()
	stsInformer := factory.Apps().V1().StatefulSets()
	dsInformer := factory.Apps().V1().DaemonSets()
	svcInformer := factory.Core().V1().Services()
	ingInformer := factory.Networking().V1().Ingresses()
	hpaInformer := factory.Autoscaling().V2().HorizontalPodAutoscalers()
	evInformer := factory.Core().V1().Events()

	_ = nsInformer.Informer()
	_ = nodeInformer.Informer()
	_ = podInformer.Informer()
	_ = deployInformer.Informer()
	_ = rsInformer.Informer()
	_ = stsInformer.Informer()
	_ = dsInformer.Informer()
	_ = svcInformer.Informer()
	_ = ingInformer.Informer()
	_ = hpaInformer.Informer()
	_ = evInformer.Informer()

	stopCh := make(chan struct{})
	m.mu.Lock()
	m.factory = factory
	m.stopCh = stopCh
	m.mu.Unlock()

	factory.Start(stopCh)

	syncCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	syncMap := factory.WaitForCacheSync(syncCtx.Done())
	allSynced := true
	var partial []diagnostic.PartialError
	for typ, ok := range syncMap {
		if !ok {
			allSynced = false
			partial = append(partial, diagnostic.PartialError{
				Resource: typ.String(),
				Message:  "informer cache did not finish initial sync within timeout",
				Code:     "sync_timeout",
			})
		}
	}

	m.mu.Lock()
	if allSynced {
		m.connectionState = diagnostic.ConnectionConnected
	} else {
		m.connectionState = diagnostic.ConnectionReconnecting
	}
	m.partialErrors = partial
	m.mu.Unlock()

	_, _ = m.Refresh(ctx)
	return nil
}

// Refresh materializes a ClusterSnapshot from the local informer cache and optional metrics provider.
func (m *InformerManager) Refresh(ctx context.Context) (*diagnostic.ClusterSnapshot, error) {
	m.mu.RLock()
	factory := m.factory
	connState := m.connectionState
	partial := append([]diagnostic.PartialError(nil), m.partialErrors...)
	m.mu.RUnlock()

	if factory == nil {
		return nil, nil
	}

	sel := labels.Everything()
	var namespaces []string
	if list, err := factory.Core().V1().Namespaces().Lister().List(sel); err == nil {
		for _, n := range list {
			namespaces = append(namespaces, n.Name)
		}
	}
	rawNodes := derefNodes(factory, sel)
	rawPods := derefPods(factory, sel)
	rawDeploys := derefDeploys(factory, sel)
	rawRS := derefRS(factory, sel)
	rawSTS := derefSTS(factory, sel)
	rawDS := derefDS(factory, sel)
	rawSvcs := derefSvcs(factory, sel)
	rawIngs := derefIngs(factory, sel)
	rawHPAs := derefHPAs(factory, sel)
	rawEvents := derefEvents(factory, sel)

	podMetrics, nodeMetrics, metricsStat := m.metrics.Collect(ctx, "")
	now := time.Now().UTC()

	snap := BuildSnapshot(
		m.clusterName, m.contextName, m.apiServer,
		namespaces,
		rawNodes, rawPods, rawDeploys, rawRS, rawSTS, rawDS,
		rawSvcs, rawIngs, rawHPAs, rawEvents,
		podMetrics, nodeMetrics, metricsStat,
		diagnostic.Freshness{
			SyncedAt:        now,
			Stale:           connState != diagnostic.ConnectionConnected,
			ConnectionState: connState,
			PartialErrors:   partial,
		},
		Scope{IncludeYAML: true},
	)

	m.mu.Lock()
	m.latest = snap
	m.syncedAt = now
	m.mu.Unlock()
	return snap, nil
}

// Latest returns the most recently materialized snapshot (or marks it stale if older than maxAge).
func (m *InformerManager) Latest() *diagnostic.ClusterSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.latest == nil {
		return nil
	}
	cp := *m.latest
	if !cp.Freshness.SyncedAt.IsZero() && time.Since(cp.Freshness.SyncedAt) > 2*time.Minute {
		cp.Freshness.Stale = true
	}
	return &cp
}

// Stop shuts down informer goroutines cleanly.
func (m *InformerManager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stopCh != nil {
		close(m.stopCh)
		m.stopCh = nil
	}
}

// Ensure cache import stays referenced if extended with event handlers.
var _ cache.ResourceEventHandlerFuncs

func derefNodes(f informers.SharedInformerFactory, sel labels.Selector) []corev1.Node {
	list, err := f.Core().V1().Nodes().Lister().List(sel)
	if err != nil {
		return nil
	}
	out := make([]corev1.Node, 0, len(list))
	for _, item := range list {
		if item != nil {
			out = append(out, *item)
		}
	}
	return out
}

func derefPods(f informers.SharedInformerFactory, sel labels.Selector) []corev1.Pod {
	list, err := f.Core().V1().Pods().Lister().List(sel)
	if err != nil {
		return nil
	}
	out := make([]corev1.Pod, 0, len(list))
	for _, item := range list {
		if item != nil {
			out = append(out, *item)
		}
	}
	return out
}

func derefDeploys(f informers.SharedInformerFactory, sel labels.Selector) []appsv1.Deployment {
	list, err := f.Apps().V1().Deployments().Lister().List(sel)
	if err != nil {
		return nil
	}
	out := make([]appsv1.Deployment, 0, len(list))
	for _, item := range list {
		if item != nil {
			out = append(out, *item)
		}
	}
	return out
}

func derefRS(f informers.SharedInformerFactory, sel labels.Selector) []appsv1.ReplicaSet {
	list, err := f.Apps().V1().ReplicaSets().Lister().List(sel)
	if err != nil {
		return nil
	}
	out := make([]appsv1.ReplicaSet, 0, len(list))
	for _, item := range list {
		if item != nil {
			out = append(out, *item)
		}
	}
	return out
}

func derefSTS(f informers.SharedInformerFactory, sel labels.Selector) []appsv1.StatefulSet {
	list, err := f.Apps().V1().StatefulSets().Lister().List(sel)
	if err != nil {
		return nil
	}
	out := make([]appsv1.StatefulSet, 0, len(list))
	for _, item := range list {
		if item != nil {
			out = append(out, *item)
		}
	}
	return out
}

func derefDS(f informers.SharedInformerFactory, sel labels.Selector) []appsv1.DaemonSet {
	list, err := f.Apps().V1().DaemonSets().Lister().List(sel)
	if err != nil {
		return nil
	}
	out := make([]appsv1.DaemonSet, 0, len(list))
	for _, item := range list {
		if item != nil {
			out = append(out, *item)
		}
	}
	return out
}

func derefSvcs(f informers.SharedInformerFactory, sel labels.Selector) []corev1.Service {
	list, err := f.Core().V1().Services().Lister().List(sel)
	if err != nil {
		return nil
	}
	out := make([]corev1.Service, 0, len(list))
	for _, item := range list {
		if item != nil {
			out = append(out, *item)
		}
	}
	return out
}

func derefIngs(f informers.SharedInformerFactory, sel labels.Selector) []networkingv1.Ingress {
	list, err := f.Networking().V1().Ingresses().Lister().List(sel)
	if err != nil {
		return nil
	}
	out := make([]networkingv1.Ingress, 0, len(list))
	for _, item := range list {
		if item != nil {
			out = append(out, *item)
		}
	}
	return out
}

func derefHPAs(f informers.SharedInformerFactory, sel labels.Selector) []autoscalingv2.HorizontalPodAutoscaler {
	list, err := f.Autoscaling().V2().HorizontalPodAutoscalers().Lister().List(sel)
	if err != nil {
		return nil
	}
	out := make([]autoscalingv2.HorizontalPodAutoscaler, 0, len(list))
	for _, item := range list {
		if item != nil {
			out = append(out, *item)
		}
	}
	return out
}

func derefEvents(f informers.SharedInformerFactory, sel labels.Selector) []corev1.Event {
	list, err := f.Core().V1().Events().Lister().List(sel)
	if err != nil {
		return nil
	}
	out := make([]corev1.Event, 0, len(list))
	for _, item := range list {
		if item != nil {
			out = append(out, *item)
		}
	}
	return out
}

