import type { Freshness, MetricsStatus, WorkloadInfo } from "@/lib/types";
import { buildQuery, fetchJSON } from "./client";

export interface WorkloadsResponse {
  items: WorkloadInfo[];
  metricsStatus: MetricsStatus;
  freshness: Freshness;
}

export interface WorkloadDetailResponse {
  workload: WorkloadInfo;
  metricsStatus: MetricsStatus;
  freshness: Freshness;
}

export function fetchWorkloads(params: {
  namespace?: string;
  kind?: string;
  status?: string;
  q?: string;
}): Promise<WorkloadsResponse> {
  return fetchJSON<WorkloadsResponse>(`/api/v1/workloads${buildQuery(params)}`);
}

export function fetchWorkloadDetail(
  namespace: string,
  kind: string,
  name: string,
): Promise<WorkloadDetailResponse> {
  return fetchJSON<WorkloadDetailResponse>(
    `/api/v1/workloads/${encodeURIComponent(namespace)}/${encodeURIComponent(kind)}/${encodeURIComponent(name)}`,
  );
}

