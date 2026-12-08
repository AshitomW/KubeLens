import Link from "next/link";
import { X } from "lucide-react";
import type { EventInfo } from "@/lib/types";
import { formatTimeClock, resourceHref } from "@/lib/format";

export function EventDetailDrawer({ event, onClose }: { event: EventInfo | null; onClose: () => void }) {
  if (!event) return null;
  return (
    <aside className="fixed inset-y-0 right-0 z-40 w-full max-w-md border-l bg-[var(--bg-surface)] flex flex-col">
      <div className="flex items-center justify-between border-b px-4 py-3">
        <div>
          <div className="font-mono text-sm font-semibold text-[var(--text-primary)]">{event.reason}</div>
          <div className="text-xs text-[var(--text-muted)]">{event.type} event</div>
        </div>
        <button
          type="button"
          onClick={onClose}
          className="rounded p-1 text-[var(--text-muted)] hover:text-[var(--text-primary)]"
          aria-label="Close event details"
        >
          <X className="h-4 w-4" />
        </button>
      </div>

      <div className="p-4 space-y-4 overflow-y-auto text-xs">
        <div className="space-y-1">
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Message</div>
          <p className="rounded border bg-[var(--bg-elevated)] p-3 font-mono text-[var(--text-primary)] leading-relaxed whitespace-pre-wrap">
            {event.message}
          </p>
        </div>

        <dl className="grid grid-cols-2 gap-3">
          <div>
            <dt className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Object</dt>
            <dd className="mt-0.5 font-mono">
              <Link
                href={resourceHref(event.involvedObject.kind, event.involvedObject.name, event.namespace)}
                className="text-blue-400 hover:text-blue-300"
              >
                {event.involvedObject.kind}/{event.involvedObject.name}
              </Link>
            </dd>
          </div>
          <div>
            <dt className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Namespace</dt>
            <dd className="mt-0.5 font-mono text-[var(--text-primary)]">{event.namespace || "—"}</dd>
          </div>
          <div>
            <dt className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Last seen</dt>
            <dd className="mt-0.5 font-mono tabular-nums text-[var(--text-primary)]">{formatTimeClock(event.lastTimestamp)}</dd>
          </div>
          <div>
            <dt className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Count</dt>
            <dd className="mt-0.5 font-mono tabular-nums text-[var(--text-primary)]">{event.count}</dd>
          </div>
          {event.source && (
            <div className="col-span-2">
              <dt className="text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Source component</dt>
              <dd className="mt-0.5 font-mono text-[var(--text-secondary)]">{event.source}</dd>
            </div>
          )}
        </dl>
      </div>
    </aside>
  );
}

