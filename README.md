# Blossam Gateway

**Blossam Gateway** is a lightweight, security-first open-source API Gateway written in **Go**. It acts as a single entry point for monolithic applications, microservices, and real-time services—with **zero mandatory databases**, **atomic zero-downtime hot reload**, **built-in resilience**, **rate limiting**, **Prometheus metrics**, and an **embedded management console**.

---

## Key Features

- **High-Performance Reverse Proxy**: HTTP/HTTPS (TLS 1.2+), HTTP/2 upstream connection pooling, `X-Forwarded-*` and `X-Request-Id` propagation.
- **Load Balancing**: `round_robin`, `weighted`, and `least_conn` strategies with atomic health and active-connection tracking.
- **Flexible Routing**: Host, HTTP method, header, and `exact` / `prefix` / `regex` path matching (evaluated in priority order: exact → longest prefix → regex).
- **Security by Default**:
  - Default response headers (`X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`)
  - Slowloris header timeouts (`read_header_timeout`), idle timeouts, and request body size limits (`max_body_bytes`)
  - IP/CIDR allow & deny filtering
  - CORS handling including preflight `OPTIONS` responses
  - Constant-time API key authentication (`crypto/subtle`)
  - Admin API bound to `127.0.0.1:9090` by default
- **Rate Limiting**: In-memory per-key Token Bucket returning HTTP `429` with `Retry-After`.
- **Resilience Engine**: Per-service Circuit Breaker (`closed` → `open` → `half_open`) returning HTTP `503` with `X-Blossam-CB-State: open` when tripped, plus active background HTTP health probers.
- **Zero-Downtime Hot Reload**: Atomic `atomic.Pointer[RuntimeSnapshot]` swaps via `POST /api/v1/config/apply`. Invalid configs are rejected without touching live traffic.
- **Observability**: Structured JSON logs (`log/slog`) with request IDs and a zero-dependency Prometheus `/metrics` endpoint.
- **Embedded Management Console**: Dark-mode web UI served directly from the binary at `http://127.0.0.1:9090/`.

---

## Architecture

```text
Client (HTTP / HTTPS)
        │
        ▼
┌────────────────────────────────────────────────────────┐
│                 Data Plane (:8080)                     │
│  Security Headers → Body Limit → Router → IP Filter    │
│  → CORS → API Key → Rate Limit → Circuit Breaker       │
│  → Load Balancer → Reverse Proxy                       │
│         ▲                                              │
│         │ atomic.Pointer[RuntimeSnapshot]              │
└─────────┼──────────────────────────────────────────────┘
          │ Validate & Hot Reload
┌─────────┴──────────────────────────────────────────────┐
│            Control Plane / Admin API (127.0.0.1:9090)  │
│  Embedded Console (/) · /healthz · /readyz · /metrics  │
│  /api/v1/routes · /api/v1/services · /api/v1/config/*  │
└────────────────────────────────────────────────────────┘
```

---

## Quick Start

### 1. Run Locally (Go)

```bash
# Build binary
go build -o bin/gateway ./cmd/gateway

# Generate a starter config (optional)
./bin/gateway init --out gateway.yaml

# Validate configuration
./bin/gateway validate --config examples/gateway.yaml

# Start gateway + embedded console
./bin/gateway start --config examples/gateway.yaml
```

### 2. Run with Docker Compose

```bash
docker compose up --build
```

- **Data Plane**: `http://localhost:8080`
- **Admin Console & API**: `http://127.0.0.1:9090`

---

## Configuration Reference (`gateway.yaml`)

```yaml
version: "1"

server:
  listen: ":8080"
  read_header_timeout: "5s"
  idle_timeout: "60s"
  max_body_bytes: 10485760   # 10 MB
  shutdown_timeout: "30s"
  # Optional TLS 1.2/1.3
  # tls:
  #   cert_file: "/path/to/cert.pem"
  #   key_file: "/path/to/key.pem"

admin:
  enabled: true
  listen: "127.0.0.1:9090"

services:
  - name: user-service
    load_balancer: round_robin   # round_robin | weighted | least_conn
    upstreams:
      - url: "http://127.0.0.1:3001"
        weight: 1
      - url: "http://127.0.0.1:3002"
        weight: 2
    health_check:
      path: "/health"
      interval: "10s"
    circuit_breaker:
      failure_threshold: 5
      recovery_timeout: "30s"

routes:
  - name: users
    host: "api.example.com"      # optional
    path: "/api/users"
    match: prefix                # exact | prefix | regex
    methods: ["GET", "POST"]     # optional
    service: user-service
    plugins:
      api_key:
        header: "X-Api-Key"
        keys:
          - "your-secret-key"
      cors:
        origins:
          - "https://app.example.com"
      ip_filter:
        allow:
          - "127.0.0.1/32"
        deny: []
      rate_limit:
        requests: 100
        interval: "1s"
        burst: 20

logging:
  level: info                    # debug | info | warn | error
  redact_headers:
    - Authorization
    - Cookie
    - Set-Cookie
    - X-Api-Key
```

---

## Admin API & Observability

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/` | Embedded Gateway Console UI |
| `GET` | `/healthz` | Liveness probe (`200 OK`) |
| `GET` | `/readyz` | Readiness probe (`200` when snapshot loaded, else `503`) |
| `GET` | `/metrics` | Prometheus text exposition format |
| `GET` | `/api/v1/routes` | List active compiled routes |
| `GET` | `/api/v1/services` | List services, upstream counts, and circuit breaker states |
| `POST` | `/api/v1/config/validate` | Dry-run parse & validate YAML/JSON config |
| `POST` | `/api/v1/config/apply` | Validate & atomically hot-reload configuration |

### Exposed Prometheus Metrics
- `blossam_requests_total`
- `blossam_responses_2xx_total`
- `blossam_responses_4xx_total`
- `blossam_responses_5xx_total`
- `blossam_rate_limited_total`
- `blossam_circuit_open_total`
- `blossam_request_latency_ms_sum`

---

## Project Structure

```text
blossam-api-gateway/
├── cmd/gateway/              # CLI entrypoint (init, validate, start)
├── internal/
│   ├── admin/                # Admin API & embedded web console (index.html)
│   ├── authentication/       # API key auth middleware
│   ├── config/               # YAML/JSON loader, defaults & validator
│   ├── healthcheck/          # Active background HTTP health probers
│   ├── loadbalancer/         # Round-robin, weighted & least-conn pools
│   ├── proxy/                # Pooled ReverseProxy wrapper
│   ├── ratelimit/            # In-memory Token Bucket limiter
│   ├── resilience/           # Circuit breaker state machine
│   ├── router/               # Exact / prefix / regex route matcher
│   ├── security/             # Security headers, IP/CIDR filter & CORS
│   ├── server/               # Data-plane server & atomic RuntimeSnapshot
│   └── telemetry/            # Structured JSON logger & Prometheus metrics
├── examples/gateway.yaml     # Sample configuration
├── Dockerfile                # Multi-stage non-root static build
└── docker-compose.yml        # Local containerized deployment
```

---

## Testing

```bash
go test -v ./...
```

---

## Roadmap

- [x] Core reverse proxy, routing, load balancing & TLS 1.2+
- [x] Security headers, IP/CIDR filtering, CORS, API key auth, `HS256`/`RS256` JWT/JWKS & RBAC scopes
- [x] Admin API Bearer token auth (`admin.token` / `BLOSSAM_ADMIN_TOKEN`), RFC 9457 `application/problem+json` errors
- [x] SSRF metadata guard, CL+TE request smuggling rejection & baseline WAF inspection
- [x] Token Bucket rate limiting with TTL cleanup eviction
- [x] Circuit breaker, idempotency-aware retry helper & active HTTP health probers
- [x] WebSocket & Socket.IO sticky session hashing (`?sid=` / `io` cookie)
- [x] Zero-downtime hot reload, monotonic snapshot revisions with SHA-256 digests & rollback
- [x] Prometheus `/metrics`, W3C `traceparent`, `gateway doctor` CLI & embedded React + Vite + Recharts live SSE console
- [x] Docker Compose, GitHub Actions CI, fuzz target, `k6` baseline & governance docs
- [ ] Live Redis distributed rate limiting & PostgreSQL snapshot persistence
- [ ] Fleet gRPC `Watch`/`Report` over mTLS
- [ ] ACME / Let's Encrypt automatic TLS, full OTLP exporter & Coraza WAF
- [ ] Kubernetes Gateway API controller & WebAssembly plugin runtime

---

## License

Licensed under the [Apache License 2.0](https://www.apache.org/licenses/LICENSE-2.0).
