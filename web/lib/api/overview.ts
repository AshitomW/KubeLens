import type { ClusterInfoResponse, ClusterOverview } from "@/lib/types";
import { buildQuery, fetchJSON } from "./client";

export function fetchClusters(): Promise<ClusterInfoResponse> {
  return fetchJSON<ClusterInfoResponse>("/api/v1/clusters");
}

export function selectCluster(context: string): Promise<{ activeContext: string }> {
  return fetchJSON<{ activeContext: string }>("/api/v1/clusters/select", {
    method: "POST",
    body: JSON.stringify({ context }),
  });
}

export function fetchOverview(namespace?: string, since?: string): Promise<ClusterOverview> {
  return fetchJSON<ClusterOverview>(`/api/v1/overview${buildQuery({ namespace, since })}`);
}

