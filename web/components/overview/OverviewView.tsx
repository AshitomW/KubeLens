"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { fetchOverview } from "@/lib/api";
import { VIEW_ERRORS } from "@/lib/errors";
import { useCluster } from "@/lib/cluster-context";
import type { ClusterOverview } from "@/lib/types";
import { formatRelativeTime, formatTimeClock, resourceHref } from "@/lib/format";
import { FreshnessBanner } from "@/components/shared/FreshnessBanner";
import { HealthBadge, SeverityBadge } from "@/components/shared/StatusBadge";
import { EmptyNotice, ErrorNotice, LoadingRows, MetricsUnavailableNotice } from "@/components/shared/DataState";
import { SummaryStrip } from "./SummaryStrip";
import { ResourceChart } from "@/components/charts/ResourceChart";

export function OverviewView() {
  const { selectedNamespace, lastRefreshTick } = useCluster();
  const [data, setData] = useState<ClusterOverview | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async (cancelled?: () => boolean) => {
    try {
      const ov = await fetchOverview(selectedNamespace);
      if (cancelled?.()) return;
      setData(ov);
      setError(null);
    } catch (err) {
      if (cancelled?.()) return;
      setError(err instanceof Error ? err.message : VIEW_ERRORS.OVERVIEW_LOAD_FAILED);
    } finally {
      if (!cancelled?.()) setLoading(false);
    }
  }, [selectedNamespace]);

  useEffect(() => {
    let isCancelled = false;
    void Promise.resolve().then(() => load(() => isCancelled));
    return () => {
      isCancelled = true;
    };
  }, [load, lastRefreshTick]);

  const workloads = data?.workloads ?? [];
  const activeInvestigations = data?.activeInvestigations ?? [];
  const recentActivity = data?.recentActivity ?? [];

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <div>
          <h1 className="text-lg font-semibold tracking-tight text-[var(--text-primary)]">Overview</h1>
          <p className="text-xs text-[var(--text-secondary)] mt-0.5">
            {data ? `${data.cluster || "Cluster"} · ${selectedNamespace === "all" ? "All namespaces" : selectedNamespace} · Last updated ${formatRelativeTime(data.freshness.syncedAt)}` : "Cluster health snapshot"}
          </p>
        </div>
      </div>

      {error && <ErrorNotice message={VIEW_ERRORS.OVERVIEW_LOAD_FAILED} detail={error} onRetry={() => void load()} />}
      {loading && !data && <LoadingRows rows={6} />}

      {data && (
        <>
          <FreshnessBanner freshness={data.freshness} />
          <SummaryStrip summary={data.summary} />

          {/* Resource utilization */}
          <section className="space-y-2.5">
            <h2 className="text-sm font-medium text-[var(--text-primary)]">Resource utilization</h2>
            {data.metricsStatus.available && data.cpuSeries && data.memorySeries ? (
              <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
                <ResourceChart title="CPU usage" series={data.cpuSeries} />
                <ResourceChart title="Memory usage" series={data.memorySeries} />
              </div>
            ) : (
              <MetricsUnavailableNotice message={data.metricsStatus.message} source={data.metricsStatus.source} />
            )}
          </section>

          <div className="grid grid-cols-1 xl:grid-cols-3 gap-6">
            {/* Workload health table */}
            <section className="xl:col-span-2 space-y-2.5">
              <div className="flex items-center justify-between">
                <h2 className="text-sm font-medium text-[var(--text-primary)]">Workload health</h2>
                <Link href="/workloads" className="text-xs text-blue-400 hover:text-blue-300">
                  View all
                </Link>
              </div>
              {workloads.length === 0 ? (
                <EmptyNotice
                  title="No workloads found"
                  description="No Deployments, StatefulSets, or DaemonSets were observed in the selected scope."
                />
              ) : (
                <div className="overflow-x-auto rounded border bg-[var(--bg-surface)]">
                  <table className="w-full text-sm">
                    <thead className="border-b bg-[var(--bg-elevated)] text-left text-[11px] uppercase tracking-wider text-[var(--text-muted)]">
                      <tr>
                        <th className="px-3 py-2 font-medium">Namespace</th>
                        <th className="px-3 py-2 font-medium">Workload</th>
                        <th className="px-3 py-2 font-medium">Kind</th>
                        <th className="px-3 py-2 font-medium">Ready</th>
                        <th className="px-3 py-2 font-medium">Status</th>
                        <th className="px-3 py-2 font-medium">Latest finding</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y">
                      {workloads.slice(0, 12).map((w) => (
                        <tr key={`${w.namespace}-${w.kind}-${w.name}`} className="hover:bg-[var(--bg-hover)]">
                          <td className="px-3 py-2 font-mono text-xs text-[var(--text-secondary)]">{w.namespace}</td>
                          <td className="px-3 py-2">
                            <Link
                              href={resourceHref(w.kind, w.name, w.namespace)}
                              className="font-mono text-xs text-[var(--text-primary)] hover:text-blue-400"
                            >
                              {w.name}
                            </Link>
                          </td>
                          <td className="px-3 py-2 text-xs text-[var(--text-secondary)]">{w.kind}</td>
                          <td className="px-3 py-2 font-mono text-xs tabular-nums text-[var(--text-primary)]">
                            {w.ready}/{w.desired}
                          </td>
                          <td className="px-3 py-2">
                            <HealthBadge status={w.status} />
                          </td>
                          <td className="px-3 py-2 text-xs text-[var(--text-secondary)] truncate max-w-[220px]">
                            {w.latestFinding || "—"}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </section>

            {/* Active investigations */}
            <section className="space-y-2.5">
              <div className="flex items-center justify-between">
                <h2 className="text-sm font-medium text-[var(--text-primary)]">Active investigations</h2>
                <Link href="/investigations" className="text-xs text-blue-400 hover:text-blue-300">
                  View all
                </Link>
              </div>
              {activeInvestigations.length === 0 ? (
                <EmptyNotice
                  title="No active findings"
                  description="No diagnostic rules matched in the selected scope and time window. This does not guarantee the cluster is error-free."
                />
              ) : (
                <div className="rounded border bg-[var(--bg-surface)] divide-y">
                  {activeInvestigations.slice(0, 8).map((inv) => (
                    <Link
                      key={inv.id}
                      href={`/investigations/${encodeURIComponent(inv.id)}`}
                      className="block p-3 hover:bg-[var(--bg-hover)] space-y-1.5"
                    >
                      <div className="flex items-center justify-between gap-2">
                        <SeverityBadge severity={inv.severity} />
                        <span className="font-mono text-[11px] text-[var(--text-muted)]">{inv.id}</span>
                      </div>
                      <div className="text-xs font-medium text-[var(--text-primary)]">{inv.title}</div>
                      <div className="font-mono text-[11px] text-[var(--text-secondary)]">
                        {inv.target.namespace ? `${inv.target.namespace}/` : ""}{inv.target.kind}/{inv.target.name}
                      </div>
                    </Link>
                  ))}
                </div>
              )}
            </section>
          </div>

          {/* Recent activity */}
          <section className="space-y-2.5">
            <div className="flex items-center justify-between">
              <h2 className="text-sm font-medium text-[var(--text-primary)]">Recent activity</h2>
              <Link href="/events" className="text-xs text-blue-400 hover:text-blue-300">
                Event explorer
              </Link>
            </div>
            {recentActivity.length === 0 ? (
              <EmptyNotice title="No recent events" description="No Kubernetes events were observed within the current window." />
            ) : (
              <div className="rounded border bg-[var(--bg-surface)] divide-y">
                {recentActivity.slice(0, 10).map((ev) => (
                  <div key={ev.id} className="px-3.5 py-2 flex flex-wrap items-baseline gap-3 text-xs">
                    <span className="font-mono tabular-nums text-[var(--text-muted)] shrink-0">
                      {formatTimeClock(ev.lastTimestamp)}
                    </span>
                    <span className={`font-mono shrink-0 ${ev.type === "Warning" ? "text-amber-400" : "text-[var(--text-secondary)]"}`}>
                      {ev.reason}
                    </span>
                    <Link
                      href={resourceHref(ev.involvedObject.kind, ev.involvedObject.name, ev.namespace)}
                      className="font-mono text-[var(--text-primary)] hover:text-blue-400 shrink-0"
                    >
                      {ev.namespace ? `${ev.namespace}/` : ""}{ev.involvedObject.name}
                    </Link>
                    <span className="text-[var(--text-secondary)] truncate flex-1">{ev.message}</span>
                  </div>
                ))}
              </div>
            )}
          </section>
        </>
      )}
    </div>
  );
}
