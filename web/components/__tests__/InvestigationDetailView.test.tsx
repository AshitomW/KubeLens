import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { InvestigationDetailView } from "@/components/investigations/InvestigationDetailView";
import type { Investigation } from "@/lib/types";

const sampleInvestigation: Investigation = {
  schemaVersion: "v1alpha1",
  id: "INV-0042",
  fingerprint: "fp-42",
  cluster: "production",
  target: { kind: "Deployment", namespace: "production", name: "api-service" },
  status: "open",
  healthStatus: "degraded",
  severity: "critical",
  title: "Deployment api-service has reduced availability (1/3)",
  summary: "Available replicas are 1 of 3 desired.",
  detectedAt: "2026-12-28T14:32:04Z",
  updatedAt: "2026-12-28T14:35:00Z",
  correlationWindow: { start: "2026-12-28T14:17:04Z", end: "2026-12-28T14:35:00Z" },
  findings: [
    {
      ruleId: "workload.oom_killed",
      severity: "critical",
      title: "Container terminated with OOMKilled",
      summary: "Container api terminated with exit code 137.",
      resource: { kind: "Pod", namespace: "production", name: "api-service-7d9c" },
      observedAt: "2026-12-28T14:32:04Z",
    },
  ],
  evidence: [
    {
      id: "ev-1",
      type: "pod_state",
      resource: { kind: "Pod", namespace: "production", name: "api-service-7d9c" },
      timestamp: "2026-12-28T14:32:04Z",
      summary: "OOMKilled",
      source: "kubernetes-pod-status",
    },
  ],
  timeline: [
    {
      timestamp: "2026-12-28T14:32:04Z",
      kind: "pod_state",
      severity: "critical",
      summary: "Pod api-service-7d9c terminated: OOMKilled",
      resource: { kind: "Pod", namespace: "production", name: "api-service-7d9c" },
    },
  ],
  relatedResources: [{ kind: "Deployment", namespace: "production", name: "api-service" }],
  assessment: {
    statement: "Memory exhaustion is a likely contributor to reduced availability.",
    confidence: "high",
    confidenceReason: "Corroborated by termination state and events. Usage metrics were unavailable.",
    isHypothesis: true,
  },
  recommendedChecks: ["Inspect application memory profile."],
  metricsStatus: {
    available: false,
    source: "metrics-server",
    message: "metrics-server is not installed.",
  },
  freshness: {
    syncedAt: "2026-12-28T14:35:00Z",
    stale: false,
    connectionState: "connected",
  },
};

describe("InvestigationDetailView", () => {
  it("distinguishes observed facts from hypothesis assessment and shows unavailable metrics", () => {
    render(<InvestigationDetailView id="INV-0042" initialData={sampleInvestigation} />);
    expect(screen.getByText(/Summary \(Observed Facts\)/i)).toBeInTheDocument();
    expect(screen.getByText(/Assessment \(Hypothesis\)/i)).toBeInTheDocument();
    expect(screen.getByText(/Confidence: high/i)).toBeInTheDocument();
    expect(screen.getByText(/Metrics unavailable/i)).toBeInTheDocument();
    expect(screen.getByText(/Inspect application memory profile/i)).toBeInTheDocument();
  });
});

