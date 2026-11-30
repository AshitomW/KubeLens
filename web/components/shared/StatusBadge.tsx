import type { HealthStatus, InvestigationStatus, Severity } from "@/lib/types";

const HEALTH_STYLES: Record<HealthStatus, { dot: string; text: string; bg: string; label: string }> = {
  healthy: { dot: "bg-emerald-500", text: "text-emerald-400", bg: "bg-emerald-500/10 border-emerald-500/20", label: "Healthy" },
  degraded: { dot: "bg-amber-500", text: "text-amber-400", bg: "bg-amber-500/10 border-amber-500/20", label: "Degraded" },
  failing: { dot: "bg-red-500", text: "text-red-400", bg: "bg-red-500/10 border-red-500/20", label: "Failing" },
  unknown: { dot: "bg-zinc-500", text: "text-zinc-300", bg: "bg-zinc-500/10 border-zinc-500/25", label: "Unknown" },
};

const SEVERITY_STYLES: Record<Severity, { dot: string; text: string; bg: string; label: string }> = {
  critical: { dot: "bg-red-500", text: "text-red-400", bg: "bg-red-500/10 border-red-500/20", label: "Critical" },
  warning: { dot: "bg-amber-500", text: "text-amber-400", bg: "bg-amber-500/10 border-amber-500/20", label: "Warning" },
  info: { dot: "bg-blue-500", text: "text-blue-400", bg: "bg-blue-500/10 border-blue-500/20", label: "Info" },
  unknown: { dot: "bg-zinc-500", text: "text-zinc-300", bg: "bg-zinc-500/10 border-zinc-500/25", label: "Unknown" },
};

const INV_STATUS_STYLES: Record<InvestigationStatus, { text: string; bg: string; label: string }> = {
  open: { text: "text-red-300", bg: "bg-red-500/10 border-red-500/20", label: "Open" },
  investigating: { text: "text-blue-300", bg: "bg-blue-500/10 border-blue-500/20", label: "Investigating" },
  resolved: { text: "text-emerald-300", bg: "bg-emerald-500/10 border-emerald-500/20", label: "Resolved" },
  suppressed: { text: "text-zinc-300", bg: "bg-zinc-500/10 border-zinc-500/25", label: "Suppressed" },
};

export function HealthBadge({ status }: { status: HealthStatus }) {
  const s = HEALTH_STYLES[status] ?? HEALTH_STYLES.unknown;
  return (
    <span className={`inline-flex items-center gap-1.5 rounded border px-2 py-0.5 text-xs font-medium ${s.bg} ${s.text}`}>
      <span className={`h-1.5 w-1.5 rounded-full ${s.dot}`} aria-hidden="true" />
      {s.label}
    </span>
  );
}

export function SeverityBadge({ severity }: { severity: Severity }) {
  const s = SEVERITY_STYLES[severity] ?? SEVERITY_STYLES.unknown;
  return (
    <span className={`inline-flex items-center gap-1.5 rounded border px-2 py-0.5 text-xs font-medium ${s.bg} ${s.text}`}>
      <span className={`h-1.5 w-1.5 rounded-full ${s.dot}`} aria-hidden="true" />
      {s.label}
    </span>
  );
}

export function InvestigationStatusBadge({ status }: { status: InvestigationStatus }) {
  const s = INV_STATUS_STYLES[status] ?? INV_STATUS_STYLES.open;
  return (
    <span className={`inline-flex items-center rounded border px-2 py-0.5 text-xs font-medium ${s.bg} ${s.text}`}>
      {s.label}
    </span>
  );
}

