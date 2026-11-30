import type { MetricsStatus, WorkloadInfo } from "@/lib/types";
import { formatBytes, formatCPU } from "@/lib/format";
import { MetricsUnavailableNotice } from "@/components/shared/DataState";

export function WorkloadResourcesTab({
  workload,
  metricsStatus,
}: {
  workload: WorkloadInfo;
  metricsStatus: MetricsStatus;
}) {
  return (
    <div className="space-y-4">
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div className="rounded border bg-[var(--bg-surface)] p-4 space-y-2">
          <h3 className="text-xs font-medium uppercase tracking-wider text-[var(--text-muted)]">CPU</h3>
          <div className="flex justify-between text-xs">
            <span className="text-[var(--text-secondary)]">Configured request (per pod)</span>
            <span className="font-mono tabular-nums">{formatCPU(workload.resources.cpuRequestMilli)}</span>
          </div>
          <div className="flex justify-between text-xs">
            <span className="text-[var(--text-secondary)]">Configured limit (per pod)</span>
            <span className="font-mono tabular-nums">{formatCPU(workload.resources.cpuLimitMilli)}</span>
          </div>
        </div>

        <div className="rounded border bg-[var(--bg-surface)] p-4 space-y-2">
          <h3 className="text-xs font-medium uppercase tracking-wider text-[var(--text-muted)]">Memory</h3>
          <div className="flex justify-between text-xs">
            <span className="text-[var(--text-secondary)]">Configured request (per pod)</span>
            <span className="font-mono tabular-nums">{formatBytes(workload.resources.memoryRequestBytes)}</span>
          </div>
          <div className="flex justify-between text-xs">
            <span className="text-[var(--text-secondary)]">Configured limit (per pod)</span>
            <span className="font-mono tabular-nums">{formatBytes(workload.resources.memoryLimitBytes)}</span>
          </div>
        </div>
      </div>

      {!metricsStatus.available ? (
        <MetricsUnavailableNotice message={metricsStatus.message} source={metricsStatus.source} />
      ) : (
        <div className="rounded border bg-[var(--bg-surface)] p-4 text-xs text-[var(--text-secondary)]">
          Live pod metrics source: <span className="font-mono text-[var(--text-primary)]">{metricsStatus.source}</span>
        </div>
      )}
    </div>
  );
}

