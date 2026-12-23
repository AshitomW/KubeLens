# KubeLens Architecture

## Layering

- **`pkg/errmsg`** — Centralized domain error message constants (Go).
- **`pkg/diagnostic`** — Public, stable, reusable diagnostic engine (models, rule registry, scope resolver, timeline builder, synthesis, overview & resource analysis). Zero dependency on HTTP, SQLite, or Cobra.
- **`internal/kubernetes`** — Kubeconfig/in-cluster client factory and actionable error classifier.
- **`internal/metrics`** — `Provider` interface, `metrics-server` adapter, `Prometheus` time-series adapter, and explicit `UnavailableProvider`.
- **`internal/collector`** — Concurrent one-shot snapshot collector (CLI) and `SharedInformerFactory` watch cache (server). Strictly excludes `Secret` objects.
- **`internal/storage`** — Pure-Go SQLite (`modernc.org/sqlite`) repository persisting events, rollout snapshots, investigations, and status transition audit history.
- **`internal/topology`** — Evidence-backed directed graph builder using only `ownerReferences`, label selectors, Ingress backends, and `spec.nodeName`.
- **`internal/api`** — REST + SSE HTTP server (`/api/v1/*`, `/healthz`, `/readyz`, `/metrics`).
- **`internal/cli`** — Terminal renderers, `DirectBackend`, `HTTPBackend`, and exit-code handling.
- **`cmd/kubelens`** — Single Cobra binary hosting both CLI commands and `kubelens serve`.
- **`web/`** — Next.js 16 + React 19 + Tailwind CSS 4 thin client consuming only `/api/v1/*` and `/api/v1/stream`.

