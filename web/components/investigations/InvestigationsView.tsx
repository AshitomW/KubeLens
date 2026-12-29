"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { fetchInvestigations, runInvestigation } from "@/lib/api";
import { VIEW_ERRORS } from "@/lib/errors";
import { useCluster } from "@/lib/cluster-context";
import type { Freshness, Investigation } from "@/lib/types";
import { formatRelativeTime, resourceHref } from "@/lib/format";
import { FreshnessBanner } from "@/components/shared/FreshnessBanner";
import { InvestigationStatusBadge, SeverityBadge } from "@/components/shared/StatusBadge";
import { EmptyNotice, ErrorNotice, LoadingRows } from "@/components/shared/DataState";

export function InvestigationsView() {
  const { selectedNamespace, lastRefreshTick } = useCluster();
  const router = useRouter();

  const [severity, setSeverity] = useState("all");
  const [status, setStatus] = useState("all");
  const [items, setItems] = useState<Investigation[]>([]);
  const [freshness, setFreshness] = useState<Freshness | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [targetKind, setTargetKind] = useState("Deployment");
  const [targetNS, setTargetNS] = useState("");
  const [targetName, setTargetName] = useState("");
  const [runError, setRunError] = useState<string | null>(null);
  const [running, setRunning] = useState(false);

  const load = useCallback(async (cancelled?: () => boolean) => {
    try {
      const resp = await fetchInvestigations({
        namespace: selectedNamespace,
        severity: severity === "all" ? undefined : severity,
        status: status === "all" ? undefined : status,
      });
      if (cancelled?.()) return;
      setItems(resp.items ?? []);
      setFreshness(resp.freshness ?? null);
      setError(null);
    } catch (err) {
      if (cancelled?.()) return;
      setError(err instanceof Error ? err.message : VIEW_ERRORS.INVESTIGATIONS_LOAD_FAILED);
    } finally {
      if (!cancelled?.()) setLoading(false);
    }
  }, [selectedNamespace, severity, status]);

  useEffect(() => {
    let isCancelled = false;
    void Promise.resolve().then(() => load(() => isCancelled));
    return () => {
      isCancelled = true;
    };
  }, [load, lastRefreshTick]);

  const handleRun = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!targetName.trim()) {
      setRunError(VIEW_ERRORS.INVESTIGATION_TARGET_REQUIRED);
      return;
    }
    setRunning(true);
    setRunError(null);
    try {
      const inv = await runInvestigation({
        kind: targetKind,
        namespace: targetNS.trim() || (selectedNamespace !== "all" ? selectedNamespace : "default"),
        name: targetName.trim(),
      });
      router.push(`/investigations/${encodeURIComponent(inv.id)}`);
    } catch (err) {
      setRunError(err instanceof Error ? err.message : VIEW_ERRORS.INVESTIGATION_RUN_FAILED);
    } finally {
      setRunning(false);
    }
  };

  return (
    <div className="space-y-5">
      <div>
        <h1 className="text-lg font-semibold tracking-tight text-[var(--text-primary)]">Investigations</h1>
        <p className="text-xs text-[var(--text-secondary)] mt-0.5">
          Evidence-backed diagnostic reports distinguishing observed facts from rule-based hypotheses.
        </p>
      </div>

      {/* Run on-demand investigation */}
      <form onSubmit={(e) => void handleRun(e)} className="rounded border bg-[var(--bg-surface)] p-3 flex flex-wrap items-center gap-2">
        <select
          aria-label="Target kind"
          value={targetKind}
          onChange={(e) => setTargetKind(e.target.value)}
          className="rounded border bg-[var(--bg-elevated)] px-2 py-1.5 text-xs text-[var(--text-primary)]"
        >
          <option value="Deployment">Deployment</option>
          <option value="StatefulSet">StatefulSet</option>
          <option value="DaemonSet">DaemonSet</option>
          <option value="Pod">Pod</option>
          <option value="Node">Node</option>
        </select>
        <input
          value={targetNS}
          onChange={(e) => setTargetNS(e.target.value)}
          placeholder={selectedNamespace !== "all" ? selectedNamespace : "namespace"}
          className="w-36 rounded border bg-[var(--bg-elevated)] px-2.5 py-1.5 text-xs font-mono text-[var(--text-primary)] placeholder:text-[var(--text-muted)]"
        />
        <input
          value={targetName}
          onChange={(e) => setTargetName(e.target.value)}
          placeholder="resource-name"
          className="flex-1 min-w-[160px] rounded border bg-[var(--bg-elevated)] px-2.5 py-1.5 text-xs font-mono text-[var(--text-primary)] placeholder:text-[var(--text-muted)]"
        />
        <button
          type="submit"
          disabled={running}
          className="rounded border border-blue-500/40 bg-blue-500/15 px-3 py-1.5 text-xs font-medium text-blue-200 hover:bg-blue-500/25 disabled:opacity-50"
        >
          {running ? "Running..." : "Run investigation"}
        </button>
        {runError && <p className="w-full text-xs text-red-400">{runError}</p>}
      </form>

      <div className="flex flex-wrap items-center gap-2.5">
        <select
          aria-label="Filter by severity"
          value={severity}
          onChange={(e) => setSeverity(e.target.value)}
          className="rounded border bg-[var(--bg-surface)] px-2.5 py-1.5 text-xs text-[var(--text-primary)]"
        >
          <option value="all">All severities</option>
          <option value="critical">Critical</option>
          <option value="warning">Warning</option>
          <option value="info">Info</option>
        </select>

        <select
          aria-label="Filter by status"
          value={status}
          onChange={(e) => setStatus(e.target.value)}
          className="rounded border bg-[var(--bg-surface)] px-2.5 py-1.5 text-xs text-[var(--text-primary)]"
        >
          <option value="all">All statuses</option>
          <option value="open">Open</option>
          <option value="investigating">Investigating</option>
          <option value="resolved">Resolved</option>
          <option value="suppressed">Suppressed</option>
        </select>
      </div>

      <FreshnessBanner freshness={freshness} />
      {error && <ErrorNotice message={VIEW_ERRORS.INVESTIGATIONS_LOAD_FAILED} detail={error} onRetry={() => void load()} />}
      {loading && items.length === 0 && <LoadingRows rows={5} />}

      {!loading && items.length === 0 && !error && (
        <EmptyNotice
          title="No investigations found"
          description="No diagnostic rules matched in the selected scope. KubeLens never closes investigations silently when symptoms clear."
        />
      )}

      {items.length > 0 && (
        <div className="overflow-x-auto rounded border bg-[var(--bg-surface)]">
          <table className="w-full text-sm">
            <thead className="border-b bg-[var(--bg-elevated)] text-left text-[11px] uppercase tracking-wider text-[var(--text-muted)]">
              <tr>
                <th className="px-3 py-2 font-medium">ID</th>
                <th className="px-3 py-2 font-medium">Severity</th>
                <th className="px-3 py-2 font-medium">Finding</th>
                <th className="px-3 py-2 font-medium">Resource</th>
                <th className="px-3 py-2 font-medium">Namespace</th>
                <th className="px-3 py-2 font-medium">Status</th>
                <th className="px-3 py-2 font-medium">Signals</th>
                <th className="px-3 py-2 font-medium">Updated</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {items.map((inv) => (
                <tr key={inv.id} className="hover:bg-[var(--bg-hover)]">
                  <td className="px-3 py-2">
                    <Link href={`/investigations/${encodeURIComponent(inv.id)}`} className="font-mono text-xs text-blue-400 hover:text-blue-300">
                      {inv.id}
                    </Link>
                  </td>
                  <td className="px-3 py-2">
                    <SeverityBadge severity={inv.severity} />
                  </td>
                  <td className="px-3 py-2 text-xs text-[var(--text-primary)]">{inv.title}</td>
                  <td className="px-3 py-2">
                    <Link
                      href={resourceHref(inv.target.kind, inv.target.name, inv.target.namespace)}
                      className="font-mono text-xs text-[var(--text-secondary)] hover:text-blue-400"
                    >
                      {inv.target.kind}/{inv.target.name}
                    </Link>
                  </td>
                  <td className="px-3 py-2 font-mono text-xs text-[var(--text-secondary)]">{inv.target.namespace || "—"}</td>
                  <td className="px-3 py-2">
                    <InvestigationStatusBadge status={inv.status} />
                  </td>
                  <td className="px-3 py-2 font-mono text-xs tabular-nums text-[var(--text-secondary)]">{(inv.evidence ?? []).length}</td>
                  <td className="px-3 py-2 font-mono text-xs tabular-nums text-[var(--text-muted)]">{formatRelativeTime(inv.updatedAt)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
