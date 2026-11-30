export const VIEW_ERRORS = {
  OVERVIEW_LOAD_FAILED: "Unable to load cluster overview.",
  WORKLOADS_LOAD_FAILED: "Unable to load workloads.",
  WORKLOAD_DETAIL_LOAD_FAILED: "Unable to load workload details.",
  INVESTIGATIONS_LOAD_FAILED: "Unable to load investigations.",
  INVESTIGATION_DETAIL_LOAD_FAILED: "Unable to load investigation report.",
  INVESTIGATION_RUN_FAILED: "Unable to run investigation for the selected target.",
  INVESTIGATION_STATUS_UPDATE_FAILED: "Unable to update investigation status.",
  INVESTIGATION_TARGET_REQUIRED: "Enter a resource kind and name (for example: Deployment / api-service).",
  EVENTS_LOAD_FAILED: "Unable to load Kubernetes events.",
  NODES_LOAD_FAILED: "Unable to load cluster nodes.",
  NODE_DETAIL_LOAD_FAILED: "Unable to load node details.",
  TOPOLOGY_LOAD_FAILED: "Unable to load infrastructure topology.",
  SETTINGS_LOAD_FAILED: "Unable to load cluster and API settings.",
  SEARCH_FAILED: "Search request failed.",
  COPY_FAILED: "Unable to copy text to clipboard.",
  CLUSTER_CONTEXT_REQUIRED: "useCluster must be used within ClusterProvider",
} as const;

