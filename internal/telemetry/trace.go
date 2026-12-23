package telemetry

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
)

// EnsureTraceparent ensures the request carries a valid W3C traceparent header
// for OpenTelemetry distributed tracing propagation.
func EnsureTraceparent(r *http.Request) string {
	if tp := r.Header.Get("traceparent"); tp != "" {
		return tp
	}
	var traceID [16]byte
	var spanID [8]byte
	_, _ = rand.Read(traceID[:])
	_, _ = rand.Read(spanID[:])
	tp := fmt.Sprintf("00-%s-%s-01", hex.EncodeToString(traceID[:]), hex.EncodeToString(spanID[:]))
	r.Header.Set("traceparent", tp)
	return tp
}
