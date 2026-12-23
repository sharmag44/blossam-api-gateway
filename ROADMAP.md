# Blossam Gateway Roadmap

## v0.1 — Core Foundation (Done)
- [x] HTTP/HTTPS reverse proxy, TLS 1.2+, exact/prefix/regex routing
- [x] Round-robin, weighted, least-connections load balancing & Socket.IO sticky sessions
- [x] Atomic zero-downtime hot reload & RFC 9457 `application/problem+json` errors

## v0.2 — Security, Resilience & Observability (Done)
- [x] API key auth, `HS256`/`RS256` JWT/JWKS & RBAC scopes
- [x] Token bucket rate limiting with TTL cleanup eviction
- [x] Circuit breaker, idempotency-aware retry helper & active health probers
- [x] SSRF metadata guard, CL+TE request smuggling check & baseline WAF
- [x] Prometheus `/metrics`, W3C `traceparent` & structured JSON logs
- [x] Embedded React + Vite + Recharts live SSE console

## v0.3 — Cluster & Fleet Management (In Progress)
- [ ] Signed monotonic revisions & `If-Match` / `Idempotency-Key` Admin API
- [ ] Live Redis distributed rate limiting & PostgreSQL snapshot persistence
- [ ] Fleet gRPC `Watch`/`Report` over mTLS

## v1.0 & Later
- [ ] ACME / Let's Encrypt automatic TLS
- [ ] Full OpenTelemetry OTLP exporter & Coraza WAF integration
- [ ] Kubernetes Gateway API controller & WebAssembly plugin runtime
- [ ] External security audit & reproducible `k6` benchmark suite
