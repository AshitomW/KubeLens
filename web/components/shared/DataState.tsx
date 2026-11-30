import { AlertCircle, Database, Info } from "lucide-react";

export function LoadingRows({ rows = 4 }: { rows?: number }) {
  return (
    <div className="space-y-2 animate-pulse" aria-label="Loading">
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="h-10 rounded border bg-[var(--bg-surface)]" />
      ))}
    </div>
  );
}

export function ErrorNotice({ message, detail, onRetry }: { message: string; detail?: string; onRetry?: () => void }) {
  return (
    <div className="rounded border border-red-500/30 bg-red-500/10 p-4 text-sm text-red-200" role="alert">
      <div className="flex items-start gap-2.5">
        <AlertCircle className="h-4 w-4 shrink-0 mt-0.5 text-red-400" />
        <div className="space-y-1 flex-1">
          <p className="font-medium">{message}</p>
          {detail && <p className="text-xs text-red-200/80 font-mono">{detail}</p>}
          {onRetry && (
            <button
              type="button"
              onClick={onRetry}
              className="mt-2 rounded border border-red-500/40 bg-red-500/10 px-2.5 py-1 text-xs font-medium text-red-100 hover:bg-red-500/20"
            >
              Retry
            </button>
          )}
        </div>
      </div>
    </div>
  );
}

export function EmptyNotice({ title, description }: { title: string; description: string }) {
  return (
    <div className="rounded border bg-[var(--bg-surface)] px-5 py-8 text-center">
      <Info className="h-5 w-5 mx-auto mb-2 text-[var(--text-muted)]" />
      <p className="text-sm font-medium text-[var(--text-primary)]">{title}</p>
      <p className="mt-1 text-xs text-[var(--text-secondary)] max-w-md mx-auto">{description}</p>
    </div>
  );
}

export function MetricsUnavailableNotice({ message, source }: { message?: string; source?: string }) {
  return (
    <div className="flex items-start gap-2.5 rounded border bg-[var(--bg-elevated)] px-3.5 py-3 text-xs text-[var(--text-secondary)]">
      <Database className="h-4 w-4 shrink-0 mt-0.5 text-[var(--text-muted)]" />
      <div>
        <span className="font-medium text-[var(--text-primary)]">Metrics unavailable</span>
        {source && source !== "none" ? ` (${source})` : ""}:{" "}
        {message || "No metrics provider is configured for this cluster. Utilization charts are omitted rather than showing zero values."}
      </div>
    </div>
  );
}

