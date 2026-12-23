package loadbalancer

import (
	"hash/fnv"
	"net/url"
	"sync/atomic"

	"github.com/blossam/blossam-api-gateway/internal/config"
)

// Target represents a single upstream backend target.
type Target struct {
	URL         *url.URL
	Weight      int
	ActiveConns atomic.Int64
	Healthy     atomic.Bool
}

// Pool selects healthy upstream targets for a service.
type Pool struct {
	name     string
	strategy string
	targets  []*Target
	rrIndex  atomic.Uint64
	weighted []*Target
}

// NewPool constructs a load-balanced upstream pool from a service config.
func NewPool(svc config.Service) (*Pool, error) {
	p := &Pool{
		name:     svc.Name,
		strategy: svc.LoadBalancer,
		targets:  make([]*Target, 0, len(svc.Upstreams)),
	}

	for _, up := range svc.Upstreams {
		u, err := url.Parse(up.URL)
		if err != nil {
			return nil, err
		}
		w := up.Weight
		if w <= 0 {
			w = 1
		}
		t := &Target{
			URL:    u,
			Weight: w,
		}
		t.Healthy.Store(true)
		p.targets = append(p.targets, t)
		for i := 0; i < w; i++ {
			p.weighted = append(p.weighted, t)
		}
	}

	return p, nil
}

// Targets returns all configured upstream targets in the pool.
func (p *Pool) Targets() []*Target {
	return p.targets
}

// Next returns the next healthy target according to the pool's strategy.
func (p *Pool) Next() *Target {
	return p.NextWithKey("")
}

// NextWithKey returns a sticky healthy target when stickyKey is non-empty (e.g. Socket.IO sid),
// otherwise falls back to the pool's configured load-balancing strategy.
func (p *Pool) NextWithKey(stickyKey string) *Target {
	n := len(p.targets)
	if n == 0 {
		return nil
	}

	if stickyKey != "" {
		h := fnv.New32a()
		_, _ = h.Write([]byte(stickyKey))
		idx := int(h.Sum32()) % n
		for i := 0; i < n; i++ {
			t := p.targets[(idx+i)%n]
			if t.Healthy.Load() {
				return t
			}
		}
		return nil
	}

	switch p.strategy {
	case "least_conn":
		var best *Target
		var minConns int64
		for _, t := range p.targets {
			if !t.Healthy.Load() {
				continue
			}
			c := t.ActiveConns.Load()
			if best == nil || c < minConns {
				best = t
				minConns = c
			}
		}
		return best

	case "weighted":
		wn := len(p.weighted)
		if wn == 0 {
			return nil
		}
		start := p.rrIndex.Add(1) - 1
		for i := 0; i < wn; i++ {
			t := p.weighted[(start+uint64(i))%uint64(wn)]
			if t.Healthy.Load() {
				return t
			}
		}
		return nil

	default: // round_robin
		start := p.rrIndex.Add(1) - 1
		for i := 0; i < n; i++ {
			t := p.targets[(start+uint64(i))%uint64(n)]
			if t.Healthy.Load() {
				return t
			}
		}
		return nil
	}
}
