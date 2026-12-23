package loadbalancer

import (
	"testing"

	"github.com/blossam/blossam-api-gateway/internal/config"
)

func TestPoolStickySession(t *testing.T) {
	pool, err := NewPool(config.Service{
		Name:         "ws",
		LoadBalancer: "round_robin",
		Upstreams: []config.Upstream{
			{URL: "http://127.0.0.1:4001"},
			{URL: "http://127.0.0.1:4002"},
			{URL: "http://127.0.0.1:4003"},
		},
	})
	if err != nil {
		t.Fatalf("new pool: %v", err)
	}

	first := pool.NextWithKey("socket-sid-abc123")
	if first == nil {
		t.Fatal("expected non-nil target")
	}
	for i := 0; i < 10; i++ {
		got := pool.NextWithKey("socket-sid-abc123")
		if got.URL.String() != first.URL.String() {
			t.Fatalf("sticky key changed target: got %s, want %s", got.URL, first.URL)
		}
	}
}
