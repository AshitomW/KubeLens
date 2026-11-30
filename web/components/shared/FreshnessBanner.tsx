import { AlertTriangle, WifiOff } from "lucide-react";
import type { Freshness } from "@/lib/types";
import { formatRelativeTime } from "@/lib/format";

export function FreshnessBanner({ freshness }: { freshness?: Freshness | null }) {
  if (!freshness) return null;
  const isStale = freshness.stale || freshness.connectionState !== "connected";
  const hasPartial = Boolean(freshness.partialErrors && freshness.partialErrors.length > 0);
  if (!isStale && !hasPartial) return null;

  return (
    <div className="space-y-2 mb-4" role="status" aria-live="polite">
      {isStale && (
        <div className="flex items-start gap-2.5 rounded border border-amber-500/30 bg-amber-500/10 px-3 py-2 text-xs text-amber-200">
          <WifiOff className="h-4 w-4 shrink-0 mt-0.5 text-amber-400" />
          <div>
            <span className="font-medium">Stale data warning:</span>{" "}
            Cluster connection is {freshness.connectionState}. Showing last known snapshot synced{" "}
            <span className="font-mono tabular-nums">{formatRelativeTime(freshness.syncedAt)}</span>.
          </div>
        </div>
      )}
      {hasPartial && (
        <div className="flex items-start gap-2.5 rounded border border-amber-500/25 bg-amber-500/5 px-3 py-2 text-xs text-amber-200">
          <AlertTriangle className="h-4 w-4 shrink-0 mt-0.5 text-amber-400" />
          <div className="space-y-1">
            <div className="font-medium">Partial collection failures</div>
            <ul className="list-disc pl-4 space-y-0.5 text-amber-200/90">
              {freshness.partialErrors!.map((pe, idx) => (
                <li key={`${pe.resource}-${idx}`}>
                  <span className="font-mono">{pe.resource}</span>: {pe.message}
                </li>
              ))}
            </ul>
          </div>
        </div>
      )}
    </div>
  );
}

