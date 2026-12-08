"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { fetchNodeDetail } from "@/lib/api";
import { VIEW_ERRORS } from "@/lib/errors";
import type { Freshness, NodeInfo } from "@/lib/types";
import { formatBytes, formatCPU, formatTimeClock, resourceHref } from "@/lib/format";
import { FreshnessBanner } from "@/components/shared/FreshnessBanner";
import { HealthBadge } from "@/components/shared/StatusBadge";
import { ErrorNotice, LoadingRows } from "@/components/shared/DataState";

export function NodeDetailView({ name }: { name: string }) {
  const [node, setNode] = useState<NodeInfo | null>(null);
  const [freshness, setFreshness] = useState<Freshness | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async (cancelled?: () => boolean) => {
    try {
      const resp = await fetchNodeDetail(name);
      if (cancelled?.()) return;
      setNode(resp.node);
      setFreshness(resp.freshness);
      setError(null);
    } catch (err) {
      if (cancelled?.()) return;
      setError(err instanceof Error ? err.message : VIEW_ERRORS.NODE_DETAIL_LOAD_FAILED);
    } finally {
      if (!cancelled?.()) setLoading(false);
    }
  }, [name]);

  useEffect(() => {
    let isCancelled = false;
    void Promise.resolve().then(() => load(() => isCancelled));
    return () => {
      isCancelled = true;
    };
  }, [load]);

  if (loading && !node) return <LoadingRows rows={6} />;
  if (error && !node) return <ErrorNotice message={VIEW_ERRORS.NODE_DETAIL_LOAD_FAILED} detail={error} onRetry={() => void load()} />;
  if (!node) return null;

  return (
    <div className="space-y-6">
      <div className="space-y-1">
        <div className="text-xs text-[var(--text-muted)]">
          <Link href="/infrastructure/nodes" className="hover:text-[var(--text-primary)]">
            Nodes
          </Link>{" "}
          / <span className="font-mono text-[var(--text-secondary)]">{node.name}</span>
        </div>
        <div className="flex items-center gap-2.5">
          <h1 className="text-lg font-mono font-semibold text-[var(--text-primary)]">{node.name}</h1>
          <HealthBadge status={node.status} />
        </div>
      </div>

      <FreshnessBanner freshness={freshness} />

      <div className="grid grid-cols-2 lg:grid-cols-4 gap-3">
        <div className="rounded border bg-[var(--bg-surface)] p-3.5">
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">CPU allocatable</div>
          <div className="text-base font-mono tabular-nums mt-1">{formatCPU(node.cpuAllocatableMilli)}</div>
          <div className="text-[11px] text-[var(--text-muted)]">Capacity: {formatCPU(node.cpuCapacityMilli)}</div>
        </div>
        <div className="rounded border bg-[var(--bg-surface)] p-3.5">
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Memory allocatable</div>
          <div className="text-base font-mono tabular-nums mt-1">{formatBytes(node.memAllocatableBytes)}</div>
          <div className="text-[11px] text-[var(--text-muted)]">Capacity: {formatBytes(node.memCapacityBytes)}</div>
        </div>
        <div className="rounded border bg-[var(--bg-surface)] p-3.5">
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Scheduled pods</div>
          <div className="text-base font-mono tabular-nums mt-1">{node.podCount}</div>
        </div>
        <div className="rounded border bg-[var(--bg-surface)] p-3.5">
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Kubelet</div>
          <div className="text-base font-mono mt-1">{node.kubeletVersion || "—"}</div>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <section className="space-y-2">
          <h2 className="text-xs font-medium uppercase tracking-wider text-[var(--text-muted)]">Conditions</h2>
          <div className="rounded border bg-[var(--bg-surface)] divide-y text-xs">
            {(node.conditions ?? []).map((c) => (
              <div key={c.type} className="px-3 py-2 flex items-baseline justify-between gap-2">
                <span className="font-mono text-[var(--text-primary)]">{c.type}</span>
                <span className="font-mono text-[var(--text-secondary)]">{c.status}</span>
                <span className="text-[var(--text-muted)] truncate flex-1 text-right">{c.reason || "—"}</span>
              </div>
            ))}
          </div>
        </section>

        <section className="space-y-2">
          <h2 className="text-xs font-medium uppercase tracking-wider text-[var(--text-muted)]">Taints</h2>
          <div className="rounded border bg-[var(--bg-surface)] p-3 text-xs">
            {!node.taints || node.taints.length === 0 ? (
              <p className="text-[var(--text-muted)]">No taints configured.</p>
            ) : (
              <ul className="space-y-1 font-mono">
                {node.taints.map((t, i) => (
                  <li key={i} className="text-[var(--text-primary)]">
                    {t.key}{t.value ? `=${t.value}` : ""}:{t.effect}
                  </li>
                ))}
              </ul>
            )}
          </div>
        </section>
      </div>

      {node.pods && node.pods.length > 0 && (
        <section className="space-y-2">
          <h2 className="text-xs font-medium uppercase tracking-wider text-[var(--text-muted)]">Scheduled Pods</h2>
          <div className="overflow-x-auto rounded border bg-[var(--bg-surface)]">
            <table className="w-full text-xs">
              <thead className="border-b bg-[var(--bg-elevated)] text-left text-[11px] uppercase tracking-wider text-[var(--text-muted)]">
                <tr>
                  <th className="px-3 py-2 font-medium">Namespace</th>
                  <th className="px-3 py-2 font-medium">Pod</th>
                  <th className="px-3 py-2 font-medium">Status</th>
                  <th className="px-3 py-2 font-medium">Restarts</th>
                </tr>
              </thead>
              <tbody className="divide-y">
                {node.pods.map((p) => (
                  <tr key={p.uid} className="hover:bg-[var(--bg-hover)]">
                    <td className="px-3 py-2 font-mono text-[var(--text-secondary)]">{p.namespace}</td>
                    <td className="px-3 py-2">
                      <Link href={resourceHref("Pod", p.name, p.namespace)} className="font-mono text-[var(--text-primary)] hover:text-blue-400">
                        {p.name}
                      </Link>
                    </td>
                    <td className="px-3 py-2">
                      <HealthBadge status={p.status} />
                    </td>
                    <td className="px-3 py-2 font-mono tabular-nums">{p.restartCount}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      )}

      {node.events && node.events.length > 0 && (
        <section className="space-y-2">
          <h2 className="text-xs font-medium uppercase tracking-wider text-[var(--text-muted)]">Recent Node Events</h2>
          <div className="rounded border bg-[var(--bg-surface)] divide-y text-xs">
            {node.events.map((ev) => (
              <div key={ev.id} className="px-3 py-2 flex items-baseline gap-3">
                <span className="font-mono tabular-nums text-[var(--text-muted)]">{formatTimeClock(ev.lastTimestamp)}</span>
                <span className="font-mono text-[var(--text-primary)]">{ev.reason}</span>
                <span className="text-[var(--text-secondary)]">{ev.message}</span>
              </div>
            ))}
          </div>
        </section>
      )}
    </div>
  );
}
