import type { Freshness, MetricsStatus, NodeInfo } from "@/lib/types";
import { fetchJSON } from "./client";

export interface NodesResponse {
  items: NodeInfo[];
  metricsStatus: MetricsStatus;
  freshness: Freshness;
}

export interface NodeDetailResponse {
  node: NodeInfo;
  metricsStatus: MetricsStatus;
  freshness: Freshness;
}

export function fetchNodes(): Promise<NodesResponse> {
  return fetchJSON<NodesResponse>("/api/v1/nodes");
}

export function fetchNodeDetail(name: string): Promise<NodeDetailResponse> {
  return fetchJSON<NodeDetailResponse>(`/api/v1/nodes/${encodeURIComponent(name)}`);
}

