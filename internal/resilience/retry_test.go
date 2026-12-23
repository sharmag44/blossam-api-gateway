package resilience

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIsIdempotentAndBackoff(t *testing.T) {
	getReq := httptest.NewRequest(http.MethodGet, "/items", nil)
	if !IsIdempotent(getReq, nil) {
		t.Fatal("expected GET to be idempotent")
	}

	postReq := httptest.NewRequest(http.MethodPost, "/payments", nil)
	if IsIdempotent(postReq, nil) {
		t.Fatal("expected POST without Idempotency-Key NOT to be idempotent")
	}

	postIdem := httptest.NewRequest(http.MethodPost, "/payments", nil)
	postIdem.Header.Set("Idempotency-Key", "pay-123")
	if !IsIdempotent(postIdem, nil) {
		t.Fatal("expected POST with Idempotency-Key to be idempotent")
	}

	d := Backoff(2, 100*time.Millisecond)
	if d < 0 || d > 400*time.Millisecond {
		t.Fatalf("backoff out of bounds: %v", d)
	}
}
