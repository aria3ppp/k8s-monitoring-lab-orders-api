# orders-web

A separate web tier for the orders lab. It is a static dispatch console served by nginx, and
the same nginx reverse-proxies every API route to `orders-api.orders.svc.cluster.local`.

The browser only talks to the origin of this service, so no CORS changes are needed in the Go
API and the frontend can use every version of the contract:

- `GET /healthz`, `GET /readyz`, `GET /metrics`
- `GET|POST /api/v1/orders`
- `GET|POST /api/v2/orders` (404 until a 2.x build is deployed)

Build from this directory:

```bash
docker build -t localhost:32000/lab/orders-web:dev .
```

The Kubernetes Deployment, Service, PDB, HPA and Traefik IngressRoute are in
`orders-deploy/charts/orders-web`.
