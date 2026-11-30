export const API_ERRORS = {
  NETWORK_FAILED: "Unable to reach the KubeLens API server. Verify `kubelens serve` is running.",
  REQUEST_FAILED: "KubeLens API request failed.",
  INVALID_JSON: "Received an invalid JSON response from the KubeLens API server.",
  STREAM_DISCONNECTED: "Live update stream disconnected. Displaying the last known snapshot.",
  CLUSTER_SWITCH_FAILED: "Failed to switch Kubernetes context.",
} as const;

