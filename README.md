# Blossam Gateway

A lightweight, security-first open-source API Gateway written in **Go** with zero mandatory databases, atomic zero-downtime hot reload, built-in resilience, rate limiting, Prometheus metrics, and an embedded management console.

## Features

- **Reverse Proxy & Load Balancing**: HTTP/HTTPS (TLS 1.2+), HTTP/2 upstream pooling, `round_robin`, `weighted`, and `least_conn`
- **Flexible Routing**: Host, method, header, and `exact` / `prefix` / `regex` path matching
- **Security by Default**: Default security headers, Slowloris timeouts, body size limits, IP/CIDR allow & deny, CORS preflight handling, constant-time API key verification
- **Rate Limiting**: In-memory per-key Token Bucket with `Retry-After` on HTTP `429`
- **Resilience**: Per-service Circuit Breaker (`closed` / `open` / `half_open`) and active background HTTP health probers
- **Zero-Downtime Hot Reload**: Atomic `RuntimeSnapshot` swaps via `POST /api/v1/config/apply`
- **Observability**: Structured JSON logs (`slog`) with request IDs and Prometheus `/metrics`
- **Embedded Console**: Dark-mode web dashboard served at `http://127.0.0.1:9090/`

## Quick Start

### Run locally
```bash
go build -o bin/gateway ./cmd/gateway
./bin/gateway validate --config examples/gateway.yaml
./bin/gateway start --config examples/gateway.yaml
```

### Run with Docker Compose
```bash
docker compose up --build
```

- **Data Plane**: `http://localhost:8080`
- **Admin Console & API**: `http://127.0.0.1:9090`

## Admin API Endpoints

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/` | Embedded Gateway Console UI |
| `GET` | `/healthz` | Liveness probe |
| `GET` | `/readyz` | Readiness probe |
| `GET` | `/metrics` | Prometheus metrics |
| `GET` | `/api/v1/routes` | Active routes |
| `GET` | `/api/v1/services` | Upstream services & circuit breaker state |
| `POST` | `/api/v1/config/validate` | Dry-run validate YAML/JSON config |
| `POST` | `/api/v1/config/apply` | Validate & hot-reload config atomically |

## Tests

```bash
go test -v ./...
```

## License

Apache License 2.0
