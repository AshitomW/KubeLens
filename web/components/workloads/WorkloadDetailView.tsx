"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { fetchWorkloadDetail, runInvestigation } from "@/lib/api";
import { VIEW_ERRORS } from "@/lib/errors";
import type { Freshness, MetricsStatus, WorkloadInfo } from "@/lib/types";
import { cliInvestigateCmd } from "@/lib/format";
import { FreshnessBanner } from "@/components/shared/FreshnessBanner";
import { HealthBadge } from "@/components/shared/StatusBadge";
import { CopyButton } from "@/components/shared/CopyButton";
import { ErrorNotice, LoadingRows } from "@/components/shared/DataState";
import { WorkloadSummaryTab } from "./WorkloadSummaryTab";
import { WorkloadPodsTab } from "./WorkloadPodsTab";
import { WorkloadResourcesTab } from "./WorkloadResourcesTab";
import { WorkloadEventsTab } from "./WorkloadEventsTab";
import { WorkloadHistoryTab } from "./WorkloadHistoryTab";
import { WorkloadYamlTab } from "./WorkloadYamlTab";

const TABS = ["Summary", "Pods", "Resources", "Events", "History", "YAML"] as const;
type Tab = (typeof TABS)[number];

export function WorkloadDetailView({
  namespace,
  kind,
  name,
}: {
  namespace: string;
  kind: string;
  name: string;
}) {
  const router = useRouter();
  const [tab, setTab] = useState<Tab>("Summary");
  const [workload, setWorkload] = useState<WorkloadInfo | null>(null);
  const [metricsStatus, setMetricsStatus] = useState<MetricsStatus>({ available: false, source: "none" });
  const [freshness, setFreshness] = useState<Freshness | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [investigating, setInvestigating] = useState(false);

  const load = useCallback(async (cancelled?: () => boolean) => {
    try {
      const resp = await fetchWorkloadDetail(namespace, kind, name);
      if (cancelled?.()) return;
      setWorkload(resp.workload);
      setMetricsStatus(resp.metricsStatus);
      setFreshness(resp.freshness);
      setError(null);
    } catch (err) {
      if (cancelled?.()) return;
      setError(err instanceof Error ? err.message : VIEW_ERRORS.WORKLOAD_DETAIL_LOAD_FAILED);
    } finally {
      if (!cancelled?.()) setLoading(false);
    }
  }, [namespace, kind, name]);

  useEffect(() => {
    let isCancelled = false;
    void Promise.resolve().then(() => load(() => isCancelled));
    return () => {
      isCancelled = true;
    };
  }, [load]);

  const handleInvestigate = async () => {
    setInvestigating(true);
    try {
      const inv = await runInvestigation({ kind, namespace, name });
      router.push(`/investigations/${encodeURIComponent(inv.id)}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : VIEW_ERRORS.INVESTIGATION_RUN_FAILED);
    } finally {
      setInvestigating(false);
    }
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="space-y-1">
          <div className="text-xs text-[var(--text-muted)]">
            <Link href="/workloads" className="hover:text-[var(--text-primary)]">
              Workloads
            </Link>{" "}
            / <span className="font-mono">{namespace}</span> / <span>{kind}</span> /{" "}
            <span className="font-mono text-[var(--text-secondary)]">{name}</span>
          </div>
          <div className="flex items-center gap-2.5">
            <h1 className="text-lg font-mono font-semibold text-[var(--text-primary)]">{name}</h1>
            {workload && <HealthBadge status={workload.status} />}
          </div>
        </div>

        <div className="flex items-center gap-2">
          <CopyButton value={cliInvestigateCmd(kind, name, namespace)} label="Copy CLI" />
          <button
            type="button"
            disabled={investigating}
            onClick={() => void handleInvestigate()}
            className="rounded border border-blue-500/40 bg-blue-500/15 px-3 py-1 text-xs font-medium text-blue-200 hover:bg-blue-500/25 disabled:opacity-50"
          >
            {investigating ? "Investigating..." : "Investigate"}
          </button>
        </div>
      </div>

      <FreshnessBanner freshness={freshness} />
      {error && <ErrorNotice message={VIEW_ERRORS.WORKLOAD_DETAIL_LOAD_FAILED} detail={error} onRetry={() => void load()} />}
      {loading && !workload && <LoadingRows rows={6} />}

      {workload && (
        <>
          <div className="flex gap-1 border-b overflow-x-auto" role="tablist">
            {TABS.map((t) => (
              <button
                key={t}
                type="button"
                role="tab"
                aria-selected={tab === t}
                onClick={() => setTab(t)}
                className={`px-3 py-2 text-xs font-medium border-b-2 transition-colors ${
                  tab === t
                    ? "border-blue-500 text-[var(--text-primary)]"
                    : "border-transparent text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
                }`}
              >
                {t}
              </button>
            ))}
          </div>

          <div>
            {tab === "Summary" && <WorkloadSummaryTab workload={workload} />}
            {tab === "Pods" && <WorkloadPodsTab pods={workload.pods} />}
            {tab === "Resources" && <WorkloadResourcesTab workload={workload} metricsStatus={metricsStatus} />}
            {tab === "Events" && <WorkloadEventsTab events={workload.events} />}
            {tab === "History" && <WorkloadHistoryTab history={workload.history} />}
            {tab === "YAML" && <WorkloadYamlTab yaml={workload.yaml} />}
          </div>
        </>
      )}
    </div>
  );
}
