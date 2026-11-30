export function formatBytes(bytes?: number): string {
  if (!bytes || bytes <= 0) return "0";
  const mib = 1024 * 1024;
  const gib = 1024 * mib;
  if (bytes >= gib) return `${(bytes / gib).toFixed(2)} GiB`;
  return `${Math.round(bytes / mib)} MiB`;
}

export function formatCPU(milli?: number): string {
  if (!milli || milli <= 0) return "0";
  if (milli >= 1000) return `${(milli / 1000).toFixed(2)} cores`;
  return `${milli}m`;
}

export function formatRelativeTime(iso?: string): string {
  if (!iso) return "unknown";
  const t = new Date(iso).getTime();
  if (Number.isNaN(t)) return "unknown";
  const diffSec = Math.max(0, Math.floor((Date.now() - t) / 1000));
  if (diffSec < 60) return `${diffSec}s ago`;
  const diffMin = Math.floor(diffSec / 60);
  if (diffMin < 60) return `${diffMin}m ago`;
  const diffHr = Math.floor(diffMin / 60);
  if (diffHr < 24) return `${diffHr}h ago`;
  return `${Math.floor(diffHr / 24)}d ago`;
}

export function formatShortAge(iso?: string): string {
  if (!iso) return "-";
  const t = new Date(iso).getTime();
  if (Number.isNaN(t)) return "-";
  const diffSec = Math.max(0, Math.floor((Date.now() - t) / 1000));
  if (diffSec < 60) return `${diffSec}s`;
  const diffMin = Math.floor(diffSec / 60);
  if (diffMin < 60) return `${diffMin}m`;
  const diffHr = Math.floor(diffMin / 60);
  if (diffHr < 24) return `${diffHr}h`;
  return `${Math.floor(diffHr / 24)}d`;
}

export function formatTimeClock(iso?: string): string {
  if (!iso) return "--:--:--";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "--:--:--";
  return d.toLocaleTimeString([], { hour12: false, hour: "2-digit", minute: "2-digit", second: "2-digit" });
}

export function resourceHref(kind: string, name: string, namespace?: string): string {
  const norm = kind.toLowerCase();
  if (norm === "node") return `/infrastructure/nodes/${encodeURIComponent(name)}`;
  if (namespace) {
    return `/workloads/${encodeURIComponent(namespace)}/${encodeURIComponent(kind)}/${encodeURIComponent(name)}`;
  }
  return "/workloads";
}

export function cliInvestigateCmd(kind: string, name: string, namespace?: string): string {
  const nsFlag = namespace ? ` -n ${namespace}` : "";
  return `kubelens investigate ${kind.toLowerCase()}/${name}${nsFlag}`;
}

