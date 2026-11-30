import type {
  Confidence,
  Freshness,
  HealthStatus,
  InvestigationStatus,
  MetricsStatus,
  ResourceRef,
  Severity,
} from "./common";

export interface EvidenceRef {
  id: string;
  type: string;
  resource: ResourceRef;
  timestamp: string;
  summary: string;
  source: string;
  details?: Record<string, unknown>;
}

export interface Finding {
  ruleId: string;
  severity: Severity;
  title: string;
  summary: string;
  resource: ResourceRef;
  facts?: Record<string, unknown>;
  observedAt: string;
  evidenceIds?: string[];
}

export interface TimelineEvent {
  timestamp: string;
  kind: string;
  severity: Severity;
  summary: string;
  resource: ResourceRef;
  evidenceId?: string;
}

export interface CorrelationWindow {
  start: string;
  end: string;
}

export interface Assessment {
  statement: string;
  confidence: Confidence;
  confidenceReason?: string;
  isHypothesis: boolean;
}

export interface StatusTransition {
  from: InvestigationStatus;
  to: InvestigationStatus;
  actor?: string;
  note?: string;
  timestamp: string;
}

export interface Investigation {
  schemaVersion: string;
  id: string;
  fingerprint: string;
  cluster: string;
  target: ResourceRef;
  status: InvestigationStatus;
  healthStatus: HealthStatus;
  severity: Severity;
  title: string;
  summary: string;
  detectedAt: string;
  updatedAt: string;
  symptomClearedAt?: string;
  correlationWindow: CorrelationWindow;
  findings: Finding[];
  evidence: EvidenceRef[];
  timeline: TimelineEvent[];
  relatedResources: ResourceRef[];
  assessment: Assessment;
  recommendedChecks: string[];
  statusHistory?: StatusTransition[];
  metricsStatus: MetricsStatus;
  freshness: Freshness;
}

