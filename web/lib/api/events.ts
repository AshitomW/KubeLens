import type { EventInfo, Freshness, RetentionMeta } from "@/lib/types";
import { buildQuery, fetchJSON } from "./client";

export interface EventsResponse {
  items: EventInfo[];
  retention: RetentionMeta;
  freshness: Freshness;
}

export function fetchEvents(params: {
  namespace?: string;
  type?: string;
  kind?: string;
  reason?: string;
  q?: string;
  since?: string;
}): Promise<EventsResponse> {
  return fetchJSON<EventsResponse>(`/api/v1/events${buildQuery(params)}`);
}

