import Link from "next/link";
import type { PodInfo } from "@/lib/types";
import { resourceHref } from "@/lib/format";
import { HealthBadge } from "@/components/shared/StatusBadge";
import { EmptyNotice } from "@/components/shared/DataState";

export function WorkloadPodsTab({ pods }: { pods?: PodInfo[] }) {
  if (!pods || pods.length === 0) {
    return <EmptyNotice title="No pods found" description="No pods are currently associated with this workload." />;
  }
  return (
    <div className="overflow-x-auto rounded border bg-[var(--bg-surface)]">
      <table className="w-full text-sm">
        <thead className="border-b bg-[var(--bg-elevated)] text-left text-[11px] uppercase tracking-wider text-[var(--text-muted)]">
          <tr>
            <th className="px-3 py-2 font-medium">Pod</th>
            <th className="px-3 py-2 font-medium">Phase</th>
            <th className="px-3 py-2 font-medium">Ready</th>
            <th className="px-3 py-2 font-medium">Restarts</th>
            <th className="px-3 py-2 font-medium">Status</th>
            <th className="px-3 py-2 font-medium">Reason</th>
            <th className="px-3 py-2 font-medium">Node</th>
          </tr>
        </thead>
        <tbody className="divide-y">
          {pods.map((p) => (
            <tr key={p.uid} className="hover:bg-[var(--bg-hover)]">
              <td className="px-3 py-2 font-mono text-xs text-[var(--text-primary)]">{p.name}</td>
              <td className="px-3 py-2 text-xs text-[var(--text-secondary)]">{p.phase}</td>
              <td className="px-3 py-2 font-mono text-xs">{p.ready ? "true" : "false"}</td>
              <td className="px-3 py-2 font-mono text-xs tabular-nums">{p.restartCount}</td>
              <td className="px-3 py-2">
                <HealthBadge status={p.status} />
              </td>
              <td className="px-3 py-2 font-mono text-xs text-[var(--text-secondary)]">{p.statusReason || "—"}</td>
              <td className="px-3 py-2">
                {p.nodeName ? (
                  <Link href={resourceHref("Node", p.nodeName)} className="font-mono text-xs text-blue-400 hover:text-blue-300">
                    {p.nodeName}
                  </Link>
                ) : (
                  <span className="text-xs text-[var(--text-muted)]">Unscheduled</span>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

