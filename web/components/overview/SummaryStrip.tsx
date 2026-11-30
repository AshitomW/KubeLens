import type { OverviewSummary } from "@/lib/types";
import { HealthBadge } from "@/components/shared/StatusBadge";

export function SummaryStrip({ summary }: { summary: OverviewSummary }) {
  const totalWorkloads =
    summary.workloadsHealthy + summary.workloadsDegraded + summary.workloadsFailing + summary.workloadsUnknown;
  const healthyRatio = `${summary.workloadsHealthy} / ${totalWorkloads}`;

  return (
    <div className="grid grid-cols-2 lg:grid-cols-5 gap-3">
      <div className="rounded border bg-[var(--bg-surface)] p-3.5">
        <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)] mb-2">Cluster health</div>
        <HealthBadge status={summary.healthStatus} />
      </div>

      <div className="rounded border bg-[var(--bg-surface)] p-3.5">
        <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)] mb-1">Nodes ready</div>
        <div className="text-xl font-semibold font-mono tabular-nums text-[var(--text-primary)]">
          {summary.nodesReady} <span className="text-sm font-normal text-[var(--text-muted)]">/ {summary.nodesTotal}</span>
        </div>
        {summary.nodesNotReady > 0 && (
          <div className="text-xs text-red-400 mt-0.5 tabular-nums">{summary.nodesNotReady} not ready</div>
        )}
      </div>

      <div className="rounded border bg-[var(--bg-surface)] p-3.5">
        <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)] mb-1">Workloads healthy</div>
        <div className="text-xl font-semibold font-mono tabular-nums text-[var(--text-primary)]">{healthyRatio}</div>
        {(summary.workloadsDegraded > 0 || summary.workloadsFailing > 0) && (
          <div className="text-xs text-amber-400 mt-0.5 tabular-nums">
            {summary.workloadsDegraded} degraded · {summary.workloadsFailing} failing
          </div>
        )}
      </div>

      <div className="rounded border bg-[var(--bg-surface)] p-3.5">
        <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)] mb-1">Active findings</div>
        <div className="text-xl font-semibold font-mono tabular-nums text-[var(--text-primary)]">
          {summary.criticalFindings + summary.warningFindings}
        </div>
        <div className="text-xs text-[var(--text-secondary)] mt-0.5 tabular-nums">
          <span className={summary.criticalFindings > 0 ? "text-red-400" : ""}>{summary.criticalFindings} crit</span>
          {" · "}
          <span className={summary.warningFindings > 0 ? "text-amber-400" : ""}>{summary.warningFindings} warn</span>
        </div>
      </div>

      <div className="rounded border bg-[var(--bg-surface)] p-3.5">
        <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)] mb-1">Unknown / stale</div>
        <div className="text-xl font-semibold font-mono tabular-nums text-[var(--text-primary)]">
          {summary.unknownDataCount}
        </div>
        <div className="text-xs text-[var(--text-muted)] mt-0.5">Missing metrics or partial data</div>
      </div>
    </div>
  );
}

