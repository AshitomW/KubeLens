export type Severity = "critical" | "warning" | "info" | "unknown";

export type HealthStatus = "healthy" | "degraded" | "failing" | "unknown";

export type InvestigationStatus = "open" | "investigating" | "resolved" | "suppressed";

export type Confidence = "high" | "medium" | "low" | "none";

export type ConnectionState = "connected" | "reconnecting" | "disconnected";

export interface ResourceRef {
  kind: string;
  namespace?: string;
  name: string;
  uid?: string;
}

export interface PartialError {
  resource: string;
  message: string;
  code?: string;
}

export interface Freshness {
  syncedAt: string;
  stale: boolean;
  connectionState: ConnectionState;
  partialErrors?: PartialError[];
}

export interface MetricsStatus {
  available: boolean;
  source: string;
  message?: string;
}

export interface ConditionInfo {
  type: string;
  status: string;
  reason?: string;
  message?: string;
  lastTransitionTime?: string;
}

export interface OwnerRef {
  kind: string;
  name: string;
  uid: string;
}

export interface ContextInfo {
  name: string;
  cluster: string;
  namespace?: string;
  current: boolean;
}

