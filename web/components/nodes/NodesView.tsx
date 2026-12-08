"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { fetchNodes } from "@/lib/api";
import { VIEW_ERRORS } from "@/lib/errors";
import { useCluster } from "@/lib/cluster-context";
import type { Freshness, NodeInfo } from "@/lib/types";
import { formatBytes, formatCPU, resourceHref } from "@/lib/format";
import { FreshnessBanner } from "@/components/shared/FreshnessBanner";
import { HealthBadge } from "@/components/shared/StatusBadge";
import { EmptyNotice, ErrorNotice, LoadingRows } from "@/components/shared/DataState";

export function NodesView() {
  const { lastRefreshTick } = useCluster();
  const [nodes, setNodes] = useState<NodeInfo[]>([]);
  const [freshness, setFreshness] = useState<Freshness | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async (cancelled?: () => boolean) => {
    try {
      const resp = await fetchNodes();
      if (cancelled?.()) return;
      setNodes(resp.items ?? []);
      setFreshness(resp.freshness ?? null);
      setError(null);
    } catch (err) {
      if (cancelled?.()) return;
      setError(err instanceof Error ? err.message : VIEW_ERRORS.NODES_LOAD_FAILED);
    } finally {
      if (!cancelled?.()) setLoading(false);
    }
  }, []);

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
        <h1 className="text-lg font-semibold tracking-tight text-[var(--text-primary)]">Nodes</h1>
        <p className="text-xs text-[var(--text-secondary)] mt-0.5">
          Inspect node readiness, conditions, allocatable capacity, and scheduled workloads.
        </p>
      </div>

      <FreshnessBanner freshness={freshness} />
      {error && <ErrorNotice message={VIEW_ERRORS.NODES_LOAD_FAILED} detail={error} onRetry={() => void load()} />}
      {loading && nodes.length === 0 && <LoadingRows rows={4} />}

      {!loading && nodes.length === 0 && !error && (
        <EmptyNotice title="No nodes found" description="No cluster nodes were returned by the API server." />
      )}

      {nodes.length > 0 && (
        <div className="overflow-x-auto rounded border bg-[var(--bg-surface)]">
          <table className="w-full text-sm">
            <thead className="border-b bg-[var(--bg-elevated)] text-left text-[11px] uppercase tracking-wider text-[var(--text-muted)]">
              <tr>
                <th className="px-3 py-2 font-medium">Name</th>
                <th className="px-3 py-2 font-medium">Status</th>
                <th className="px-3 py-2 font-medium">Roles</th>
                <th className="px-3 py-2 font-medium">CPU allocatable</th>
                <th className="px-3 py-2 font-medium">Memory allocatable</th>
                <th className="px-3 py-2 font-medium">Pods</th>
                <th className="px-3 py-2 font-medium">Kubelet</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {nodes.map((n) => (
                <tr key={n.name} className="hover:bg-[var(--bg-hover)]">
                  <td className="px-3 py-2">
                    <Link href={resourceHref("Node", n.name)} className="font-mono text-xs text-[var(--text-primary)] hover:text-blue-400">
                      {n.name}
                    </Link>
                  </td>
                  <td className="px-3 py-2">
                    <HealthBadge status={n.status} />
                  </td>
                  <td className="px-3 py-2 font-mono text-xs text-[var(--text-secondary)]">
                    {n.roles?.length ? n.roles.join(", ") : "<none>"}
                  </td>
                  <td className="px-3 py-2 font-mono text-xs tabular-nums text-[var(--text-primary)]">
                    {formatCPU(n.cpuAllocatableMilli)}
                  </td>
                  <td className="px-3 py-2 font-mono text-xs tabular-nums text-[var(--text-primary)]">
                    {formatBytes(n.memAllocatableBytes)}
                  </td>
                  <td className="px-3 py-2 font-mono text-xs tabular-nums text-[var(--text-primary)]">{n.podCount}</td>
                  <td className="px-3 py-2 font-mono text-xs text-[var(--text-secondary)]">{n.kubeletVersion || "—"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
