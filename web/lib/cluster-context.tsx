"use client";

import React, { createContext, useCallback, useContext, useEffect, useState } from "react";
import { fetchClusters, selectCluster } from "@/lib/api";
import { API_ERRORS, VIEW_ERRORS } from "@/lib/errors";
import type { ContextInfo, Freshness, MetricsStatus } from "@/lib/types";

interface ClusterContextValue {
  activeCluster: string;
  activeContext: string;
  contexts: ContextInfo[];
  namespaces: string[];
  selectedNamespace: string;
  setSelectedNamespace: (ns: string) => void;
  switchClusterContext: (ctxName: string) => Promise<void>;
  freshness: Freshness | null;
  metricsStatus: MetricsStatus | null;
  streamConnected: boolean;
  lastRefreshTick: number;
  triggerRefresh: () => void;
  clusterError: string | null;
  loadingCluster: boolean;
  commandOpen: boolean;
  setCommandOpen: (open: boolean) => void;
}

const ClusterContext = createContext<ClusterContextValue | null>(null);

export function ClusterProvider({ children }: { children: React.ReactNode }) {
  const [activeCluster, setActiveCluster] = useState("");
  const [activeContext, setActiveContext] = useState("");
  const [contexts, setContexts] = useState<ContextInfo[]>([]);
  const [namespaces, setNamespaces] = useState<string[]>([]);
  const [selectedNamespace, setSelectedNamespace] = useState("all");
  const [freshness, setFreshness] = useState<Freshness | null>(null);
  const [metricsStatus, setMetricsStatus] = useState<MetricsStatus | null>(null);
  const [streamConnected, setStreamConnected] = useState(false);
  const [lastRefreshTick, setLastRefreshTick] = useState(0);
  const [clusterError, setClusterError] = useState<string | null>(null);
  const [loadingCluster, setLoadingCluster] = useState(true);
  const [commandOpen, setCommandOpen] = useState(false);

  const loadClusterMeta = useCallback(async () => {
    try {
      const info = await fetchClusters();
      setActiveCluster(info.activeCluster || info.activeContext || "");
      setActiveContext(info.activeContext || "");
      setContexts(info.contexts ?? []);
      setNamespaces(info.namespaces ?? []);
      setFreshness(info.freshness ?? null);
      setMetricsStatus(info.metricsStatus ?? null);
      setClusterError(null);
    } catch (err) {
      setClusterError(err instanceof Error ? err.message : API_ERRORS.NETWORK_FAILED);
    } finally {
      setLoadingCluster(false);
    }
  }, []);

  useEffect(() => {
    void Promise.resolve().then(() => loadClusterMeta());
  }, [loadClusterMeta]);

  useEffect(() => {
    if (typeof EventSource === "undefined") return;
    const es = new EventSource("/api/v1/stream");
    es.addEventListener("heartbeat", () => {
      setStreamConnected(true);
    });
    es.addEventListener("snapshot_updated", () => {
      setStreamConnected(true);
      setLastRefreshTick((t) => t + 1);
      void loadClusterMeta();
    });
    es.addEventListener("investigation_updated", () => {
      setStreamConnected(true);
      setLastRefreshTick((t) => t + 1);
    });
    es.onerror = () => {
      setStreamConnected(false);
    };
    return () => {
      es.close();
    };
  }, [loadClusterMeta]);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setCommandOpen((prev) => !prev);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, []);

  const switchClusterContext = useCallback(
    async (ctxName: string) => {
      setClusterError(null);
      try {
        await selectCluster(ctxName);
        setSelectedNamespace("all");
        await loadClusterMeta();
        setLastRefreshTick((t) => t + 1);
      } catch (err) {
        setClusterError(err instanceof Error ? err.message : API_ERRORS.CLUSTER_SWITCH_FAILED);
      }
    },
    [loadClusterMeta],
  );

  const triggerRefresh = useCallback(() => {
    void loadClusterMeta();
    setLastRefreshTick((t) => t + 1);
  }, [loadClusterMeta]);

  return (
    <ClusterContext.Provider
      value={{
        activeCluster,
        activeContext,
        contexts,
        namespaces,
        selectedNamespace,
        setSelectedNamespace,
        switchClusterContext,
        freshness,
        metricsStatus,
        streamConnected,
        lastRefreshTick,
        triggerRefresh,
        clusterError,
        loadingCluster,
        commandOpen,
        setCommandOpen,
      }}
    >
      {children}
    </ClusterContext.Provider>
  );
}

export function useCluster(): ClusterContextValue {
  const ctx = useContext(ClusterContext);
  if (!ctx) {
    throw new Error(VIEW_ERRORS.CLUSTER_CONTEXT_REQUIRED);
  }
  return ctx;
}
