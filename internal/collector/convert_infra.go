package collector

import (
	"fmt"
	"sort"
	"strings"

	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

func ConvertNode(n *corev1.Node, podCount int, nodeMetrics map[string]diagnostic.ResourceUsage) diagnostic.NodeInfo {
	ready := false
	hasPressure := false
	conditions := make([]diagnostic.ConditionInfo, 0, len(n.Status.Conditions))
	for _, c := range n.Status.Conditions {
		if c.Type == corev1.NodeReady && c.Status == corev1.ConditionTrue {
			ready = true
		}
		if (c.Type == corev1.NodeMemoryPressure || c.Type == corev1.NodeDiskPressure || c.Type == corev1.NodePIDPressure) && c.Status == corev1.ConditionTrue {
			hasPressure = true
		}
		conditions = append(conditions, diagnostic.ConditionInfo{
			Type:               string(c.Type),
			Status:             string(c.Status),
			Reason:             c.Reason,
			Message:            c.Message,
			LastTransitionTime: c.LastTransitionTime.Time,
		})
	}

	status := diagnostic.HealthHealthy
	if !ready {
		status = diagnostic.HealthFailing
	} else if hasPressure || n.Spec.Unschedulable {
		status = diagnostic.HealthDegraded
	}

	roles := make([]string, 0)
	for k := range n.Labels {
		if strings.HasPrefix(k, "node-role.kubernetes.io/") {
			role := strings.TrimPrefix(k, "node-role.kubernetes.io/")
			if role != "" {
				roles = append(roles, role)
			}
		}
	}
	sort.Strings(roles)

	taints := make([]diagnostic.TaintInfo, 0, len(n.Spec.Taints))
	for _, t := range n.Spec.Taints {
		taints = append(taints, diagnostic.TaintInfo{
			Key:    t.Key,
			Value:  t.Value,
			Effect: string(t.Effect),
		})
	}

	var usage *diagnostic.ResourceUsage
	if u, ok := nodeMetrics[n.Name]; ok {
		usageCopy := u
		usage = &usageCopy
	}

	return diagnostic.NodeInfo{
		UID:                 string(n.UID),
		Name:                n.Name,
		Status:              status,
		Ready:               ready,
		Unschedulable:       n.Spec.Unschedulable,
		Roles:               roles,
		KubeletVersion:      n.Status.NodeInfo.KubeletVersion,
		CPUCapacityMilli:    n.Status.Capacity.Cpu().MilliValue(),
		CPUAllocatableMilli: n.Status.Allocatable.Cpu().MilliValue(),
		MemCapacityBytes:    n.Status.Capacity.Memory().Value(),
		MemAllocatableBytes: n.Status.Allocatable.Memory().Value(),
		PodCount:            podCount,
		Labels:              copyMap(n.Labels),
		Taints:              taints,
		Conditions:          conditions,
		Usage:               usage,
		CreatedAt:           n.CreationTimestamp.Time,
	}
}

func ConvertEvent(ev *corev1.Event) diagnostic.EventInfo {
	last := ev.LastTimestamp.Time
	if last.IsZero() && !ev.EventTime.Time.IsZero() {
		last = ev.EventTime.Time
	}
	if last.IsZero() {
		last = ev.CreationTimestamp.Time
	}
	first := ev.FirstTimestamp.Time
	if first.IsZero() {
		first = last
	}
	count := ev.Count
	if count == 0 {
		count = 1
	}
	id := string(ev.UID)
	if id == "" {
		id = fmt.Sprintf("%s/%s/%s", ev.Namespace, ev.InvolvedObject.Name, ev.Reason)
	}
	return diagnostic.EventInfo{
		ID:        id,
		UID:       string(ev.UID),
		Namespace: ev.Namespace,
		Type:      ev.Type,
		Reason:    ev.Reason,
		Message:   ev.Message,
		InvolvedObject: diagnostic.ResourceRef{
			Kind:      ev.InvolvedObject.Kind,
			Namespace: ev.InvolvedObject.Namespace,
			Name:      ev.InvolvedObject.Name,
			UID:       string(ev.InvolvedObject.UID),
		},
		Count:          count,
		FirstTimestamp: first,
		LastTimestamp:  last,
		Source:         ev.Source.Component,
	}
}

func ConvertServices(rawServices []corev1.Service) []diagnostic.ServiceInfo {
	services := make([]diagnostic.ServiceInfo, 0, len(rawServices))
	for i := range rawServices {
		s := &rawServices[i]
		ports := make([]int32, 0, len(s.Spec.Ports))
		for _, p := range s.Spec.Ports {
			ports = append(ports, p.Port)
		}
		services = append(services, diagnostic.ServiceInfo{
			UID:       string(s.UID),
			Name:      s.Name,
			Namespace: s.Namespace,
			Type:      string(s.Spec.Type),
			Selector:  copyMap(s.Spec.Selector),
			Ports:     ports,
			Labels:    copyMap(s.Labels),
			CreatedAt: s.CreationTimestamp.Time,
		})
	}
	return services
}

func ConvertIngresses(rawIngresses []networkingv1.Ingress) []diagnostic.IngressInfo {
	ingresses := make([]diagnostic.IngressInfo, 0, len(rawIngresses))
	for i := range rawIngresses {
		ing := &rawIngresses[i]
		hosts := make([]string, 0, len(ing.Spec.Rules))
		svcSet := make(map[string]struct{})
		if ing.Spec.DefaultBackend != nil && ing.Spec.DefaultBackend.Service != nil {
			svcSet[ing.Spec.DefaultBackend.Service.Name] = struct{}{}
		}
		for _, rule := range ing.Spec.Rules {
			if rule.Host != "" {
				hosts = append(hosts, rule.Host)
			}
			if rule.HTTP != nil {
				for _, path := range rule.HTTP.Paths {
					if path.Backend.Service != nil && path.Backend.Service.Name != "" {
						svcSet[path.Backend.Service.Name] = struct{}{}
					}
				}
			}
		}
		svcs := make([]string, 0, len(svcSet))
		for svc := range svcSet {
			svcs = append(svcs, svc)
		}
		sort.Strings(svcs)
		ingresses = append(ingresses, diagnostic.IngressInfo{
			UID:             string(ing.UID),
			Name:            ing.Name,
			Namespace:       ing.Namespace,
			Hosts:           hosts,
			BackendServices: svcs,
			CreatedAt:       ing.CreationTimestamp.Time,
		})
	}
	return ingresses
}

func ConvertHPAs(rawHPAs []autoscalingv2.HorizontalPodAutoscaler) []diagnostic.HPAInfo {
	hpas := make([]diagnostic.HPAInfo, 0, len(rawHPAs))
	for i := range rawHPAs {
		h := &rawHPAs[i]
		var minReplicas int32 = 1
		if h.Spec.MinReplicas != nil {
			minReplicas = *h.Spec.MinReplicas
		}
		hpas = append(hpas, diagnostic.HPAInfo{
			UID:             string(h.UID),
			Name:            h.Name,
			Namespace:       h.Namespace,
			TargetKind:      h.Spec.ScaleTargetRef.Kind,
			TargetName:      h.Spec.ScaleTargetRef.Name,
			MinReplicas:     minReplicas,
			MaxReplicas:     h.Spec.MaxReplicas,
			CurrentReplicas: h.Status.CurrentReplicas,
			DesiredReplicas: h.Status.DesiredReplicas,
		})
	}
	return hpas
}

func copyMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// sanitizeAnnotations removes noisy or potentially sensitive last-applied configs from display/YAML.
func sanitizeAnnotations(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		if k == "kubectl.kubernetes.io/last-applied-configuration" {
			continue
		}
		out[k] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

