package resilience

import (
	"testing"
	"time"
)

func TestCircuitBreakerTransitions(t *testing.T) {
	cb := NewCircuitBreaker(2, 50*time.Millisecond)

	if cb.State() != StateClosed || !cb.Allow() {
		t.Fatalf("expected closed breaker to allow requests")
	}

	cb.RecordFailure()
	if cb.State() != StateClosed {
		t.Fatalf("expected breaker to stay closed after 1 failure")
	}

	cb.RecordFailure()
	if cb.State() != StateOpen || cb.Allow() {
		t.Fatalf("expected breaker to open after 2 failures")
	}

	time.Sleep(60 * time.Millisecond)
	if !cb.Allow() || cb.State() != StateHalfOpen {
		t.Fatalf("expected breaker to transition to half_open after recovery timeout")
	}

	cb.RecordSuccess()
	if cb.State() != StateClosed {
		t.Fatalf("expected breaker to close after success")
	}
}
