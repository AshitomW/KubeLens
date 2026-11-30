import type { SearchResult, TopologyGraph } from "@/lib/types";
import { buildQuery, fetchJSON } from "./client";

export function fetchTopology(params: {
  namespace?: string;
  kind?: string;
}): Promise<TopologyGraph> {
  return fetchJSON<TopologyGraph>(`/api/v1/topology${buildQuery(params)}`);
}

export function searchCluster(q: string): Promise<SearchResult> {
  return fetchJSON<SearchResult>(`/api/v1/search${buildQuery({ q })}`);
}

