import type { ConditionInfo, HealthStatus, OwnerRef, ResourceRef } from "./common";

export interface ResourceUsage {
  cpuMilli: number;
  memoryBytes: number;
  timestamp: string;
}

export interface ResourceRequirements {
  cpuRequestMilli?: number;
  cpuLimitMilli?: number;
  memoryRequestBytes?: number;
  memoryLimitBytes?: number;
}

export interface ContainerState {
  name: string;
  image: string;
  ready: boolean;
  restartCount: number;
  state: string;
  waitingReason?: string;
  waitingMessage?: string;
  lastTerminationReason?: string;
  lastTerminationExitCode?: number;
  lastTerminationMessage?: string;
  lastTerminatedAt?: string;
  startedAt?: string;
  resources: ResourceRequirements;
  usage?: ResourceUsage;
}

export interface PodInfo {
  uid: string;
  name: string;
  namespace: string;
  nodeName?: string;
  phase: string;
  ready: boolean;
  restartCount: number;
  status: HealthStatus;
  statusReason?: string;
  labels?: Record<string, string>;
  annotations?: Record<string, string>;
  ownerRefs?: OwnerRef[];
  conditions?: ConditionInfo[];
  containers?: ContainerState[];
  initContainers?: ContainerState[];
  createdAt: string;
  startTime?: string;
  yaml?: string;
}

export interface ReplicaSetInfo {
  uid: string;
  name: string;
  namespace: string;
  revision?: string;
  replicas: number;
  ready: number;
  available: number;
  images?: string[];
  labels?: Record<string, string>;
  ownerRefs?: OwnerRef[];
  createdAt: string;
}

export interface RolloutSnapshot {
  id?: number;
  namespace: string;
  kind: string;
  name: string;
  revision?: string;
  images?: string[];
  replicas: number;
  observedAt: string;
}

export interface EventInfo {
  id: string;
  uid?: string;
  namespace: string;
  type: string;
  reason: string;
  message: string;
  involvedObject: ResourceRef;
  count: number;
  firstTimestamp?: string;
  lastTimestamp: string;
  source?: string;
  investigationId?: string;
}

export interface RetentionMeta {
  oldestStoredAt?: string;
  retentionWindow: string;
  note?: string;
}

export interface WorkloadInfo {
  uid: string;
  kind: string;
  name: string;
  namespace: string;
  desired: number;
  ready: number;
  available: number;
  updated: number;
  status: HealthStatus;
  latestFinding?: string;
  activeFindings: number;
  revision?: string;
  images?: string[];
  selector?: Record<string, string>;
  labels?: Record<string, string>;
  annotations?: Record<string, string>;
  conditions?: ConditionInfo[];
  resources: ResourceRequirements;
  usage?: ResourceUsage;
  createdAt: string;
  pods?: PodInfo[];
  replicaSets?: ReplicaSetInfo[];
  events?: EventInfo[];
  history?: RolloutSnapshot[];
  yaml?: string;
}

export interface TaintInfo {
  key: string;
  value?: string;
  effect: string;
}

export interface NodeInfo {
  uid: string;
  name: string;
  status: HealthStatus;
  ready: boolean;
  unschedulable?: boolean;
  roles?: string[];
  kubeletVersion?: string;
  cpuCapacityMilli: number;
  cpuAllocatableMilli: number;
  memCapacityBytes: number;
  memAllocatableBytes: number;
  podCount: number;
  labels?: Record<string, string>;
  taints?: TaintInfo[];
  conditions?: ConditionInfo[];
  usage?: ResourceUsage;
  createdAt: string;
  events?: EventInfo[];
  pods?: PodInfo[];
}

