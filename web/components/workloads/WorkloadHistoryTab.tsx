import type { RolloutSnapshot } from "@/lib/types";
import { formatTimeClock } from "@/lib/format";
import { EmptyNotice } from "@/components/shared/DataState";

export function WorkloadHistoryTab({ history }: { history?: RolloutSnapshot[] }) {
  if (!history || history.length === 0) {
    return (
      <EmptyNotice
        title="No rollout history recorded yet"
        description="KubeLens records observed revision and image changes while running in server mode."
      />
    );
  }
  return (
    <div className="rounded border bg-[var(--bg-surface)] divide-y">
      {history.map((snap, idx) => (
        <div key={snap.id ?? idx} className="p-3 flex flex-wrap items-baseline justify-between gap-2 text-xs">
          <div className="space-y-1">
            <div className="font-mono text-[var(--text-primary)]">
              Revision {snap.revision || "n/a"} · {snap.replicas} desired replica(s)
            </div>
            <div className="font-mono text-[var(--text-secondary)]">{(snap.images ?? []).join(", ") || "No images"}</div>
          </div>
          <div className="font-mono tabular-nums text-[var(--text-muted)]">{formatTimeClock(snap.observedAt)}</div>
        </div>
      ))}
    </div>
  );
}

