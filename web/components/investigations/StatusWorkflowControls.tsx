"use client";

import { useState } from "react";
import { updateInvestigationStatus } from "@/lib/api";
import { VIEW_ERRORS } from "@/lib/errors";
import type { Investigation, InvestigationStatus } from "@/lib/types";

const ACTIONS: { status: InvestigationStatus; label: string }[] = [
  { status: "investigating", label: "Mark investigating" },
  { status: "resolved", label: "Resolve" },
  { status: "suppressed", label: "Suppress" },
  { status: "open", label: "Reopen" },
];

export function StatusWorkflowControls({
  investigation,
  onUpdated,
}: {
  investigation: Investigation;
  onUpdated: (updated: Investigation) => void;
}) {
  const [note, setNote] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const transition = async (to: InvestigationStatus) => {
    setSaving(true);
    setError(null);
    try {
      const updated = await updateInvestigationStatus(investigation.id, to, note.trim() || undefined);
      setNote("");
      onUpdated(updated);
    } catch (err) {
      setError(err instanceof Error ? err.message : VIEW_ERRORS.INVESTIGATION_STATUS_UPDATE_FAILED);
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="rounded border bg-[var(--bg-surface)] p-3.5 space-y-2.5">
      <div className="text-xs font-medium text-[var(--text-primary)]">Update status</div>
      <input
        value={note}
        onChange={(e) => setNote(e.target.value)}
        placeholder="Optional note for audit trail..."
        className="w-full rounded border bg-[var(--bg-elevated)] px-2.5 py-1.5 text-xs text-[var(--text-primary)] placeholder:text-[var(--text-muted)]"
      />
      <div className="flex flex-wrap gap-2">
        {ACTIONS.filter((a) => a.status !== investigation.status).map((a) => (
          <button
            key={a.status}
            type="button"
            disabled={saving}
            onClick={() => void transition(a.status)}
            className="rounded border bg-[var(--bg-elevated)] px-2.5 py-1 text-xs text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-hover)] disabled:opacity-50"
          >
            {a.label}
          </button>
        ))}
      </div>
      {error && <p className="text-xs text-red-400">{error}</p>}
    </div>
  );
}

