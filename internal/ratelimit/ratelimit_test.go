package ratelimit

import (
	"testing"
	"time"
)

func TestTokenBucketCleanupEviction(t *testing.T) {
	tb := NewTokenBucket(10, time.Second, 10)
	if !tb.Allow("stale-ip").Allowed {
		t.Fatal("expected stale-ip first request allowed")
	}
	time.Sleep(40 * time.Millisecond)

	if !tb.Allow("active-ip").Allowed {
		t.Fatal("expected active-ip first request allowed")
	}

	evicted := tb.Cleanup(25 * time.Millisecond)
	if evicted != 1 {
		t.Fatalf("expected 1 evicted bucket, got %d", evicted)
	}
	if tb.Len() != 1 {
		t.Fatalf("expected 1 remaining bucket, got %d", tb.Len())
	}
}
