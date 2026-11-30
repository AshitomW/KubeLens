import type { Freshness, Investigation, InvestigationStatus, MetricsStatus } from "@/lib/types";
import { buildQuery, fetchJSON } from "./client";

export interface InvestigationsResponse {
  items: Investigation[];
  metricsStatus: MetricsStatus;
  freshness: Freshness;
}

export function fetchInvestigations(params: {
  namespace?: string;
  severity?: string;
  status?: string;
  kind?: string;
  since?: string;
}): Promise<InvestigationsResponse> {
  return fetchJSON<InvestigationsResponse>(`/api/v1/investigations${buildQuery(params)}`);
}

export function fetchInvestigation(id: string): Promise<Investigation> {
  return fetchJSON<Investigation>(`/api/v1/investigations/${encodeURIComponent(id)}`);
}

export function runInvestigation(target: {
  kind: string;
  namespace?: string;
  name: string;
}): Promise<Investigation> {
  return fetchJSON<Investigation>("/api/v1/investigations/run", {
    method: "POST",
    body: JSON.stringify(target),
  });
}

export function updateInvestigationStatus(
  id: string,
  status: InvestigationStatus,
  note?: string,
  actor = "engineer",
): Promise<Investigation> {
  return fetchJSON<Investigation>(`/api/v1/investigations/${encodeURIComponent(id)}/status`, {
    method: "PATCH",
    body: JSON.stringify({ status, note, actor }),
  });
}

