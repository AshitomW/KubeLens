import type {
  ContextInfo,
  Freshness,
  HealthStatus,
  MetricsStatus,
  ResourceRef,
} from "./common";
import type { EventInfo, WorkloadInfo } from "./resources";
import type { Investigation } from "./investigation";

export interface MetricPoint {
  timestamp: string;
  value: number;
}

export interface ResourceSeries {
  unit: string;
  source: string;
  window: string;
  current?: number;
  requests?: number;
  limits?: number;
  allocatable?: number;
  points?: MetricPoint[];
}

export interface OverviewSummary {
  healthStatus: HealthStatus;
  nodesReady: number;
  nodesNotReady: number;
  nodesTotal: number;
  workloadsHealthy: number;
  workloadsDegraded: number;
  workloadsFailing: number;
  workloadsUnknown: number;
  criticalFindings: number;
  warningFindings: number;
  infoFindings: number;
  unknownDataCount: number;
}

export interface ClusterOverview {
  cluster: string;
  context?: string;
  namespace: string;
  apiServerReachable: boolean;
  summary: OverviewSummary;
  metricsStatus: MetricsStatus;
  cpuSeries?: ResourceSeries;
  memorySeries?: ResourceSeries;
  workloads: WorkloadInfo[];
  activeInvestigations: Investigation[];
  recentActivity: EventInfo[];
  freshness: Freshness;
}

export interface ClusterInfoResponse {
  activeContext: string;
  activeCluster: string;
  apiServer: string;
  contexts: ContextInfo[];
  namespaces: string[];
  freshness: Freshness;
  metricsStatus: MetricsStatus;
  eventRetention: string;
  readOnly: boolean;
}

export interface TopologyNode {
  id: string;
  resource: ResourceRef;
  status: HealthStatus;
  label: string;
  subtitle?: string;
}

export interface TopologyEdge {
  id: string;
  source: string;
  target: string;
  reason: string;
  evidence: string;
}

export interface TopologyGraph {
  cluster: string;
  namespace: string;
  nodes: TopologyNode[];
  edges: TopologyEdge[];
  freshness: Freshness;
}

export interface SearchResult {
  query: string;
  resources: ResourceRef[];
  investigations: Investigation[];
  events: EventInfo[];
}

