package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/AshitomW/KubeLens/internal/collector"
	"github.com/AshitomW/KubeLens/internal/kubernetes"
	"github.com/AshitomW/KubeLens/internal/metrics"
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/diagnostic/rules"
	"github.com/AshitomW/KubeLens/pkg/diagnostic/timeline"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

// DirectBackend executes the canonical diagnostic engine directly against Kubernetes.
type DirectBackend struct {
	bundle *kubernetes.ClientBundle
	engine *diagnostic.Engine
}

// NewDirectBackend connects to Kubernetes using kubeconfig/in-cluster config.
func NewDirectBackend(kubeconfig, contextName string) (*DirectBackend, error) {
	bundle, err := kubernetes.NewClient(kubeconfig, contextName)
	if err != nil {
		return nil, err
	}
	eng := diagnostic.NewEngine(rules.DefaultRegistry(), 15*time.Minute, timeline.Build)
	return &DirectBackend{bundle: bundle, engine: eng}, nil
}

func (b *DirectBackend) collect(ctx context.Context, scope collector.Scope) (*diagnostic.ClusterSnapshot, error) {
	if err := b.bundle.CheckReachable(ctx); err != nil {
		return nil, err
	}
	var mp metrics.Provider = metrics.UnavailableProvider{Reason: errmsg.MetricsServerNotInitialized}
	if b.bundle.MetricsClient != nil {
		mp = metrics.NewMetricsServerProvider(b.bundle.MetricsClient)
	}
	col := collector.NewSnapshotCollector(
		b.bundle.Clientset,
		mp,
		b.bundle.ClusterName,
		b.bundle.ContextName,
		b.bundle.APIServer,
	)
	return col.Collect(ctx, scope)
}

func (b *DirectBackend) Overview(ctx context.Context, namespace string, since time.Duration) (diagnostic.ClusterOverview, error) {
	snap, err := b.collect(ctx, collector.Scope{Namespace: namespace, Since: since})
	if err != nil {
		return diagnostic.ClusterOverview{}, err
	}
	invs, _ := b.engine.InvestigateAll(ctx, snap)
	return b.engine.BuildOverview(ctx, snap, invs, namespace), nil
}

func (b *DirectBackend) Workloads(ctx context.Context, namespace, selector string) ([]diagnostic.WorkloadInfo, error) {
	snap, err := b.collect(ctx, collector.Scope{Namespace: namespace, LabelSelector: selector})
	if err != nil {
		return nil, err
	}
	return snap.Workloads, nil
}

func (b *DirectBackend) WorkloadDetail(ctx context.Context, namespace, kind, name string) (diagnostic.WorkloadInfo, error) {
	snap, err := b.collect(ctx, collector.Scope{Namespace: namespace, IncludeYAML: true})
	if err != nil {
		return diagnostic.WorkloadInfo{}, err
	}
	norm := diagnostic.NormalizeKind(kind)
	for _, w := range snap.Workloads {
		if w.Kind == norm && w.Name == name && (namespace == "" || w.Namespace == namespace) {
			scope := diagnostic.ResolveScope(snap, diagnostic.ResourceRef{Kind: norm, Namespace: w.Namespace, Name: w.Name, UID: w.UID})
			w.Pods = scope.Pods
			w.Events = scope.Events
			return w, nil
		}
	}
	return diagnostic.WorkloadInfo{}, fmt.Errorf(errmsg.DiagWorkloadNotFound, norm, name, namespace)
}

func (b *DirectBackend) Investigate(ctx context.Context, namespace, kind, name string, since time.Duration) (diagnostic.Investigation, error) {
	snap, err := b.collect(ctx, collector.Scope{Namespace: namespace, Since: since})
	if err != nil {
		return diagnostic.Investigation{}, err
	}
	inv, err := b.engine.InvestigateTarget(ctx, snap, diagnostic.ResourceRef{
		Kind:      kind,
		Namespace: namespace,
		Name:      name,
	})
	if err != nil {
		return diagnostic.Investigation{}, err
	}
	return *inv, nil
}

func (b *DirectBackend) ActiveInvestigations(ctx context.Context, namespace, selector string, since time.Duration) ([]diagnostic.Investigation, error) {
	snap, err := b.collect(ctx, collector.Scope{Namespace: namespace, LabelSelector: selector, Since: since})
	if err != nil {
		return nil, err
	}
	return b.engine.InvestigateAll(ctx, snap)
}

func (b *DirectBackend) Events(ctx context.Context, namespace string, since time.Duration, eventType, reason, kind string) ([]diagnostic.EventInfo, error) {
	snap, err := b.collect(ctx, collector.Scope{Namespace: namespace, Since: since})
	if err != nil {
		return nil, err
	}
	normKind := diagnostic.NormalizeKind(kind)
	var out []diagnostic.EventInfo
	for _, ev := range snap.Events {
		if eventType != "" && !strings.EqualFold(ev.Type, eventType) {
			continue
		}
		if reason != "" && !strings.EqualFold(ev.Reason, reason) {
			continue
		}
		if normKind != "" && !strings.EqualFold(ev.InvolvedObject.Kind, normKind) {
			continue
		}
		out = append(out, ev)
	}
	return out, nil
}

func (b *DirectBackend) Nodes(ctx context.Context) ([]diagnostic.NodeInfo, error) {
	snap, err := b.collect(ctx, collector.Scope{})
	if err != nil {
		return nil, err
	}
	return snap.Nodes, nil
}

func (b *DirectBackend) NodeDetail(ctx context.Context, name string) (diagnostic.NodeInfo, error) {
	snap, err := b.collect(ctx, collector.Scope{})
	if err != nil {
		return diagnostic.NodeInfo{}, err
	}
	for _, n := range snap.Nodes {
		if n.Name == name {
			scope := diagnostic.ResolveScope(snap, diagnostic.ResourceRef{Kind: "Node", Name: name, UID: n.UID})
			n.Pods = scope.Pods
			n.Events = scope.Events
			return n, nil
		}
	}
	return diagnostic.NodeInfo{}, fmt.Errorf(errmsg.DiagNodeNotFound, name)
}

func (b *DirectBackend) ResourceAnalysis(ctx context.Context, namespace string) (diagnostic.ResourceAnalysis, error) {
	snap, err := b.collect(ctx, collector.Scope{Namespace: namespace})
	if err != nil {
		return diagnostic.ResourceAnalysis{}, err
	}
	return b.engine.AnalyzeResources(snap, namespace), nil
}

