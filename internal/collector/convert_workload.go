package collector

import (
	appsv1 "k8s.io/api/apps/v1"
	"sigs.k8s.io/yaml"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

func ConvertReplicaSet(rs *appsv1.ReplicaSet) diagnostic.ReplicaSetInfo {
	owners := make([]diagnostic.OwnerRef, 0, len(rs.OwnerReferences))
	for _, o := range rs.OwnerReferences {
		owners = append(owners, diagnostic.OwnerRef{
			Kind: o.Kind,
			Name: o.Name,
			UID:  string(o.UID),
		})
	}
	_, images := aggregatePodSpecRequirements(rs.Spec.Template.Spec)
	var desired int32
	if rs.Spec.Replicas != nil {
		desired = *rs.Spec.Replicas
	}
	return diagnostic.ReplicaSetInfo{
		UID:       string(rs.UID),
		Name:      rs.Name,
		Namespace: rs.Namespace,
		Revision:  rs.Annotations["deployment.kubernetes.io/revision"],
		Replicas:  desired,
		Ready:     rs.Status.ReadyReplicas,
		Available: rs.Status.AvailableReplicas,
		Images:    images,
		Labels:    copyMap(rs.Labels),
		OwnerRefs: owners,
		CreatedAt: rs.CreationTimestamp.Time,
	}
}

func ConvertDeployment(d *appsv1.Deployment, includeYAML bool) diagnostic.WorkloadInfo {
	var desired int32 = 1
	if d.Spec.Replicas != nil {
		desired = *d.Spec.Replicas
	}
	conditions := make([]diagnostic.ConditionInfo, 0, len(d.Status.Conditions))
	for _, c := range d.Status.Conditions {
		conditions = append(conditions, diagnostic.ConditionInfo{
			Type:               string(c.Type),
			Status:             string(c.Status),
			Reason:             c.Reason,
			Message:            c.Message,
			LastTransitionTime: c.LastTransitionTime.Time,
		})
	}
	reqs, images := aggregatePodSpecRequirements(d.Spec.Template.Spec)
	var selector map[string]string
	if d.Spec.Selector != nil {
		selector = copyMap(d.Spec.Selector.MatchLabels)
	}
	info := diagnostic.WorkloadInfo{
		UID:         string(d.UID),
		Kind:        "Deployment",
		Name:        d.Name,
		Namespace:   d.Namespace,
		Desired:     desired,
		Ready:       d.Status.ReadyReplicas,
		Available:   d.Status.AvailableReplicas,
		Updated:     d.Status.UpdatedReplicas,
		Status:      computeReplicaHealth(desired, d.Status.AvailableReplicas),
		Revision:    d.Annotations["deployment.kubernetes.io/revision"],
		Images:      images,
		Selector:    selector,
		Labels:      copyMap(d.Labels),
		Annotations: sanitizeAnnotations(d.Annotations),
		Conditions:  conditions,
		Resources:   reqs,
		CreatedAt:   d.CreationTimestamp.Time,
	}
	if includeYAML {
		cp := d.DeepCopy()
		cp.ManagedFields = nil
		cp.Annotations = sanitizeAnnotations(cp.Annotations)
		if b, err := yaml.Marshal(cp); err == nil {
			info.YAML = string(b)
		}
	}
	return info
}

func ConvertStatefulSet(s *appsv1.StatefulSet, includeYAML bool) diagnostic.WorkloadInfo {
	var desired int32 = 1
	if s.Spec.Replicas != nil {
		desired = *s.Spec.Replicas
	}
	conditions := make([]diagnostic.ConditionInfo, 0, len(s.Status.Conditions))
	for _, c := range s.Status.Conditions {
		conditions = append(conditions, diagnostic.ConditionInfo{
			Type:               string(c.Type),
			Status:             string(c.Status),
			Reason:             c.Reason,
			Message:            c.Message,
			LastTransitionTime: c.LastTransitionTime.Time,
		})
	}
	reqs, images := aggregatePodSpecRequirements(s.Spec.Template.Spec)
	var selector map[string]string
	if s.Spec.Selector != nil {
		selector = copyMap(s.Spec.Selector.MatchLabels)
	}
	info := diagnostic.WorkloadInfo{
		UID:         string(s.UID),
		Kind:        "StatefulSet",
		Name:        s.Name,
		Namespace:   s.Namespace,
		Desired:     desired,
		Ready:       s.Status.ReadyReplicas,
		Available:   s.Status.AvailableReplicas,
		Updated:     s.Status.UpdatedReplicas,
		Status:      computeReplicaHealth(desired, s.Status.ReadyReplicas),
		Revision:    s.Status.CurrentRevision,
		Images:      images,
		Selector:    selector,
		Labels:      copyMap(s.Labels),
		Annotations: sanitizeAnnotations(s.Annotations),
		Conditions:  conditions,
		Resources:   reqs,
		CreatedAt:   s.CreationTimestamp.Time,
	}
	if includeYAML {
		cp := s.DeepCopy()
		cp.ManagedFields = nil
		cp.Annotations = sanitizeAnnotations(cp.Annotations)
		if b, err := yaml.Marshal(cp); err == nil {
			info.YAML = string(b)
		}
	}
	return info
}

func ConvertDaemonSet(ds *appsv1.DaemonSet, includeYAML bool) diagnostic.WorkloadInfo {
	conditions := make([]diagnostic.ConditionInfo, 0, len(ds.Status.Conditions))
	for _, c := range ds.Status.Conditions {
		conditions = append(conditions, diagnostic.ConditionInfo{
			Type:               string(c.Type),
			Status:             string(c.Status),
			Reason:             c.Reason,
			Message:            c.Message,
			LastTransitionTime: c.LastTransitionTime.Time,
		})
	}
	reqs, images := aggregatePodSpecRequirements(ds.Spec.Template.Spec)
	var selector map[string]string
	if ds.Spec.Selector != nil {
		selector = copyMap(ds.Spec.Selector.MatchLabels)
	}
	info := diagnostic.WorkloadInfo{
		UID:         string(ds.UID),
		Kind:        "DaemonSet",
		Name:        ds.Name,
		Namespace:   ds.Namespace,
		Desired:     ds.Status.DesiredNumberScheduled,
		Ready:       ds.Status.NumberReady,
		Available:   ds.Status.NumberAvailable,
		Updated:     ds.Status.UpdatedNumberScheduled,
		Status:      computeReplicaHealth(ds.Status.DesiredNumberScheduled, ds.Status.NumberAvailable),
		Images:      images,
		Selector:    selector,
		Labels:      copyMap(ds.Labels),
		Annotations: sanitizeAnnotations(ds.Annotations),
		Conditions:  conditions,
		Resources:   reqs,
		CreatedAt:   ds.CreationTimestamp.Time,
	}
	if includeYAML {
		cp := ds.DeepCopy()
		cp.ManagedFields = nil
		cp.Annotations = sanitizeAnnotations(cp.Annotations)
		if b, err := yaml.Marshal(cp); err == nil {
			info.YAML = string(b)
		}
	}
	return info
}

func computeReplicaHealth(desired, available int32) diagnostic.HealthStatus {
	if desired == 0 {
		return diagnostic.HealthHealthy
	}
	if available <= 0 {
		return diagnostic.HealthFailing
	}
	if available < desired {
		return diagnostic.HealthDegraded
	}
	return diagnostic.HealthHealthy
}

