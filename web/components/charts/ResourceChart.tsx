"use client";

import { useEffect, useRef } from "react";
import * as echarts from "echarts";
import type { ResourceSeries } from "@/lib/types";
import { formatBytes, formatCPU, formatTimeClock } from "@/lib/format";

export function ResourceChart({ title, series }: { title: string; series: ResourceSeries }) {
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const chart = echarts.init(el);

    const points = series.points ?? [];
    const formatVal = (v: number) => (series.unit === "bytes" ? formatBytes(v) : formatCPU(v));

    chart.setOption({
      backgroundColor: "transparent",
      grid: { top: 20, right: 16, bottom: 28, left: 56 },
      tooltip: {
        trigger: "axis",
        backgroundColor: "#1a1e26",
        borderColor: "#32394a",
        textStyle: { color: "#e6e8ec", fontSize: 11, fontFamily: "JetBrains Mono, monospace" },
        valueFormatter: (v: unknown) => (typeof v === "number" ? formatVal(v) : String(v)),
      },
      xAxis: {
        type: "category",
        data: points.map((p) => formatTimeClock(p.timestamp)),
        axisLine: { lineStyle: { color: "#242935" } },
        axisLabel: { color: "#6f7787", fontSize: 10 },
      },
      yAxis: {
        type: "value",
        splitLine: { lineStyle: { color: "#1c2029" } },
        axisLabel: {
          color: "#6f7787",
          fontSize: 10,
          formatter: (val: number) => formatVal(val),
        },
      },
      series: [
        {
          name: "Usage",
          type: "line",
          showSymbol: false,
          lineStyle: { color: "#3b82f6", width: 2 },
          data: points.map((p) => p.value),
        },
      ],
    });

    const ro = new ResizeObserver(() => chart.resize());
    ro.observe(el);
    return () => {
      ro.disconnect();
      chart.dispose();
    };
  }, [series]);

  const currentLabel =
    series.current !== undefined
      ? series.unit === "bytes"
        ? formatBytes(series.current)
        : formatCPU(series.current)
      : "—";

  return (
    <div className="rounded border bg-[var(--bg-surface)] p-4">
      <div className="flex items-baseline justify-between mb-2">
        <div>
          <h3 className="text-xs font-medium text-[var(--text-primary)]">{title}</h3>
          <p className="text-[11px] text-[var(--text-muted)]">
            Source: {series.source} · Window: {series.window}
          </p>
        </div>
        <div className="font-mono text-sm tabular-nums text-[var(--text-primary)]">{currentLabel}</div>
      </div>
      <div ref={ref} className="h-[220px] w-full" aria-label={`${title} time-series chart`} />
    </div>
  );
}

