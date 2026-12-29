import Link from "next/link";
import type { TopologyGraph } from "@/lib/types";
import { resourceHref } from "@/lib/format";
import { HealthBadge } from "@/components/shared/StatusBadge";

export function TopologyTableView({ graph }: { graph: TopologyGraph }) {
  const nodes = graph.nodes ?? [];
  const edges = graph.edges ?? [];
  const nodeMap = new Map(nodes.map((n) => [n.id, n]));
  return (
    <div className="overflow-x-auto rounded border bg-[var(--bg-surface)]">
      <table className="w-full text-xs">
        <thead className="border-b bg-[var(--bg-elevated)] text-left text-[11px] uppercase tracking-wider text-[var(--text-muted)]">
          <tr>
            <th className="px-3 py-2 font-medium">Source</th>
            <th className="px-3 py-2 font-medium">Relationship</th>
            <th className="px-3 py-2 font-medium">Target</th>
            <th className="px-3 py-2 font-medium">Target status</th>
            <th className="px-3 py-2 font-medium">Evidence</th>
          </tr>
        </thead>
        <tbody className="divide-y">
          {edges.map((e) => {
            const src = nodeMap.get(e.source);
            const dst = nodeMap.get(e.target);
            return (
              <tr key={e.id} className="hover:bg-[var(--bg-hover)]">
                <td className="px-3 py-2 font-mono">
                  {src ? (
                    <Link href={resourceHref(src.resource.kind, src.resource.name, src.resource.namespace)} className="text-blue-400 hover:text-blue-300">
                      {src.resource.kind}/{src.resource.name}
                    </Link>
                  ) : (
                    e.source
                  )}
                </td>
                <td className="px-3 py-2 font-mono text-[var(--text-secondary)]">{e.reason}</td>
                <td className="px-3 py-2 font-mono">
                  {dst ? (
                    <Link href={resourceHref(dst.resource.kind, dst.resource.name, dst.resource.namespace)} className="text-blue-400 hover:text-blue-300">
                      {dst.resource.kind}/{dst.resource.name}
                    </Link>
                  ) : (
                    e.target
                  )}
                </td>
                <td className="px-3 py-2">{dst && <HealthBadge status={dst.status} />}</td>
                <td className="px-3 py-2 text-[var(--text-secondary)]">{e.evidence}</td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

