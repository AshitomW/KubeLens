"use client";

import { useEffect, useState } from "react";
import { ShieldCheck } from "lucide-react";
import { fetchClusters } from "@/lib/api";
import { VIEW_ERRORS } from "@/lib/errors";
import type { ClusterInfoResponse } from "@/lib/types";
import { ErrorNotice, LoadingRows } from "@/components/shared/DataState";

export function SettingsView() {
  const [info, setInfo] = useState<ClusterInfoResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetchClusters()
      .then((res) => {
        setInfo(res);
        setError(null);
      })
      .catch((err) => {
        setError(err instanceof Error ? err.message : VIEW_ERRORS.SETTINGS_LOAD_FAILED);
      })
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <LoadingRows rows={4} />;
  if (error) return <ErrorNotice message={VIEW_ERRORS.SETTINGS_LOAD_FAILED} detail={error} />;
  if (!info) return null;

  return (
    <div className="space-y-5 max-w-3xl">
      <div>
        <h1 className="text-lg font-semibold tracking-tight text-[var(--text-primary)]">Settings</h1>
        <p className="text-xs text-[var(--text-secondary)] mt-0.5">
          Connection metadata, metrics provider status, and read-only safety posture.
        </p>
      </div>

      <section className="rounded border bg-[var(--bg-surface)] p-4 space-y-3 text-xs">
        <h2 className="font-medium text-sm text-[var(--text-primary)]">Cluster Connection</h2>
        <dl className="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <dt className="text-[var(--text-muted)]">Active cluster</dt>
            <dd className="font-mono text-[var(--text-primary)] mt-0.5">{info.activeCluster || "—"}</dd>
          </div>
          <div>
            <dt className="text-[var(--text-muted)]">Active context</dt>
            <dd className="font-mono text-[var(--text-primary)] mt-0.5">{info.activeContext || "—"}</dd>
          </div>
          <div className="sm:col-span-2">
            <dt className="text-[var(--text-muted)]">API server endpoint</dt>
            <dd className="font-mono text-[var(--text-primary)] mt-0.5">{info.apiServer || "—"}</dd>
          </div>
          <div>
            <dt className="text-[var(--text-muted)]">Connection state</dt>
            <dd className="font-mono text-[var(--text-primary)] mt-0.5">{info.freshness?.connectionState || "unknown"}</dd>
          </div>
          <div>
            <dt className="text-[var(--text-muted)]">Event retention</dt>
            <dd className="font-mono text-[var(--text-primary)] mt-0.5">{info.eventRetention}</dd>
          </div>
        </dl>
      </section>

      <section className="rounded border bg-[var(--bg-surface)] p-4 space-y-2 text-xs">
        <h2 className="font-medium text-sm text-[var(--text-primary)]">Metrics Provider</h2>
        <p className="text-[var(--text-secondary)]">
          Source: <span className="font-mono text-[var(--text-primary)]">{info.metricsStatus?.source || "none"}</span> ·{" "}
          Status:{" "}
          <span className={info.metricsStatus?.available ? "text-emerald-400" : "text-amber-400"}>
            {info.metricsStatus?.available ? "Available" : "Unavailable"}
          </span>
        </p>
        {info.metricsStatus?.message && <p className="text-[var(--text-muted)]">{info.metricsStatus.message}</p>}
      </section>

      <section className="rounded border border-emerald-500/25 bg-emerald-500/5 p-4 flex items-start gap-3 text-xs">
        <ShieldCheck className="h-5 w-5 text-emerald-400 shrink-0" />
        <div className="space-y-1">
          <div className="font-medium text-emerald-300">Strict Read-Only Access</div>
          <p className="text-[var(--text-secondary)]">
            KubeLens operates exclusively with read-only Kubernetes permissions (`get`, `list`, `watch`), never fetches Secret objects, and never executes mutating cluster operations.
          </p>
        </div>
      </section>
    </div>
  );
}

