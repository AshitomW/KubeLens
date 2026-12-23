# KubeLens

Open-source, read-only Kubernetes observability and root-cause investigation platform with a shared Go diagnostic engine exposed through both a **CLI** and a **Next.js Web UI**.

## Core Principles

- **Single diagnostic engine (`pkg/diagnostic`)** — CLI (direct kubeconfig or `--server`) and Web UI return identical canonical investigation reports.
- **Evidence before conclusions** — Every finding links to Kubernetes state, events, or metrics; assessments are explicitly marked as hypotheses with confidence rationale.
- **Read-only by default** — Only `get`, `list`, `watch` verbs; `Secret` resources are never fetched or exposed.
- **Honest freshness & metrics** — Missing metrics or partial RBAC failures are surfaced explicitly, never replaced with zeros or green "healthy" badges.

## Quick Start

### CLI (standalone via kubeconfig)

```bash
make build
./bin/kubelens cluster status
./bin/kubelens workloads list -n production
./bin/kubelens investigate deployment/api-service -n production
./bin/kubelens investigate deployment/api-service -n production --output json
./bin/kubelens investigate --active --fail-on critical
./bin/kubelens events -n production --reason OOMKilled
./bin/kubelens resources analyze -n production
```

Exit codes: `0` success, `1` runtime/API error, `2` invalid arguments, `3` `--fail-on` threshold met.

### Server + Web UI

```bash
# Start API + informer watch cache + SQLite retention store
./bin/kubelens serve --addr :8080 --db ~/.kubelens/kubelens.db

# Start Web UI (in another terminal)
cd web && npm ci --ignore-scripts && npm run dev
```

Open `http://localhost:3000`.

### Docker Compose

```bash
docker compose -f deployments/docker-compose.yml up --build
```

## Development & Verification

```bash
go mod verify
go vet ./...
go test -race ./...
cd web && npm audit --audit-level=moderate && npm run lint && npx tsc --noEmit && npm test && npm run build
```

## License

Apache License 2.0 — see [LICENSE](LICENSE).

