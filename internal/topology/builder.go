package topology

import (
	"fmt"
	"sort"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// Build constructs a verified directed resource relationship graph strictly from
// Kubernetes metadata (ownerReferences, label selectors, Ingress backends, nodeName).
// It never invents dependency edges.
func Build(snap *diagnostic.ClusterSnapshot, namespace, kindFilter string) diagnostic.TopologyGraph {
	if snap == nil {
		return diagnostic.TopologyGraph{
			Namespace: namespace,
			Nodes:     []diagnostic.TopologyNode{},
			Edges:     []diagnostic.TopologyEdge{},
		}
	}
	if namespace == "" {
		namespace = "all"
	}
	normKind := ""
	if kindFilter != "" {
		normKind = diagnostic.NormalizeKind(kindFilter)
	}

	nodesByID := make(map[string]diagnostic.TopologyNode)
	edgesByID := make(map[string]diagnostic.TopologyEdge)

	nodeID := func(r diagnostic.ResourceRef) string {
		if r.Namespace != "" {
			return fmt.Sprintf("%s/%s/%s", r.Kind, r.Namespace, r.Name)
		}
		return fmt.Sprintf("%s/%s", r.Kind, r.Name)
	}
	inScopeNS := func(ns string) bool {
		return namespace == "all" || ns == namespace
	}
	addNode := func(r diagnostic.ResourceRef, status diagnostic.HealthStatus, subtitle string) string {
		id := nodeID(r)
		if _, ok := nodesByID[id]; !ok {
			nodesByID[id] = diagnostic.TopologyNode{
				ID:       id,
				Resource: r,
				Status:   status,
				Label:    r.Name,
				Subtitle: subtitle,
			}
		}
		return id
	}
	addEdge := func(src, dst, reason, evidence string) {
		if src == "" || dst == "" || src == dst {
			return
		}
		id := fmt.Sprintf("%s->%s:%s", src, dst, reason)
		if _, ok := edgesByID[id]; !ok {
			edgesByID[id] = diagnostic.TopologyEdge{
				ID:       id,
				Source:   src,
				Target:   dst,
				Reason:   reason,
				Evidence: evidence,
			}
		}
	}

	// Index workloads, replicaSets, services, nodes.
	workloadByUID := make(map[string]string)
	workloadByKey := make(map[string]string)
	for _, w := range snap.Workloads {
		if !inScopeNS(w.Namespace) {
			continue
		}
		ref := diagnostic.ResourceRef{Kind: w.Kind, Namespace: w.Namespace, Name: w.Name, UID: w.UID}
		id := addNode(ref, w.Status, fmt.Sprintf("%s · %d/%d", w.Kind, w.Ready, w.Desired))
		if w.UID != "" {
			workloadByUID[w.UID] = id
		}
		workloadByKey[w.Kind+"/"+w.Namespace+"/"+w.Name] = id
	}

	rsByUID := make(map[string]string)
	rsByKey := make(map[string]string)
	for _, rs := range snap.ReplicaSets {
		if !inScopeNS(rs.Namespace) {
			continue
		}
		rsRef := diagnostic.ResourceRef{Kind: "ReplicaSet", Namespace: rs.Namespace, Name: rs.Name, UID: rs.UID}
		for _, o := range rs.OwnerRefs {
			parentID := workloadByUID[o.UID]
			if parentID == "" {
				parentID = workloadByKey[o.Kind+"/"+rs.Namespace+"/"+o.Name]
			}
			if parentID != "" {
				rsByUID[rs.UID] = parentID
				rsByKey[rs.Namespace+"/"+rs.Name] = parentID
				break
			}
		}
		_ = rsRef
	}

	nodeIDs := make(map[string]string)
	for _, n := range snap.Nodes {
		ref := diagnostic.ResourceRef{Kind: "Node", Name: n.Name, UID: n.UID}
		nodeIDs[n.Name] = addNode(ref, n.Status, fmt.Sprintf("Node · %d pods", n.PodCount))
	}

	podIDs := make([]struct {
		id  string
		pod diagnostic.PodInfo
	}, 0, len(snap.Pods))
	for _, p := range snap.Pods {
		if !inScopeNS(p.Namespace) {
			continue
		}
		ref := diagnostic.ResourceRef{Kind: "Pod", Namespace: p.Namespace, Name: p.Name, UID: p.UID}
		pid := addNode(ref, p.Status, fmt.Sprintf("Pod · %s", p.Phase))
		podIDs = append(podIDs, struct {
			id  string
			pod diagnostic.PodInfo
		}{id: pid, pod: p})

		for _, o := range p.OwnerRefs {
			if o.Kind == "ReplicaSet" {
				if parent := rsByUID[o.UID]; parent != "" {
					addEdge(parent, pid, "owner_reference", fmt.Sprintf("Owned via ReplicaSet %s", o.Name))
				} else if parent := rsByKey[p.Namespace+"/"+o.Name]; parent != "" {
					addEdge(parent, pid, "owner_reference", fmt.Sprintf("Owned via ReplicaSet %s", o.Name))
				}
			} else {
				if parent := workloadByUID[o.UID]; parent != "" {
					addEdge(parent, pid, "owner_reference", fmt.Sprintf("ownerReferences -> %s/%s", o.Kind, o.Name))
				} else if parent := workloadByKey[o.Kind+"/"+p.Namespace+"/"+o.Name]; parent != "" {
					addEdge(parent, pid, "owner_reference", fmt.Sprintf("ownerReferences -> %s/%s", o.Kind, o.Name))
				}
			}
		}

		if p.NodeName != "" {
			if nid, ok := nodeIDs[p.NodeName]; ok {
				addEdge(pid, nid, "scheduled_on", fmt.Sprintf("spec.nodeName = %s", p.NodeName))
			}
		}
	}

	svcIDs := make(map[string]string)
	for _, svc := range snap.Services {
		if !inScopeNS(svc.Namespace) {
			continue
		}
		ref := diagnostic.ResourceRef{Kind: "Service", Namespace: svc.Namespace, Name: svc.Name, UID: svc.UID}
		sid := addNode(ref, diagnostic.HealthHealthy, fmt.Sprintf("Service · %s", svc.Type))
		svcIDs[svc.Namespace+"/"+svc.Name] = sid

		if len(svc.Selector) == 0 {
			continue
		}
		matchedWorkload := false
		for _, w := range snap.Workloads {
			if w.Namespace != svc.Namespace {
				continue
			}
			if selectorMatches(svc.Selector, w.Selector) {
				wid := workloadByKey[w.Kind+"/"+w.Namespace+"/"+w.Name]
				addEdge(sid, wid, "selector_match", fmt.Sprintf("Service selector matches %s/%s", w.Kind, w.Name))
				matchedWorkload = true
			}
		}
		if !matchedWorkload {
			for _, item := range podIDs {
				if item.pod.Namespace == svc.Namespace && selectorMatches(svc.Selector, item.pod.Labels) {
					addEdge(sid, item.id, "selector_match", fmt.Sprintf("Service selector matches Pod/%s", item.pod.Name))
				}
			}
		}
	}

	for _, ing := range snap.Ingresses {
		if !inScopeNS(ing.Namespace) {
			continue
		}
		ref := diagnostic.ResourceRef{Kind: "Ingress", Namespace: ing.Namespace, Name: ing.Name, UID: ing.UID}
		iid := addNode(ref, diagnostic.HealthHealthy, "Ingress")
		for _, svcName := range ing.BackendServices {
			if sid, ok := svcIDs[ing.Namespace+"/"+svcName]; ok {
				addEdge(iid, sid, "ingress_backend", fmt.Sprintf("Ingress routes to Service/%s", svcName))
			}
		}
	}

	// Prune nodes when a kind filter is specified, keeping only matching nodes and direct neighbors.
	nodes := make([]diagnostic.TopologyNode, 0)
	edges := make([]diagnostic.TopologyEdge, 0)
	if normKind == "" {
		for _, n := range nodesByID {
			nodes = append(nodes, n)
		}
		for _, e := range edgesByID {
			edges = append(edges, e)
		}
	} else {
		keep := make(map[string]bool)
		for id, n := range nodesByID {
			if n.Resource.Kind == normKind {
				keep[id] = true
			}
		}
		for _, e := range edgesByID {
			if keep[e.Source] || keep[e.Target] {
				edges = append(edges, e)
				keep[e.Source] = true
				keep[e.Target] = true
			}
		}
		for id := range keep {
			if n, ok := nodesByID[id]; ok {
				nodes = append(nodes, n)
			}
		}
	}

	sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })
	sort.Slice(edges, func(i, j int) bool { return edges[i].ID < edges[j].ID })

	return diagnostic.TopologyGraph{
		Cluster:   snap.ClusterName,
		Namespace: namespace,
		Nodes:     nodes,
		Edges:     edges,
		Freshness: snap.Freshness,
	}
}

func selectorMatches(selector, labels map[string]string) bool {
	if len(selector) == 0 || len(labels) == 0 {
		return false
	}
	for k, v := range selector {
		if labels[k] != v {
			return false
		}
	}
	return true
}

