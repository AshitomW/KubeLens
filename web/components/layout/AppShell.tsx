"use client";

import React, { useState } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  Activity,
  Box,
  FileWarning,
  LayoutDashboard,
  Menu,
  Network,
  RefreshCw,
  Search,
  Server,
  Settings,
  ShieldCheck,
  X,
} from "lucide-react";
import { useCluster } from "@/lib/cluster-context";
import { formatRelativeTime } from "@/lib/format";
import { CommandPalette } from "@/components/search/CommandPalette";

const NAV_ITEMS = [
  { href: "/overview", label: "Overview", icon: LayoutDashboard },
  { href: "/investigations", label: "Investigations", icon: FileWarning },
  { href: "/workloads", label: "Workloads", icon: Box },
  { href: "/infrastructure/nodes", label: "Nodes", icon: Server },
  { href: "/infrastructure/topology", label: "Topology", icon: Network },
  { href: "/events", label: "Events", icon: Activity },
  { href: "/settings", label: "Settings", icon: Settings },
];

export function AppShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const [mobileOpen, setMobileOpen] = useState(false);
  const {
    activeCluster,
    activeContext,
    contexts,
    namespaces,
    selectedNamespace,
    setSelectedNamespace,
    switchClusterContext,
    freshness,
    streamConnected,
    triggerRefresh,
    setCommandOpen,
  } = useCluster();

  const isActive = (href: string) => pathname === href || pathname.startsWith(href + "/");

  const sidebarContent = (
    <nav className="flex flex-col h-full p-3 gap-1" aria-label="Primary navigation">
      <div className="flex items-center gap-2 px-2 py-2 mb-3">
        <div className="h-6 w-6 rounded border border-[var(--border-strong)] bg-[var(--bg-elevated)] flex items-center justify-center font-mono text-xs font-semibold text-blue-400">
          KL
        </div>
        <span className="font-semibold tracking-tight text-sm text-[var(--text-primary)]">KubeLens</span>
      </div>

      {NAV_ITEMS.map(({ href, label, icon: Icon }) => {
        const active = isActive(href);
        return (
          <Link
            key={href}
            href={href}
            onClick={() => setMobileOpen(false)}
            className={`flex items-center gap-2.5 rounded px-2.5 py-2 text-sm transition-colors ${
              active
                ? "bg-[var(--bg-elevated)] text-[var(--text-primary)] border border-[var(--border-subtle)]"
                : "text-[var(--text-secondary)] hover:bg-[var(--bg-hover)] hover:text-[var(--text-primary)] border border-transparent"
            }`}
          >
            <Icon className="h-4 w-4 shrink-0" />
            <span>{label}</span>
          </Link>
        );
      })}

      <div className="mt-auto pt-3 border-t text-[11px] text-[var(--text-muted)] px-2 space-y-1">
        <div className="flex items-center gap-1.5 text-[var(--text-secondary)]">
          <ShieldCheck className="h-3.5 w-3.5 text-emerald-500" />
          <span>Read-only mode</span>
        </div>
        <div>No mutations performed</div>
      </div>
    </nav>
  );

  return (
    <div className="min-h-screen flex bg-[var(--bg-canvas)] text-[var(--text-primary)]">
      {/* Desktop sidebar */}
      <aside className="hidden md:flex md:w-56 md:shrink-0 border-r bg-[var(--bg-surface)] flex-col sticky top-0 h-screen">
        {sidebarContent}
      </aside>

      {/* Mobile drawer */}
      {mobileOpen && (
        <div className="fixed inset-0 z-40 md:hidden flex">
          <div className="fixed inset-0 bg-black/60" onClick={() => setMobileOpen(false)} />
          <aside className="relative z-50 w-60 bg-[var(--bg-surface)] border-r flex flex-col">
            <button
              type="button"
              onClick={() => setMobileOpen(false)}
              className="absolute right-2 top-3 rounded p-1 text-[var(--text-muted)] hover:text-[var(--text-primary)]"
              aria-label="Close navigation"
            >
              <X className="h-4 w-4" />
            </button>
            {sidebarContent}
          </aside>
        </div>
      )}

      <div className="flex-1 flex flex-col min-w-0">
        {/* Global header */}
        <header className="sticky top-0 z-30 h-14 border-b bg-[var(--bg-surface)] px-4 flex items-center gap-3">
          <button
            type="button"
            onClick={() => setMobileOpen(true)}
            className="md:hidden rounded border p-1.5 text-[var(--text-secondary)]"
            aria-label="Open navigation"
          >
            <Menu className="h-4 w-4" />
          </button>

          {/* Explicit cluster selector */}
          <label className="flex items-center gap-1.5 text-xs text-[var(--text-secondary)]">
            <span className="hidden sm:inline">Cluster</span>
            <select
              aria-label="Active cluster context"
              value={activeContext || activeCluster}
              onChange={(e) => void switchClusterContext(e.target.value)}
              className="rounded border bg-[var(--bg-elevated)] px-2 py-1 text-xs font-mono text-[var(--text-primary)]"
            >
              {contexts.length > 0 ? (
                contexts.map((c) => (
                  <option key={c.name} value={c.name}>
                    {c.name}
                  </option>
                ))
              ) : (
                <option value={activeContext || ""}>{activeCluster || "Disconnected"}</option>
              )}
            </select>
          </label>

          {/* Namespace selector */}
          <label className="flex items-center gap-1.5 text-xs text-[var(--text-secondary)]">
            <span className="hidden sm:inline">Namespace</span>
            <select
              aria-label="Active namespace"
              value={selectedNamespace}
              onChange={(e) => setSelectedNamespace(e.target.value)}
              className="rounded border bg-[var(--bg-elevated)] px-2 py-1 text-xs font-mono text-[var(--text-primary)]"
            >
              <option value="all">All namespaces</option>
              {namespaces.map((ns) => (
                <option key={ns} value={ns}>
                  {ns}
                </option>
              ))}
            </select>
          </label>

          <div className="ml-auto flex items-center gap-2">
            {/* Freshness / connection indicator */}
            <div className="hidden lg:flex items-center gap-1.5 rounded border bg-[var(--bg-elevated)] px-2 py-1 text-[11px] font-mono tabular-nums text-[var(--text-secondary)]">
              <span
                className={`h-1.5 w-1.5 rounded-full ${
                  streamConnected && freshness?.connectionState === "connected"
                    ? "bg-emerald-500"
                    : freshness?.stale
                      ? "bg-amber-500"
                      : "bg-zinc-500"
                }`}
              />
              <span>
                {freshness?.syncedAt ? formatRelativeTime(freshness.syncedAt) : "not synced"}
              </span>
            </div>

            <button
              type="button"
              onClick={triggerRefresh}
              className="rounded border bg-[var(--bg-elevated)] p-1.5 text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
              aria-label="Refresh cluster data"
              title="Refresh"
            >
              <RefreshCw className="h-3.5 w-3.5" />
            </button>

            <button
              type="button"
              onClick={() => setCommandOpen(true)}
              className="flex items-center gap-2 rounded border bg-[var(--bg-elevated)] px-2.5 py-1 text-xs text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
            >
              <Search className="h-3.5 w-3.5" />
              <span className="hidden sm:inline">Search</span>
              <kbd className="hidden sm:inline rounded bg-[var(--bg-surface)] px-1 text-[10px] font-mono border">⌘K</kbd>
            </button>
          </div>
        </header>

        <main className="flex-1 p-4 md:p-6 max-w-[1600px] w-full mx-auto">{children}</main>
      </div>

      <CommandPalette />
    </div>
  );
}

