"use client";

import { useCallback, useEffect, useState } from "react";
import { useSearchParams } from "next/navigation";
import { Search } from "lucide-react";
import { fetchEvents } from "@/lib/api";
import { VIEW_ERRORS } from "@/lib/errors";
import { useCluster } from "@/lib/cluster-context";
import type { EventInfo, Freshness, RetentionMeta } from "@/lib/types";
import { formatTimeClock } from "@/lib/format";
import { FreshnessBanner } from "@/components/shared/FreshnessBanner";
import { EmptyNotice, ErrorNotice, LoadingRows } from "@/components/shared/DataState";
import { EventDetailDrawer } from "./EventDetailDrawer";

export function EventsView() {
  const { selectedNamespace, lastRefreshTick } = useCluster();
  const searchParams = useSearchParams();

  const [eventType, setEventType] = useState("all");
  const [kind, setKind] = useState("all");
  const [reason, setReason] = useState(searchParams.get("reason") ?? "");
  const [q, setQ] = useState("");
  const [since, setSince] = useState("1h");

  const [events, setEvents] = useState<EventInfo[]>([]);
  const [retention, setRetention] = useState<RetentionMeta | null>(null);
  const [freshness, setFreshness] = useState<Freshness | null>(null);
  const [selected, setSelected] = useState<EventInfo | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async (cancelled?: () => boolean) => {
    try {
      const resp = await fetchEvents({
        namespace: selectedNamespace,
        type: eventType === "all" ? undefined : eventType,
        kind: kind === "all" ? undefined : kind,
        reason: reason.trim() || undefined,
        q: q.trim() || undefined,
        since,
      });
      if (cancelled?.()) return;
      setEvents(resp.items ?? []);
      setRetention(resp.retention ?? null);
      setFreshness(resp.freshness ?? null);
      setError(null);
    } catch (err) {
      if (cancelled?.()) return;
      setError(err instanceof Error ? err.message : VIEW_ERRORS.EVENTS_LOAD_FAILED);
    } finally {
      if (!cancelled?.()) setLoading(false);
    }
  }, [selectedNamespace, eventType, kind, reason, q, since]);

  useEffect(() => {
    let isCancelled = false;
    void Promise.resolve().then(() => load(() => isCancelled));
    return () => {
      isCancelled = true;
    };
  }, [load, lastRefreshTick]);

  return (
    <div className="space-y-5">
      <div>
        <h1 className="text-lg font-semibold tracking-tight text-[var(--text-primary)]">Events</h1>
        <p className="text-xs text-[var(--text-secondary)] mt-0.5">
          Search Kubernetes infrastructure events with explicit retention bounds.
        </p>
      </div>

      {retention && (
        <div className="rounded border bg-[var(--bg-elevated)] px-3.5 py-2 text-xs text-[var(--text-secondary)]">
          Retention window: <span className="font-mono text-[var(--text-primary)]">{retention.retentionWindow}</span>
          {retention.note ? ` · ${retention.note}` : ""}
        </div>
      )}

      <div className="flex flex-wrap items-center gap-2.5">
        <div className="relative flex-1 min-w-[200px] max-w-sm">
          <Search className="h-3.5 w-3.5 absolute left-2.5 top-1/2 -translate-y-1/2 text-[var(--text-muted)]" />
          <input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="Search message or object..."
            className="w-full rounded border bg-[var(--bg-surface)] pl-8 pr-3 py-1.5 text-xs text-[var(--text-primary)] placeholder:text-[var(--text-muted)]"
          />
        </div>
        <input
          value={reason}
          onChange={(e) => setReason(e.target.value)}
          placeholder="Reason (e.g. OOMKilled)"
          className="w-40 rounded border bg-[var(--bg-surface)] px-2.5 py-1.5 text-xs font-mono text-[var(--text-primary)] placeholder:text-[var(--text-muted)]"
        />
        <select
          aria-label="Event type"
          value={eventType}
          onChange={(e) => setEventType(e.target.value)}
          className="rounded border bg-[var(--bg-surface)] px-2.5 py-1.5 text-xs text-[var(--text-primary)]"
        >
          <option value="all">All types</option>
          <option value="Warning">Warning</option>
          <option value="Normal">Normal</option>
        </select>
        <select
          aria-label="Resource kind"
          value={kind}
          onChange={(e) => setKind(e.target.value)}
          className="rounded border bg-[var(--bg-surface)] px-2.5 py-1.5 text-xs text-[var(--text-primary)]"
        >
          <option value="all">All kinds</option>
          <option value="Pod">Pod</option>
          <option value="Deployment">Deployment</option>
          <option value="ReplicaSet">ReplicaSet</option>
          <option value="Node">Node</option>
        </select>
        <select
          aria-label="Time range"
          value={since}
          onChange={(e) => setSince(e.target.value)}
          className="rounded border bg-[var(--bg-surface)] px-2.5 py-1.5 text-xs text-[var(--text-primary)]"
        >
          <option value="15m">Last 15m</option>
          <option value="1h">Last 1h</option>
          <option value="6h">Last 6h</option>
          <option value="24h">Last 24h</option>
          <option value="168h">Last 7d</option>
        </select>
      </div>

      <FreshnessBanner freshness={freshness} />
      {error && <ErrorNotice message={VIEW_ERRORS.EVENTS_LOAD_FAILED} detail={error} onRetry={() => void load()} />}
      {loading && events.length === 0 && <LoadingRows rows={6} />}

      {!loading && events.length === 0 && !error && (
        <EmptyNotice title="No events found" description="Try expanding the time range or clearing event filters." />
      )}

      {events.length > 0 && (
        <div className="overflow-x-auto rounded border bg-[var(--bg-surface)]">
          <table className="w-full text-sm">
            <thead className="border-b bg-[var(--bg-elevated)] text-left text-[11px] uppercase tracking-wider text-[var(--text-muted)]">
              <tr>
                <th className="px-3 py-2 font-medium">Time</th>
                <th className="px-3 py-2 font-medium">Type</th>
                <th className="px-3 py-2 font-medium">Reason</th>
                <th className="px-3 py-2 font-medium">Object</th>
                <th className="px-3 py-2 font-medium">Namespace</th>
                <th className="px-3 py-2 font-medium">Count</th>
                <th className="px-3 py-2 font-medium">Message</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {events.map((ev) => (
                <tr
                  key={ev.id}
                  onClick={() => setSelected(ev)}
                  className="hover:bg-[var(--bg-hover)] cursor-pointer"
                >
                  <td className="px-3 py-2 font-mono text-xs tabular-nums text-[var(--text-muted)] whitespace-nowrap">
                    {formatTimeClock(ev.lastTimestamp)}
                  </td>
                  <td className={`px-3 py-2 text-xs ${ev.type === "Warning" ? "text-amber-400" : "text-[var(--text-secondary)]"}`}>
                    {ev.type}
                  </td>
                  <td className="px-3 py-2 font-mono text-xs text-[var(--text-primary)]">{ev.reason}</td>
                  <td className="px-3 py-2 font-mono text-xs text-[var(--text-secondary)] whitespace-nowrap">
                    {ev.involvedObject.kind}/{ev.involvedObject.name}
                  </td>
                  <td className="px-3 py-2 font-mono text-xs text-[var(--text-secondary)]">{ev.namespace || "—"}</td>
                  <td className="px-3 py-2 font-mono text-xs tabular-nums text-[var(--text-secondary)]">{ev.count}</td>
                  <td className="px-3 py-2 text-xs text-[var(--text-secondary)] max-w-md truncate">{ev.message}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <EventDetailDrawer event={selected} onClose={() => setSelected(null)} />
    </div>
  );
}
