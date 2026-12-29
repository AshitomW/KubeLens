"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { Background, Controls, ReactFlow, type Edge, type Node } from "@xyflow/react";
import "@xyflow/react/dist/style.css";
import { fetchTopology } from "@/lib/api";
import { VIEW_ERRORS } from "@/lib/errors";
import { useCluster } from "@/lib/cluster-context";
import type { TopologyGraph, TopologyNode } from "@/lib/types";
import { resourceHref } from "@/lib/format";
import { FreshnessBanner } from "@/components/shared/FreshnessBanner";
import { HealthBadge } from "@/components/shared/StatusBadge";
import { EmptyNotice, ErrorNotice, LoadingRows } from "@/components/shared/DataState";
import { TopologyTableView } from "./TopologyTableView";

const KIND_COLUMN: Record<string, number> = {
  Ingress: 0,
  Service: 1,
  Deployment: 2,
  StatefulSet: 2,
  DaemonSet: 2,
  Pod: 3,
  Node: 4,
};

const STATUS_BORDER: Record<string, string> = {
  healthy: "#22c55e",
  degraded: "#f59e0b",
  failing: "#ef4444",
  unknown: "#71717a",
};

export function TopologyView() {
  const { selectedNamespace, lastRefreshTick } = useCluster();
  const [kindFilter, setKindFilter] = useState("all");
  const [mode, setMode] = useState<"graph" | "table">("graph");
  const [graph, setGraph] = useState<TopologyGraph | null>(null);
  const [selectedNode, setSelectedNode] = useState<TopologyNode | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async (cancelled?: () => boolean) => {
    try {
      const resp = await fetchTopology({
        namespace: selectedNamespace,
        kind: kindFilter === "all" ? undefined : kindFilter,
      });
      if (cancelled?.()) return;
      setGraph(resp);
      setError(null);
    } catch (err) {
      if (cancelled?.()) return;
      setError(err instanceof Error ? err.message : VIEW_ERRORS.TOPOLOGY_LOAD_FAILED);
    } finally {
      if (!cancelled?.()) setLoading(false);
    }
  }, [selectedNamespace, kindFilter]);

  useEffect(() => {
    let isCancelled = false;
    void Promise.resolve().then(() => load(() => isCancelled));
    return () => {
      isCancelled = true;
    };
  }, [load, lastRefreshTick]);

  const graphNodes = useMemo(() => graph?.nodes ?? [], [graph]);
  const graphEdges = useMemo(() => graph?.edges ?? [], [graph]);

  const { flowNodes, flowEdges } = useMemo(() => {
    if (!graph) return { flowNodes: [] as Node[], flowEdges: [] as Edge[] };
    const colCounts = new Map<number, number>();
    const nodes: Node[] = graphNodes.map((n) => {
      const col = KIND_COLUMN[n.resource.kind] ?? 2;
      const row = colCounts.get(col) ?? 0;
      colCounts.set(col, row + 1);
      const isSelected = selectedNode?.id === n.id;
      return {
        id: n.id,
        position: { x: col * 240, y: row * 92 },
        data: { label: `${n.resource.kind}: ${n.label}` },
        style: {
          background: "#13161c",
          color: "#e6e8ec",
          border: `1.5px solid ${isSelected ? "#3b82f6" : (STATUS_BORDER[n.status] ?? "#71717a")}`,
          borderRadius: 6,
          fontSize: 11,
          fontFamily: "JetBrains Mono, monospace",
          padding: "8px 10px",
          width: 195,
        },
      };
    });

    const edges: Edge[] = graphEdges.map((e) => {
      const highlighted = selectedNode && (e.source === selectedNode.id || e.target === selectedNode.id);
      return {
        id: e.id,
        source: e.source,
        target: e.target,
        label: e.reason,
        style: { stroke: highlighted ? "#3b82f6" : "#3f4657", strokeWidth: highlighted ? 2 : 1 },
        labelStyle: { fill: "#9aa2b1", fontSize: 10 },
      };
    });

    return { flowNodes: nodes, flowEdges: edges };
  }, [graph, graphNodes, graphEdges, selectedNode]);

  const relatedEdges = useMemo(() => {
    if (!graph || !selectedNode) return [];
    return graphEdges.filter((e) => e.source === selectedNode.id || e.target === selectedNode.id);
  }, [graph, graphEdges, selectedNode]);

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-lg font-semibold tracking-tight text-[var(--text-primary)]">Topology</h1>
          <p className="text-xs text-[var(--text-secondary)] mt-0.5">
            Evidence-backed relationships derived strictly from Kubernetes metadata.
          </p>
        </div>

        <div className="flex items-center gap-2">
          <select
            aria-label="Filter topology by kind"
            value={kindFilter}
            onChange={(e) => setKindFilter(e.target.value)}
            className="rounded border bg-[var(--bg-surface)] px-2.5 py-1.5 text-xs text-[var(--text-primary)]"
          >
            <option value="all">All kinds</option>
            <option value="Ingress">Ingress</option>
            <option value="Service">Service</option>
            <option value="Deployment">Deployment</option>
            <option value="Pod">Pod</option>
            <option value="Node">Node</option>
          </select>

          <div className="flex rounded border bg-[var(--bg-surface)] overflow-hidden text-xs">
            <button
              type="button"
              onClick={() => setMode("graph")}
              className={`px-2.5 py-1.5 ${mode === "graph" ? "bg-[var(--bg-elevated)] text-[var(--text-primary)]" : "text-[var(--text-secondary)]"}`}
            >
              Graph
            </button>
            <button
              type="button"
              onClick={() => setMode("table")}
              className={`px-2.5 py-1.5 ${mode === "table" ? "bg-[var(--bg-elevated)] text-[var(--text-primary)]" : "text-[var(--text-secondary)]"}`}
            >
              Table
            </button>
          </div>
        </div>
      </div>

      <FreshnessBanner freshness={graph?.freshness} />
      {error && <ErrorNotice message={VIEW_ERRORS.TOPOLOGY_LOAD_FAILED} detail={error} onRetry={() => void load()} />}
      {loading && !graph && <LoadingRows rows={6} />}

      {graph && graphNodes.length === 0 && (
        <EmptyNotice title="No topology nodes" description="No resources were observed in the selected scope." />
      )}

      {graph && graphNodes.length > 0 && mode === "table" && <TopologyTableView graph={graph} />}

      {graph && graphNodes.length > 0 && mode === "graph" && (
        <div className="grid grid-cols-1 lg:grid-cols-4 gap-4">
          <div className="lg:col-span-3 h-[560px] rounded border bg-[var(--bg-surface)] overflow-hidden">
            <ReactFlow
              nodes={flowNodes}
              edges={flowEdges}
              fitView
              onNodeClick={(_, node) => {
                const found = graphNodes.find((n) => n.id === node.id) ?? null;
                setSelectedNode(found);
              }}
            >
              <Background color="#1c2029" gap={20} />
              <Controls />
            </ReactFlow>
          </div>

          <aside className="rounded border bg-[var(--bg-surface)] p-3.5 space-y-3 text-xs">
            <div className="font-medium text-[var(--text-primary)]">Selection details</div>
            {!selectedNode ? (
              <p className="text-[var(--text-muted)]">Select a node in the graph to inspect incoming and outgoing relationships and edge evidence.</p>
            ) : (
              <div className="space-y-3">
                <div className="space-y-1">
                  <HealthBadge status={selectedNode.status} />
                  <div className="font-mono text-sm text-[var(--text-primary)]">{selectedNode.label}</div>
                  <div className="text-[var(--text-secondary)]">{selectedNode.subtitle}</div>
                  <Link
                    href={resourceHref(selectedNode.resource.kind, selectedNode.resource.name, selectedNode.resource.namespace)}
                    className="inline-block text-blue-400 hover:text-blue-300 mt-1"
                  >
                    Open resource →
                  </Link>
                </div>

                <div className="border-t pt-2 space-y-1.5">
                  <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Verified edges</div>
                  {relatedEdges.length === 0 ? (
                    <p className="text-[var(--text-muted)]">No verified edges.</p>
                  ) : (
                    relatedEdges.map((e) => (
                      <div key={e.id} className="rounded border bg-[var(--bg-elevated)] p-2 space-y-0.5">
                        <div className="font-mono text-[var(--text-primary)]">{e.reason}</div>
                        <div className="text-[var(--text-secondary)]">{e.evidence}</div>
                      </div>
                    ))
                  )}
                </div>
              </div>
            )}
          </aside>
        </div>
      )}
    </div>
  );
}
