package diagnostic

import "context"

// BuildOverview computes a ClusterOverview matching both CLI status and web Overview screens.
func (e *Engine) BuildOverview(_ context.Context, snap *ClusterSnapshot, investigations []Investigation, namespace string) ClusterOverview {
	if namespace == "" {
		namespace = "all"
	}
	var sum OverviewSummary
	sum.NodesTotal = len(snap.Nodes)
	for _, n := range snap.Nodes {
		if n.Ready {
			sum.NodesReady++
		} else {
			sum.NodesNotReady++
		}
	}

	workloads := make([]WorkloadInfo, len(snap.Workloads))
	copy(workloads, snap.Workloads)

	findingCountByTarget := make(map[string]int)
	latestFindingByTarget := make(map[string]string)
	for _, inv := range investigations {
		key := inv.Target.Namespace + "/" + inv.Target.Kind + "/" + inv.Target.Name
		findingCountByTarget[key] += len(inv.Findings)
		if len(inv.Findings) > 0 {
			latestFindingByTarget[key] = inv.Findings[0].Title
		}
		for _, f := range inv.Findings {
			switch f.Severity {
			case SeverityCritical:
				sum.CriticalFindings++
			case SeverityWarning:
				sum.WarningFindings++
			case SeverityInfo:
				sum.InfoFindings++
			}
		}
	}

	for i := range workloads {
		key := workloads[i].Namespace + "/" + workloads[i].Kind + "/" + workloads[i].Name
		workloads[i].ActiveFindings = findingCountByTarget[key]
		workloads[i].LatestFinding = latestFindingByTarget[key]
		switch workloads[i].Status {
		case HealthHealthy:
			sum.WorkloadsHealthy++
		case HealthDegraded:
			sum.WorkloadsDegraded++
		case HealthFailing:
			sum.WorkloadsFailing++
		default:
			sum.WorkloadsUnknown++
			sum.UnknownDataCount++
		}
	}

	sum.UnknownDataCount += len(snap.Freshness.PartialErrors)
	if !snap.MetricsStatus.Available {
		sum.UnknownDataCount++
	}

	switch {
	case snap.Freshness.ConnectionState == ConnectionDisconnected:
		sum.HealthStatus = HealthUnknown
	case sum.CriticalFindings > 0 || sum.WorkloadsFailing > 0 || sum.NodesNotReady > 0:
		sum.HealthStatus = HealthFailing
	case sum.WarningFindings > 0 || sum.WorkloadsDegraded > 0:
		sum.HealthStatus = HealthDegraded
	case len(snap.Workloads) == 0 && len(snap.Nodes) == 0:
		sum.HealthStatus = HealthUnknown
	default:
		sum.HealthStatus = HealthHealthy
	}

	recent := snap.Events
	if len(recent) > 25 {
		recent = recent[:25]
	}
	if investigations == nil {
		investigations = []Investigation{}
	}
	if recent == nil {
		recent = []EventInfo{}
	}

	return ClusterOverview{
		Cluster:              snap.ClusterName,
		Context:              snap.ContextName,
		Namespace:            namespace,
		APIServerReachable:   snap.Freshness.ConnectionState != ConnectionDisconnected,
		Summary:              sum,
		MetricsStatus:        snap.MetricsStatus,
		Workloads:            workloads,
		ActiveInvestigations: investigations,
		RecentActivity:       recent,
		Freshness:            snap.Freshness,
	}
}

