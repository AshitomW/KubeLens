import { CopyButton } from "@/components/shared/CopyButton";
import { EmptyNotice } from "@/components/shared/DataState";

export function WorkloadYamlTab({ yaml }: { yaml?: string }) {
  if (!yaml) {
    return <EmptyNotice title="YAML unavailable" description="No read-only manifest was captured for this resource." />;
  }
  return (
    <div className="rounded border bg-[var(--bg-surface)] overflow-hidden">
      <div className="flex items-center justify-between border-b bg-[var(--bg-elevated)] px-3 py-2 text-xs text-[var(--text-secondary)]">
        <span>Read-only manifest (last-applied-configuration stripped)</span>
        <CopyButton value={yaml} label="Copy YAML" />
      </div>
      <pre className="p-4 overflow-x-auto font-mono text-xs leading-relaxed text-[var(--text-primary)] max-h-[600px] overflow-y-auto">
        {yaml}
      </pre>
    </div>
  );
}

