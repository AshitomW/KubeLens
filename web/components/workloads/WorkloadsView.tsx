"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { ArrowUpDown, Search } from "lucide-react";
import { fetchWorkloads } from "@/lib/api";
import { VIEW_ERRORS } from "@/lib/errors";
import { useCluster } from "@/lib/cluster-context";
import type { Freshness, WorkloadInfo } from "@/lib/types";
import { formatShortAge, resourceHref } from "@/lib/format";
import { FreshnessBanner } from "@/components/shared/FreshnessBanner";
import { HealthBadge } from "@/components/shared/StatusBadge";
import { EmptyNotice, ErrorNotice, LoadingRows } from "@/components/shared/DataState";

type SortKey = "name" | "namespace" | "kind" | "status" | "age" | "findings";

export function WorkloadsView() {
  const { selectedNamespace, lastRefreshTick } = useCluster();
  const router = useRouter();
  const searchParams = useSearchParams();

  const [kind, setKind] = useState(searchParams.get("kind") ?? "all");
  const [status, setStatus] = useState(searchParams.get("status") ?? "all");
  const [query, setQuery] = useState(searchParams.get("q") ?? "");
  const [sortKey, setSortKey] = useState<SortKey>("status");
  const [sortAsc, setSortAsc] = useState(true);

  const [items, setItems] = useState<WorkloadInfo[]>([]);
  const [freshness, setFreshness] = useState<Freshness | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async (cancelled?: () => boolean) => {
    try {
      const resp = await fetchWorkloads({
        namespace: selectedNamespace,
        kind: kind === "all" ? undefined : kind,
        status: status === "all" ? undefined : status,
        q: query.trim() || undefined,
      });
      if (cancelled?.()) return;
      setItems(resp.items ?? []);
      setFreshness(resp.freshness ?? null);
      setError(null);
    } catch (err) {
      if (cancelled?.()) return;
      setError(err instanceof Error ? err.message : VIEW_ERRORS.WORKLOADS_LOAD_FAILED);
    } finally {
      if (!cancelled?.()) setLoading(false);
    }
  }, [selectedNamespace, kind, status, query]);

  useEffect(() => {
    let isCancelled = false;
    void Promise.resolve().then(() => load(() => isCancelled));
    return () => {
      isCancelled = true;
    };
  }, [load, lastRefreshTick]);

  useEffect(() => {
    const sp = new URLSearchParams();
    if (kind !== "all") sp.set("kind", kind);
    if (status !== "all") sp.set("status", status);
    if (query.trim()) sp.set("q", query.trim());
    const qs = sp.toString();
    router.replace(qs ? `/workloads?${qs}` : "/workloads", { scroll: false });
  }, [kind, status, query, router]);

  const sorted = useMemo(() => {
    const rank: Record<string, number> = { failing: 0, degraded: 1, unknown: 2, healthy: 3 };
    const cp = [...items];
    cp.sort((a, b) => {
      let cmp = 0;
      switch (sortKey) {
        case "name":
          cmp = a.name.localeCompare(b.name);
          break;
        case "namespace":
          cmp = a.namespace.localeCompare(b.namespace);
          break;
        case "kind":
          cmp = a.kind.localeCompare(b.kind);
          break;
        case "status":
          cmp = (rank[a.status] ?? 4) - (rank[b.status] ?? 4);
          break;
        case "age":
          cmp = new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime();
          break;
        case "findings":
          cmp = b.activeFindings - a.activeFindings;
          break;
      }
      return sortAsc ? cmp : -cmp;
    });
    return cp;
  }, [items, sortKey, sortAsc]);

  const toggleSort = (k: SortKey) => {
    if (sortKey === k) setSortAsc((v) => !v);
    else {
      setSortKey(k);
      setSortAsc(true);
    }
  };

  return (
    <div className="space-y-5">
      <div>
        <h1 className="text-lg font-semibold tracking-tight text-[var(--text-primary)]">Workloads</h1>
        <p className="text-xs text-[var(--text-secondary)] mt-0.5">
          Explore Deployments, StatefulSets, DaemonSets, and Pods in {selectedNamespace === "all" ? "all namespaces" : selectedNamespace}.
        </p>
      </div>

      <div className="flex flex-wrap items-center gap-2.5">
        <div className="relative flex-1 min-w-[200px] max-w-sm">
          <Search className="h-3.5 w-3.5 absolute left-2.5 top-1/2 -translate-y-1/2 text-[var(--text-muted)]" />
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Filter by name..."
            className="w-full rounded border bg-[var(--bg-surface)] pl-8 pr-3 py-1.5 text-xs text-[var(--text-primary)] placeholder:text-[var(--text-muted)]"
          />
        </div>

        <select
          aria-label="Filter by kind"
          value={kind}
          onChange={(e) => setKind(e.target.value)}
          className="rounded border bg-[var(--bg-surface)] px-2.5 py-1.5 text-xs text-[var(--text-primary)]"
        >
          <option value="all">All kinds</option>
          <option value="Deployment">Deployment</option>
          <option value="StatefulSet">StatefulSet</option>
          <option value="DaemonSet">DaemonSet</option>
          <option value="Pod">Pod</option>
        </select>

        <select
          aria-label="Filter by status"
          value={status}
          onChange={(e) => setStatus(e.target.value)}
          className="rounded border bg-[var(--bg-surface)] px-2.5 py-1.5 text-xs text-[var(--text-primary)]"
        >
          <option value="all">All statuses</option>
          <option value="failing">Failing</option>
          <option value="degraded">Degraded</option>
          <option value="healthy">Healthy</option>
          <option value="unknown">Unknown</option>
        </select>
      </div>

      <FreshnessBanner freshness={freshness} />
      {error && <ErrorNotice message={VIEW_ERRORS.WORKLOADS_LOAD_FAILED} detail={error} onRetry={() => void load()} />}
      {loading && items.length === 0 && <LoadingRows rows={6} />}

      {!loading && sorted.length === 0 && !error && (
        <EmptyNotice title="No workloads match the current filters" description="Adjust kind, status, namespace, or search filters to broaden results." />
      )}

      {sorted.length > 0 && (
        <div className="overflow-x-auto rounded border bg-[var(--bg-surface)]">
          <table className="w-full text-sm">
            <thead className="border-b bg-[var(--bg-elevated)] text-left text-[11px] uppercase tracking-wider text-[var(--text-muted)]">
              <tr>
                {(
                  [
                    ["name", "Name"],
                    ["namespace", "Namespace"],
                    ["kind", "Kind"],
                    ["status", "Status"],
                    ["age", "Age"],
                    ["findings", "Findings"],
                  ] as [SortKey, string][]
                ).map(([key, label]) => (
                  <th key={key} className="px-3 py-2 font-medium">
                    <button
                      type="button"
                      onClick={() => toggleSort(key)}
                      className="inline-flex items-center gap-1 hover:text-[var(--text-primary)]"
                    >
                      {label}
                      <ArrowUpDown className="h-3 w-3" />
                    </button>
                  </th>
                ))}
                <th className="px-3 py-2 font-medium">Replicas (R/D/A)</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {sorted.map((w) => (
                <tr key={`${w.namespace}-${w.kind}-${w.name}`} className="hover:bg-[var(--bg-hover)]">
                  <td className="px-3 py-2">
                    <Link
                      href={resourceHref(w.kind, w.name, w.namespace)}
                      className="font-mono text-xs text-[var(--text-primary)] hover:text-blue-400"
                    >
                      {w.name}
                    </Link>
                  </td>
                  <td className="px-3 py-2 font-mono text-xs text-[var(--text-secondary)]">{w.namespace}</td>
                  <td className="px-3 py-2 text-xs text-[var(--text-secondary)]">{w.kind}</td>
                  <td className="px-3 py-2">
                    <HealthBadge status={w.status} />
                  </td>
                  <td className="px-3 py-2 font-mono text-xs tabular-nums text-[var(--text-secondary)]">
                    {formatShortAge(w.createdAt)}
                  </td>
                  <td className="px-3 py-2 font-mono text-xs tabular-nums">
                    {w.activeFindings > 0 ? (
                      <span className="text-red-400">{w.activeFindings}</span>
                    ) : (
                      <span className="text-[var(--text-muted)]">0</span>
                    )}
                  </td>
                  <td className="px-3 py-2 font-mono text-xs tabular-nums text-[var(--text-primary)]">
                    {w.ready}/{w.desired}/{w.available}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
