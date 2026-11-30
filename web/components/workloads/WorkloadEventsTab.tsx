import type { EventInfo } from "@/lib/types";
import { formatTimeClock } from "@/lib/format";
import { EmptyNotice } from "@/components/shared/DataState";

export function WorkloadEventsTab({ events }: { events?: EventInfo[] }) {
  if (!events || events.length === 0) {
    return <EmptyNotice title="No workload events" description="No events were recorded for this workload or its pods in the current retention window." />;
  }
  return (
    <div className="overflow-x-auto rounded border bg-[var(--bg-surface)]">
      <table className="w-full text-sm">
        <thead className="border-b bg-[var(--bg-elevated)] text-left text-[11px] uppercase tracking-wider text-[var(--text-muted)]">
          <tr>
            <th className="px-3 py-2 font-medium">Time</th>
            <th className="px-3 py-2 font-medium">Type</th>
            <th className="px-3 py-2 font-medium">Reason</th>
            <th className="px-3 py-2 font-medium">Object</th>
            <th className="px-3 py-2 font-medium">Message</th>
          </tr>
        </thead>
        <tbody className="divide-y">
          {events.map((ev) => (
            <tr key={ev.id} className="hover:bg-[var(--bg-hover)]">
              <td className="px-3 py-2 font-mono text-xs tabular-nums text-[var(--text-muted)]">{formatTimeClock(ev.lastTimestamp)}</td>
              <td className={`px-3 py-2 text-xs ${ev.type === "Warning" ? "text-amber-400" : "text-[var(--text-secondary)]"}`}>{ev.type}</td>
              <td className="px-3 py-2 font-mono text-xs text-[var(--text-primary)]">{ev.reason}</td>
              <td className="px-3 py-2 font-mono text-xs text-[var(--text-secondary)]">{ev.involvedObject.name}</td>
              <td className="px-3 py-2 text-xs text-[var(--text-secondary)]">{ev.message}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

