"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { fetchInvestigation } from "@/lib/api";
import { VIEW_ERRORS } from "@/lib/errors";
import type { Investigation } from "@/lib/types";
import { cliInvestigateCmd, formatTimeClock, resourceHref } from "@/lib/format";
import { FreshnessBanner } from "@/components/shared/FreshnessBanner";
import { HealthBadge, InvestigationStatusBadge, SeverityBadge } from "@/components/shared/StatusBadge";
import { CopyButton } from "@/components/shared/CopyButton";
import { ErrorNotice, LoadingRows, MetricsUnavailableNotice } from "@/components/shared/DataState";
import { StatusWorkflowControls } from "./StatusWorkflowControls";

export function InvestigationDetailView({ id, initialData }: { id: string; initialData?: Investigation }) {
  const [inv, setInv] = useState<Investigation | null>(initialData ?? null);
  const [loading, setLoading] = useState(!initialData);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async (cancelled?: () => boolean) => {
    try {
      const data = await fetchInvestigation(id);
      if (cancelled?.()) return;
      setInv(data);
      setError(null);
    } catch (err) {
      if (cancelled?.()) return;
      setError(err instanceof Error ? err.message : VIEW_ERRORS.INVESTIGATION_DETAIL_LOAD_FAILED);
    } finally {
      if (!cancelled?.()) setLoading(false);
    }
  }, [id]);

  useEffect(() => {
    if (initialData) return;
    let isCancelled = false;
    void Promise.resolve().then(() => load(() => isCancelled));
    return () => {
      isCancelled = true;
    };
  }, [initialData, load]);

  if (loading && !inv) return <LoadingRows rows={8} />;
  if (error && !inv) return <ErrorNotice message={VIEW_ERRORS.INVESTIGATION_DETAIL_LOAD_FAILED} detail={error} onRetry={() => void load()} />;
  if (!inv) return null;

  const findings = inv.findings ?? [];
  const evidence = inv.evidence ?? [];
  const timeline = inv.timeline ?? [];
  const relatedResources = inv.relatedResources ?? [];
  const recommendedChecks = inv.recommendedChecks ?? [];

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="space-y-1.5">
          <div className="text-xs text-[var(--text-muted)]">
            <Link href="/investigations" className="hover:text-[var(--text-primary)]">
              Investigations
            </Link>{" "}
            / <span className="font-mono text-[var(--text-secondary)]">{inv.id}</span>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <HealthBadge status={inv.healthStatus} />
            <InvestigationStatusBadge status={inv.status} />
            <h1 className="text-lg font-semibold text-[var(--text-primary)]">{inv.title}</h1>
          </div>
          <div className="text-xs text-[var(--text-secondary)] font-mono">
            <Link href={resourceHref(inv.target.kind, inv.target.name, inv.target.namespace)} className="hover:text-blue-400">
              {inv.target.namespace ? `${inv.target.namespace} / ` : ""}{inv.target.kind} / {inv.target.name}
            </Link>
            <span className="text-[var(--text-muted)]">
              {" "}· First detected {formatTimeClock(inv.detectedAt)} · Updated {formatTimeClock(inv.updatedAt)} · {evidence.length} supporting signal(s)
            </span>
          </div>
        </div>
        <CopyButton value={cliInvestigateCmd(inv.target.kind, inv.target.name, inv.target.namespace)} label="Copy CLI" />
      </div>

      <FreshnessBanner freshness={inv.freshness} />

      {inv.symptomClearedAt && (
        <div className="rounded border border-blue-500/30 bg-blue-500/10 px-3.5 py-2.5 text-xs text-blue-200">
          Recovery observed at <span className="font-mono tabular-nums">{formatTimeClock(inv.symptomClearedAt)}</span>. This investigation remains{" "}
          <span className="font-medium">{inv.status}</span> until explicitly resolved or suppressed.
        </div>
      )}

      {!inv.metricsStatus.available && (
        <MetricsUnavailableNotice message={inv.metricsStatus.message} source={inv.metricsStatus.source} />
      )}

      <div className="grid grid-cols-1 xl:grid-cols-3 gap-6">
        <div className="xl:col-span-2 space-y-6">
          {/* Observed Facts Summary */}
          <section className="rounded border bg-[var(--bg-surface)] p-4 space-y-1.5">
            <h2 className="text-xs font-medium uppercase tracking-wider text-[var(--text-muted)]">Summary (Observed Facts)</h2>
            <p className="text-sm text-[var(--text-primary)] leading-relaxed">{inv.summary}</p>
          </section>

          {/* Deterministic Findings */}
          <section className="space-y-2.5">
            <h2 className="text-xs font-medium uppercase tracking-wider text-[var(--text-muted)]">Findings</h2>
            {findings.length === 0 ? (
              <p className="text-xs text-[var(--text-secondary)]">No findings detected in the selected scope and time window.</p>
            ) : (
              <div className="space-y-2.5">
                {findings.map((f, idx) => (
                  <div key={`${f.ruleId}-${idx}`} className="rounded border bg-[var(--bg-surface)] p-3.5 space-y-1.5">
                    <div className="flex flex-wrap items-center gap-2">
                      <SeverityBadge severity={f.severity} />
                      <span className="text-sm font-medium text-[var(--text-primary)]">{f.title}</span>
                      <span className="ml-auto font-mono text-[11px] text-[var(--text-muted)]">{f.ruleId}</span>
                    </div>
                    <p className="text-xs text-[var(--text-secondary)]">{f.summary}</p>
                    <div className="font-mono text-[11px] text-[var(--text-muted)]">
                      Resource:{" "}
                      <Link href={resourceHref(f.resource.kind, f.resource.name, f.resource.namespace)} className="text-blue-400 hover:text-blue-300">
                        {f.resource.kind}/{f.resource.name}
                      </Link>{" "}
                      · Observed {formatTimeClock(f.observedAt)}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </section>

          {/* Chronological Evidence Timeline */}
          <section className="space-y-2.5">
            <div className="flex items-baseline justify-between">
              <h2 className="text-xs font-medium uppercase tracking-wider text-[var(--text-muted)]">Correlated Timeline</h2>
              <span className="font-mono text-[11px] text-[var(--text-muted)] tabular-nums">
                Window: {formatTimeClock(inv.correlationWindow.start)} – {formatTimeClock(inv.correlationWindow.end)}
              </span>
            </div>
            <div className="rounded border bg-[var(--bg-surface)] divide-y">
              {timeline.length === 0 ? (
                <p className="p-3.5 text-xs text-[var(--text-muted)]">No timeline entries within the correlation window.</p>
              ) : (
                timeline.map((ev, idx) => (
                  <div key={`${ev.timestamp}-${idx}`} className="px-3.5 py-2.5 flex items-baseline gap-3 text-xs">
                    <span className="font-mono tabular-nums text-[var(--text-muted)] shrink-0">{formatTimeClock(ev.timestamp)}</span>
                    <span className="font-mono text-[11px] text-[var(--text-secondary)] shrink-0">{ev.kind}</span>
                    <span className="text-[var(--text-primary)] flex-1">{ev.summary}</span>
                  </div>
                ))
              )}
            </div>
          </section>

          {/* Recommended Checks */}
          <section className="rounded border bg-[var(--bg-surface)] p-4 space-y-2">
            <h2 className="text-xs font-medium uppercase tracking-wider text-[var(--text-muted)]">Recommended Checks (Read-Only)</h2>
            <ol className="list-decimal pl-5 space-y-1 text-xs text-[var(--text-primary)]">
              {recommendedChecks.map((check, i) => (
                <li key={i}>{check}</li>
              ))}
            </ol>
          </section>
        </div>

        {/* Right rail: Assessment, Related Resources, Workflow & Audit History */}
        <div className="space-y-4">
          <section className="rounded border bg-[var(--bg-surface)] p-4 space-y-2">
            <div className="flex items-center justify-between gap-2">
              <h2 className="text-xs font-medium uppercase tracking-wider text-[var(--text-muted)]">
                {inv.assessment.isHypothesis ? "Assessment (Hypothesis)" : "Assessment"}
              </h2>
              <span className="rounded border bg-[var(--bg-elevated)] px-2 py-0.5 text-[11px] font-mono text-[var(--text-secondary)]">
                Confidence: {inv.assessment.confidence}
              </span>
            </div>
            <p className="text-xs text-[var(--text-primary)] leading-relaxed">{inv.assessment.statement}</p>
            {inv.assessment.confidenceReason && (
              <p className="text-[11px] text-[var(--text-muted)] border-t pt-2">{inv.assessment.confidenceReason}</p>
            )}
          </section>

          <section className="rounded border bg-[var(--bg-surface)] p-4 space-y-2">
            <h2 className="text-xs font-medium uppercase tracking-wider text-[var(--text-muted)]">Related Resources</h2>
            <ul className="space-y-1.5">
              {relatedResources.map((r, i) => (
                <li key={`${r.kind}-${r.namespace}-${r.name}-${i}`} className="text-xs font-mono">
                  <Link href={resourceHref(r.kind, r.name, r.namespace)} className="text-blue-400 hover:text-blue-300">
                    {r.kind}/{r.name}
                  </Link>
                </li>
              ))}
            </ul>
          </section>

          <StatusWorkflowControls investigation={inv} onUpdated={setInv} />

          {inv.statusHistory && inv.statusHistory.length > 0 && (
            <section className="rounded border bg-[var(--bg-surface)] p-4 space-y-2">
              <h2 className="text-xs font-medium uppercase tracking-wider text-[var(--text-muted)]">Status Audit History</h2>
              <div className="space-y-2 text-xs">
                {inv.statusHistory.map((h, i) => (
                  <div key={i} className="border-t first:border-t-0 pt-2 first:pt-0 space-y-0.5">
                    <div className="font-mono text-[var(--text-primary)]">
                      {h.from} → {h.to}
                    </div>
                    <div className="text-[11px] text-[var(--text-muted)]">
                      {h.actor || "system"} · {formatTimeClock(h.timestamp)}
                    </div>
                    {h.note && <div className="text-[var(--text-secondary)]">{h.note}</div>}
                  </div>
                ))}
              </div>
            </section>
          )}
        </div>
      </div>
    </div>
  );
}
