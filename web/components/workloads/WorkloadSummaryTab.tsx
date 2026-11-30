import type { WorkloadInfo } from "@/lib/types";
import { formatShortAge } from "@/lib/format";

export function WorkloadSummaryTab({ workload }: { workload: WorkloadInfo }) {
  return (
    <div className="space-y-5">
      <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
        <div className="rounded border bg-[var(--bg-surface)] p-3">
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Desired</div>
          <div className="text-lg font-mono tabular-nums mt-1">{workload.desired}</div>
        </div>
        <div className="rounded border bg-[var(--bg-surface)] p-3">
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Ready</div>
          <div className="text-lg font-mono tabular-nums mt-1">{workload.ready}</div>
        </div>
        <div className="rounded border bg-[var(--bg-surface)] p-3">
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Available</div>
          <div className="text-lg font-mono tabular-nums mt-1">{workload.available}</div>
        </div>
        <div className="rounded border bg-[var(--bg-surface)] p-3">
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Age</div>
          <div className="text-lg font-mono tabular-nums mt-1">{formatShortAge(workload.createdAt)}</div>
        </div>
      </div>

      {workload.replicaSets && workload.replicaSets.length > 0 && (
        <div className="space-y-2">
          <h3 className="text-xs font-medium uppercase tracking-wider text-[var(--text-muted)]">Owned ReplicaSets</h3>
          <div className="rounded border bg-[var(--bg-surface)] divide-y">
            {workload.replicaSets.map((rs) => (
              <div key={rs.uid} className="px-3 py-2 flex flex-wrap items-center justify-between gap-2 text-xs">
                <div>
                  <span className="font-mono text-[var(--text-primary)]">{rs.name}</span>
                  {rs.revision && <span className="ml-2 text-[var(--text-muted)]">rev {rs.revision}</span>}
                </div>
                <div className="font-mono tabular-nums text-[var(--text-secondary)]">
                  {rs.ready}/{rs.replicas} ready
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <KeyValueBlock title="Selector" data={workload.selector} />
        <KeyValueBlock title="Labels" data={workload.labels} />
      </div>
      <KeyValueBlock title="Annotations" data={workload.annotations} />
    </div>
  );
}

function KeyValueBlock({ title, data }: { title: string; data?: Record<string, string> }) {
  const entries = Object.entries(data ?? {});
  return (
    <div className="rounded border bg-[var(--bg-surface)] p-3.5 space-y-2">
      <h3 className="text-xs font-medium uppercase tracking-wider text-[var(--text-muted)]">{title}</h3>
      {entries.length === 0 ? (
        <p className="text-xs text-[var(--text-muted)]">None</p>
      ) : (
        <div className="space-y-1">
          {entries.map(([k, v]) => (
            <div key={k} className="flex gap-2 font-mono text-xs break-all">
              <span className="text-[var(--text-secondary)]">{k}:</span>
              <span className="text-[var(--text-primary)]">{v}</span>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

