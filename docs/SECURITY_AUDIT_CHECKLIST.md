# Security Audit & Load Testing Checklist

## 1. Automated Security Checks
- [ ] Run `govulncheck ./...` to verify zero known CVEs in dependencies.
- [ ] Run `gosec ./...` for static security analysis.
- [ ] Run `go test -race ./...` to verify zero data races.
- [ ] Run fuzzing: `go test -fuzz=FuzzParseConfig -fuzztime=5m ./internal/config`.

## 2. OWASP API Security Top 10 Verification
- [ ] Confirm Admin API (`:9090`) is bound to loopback or protected by mTLS/auth in production.
- [ ] Verify TLS 1.2/1.3 cipher suites and HSTS headers at edge.
- [ ] Confirm `Authorization`, `Cookie`, and `X-Api-Key` headers are redacted in logs.
- [ ] Test SSRF metadata block (`169.254.169.254`), CL+TE framing rejection, and WAF signatures.

## 3. Sustained Load Test (`k6`)
```bash
k6 run -e TARGET_URL=https://api.example.com/api/users benchmarks/k6_baseline.js
```
Target baseline:
- Throughput: `10,000+ req/s` (hardware dependent)
- Added proxy P95 latency: `< 5 ms`
- Error rate: `< 0.1%`
- Memory usage: stable over 1-hour soak test (rate-limiter TTL eviction active)
