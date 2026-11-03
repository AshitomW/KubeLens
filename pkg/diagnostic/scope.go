package diagnostic

import "strings"

// ResolveScope expands ownership relationships (Deployment -> ReplicaSet -> Pod -> Node)
// strictly using Kubernetes ownerReferences, selectors, and nodeName.
func ResolveScope(snap *ClusterSnapshot, target ResourceRef) ScopeContext {
	kind := NormalizeKind(target.Kind)
	var scope ScopeContext

	switch kind {
	case "Deployment", "StatefulSet", "DaemonSet":
		var wl *WorkloadInfo
		for i := range snap.Workloads {
			w := &snap.Workloads[i]
			if w.Kind == kind && w.Name == target.Name && (target.Namespace == "" || w.Namespace == target.Namespace) {
				wl = w
				break
			}
		}
		if wl == nil {
			return scope
		}
		ref := ResourceRef{Kind: wl.Kind, Namespace: wl.Namespace, Name: wl.Name, UID: wl.UID}
		scope.Target = &ref
		scope.Workload = wl

		rsUIDs := make(map[string]bool)
		rsNames := make(map[string]bool)
		for _, rs := range snap.ReplicaSets {
			if rs.Namespace != wl.Namespace {
				continue
			}
			for _, o := range rs.OwnerRefs {
				if (wl.UID != "" && o.UID == wl.UID) || (o.Kind == wl.Kind && o.Name == wl.Name) {
					rsUIDs[rs.UID] = true
					rsNames[rs.Name] = true
				}
			}
		}

		podNames := make(map[string]bool)
		nodeNames := make(map[string]bool)
		for _, p := range snap.Pods {
			if p.Namespace != wl.Namespace {
				continue
			}
			matched := false
			for _, o := range p.OwnerRefs {
				if rsUIDs[o.UID] || rsNames[o.Name] || (wl.UID != "" && o.UID == wl.UID) || (o.Kind == wl.Kind && o.Name == wl.Name) {
					matched = true
					break
				}
			}
			if !matched && len(wl.Selector) > 0 && selectorMatches(wl.Selector, p.Labels) {
				matched = true
			}
			if matched {
				scope.Pods = append(scope.Pods, p)
				podNames[p.Name] = true
				if p.NodeName != "" {
					nodeNames[p.NodeName] = true
				}
			}
		}

		for _, n := range snap.Nodes {
			if nodeNames[n.Name] {
				scope.Nodes = append(scope.Nodes, n)
			}
		}

		for _, h := range snap.HPAs {
			if h.Namespace == wl.Namespace && NormalizeKind(h.TargetKind) == wl.Kind && h.TargetName == wl.Name {
				scope.HPAs = append(scope.HPAs, h)
			}
		}

		for _, ev := range snap.Events {
			if ev.Namespace != wl.Namespace {
				continue
			}
			if (ev.InvolvedObject.Kind == wl.Kind && ev.InvolvedObject.Name == wl.Name) ||
				(ev.InvolvedObject.Kind == "ReplicaSet" && rsNames[ev.InvolvedObject.Name]) ||
				(ev.InvolvedObject.Kind == "Pod" && podNames[ev.InvolvedObject.Name]) {
				scope.Events = append(scope.Events, ev)
			}
		}

	case "Pod":
		var pod *PodInfo
		for i := range snap.Pods {
			p := &snap.Pods[i]
			if p.Name == target.Name && (target.Namespace == "" || p.Namespace == target.Namespace) {
				pod = p
				break
			}
		}
		if pod == nil {
			return scope
		}
		ref := ResourceRef{Kind: "Pod", Namespace: pod.Namespace, Name: pod.Name, UID: pod.UID}
		scope.Target = &ref
		scope.Pods = []PodInfo{*pod}
		for _, n := range snap.Nodes {
			if n.Name == pod.NodeName {
				scope.Nodes = append(scope.Nodes, n)
			}
		}
		for _, ev := range snap.Events {
			if ev.Namespace == pod.Namespace && ev.InvolvedObject.Kind == "Pod" && ev.InvolvedObject.Name == pod.Name {
				scope.Events = append(scope.Events, ev)
			}
		}

	case "Node":
		var node *NodeInfo
		for i := range snap.Nodes {
			if snap.Nodes[i].Name == target.Name {
				node = &snap.Nodes[i]
				break
			}
		}
		if node == nil {
			return scope
		}
		ref := ResourceRef{Kind: "Node", Name: node.Name, UID: node.UID}
		scope.Target = &ref
		scope.Nodes = []NodeInfo{*node}
		for _, p := range snap.Pods {
			if p.NodeName == node.Name {
				scope.Pods = append(scope.Pods, p)
			}
		}
		for _, ev := range snap.Events {
			if ev.InvolvedObject.Kind == "Node" && ev.InvolvedObject.Name == node.Name {
				scope.Events = append(scope.Events, ev)
			}
		}
	}

	return scope
}

// NormalizeKind maps common Kubernetes kind aliases to canonical PascalCase names.
func NormalizeKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "deploy", "deployment", "deployments":
		return "Deployment"
	case "sts", "statefulset", "statefulsets":
		return "StatefulSet"
	case "ds", "daemonset", "daemonsets":
		return "DaemonSet"
	case "rs", "replicaset", "replicasets":
		return "ReplicaSet"
	case "pod", "pods", "po":
		return "Pod"
	case "node", "nodes", "no":
		return "Node"
	case "svc", "service", "services":
		return "Service"
	case "ing", "ingress", "ingresses":
		return "Ingress"
	default:
		return kind
	}
}

func selectorMatches(selector, labels map[string]string) bool {
	if len(selector) == 0 {
		return false
	}
	for k, v := range selector {
		if labels[k] != v {
			return false
		}
	}
	return true
}

