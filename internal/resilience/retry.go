package resilience

import (
	"math/rand"
	"net/http"
	"strings"
	"time"
)

// DefaultRetryMethods are safe idempotent HTTP methods eligible for automatic retries.
var DefaultRetryMethods = []string{http.MethodGet, http.MethodHead, http.MethodOptions}

// IsIdempotent reports whether the request may be safely retried.
// Non-idempotent methods are only allowed if an explicit Idempotency-Key header is present.
func IsIdempotent(r *http.Request, allowedMethods []string) bool {
	if r.Header.Get("Idempotency-Key") != "" {
		return true
	}
	methods := allowedMethods
	if len(methods) == 0 {
		methods = DefaultRetryMethods
	}
	for _, m := range methods {
		if strings.EqualFold(r.Method, m) {
			return true
		}
	}
	return false
}

// Backoff computes exponential backoff with full jitter for the given 0-indexed attempt.
func Backoff(attempt int, base time.Duration) time.Duration {
	if base <= 0 {
		base = 100 * time.Millisecond
	}
	if attempt < 0 {
		attempt = 0
	}
	maxDelay := base * time.Duration(1<<uint(attempt))
	const capDelay = 5 * time.Second
	if maxDelay > capDelay {
		maxDelay = capDelay
	}
	return time.Duration(rand.Int63n(int64(maxDelay) + 1))
}
