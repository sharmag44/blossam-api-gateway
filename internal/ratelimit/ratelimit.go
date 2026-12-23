package ratelimit

import (
	"sync"
	"time"
)

// Result represents the outcome of a rate-limit check.
type Result struct {
	Allowed    bool
	RetryAfter time.Duration
}

// TokenBucket is an in-memory per-key token bucket rate limiter.
type TokenBucket struct {
	mu      sync.Mutex
	rate    float64 // tokens per second
	burst   float64
	buckets map[string]*bucket
}

type bucket struct {
	tokens float64
	last   time.Time
}

// NewTokenBucket creates a limiter allowing `requests` per `interval` with optional `burst`.
func NewTokenBucket(requests int, interval time.Duration, burst int) *TokenBucket {
	if interval <= 0 {
		interval = time.Second
	}
	if requests <= 0 {
		requests = 1
	}
	if burst <= 0 {
		burst = requests
	}
	return &TokenBucket{
		rate:    float64(requests) / interval.Seconds(),
		burst:   float64(burst),
		buckets: make(map[string]*bucket),
	}
}

// Allow checks whether a request for `key` is permitted right now.
func (tb *TokenBucket) Allow(key string) Result {
	now := time.Now()
	tb.mu.Lock()
	defer tb.mu.Unlock()

	b, ok := tb.buckets[key]
	if !ok {
		tb.buckets[key] = &bucket{tokens: tb.burst - 1, last: now}
		return Result{Allowed: true}
	}

	elapsed := now.Sub(b.last).Seconds()
	b.last = now
	b.tokens += elapsed * tb.rate
	if b.tokens > tb.burst {
		b.tokens = tb.burst
	}

	if b.tokens >= 1 {
		b.tokens -= 1
		return Result{Allowed: true}
	}

	wait := time.Duration(((1 - b.tokens) / tb.rate) * float64(time.Second))
	return Result{Allowed: false, RetryAfter: wait}
}

// Cleanup evicts buckets that have been idle longer than maxAge and returns how many were removed.
func (tb *TokenBucket) Cleanup(maxAge time.Duration) int {
	if maxAge <= 0 {
		return 0
	}
	cutoff := time.Now().Add(-maxAge)
	tb.mu.Lock()
	defer tb.mu.Unlock()

	removed := 0
	for k, b := range tb.buckets {
		if b.last.Before(cutoff) {
			delete(tb.buckets, k)
			removed++
		}
	}
	return removed
}

// Len returns the current number of tracked keys.
func (tb *TokenBucket) Len() int {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	return len(tb.buckets)
}
