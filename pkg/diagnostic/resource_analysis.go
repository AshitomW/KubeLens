package diagnostic

import (
	"fmt"
	"time"
)

// AnalyzeResources summarizes requests, limits, and optional usage across workloads.
func (e *Engine) AnalyzeResources(snap *ClusterSnapshot, namespace string) ResourceAnalysis {
	if namespace == "" {
		namespace = "all"
	}
	items := make([]ResourcePressureItem, 0, len(snap.Workloads))
	for _, w := range snap.Workloads {
		if namespace != "all" && w.Namespace != namespace {
			continue
		}
		item := ResourcePressureItem{
			Resource:        ResourceRef{Kind: w.Kind, Namespace: w.Namespace, Name: w.Name, UID: w.UID},
			Requirements:    w.Resources,
			MissingCPULimit: w.Resources.CPULimitMilli == 0,
			MissingMemLimit: w.Resources.MemoryLimitBytes == 0,
		}
		if item.MissingCPULimit {
			item.Notes = append(item.Notes, "CPU limit not configured")
		}
		if item.MissingMemLimit {
			item.Notes = append(item.Notes, "Memory limit not configured")
		}

		// Sum live usage across owned pods only when real metrics are available.
		if snap.MetricsStatus.Available {
			scope := ResolveScope(snap, item.Resource)
			var totalCPU, totalMem int64
			var ts time.Time
			hasUsage := false
			for _, p := range scope.Pods {
				for _, c := range p.Containers {
					if c.Usage != nil {
						hasUsage = true
						totalCPU += c.Usage.CPUMilli
						totalMem += c.Usage.MemoryBytes
						if c.Usage.Timestamp.After(ts) {
							ts = c.Usage.Timestamp
						}
					}
				}
			}
			if hasUsage {
				item.Usage = &ResourceUsage{CPUMilli: totalCPU, MemoryBytes: totalMem, Timestamp: ts}
				replicas := int64(w.Desired)
				if replicas <= 0 {
					replicas = 1
				}
				if w.Resources.CPULimitMilli > 0 {
					pct := (float64(totalCPU) / float64(w.Resources.CPULimitMilli*replicas)) * 100
					item.CPUPercentOfLimit = &pct
				}
				if w.Resources.MemoryLimitBytes > 0 {
					pct := (float64(totalMem) / float64(w.Resources.MemoryLimitBytes*replicas)) * 100
					item.MemPercentOfLimit = &pct
					if pct >= 85 {
						item.Notes = append(item.Notes, fmt.Sprintf("Memory usage at %.0f%% of aggregate limit", pct))
					}
				}
			}
		}

		items = append(items, item)
	}

	return ResourceAnalysis{
		Cluster:       snap.ClusterName,
		Namespace:     namespace,
		MetricsStatus: snap.MetricsStatus,
		Items:         items,
		Freshness:     snap.Freshness,
	}
}

