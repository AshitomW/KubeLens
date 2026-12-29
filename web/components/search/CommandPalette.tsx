"use client";

import React, { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { Activity, Box, FileWarning, Search, X } from "lucide-react";
import { searchCluster } from "@/lib/api";
import { VIEW_ERRORS } from "@/lib/errors";
import type { SearchResult } from "@/lib/types";
import { useCluster } from "@/lib/cluster-context";
import { resourceHref } from "@/lib/format";

export function CommandPalette() {
  const { commandOpen, setCommandOpen } = useCluster();
  const router = useRouter();
  const [query, setQuery] = useState("");
  const [result, setResult] = useState<SearchResult | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!commandOpen) return;
    const handle = setTimeout(async () => {
      setLoading(true);
      try {
        const res = await searchCluster(query);
        setResult(res);
        setError(null);
      } catch (err) {
        setError(err instanceof Error ? err.message : VIEW_ERRORS.SEARCH_FAILED);
      } finally {
        setLoading(false);
      }
    }, 150);
    return () => clearTimeout(handle);
  }, [commandOpen, query]);

  useEffect(() => {
    if (!commandOpen) return;
    const onEsc = (e: KeyboardEvent) => {
      if (e.key === "Escape") setCommandOpen(false);
    };
    window.addEventListener("keydown", onEsc);
    return () => window.removeEventListener("keydown", onEsc);
  }, [commandOpen, setCommandOpen]);

  if (!commandOpen) return null;

  const go = (href: string) => {
    setCommandOpen(false);
    setQuery("");
    router.push(href);
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-start justify-center bg-black/60 pt-20 px-4"
      role="dialog"
      aria-modal="true"
      aria-label="Command palette search"
      onClick={() => setCommandOpen(false)}
    >
      <div
        className="w-full max-w-2xl rounded border border-[var(--border-strong)] bg-[var(--bg-surface)] overflow-hidden"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center gap-2 border-b px-3 py-2.5">
          <Search className="h-4 w-4 text-[var(--text-muted)]" />
          <input
            autoFocus
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search resources, investigations, events (e.g. namespace:production event:OOMKilled)"
            className="flex-1 bg-transparent text-sm text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:outline-none"
          />
          <button
            type="button"
            onClick={() => setCommandOpen(false)}
            className="rounded p-1 text-[var(--text-muted)] hover:text-[var(--text-primary)]"
            aria-label="Close search"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <div className="max-h-[420px] overflow-y-auto p-2 space-y-3">
          {error && <p className="px-2 py-1 text-xs text-red-400">{error}</p>}
          {loading && <p className="px-2 py-1 text-xs text-[var(--text-muted)]">Searching...</p>}

          {result && (
            <>
              {(result.resources ?? []).length > 0 && (
                <div>
                  <div className="px-2 py-1 text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Resources</div>
                  {(result.resources ?? []).map((r, i) => (
                    <button
                      key={`${r.kind}-${r.namespace}-${r.name}-${i}`}
                      type="button"
                      onClick={() => go(resourceHref(r.kind, r.name, r.namespace))}
                      className="flex w-full items-center gap-2.5 rounded px-2 py-1.5 text-left text-sm hover:bg-[var(--bg-hover)]"
                    >
                      <Box className="h-3.5 w-3.5 text-[var(--text-muted)]" />
                      <span className="font-mono text-xs text-[var(--text-secondary)]">{r.kind}</span>
                      <span className="text-[var(--text-primary)]">{r.name}</span>
                      {r.namespace && <span className="ml-auto font-mono text-xs text-[var(--text-muted)]">{r.namespace}</span>}
                    </button>
                  ))}
                </div>
              )}

              {(result.investigations ?? []).length > 0 && (
                <div>
                  <div className="px-2 py-1 text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Investigations</div>
                  {(result.investigations ?? []).map((inv) => (
                    <button
                      key={inv.id}
                      type="button"
                      onClick={() => go(`/investigations/${encodeURIComponent(inv.id)}`)}
                      className="flex w-full items-center gap-2.5 rounded px-2 py-1.5 text-left text-sm hover:bg-[var(--bg-hover)]"
                    >
                      <FileWarning className="h-3.5 w-3.5 text-amber-400" />
                      <span className="font-mono text-xs text-[var(--text-secondary)]">{inv.id}</span>
                      <span className="truncate text-[var(--text-primary)]">{inv.title}</span>
                    </button>
                  ))}
                </div>
              )}

              {(result.events ?? []).length > 0 && (
                <div>
                  <div className="px-2 py-1 text-[11px] uppercase tracking-wider text-[var(--text-muted)]">Events</div>
                  {(result.events ?? []).map((ev) => (
                    <button
                      key={ev.id}
                      type="button"
                      onClick={() => go(`/events?reason=${encodeURIComponent(ev.reason)}`)}
                      className="flex w-full items-center gap-2.5 rounded px-2 py-1.5 text-left text-sm hover:bg-[var(--bg-hover)]"
                    >
                      <Activity className="h-3.5 w-3.5 text-[var(--text-muted)]" />
                      <span className="font-mono text-xs text-[var(--text-secondary)]">{ev.reason}</span>
                      <span className="truncate text-xs text-[var(--text-secondary)]">{ev.message}</span>
                    </button>
                  ))}
                </div>
              )}

              {(result.resources ?? []).length === 0 && (result.investigations ?? []).length === 0 && (result.events ?? []).length === 0 && !loading && (
                <p className="px-2 py-6 text-center text-xs text-[var(--text-muted)]">
                  No matching resources, investigations, or events.
                </p>
              )}
            </>
          )}
        </div>
      </div>
    </div>
  );
}

