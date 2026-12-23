package telemetry

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

// Metrics holds lock-free atomic counters for Prometheus scraping.
type Metrics struct {
	RequestsTotal   atomic.Uint64
	Status2xx       atomic.Uint64
	Status4xx       atomic.Uint64
	Status5xx       atomic.Uint64
	RateLimited     atomic.Uint64
	CircuitOpen     atomic.Uint64
	TotalLatencyMS  atomic.Uint64
}

// Record increments counters for a completed request.
func (m *Metrics) Record(status int, latencyMS int64) {
	if m == nil {
		return
	}
	m.RequestsTotal.Add(1)
	if latencyMS > 0 {
		m.TotalLatencyMS.Add(uint64(latencyMS))
	}
	switch {
	case status >= 200 && status < 300:
		m.Status2xx.Add(1)
	case status == http.StatusTooManyRequests:
		m.Status4xx.Add(1)
		m.RateLimited.Add(1)
	case status >= 400 && status < 500:
		m.Status4xx.Add(1)
	case status >= 500:
		m.Status5xx.Add(1)
	}
}

// PrometheusText renders metrics in standard Prometheus text exposition format.
func (m *Metrics) PrometheusText() string {
	return fmt.Sprintf(`# HELP blossam_requests_total Total HTTP requests handled by the gateway.
# TYPE blossam_requests_total counter
blossam_requests_total %d
# HELP blossam_responses_2xx_total Total 2xx responses.
# TYPE blossam_responses_2xx_total counter
blossam_responses_2xx_total %d
# HELP blossam_responses_4xx_total Total 4xx responses.
# TYPE blossam_responses_4xx_total counter
blossam_responses_4xx_total %d
# HELP blossam_responses_5xx_total Total 5xx responses.
# TYPE blossam_responses_5xx_total counter
blossam_responses_5xx_total %d
# HELP blossam_rate_limited_total Total requests rejected with HTTP 429.
# TYPE blossam_rate_limited_total counter
blossam_rate_limited_total %d
# HELP blossam_circuit_open_total Total requests rejected due to open circuit breaker.
# TYPE blossam_circuit_open_total counter
blossam_circuit_open_total %d
# HELP blossam_request_latency_ms_sum Cumulative request latency in milliseconds.
# TYPE blossam_request_latency_ms_sum counter
blossam_request_latency_ms_sum %d
`,
		m.RequestsTotal.Load(),
		m.Status2xx.Load(),
		m.Status4xx.Load(),
		m.Status5xx.Load(),
		m.RateLimited.Load(),
		m.CircuitOpen.Load(),
		m.TotalLatencyMS.Load(),
	)
}
