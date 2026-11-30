"use client";

import { useState } from "react";
import { Check, Copy } from "lucide-react";
import { VIEW_ERRORS } from "@/lib/errors";

export function CopyButton({ value, label }: { value: string; label?: string }) {
  const [copied, setCopied] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(value);
      setCopied(true);
      setError(null);
      setTimeout(() => setCopied(false), 1500);
    } catch {
      setError(VIEW_ERRORS.COPY_FAILED);
    }
  };

  return (
    <button
      type="button"
      onClick={() => void handleCopy()}
      title={error || (copied ? "Copied" : label || "Copy to clipboard")}
      className="inline-flex items-center gap-1 rounded border bg-[var(--bg-elevated)] px-2 py-1 text-xs text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-hover)]"
    >
      {copied ? <Check className="h-3.5 w-3.5 text-emerald-400" /> : <Copy className="h-3.5 w-3.5" />}
      {label && <span>{copied ? "Copied" : label}</span>}
    </button>
  );
}

