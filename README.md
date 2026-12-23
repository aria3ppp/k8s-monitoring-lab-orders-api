# orders-api

The Go API and nginx web console behind [k8s-monitoring-lab](https://github.com/aria3ppp/k8s-monitoring-lab).
The Kubernetes manifests and Argo CD applications are in
[k8s-monitoring-lab-orders-deploy](https://github.com/aria3ppp/k8s-monitoring-lab-orders-deploy).

## Contents

| Path | Purpose |
|---|---|
| `cmd/api` | Entrypoint: config, pgx pool, Prometheus registry, graceful shutdown |
| `internal/api` | v1/v2 handlers, validation, request ID, metrics middleware |
| `internal/metrics` | Prometheus counters, latency histogram, DB pool gauges |
| `internal/store` | PostgreSQL queries through pgx (dual-write/dual-read during the v1 to v2 migration) |
| `migrations` | golang-migrate SQL migrations |
| `manual` | Batched backfill and the gated contract SQL |
| `web` | Static dispatch console (nginx) which also proxies the API |
| `.gitea/workflows/ci.yaml` | Gitea Actions: test, build/push images, open a promotion PR |

## API and operations

| Endpoint | Purpose |
|---|---|
| `GET /healthz`, `GET /readyz` | Liveness (no DB) and readiness (pings the DB) |
| `GET /metrics` | Prometheus metrics (`http_requests_total`, `http_request_duration_seconds`, `orders_created_total`, `build_info`, `db_pool_*`, Go/process collectors) |
| `GET`, `POST /api/v1/orders` | Flat v1 contract (legacy) |
| `GET`, `POST /api/v2/orders` | Nested envelope contract; registered only when the build major is >= 2 |

From 2.0.0 on, one binary serves both versions. A 1.x image returns 404 on `/api/v2`. When v2
is enabled, v1 responses carry `Deprecation`, `Sunset` and `Link` headers.

## Build and test

```bash
go test ./...
go vet ./...
make build
docker build -t localhost:32000/lab/orders-api:v1.0.0 .
```

The Dockerfile is multi-stage (`golang` builder -> `alpine` runtime, `CGO_ENABLED=0`, non-root
`USER 65532`) and includes the `migrate` binary and the `migrations/` directory.

## Delivery

A push to `main` or a `v*` tag runs tests, pushes immutable `orders-api` and `orders-web` images
to the in-cluster registry, and opens a promotion PR against the protected deploy repo. It never
pushes deploy `main` directly. Release images are tagged `vX.Y.Z-<sha>`; `main` images are
tagged `<sha>`.

Architecture and runbooks are in the root repo:
[architecture](https://github.com/aria3ppp/k8s-monitoring-lab/blob/main/docs/architecture.md),
[runbook 03 — migrations](https://github.com/aria3ppp/k8s-monitoring-lab/blob/main/docs/runbooks/03-migrations.md),
[runbook 04 — API v2](https://github.com/aria3ppp/k8s-monitoring-lab/blob/main/docs/runbooks/04-api-v2.md).
