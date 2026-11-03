package collector

import (
	"time"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/yaml"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

func ConvertPod(p *corev1.Pod, podMetrics map[string]map[string]diagnostic.ResourceUsage, includeYAML bool) diagnostic.PodInfo {
	containerMetrics := podMetrics[p.Namespace+"/"+p.Name]

	ready := false
	conditions := make([]diagnostic.ConditionInfo, 0, len(p.Status.Conditions))
	for _, cond := range p.Status.Conditions {
		if cond.Type == corev1.PodReady && cond.Status == corev1.ConditionTrue {
			ready = true
		}
		conditions = append(conditions, diagnostic.ConditionInfo{
			Type:               string(cond.Type),
			Status:             string(cond.Status),
			Reason:             cond.Reason,
			Message:            cond.Message,
			LastTransitionTime: cond.LastTransitionTime.Time,
		})
	}

	reqMap := make(map[string]corev1.ResourceRequirements, len(p.Spec.Containers)+len(p.Spec.InitContainers))
	for _, c := range p.Spec.Containers {
		reqMap[c.Name] = c.Resources
	}
	for _, c := range p.Spec.InitContainers {
		reqMap[c.Name] = c.Resources
	}

	var restarts int32
	statusReason := ""
	containers := make([]diagnostic.ContainerState, 0, len(p.Status.ContainerStatuses))
	for _, cs := range p.Status.ContainerStatuses {
		restarts += cs.RestartCount
		st := convertContainerStatus(cs, reqMap[cs.Name], containerMetrics)
		if st.WaitingReason != "" && statusReason == "" {
			statusReason = st.WaitingReason
		} else if st.LastTerminationReason != "" && statusReason == "" && !st.Ready {
			statusReason = st.LastTerminationReason
		}
		containers = append(containers, st)
	}
	if len(containers) == 0 {
		for _, c := range p.Spec.Containers {
			containers = append(containers, diagnostic.ContainerState{
				Name:      c.Name,
				Image:     c.Image,
				State:     "unknown",
				Resources: convertRequirements(c.Resources),
			})
		}
	}

	initContainers := make([]diagnostic.ContainerState, 0, len(p.Status.InitContainerStatuses))
	for _, cs := range p.Status.InitContainerStatuses {
		restarts += cs.RestartCount
		initContainers = append(initContainers, convertContainerStatus(cs, reqMap[cs.Name], containerMetrics))
	}

	health := diagnostic.HealthUnknown
	switch p.Status.Phase {
	case corev1.PodSucceeded:
		health = diagnostic.HealthHealthy
	case corev1.PodRunning:
		if ready {
			health = diagnostic.HealthHealthy
		} else {
			health = diagnostic.HealthDegraded
		}
		if statusReason == "CrashLoopBackOff" || statusReason == "ImagePullBackOff" || statusReason == "ErrImagePull" {
			health = diagnostic.HealthFailing
		}
	case corev1.PodFailed:
		health = diagnostic.HealthFailing
	case corev1.PodPending:
		health = diagnostic.HealthDegraded
		if statusReason == "ImagePullBackOff" || statusReason == "ErrImagePull" {
			health = diagnostic.HealthFailing
		}
	}

	owners := make([]diagnostic.OwnerRef, 0, len(p.OwnerReferences))
	for _, o := range p.OwnerReferences {
		owners = append(owners, diagnostic.OwnerRef{
			Kind: o.Kind,
			Name: o.Name,
			UID:  string(o.UID),
		})
	}

	var startTime time.Time
	if p.Status.StartTime != nil {
		startTime = p.Status.StartTime.Time
	}

	info := diagnostic.PodInfo{
		UID:            string(p.UID),
		Name:           p.Name,
		Namespace:      p.Namespace,
		NodeName:       p.Spec.NodeName,
		Phase:          string(p.Status.Phase),
		Ready:          ready,
		RestartCount:   restarts,
		Status:         health,
		StatusReason:   statusReason,
		Labels:         copyMap(p.Labels),
		Annotations:    sanitizeAnnotations(p.Annotations),
		OwnerRefs:      owners,
		Conditions:     conditions,
		Containers:     containers,
		InitContainers: initContainers,
		CreatedAt:      p.CreationTimestamp.Time,
		StartTime:      startTime,
	}
	if includeYAML {
		cp := p.DeepCopy()
		cp.ManagedFields = nil
		cp.Annotations = sanitizeAnnotations(cp.Annotations)
		if b, err := yaml.Marshal(cp); err == nil {
			info.YAML = string(b)
		}
	}
	return info
}

func convertContainerStatus(
	cs corev1.ContainerStatus,
	reqs corev1.ResourceRequirements,
	containerMetrics map[string]diagnostic.ResourceUsage,
) diagnostic.ContainerState {
	st := diagnostic.ContainerState{
		Name:         cs.Name,
		Image:        cs.Image,
		Ready:        cs.Ready,
		RestartCount: cs.RestartCount,
		State:        "unknown",
		Resources:    convertRequirements(reqs),
	}

	if cs.State.Waiting != nil {
		st.State = "waiting"
		st.WaitingReason = cs.State.Waiting.Reason
		st.WaitingMessage = cs.State.Waiting.Message
	} else if cs.State.Running != nil {
		st.State = "running"
		st.StartedAt = cs.State.Running.StartedAt.Time
	} else if cs.State.Terminated != nil {
		st.State = "terminated"
		st.LastTerminationReason = cs.State.Terminated.Reason
		st.LastTerminationExitCode = cs.State.Terminated.ExitCode
		st.LastTerminationMessage = cs.State.Terminated.Message
		st.LastTerminatedAt = cs.State.Terminated.FinishedAt.Time
	}

	if cs.LastTerminationState.Terminated != nil {
		st.LastTerminationReason = cs.LastTerminationState.Terminated.Reason
		st.LastTerminationExitCode = cs.LastTerminationState.Terminated.ExitCode
		st.LastTerminationMessage = cs.LastTerminationState.Terminated.Message
		st.LastTerminatedAt = cs.LastTerminationState.Terminated.FinishedAt.Time
	}

	if u, ok := containerMetrics[cs.Name]; ok {
		usageCopy := u
		st.Usage = &usageCopy
	}
	return st
}

func convertRequirements(reqs corev1.ResourceRequirements) diagnostic.ResourceRequirements {
	var out diagnostic.ResourceRequirements
	if q, ok := reqs.Requests[corev1.ResourceCPU]; ok {
		out.CPURequestMilli = q.MilliValue()
	}
	if q, ok := reqs.Limits[corev1.ResourceCPU]; ok {
		out.CPULimitMilli = q.MilliValue()
	}
	if q, ok := reqs.Requests[corev1.ResourceMemory]; ok {
		out.MemoryRequestBytes = q.Value()
	}
	if q, ok := reqs.Limits[corev1.ResourceMemory]; ok {
		out.MemoryLimitBytes = q.Value()
	}
	return out
}

func aggregatePodSpecRequirements(spec corev1.PodSpec) (diagnostic.ResourceRequirements, []string) {
	var total diagnostic.ResourceRequirements
	images := make([]string, 0, len(spec.Containers))
	for _, c := range spec.Containers {
		r := convertRequirements(c.Resources)
		total.CPURequestMilli += r.CPURequestMilli
		total.CPULimitMilli += r.CPULimitMilli
		total.MemoryRequestBytes += r.MemoryRequestBytes
		total.MemoryLimitBytes += r.MemoryLimitBytes
		images = append(images, c.Image)
	}
	return total, images
}

