package server

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/blossam/blossam-api-gateway/internal/authentication"
	"github.com/blossam/blossam-api-gateway/internal/config"
	"github.com/blossam/blossam-api-gateway/internal/healthcheck"
	"github.com/blossam/blossam-api-gateway/internal/loadbalancer"
	"github.com/blossam/blossam-api-gateway/internal/proxy"
	"github.com/blossam/blossam-api-gateway/internal/ratelimit"
	"github.com/blossam/blossam-api-gateway/internal/resilience"
	"github.com/blossam/blossam-api-gateway/internal/router"
	"github.com/blossam/blossam-api-gateway/internal/security"
	"github.com/blossam/blossam-api-gateway/internal/telemetry"
)

// RoutePlugins holds pre-compiled middleware instances for a single route.
type RoutePlugins struct {
	APIKey    *authentication.APIKeyAuth
	JWT       *authentication.JWTAuth
	IPFilter  *security.IPFilter
	CORS      *config.CORSCfg
	RateLimit *ratelimit.TokenBucket
}

// RuntimeSnapshot is an immutable compiled view of the active configuration.
type RuntimeSnapshot struct {
	Config    *config.Config
	Router    *router.Router
	Pools     map[string]*loadbalancer.Pool
	Breakers  map[string]*resilience.CircuitBreaker
	Plugins   map[string]*RoutePlugins
	Transport *http.Transport
	cancel    context.CancelFunc
}

// Close stops background health probers and rate-limiter cleanup goroutines for this snapshot.
func (s *RuntimeSnapshot) Close() {
	if s != nil && s.cancel != nil {
		s.cancel()
	}
}

// CompileSnapshot validates and builds a RuntimeSnapshot from a Config.
func CompileSnapshot(cfg *config.Config) (*RuntimeSnapshot, error) {
	ctx, cancel := context.WithCancel(context.Background())

	r, err := router.New(cfg.Routes)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("compile router: %w", err)
	}

	pools := make(map[string]*loadbalancer.Pool, len(cfg.Services))
	breakers := make(map[string]*resilience.CircuitBreaker, len(cfg.Services))
	for _, svc := range cfg.Services {
		pool, err := loadbalancer.NewPool(svc)
		if err != nil {
			cancel()
			return nil, fmt.Errorf("compile service %q: %w", svc.Name, err)
		}
		pools[svc.Name] = pool
		if svc.HealthCheck != nil && svc.HealthCheck.Path != "" {
			interval := config.ParsedDuration(svc.HealthCheck.Interval, 10*time.Second)
			for _, t := range pool.Targets() {
				healthcheck.StartProber(ctx, t, svc.HealthCheck.Path, interval)
			}
		}
		if svc.CircuitBreaker != nil {
			recovery := config.ParsedDuration(svc.CircuitBreaker.RecoveryTimeout, 30*time.Second)
			breakers[svc.Name] = resilience.NewCircuitBreaker(svc.CircuitBreaker.FailureThreshold, recovery)
		}
	}

	plugins := make(map[string]*RoutePlugins, len(cfg.Routes))
	for _, rt := range cfg.Routes {
		rp := &RoutePlugins{
			APIKey: authentication.NewAPIKeyAuth(rt.Plugins.APIKey),
			JWT:    authentication.NewJWTAuth(rt.Plugins.JWT),
			CORS:   rt.Plugins.CORS,
		}
		if rt.Plugins.IPFilter != nil {
			f, err := security.NewIPFilter(rt.Plugins.IPFilter)
			if err != nil {
				cancel()
				return nil, fmt.Errorf("route %q ip_filter: %w", rt.Name, err)
			}
			rp.IPFilter = f
		}
		if rt.Plugins.RateLimit != nil {
			interval := config.ParsedDuration(rt.Plugins.RateLimit.Interval, time.Second)
			tb := ratelimit.NewTokenBucket(rt.Plugins.RateLimit.Requests, interval, rt.Plugins.RateLimit.Burst)
			rp.RateLimit = tb
			go func(limiter *ratelimit.TokenBucket, maxAge time.Duration) {
				ticker := time.NewTicker(time.Minute)
				defer ticker.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
						limiter.Cleanup(maxAge)
					}
				}
			}(tb, 5*interval)
		}
		plugins[rt.Name] = rp
	}

	return &RuntimeSnapshot{
		Config:    cfg,
		Router:    r,
		Pools:     pools,
		Breakers:  breakers,
		Plugins:   plugins,
		Transport: proxy.NewTransport(),
		cancel:    cancel,
	}, nil
}

// Gateway is the core HTTP data-plane server supporting atomic config reloads.
type Gateway struct {
	snapshot atomic.Pointer[RuntimeSnapshot]
	history  *snapshotHistory
	logger   *slog.Logger
	metrics  *telemetry.Metrics
}

// NewGateway creates a new Gateway loaded with an initial snapshot.
func NewGateway(initial *RuntimeSnapshot, logger *slog.Logger) *Gateway {
	g := &Gateway{
		history: newSnapshotHistory(20),
		logger:  logger,
		metrics: &telemetry.Metrics{},
	}
	g.snapshot.Store(initial)
	return g
}

// MetricsText returns Prometheus exposition text for the Admin API.
func (g *Gateway) MetricsText() string {
	return g.metrics.PrometheusText()
}

// Reload atomically swaps in a newly compiled snapshot and closes the previous one.
func (g *Gateway) Reload(next *RuntimeSnapshot) {
	prev := g.snapshot.Swap(next)
	prev.Close()
}

// ValidateConfig parses and compiles raw YAML/JSON config without applying it.
func (g *Gateway) ValidateConfig(data []byte) error {
	cfg, err := config.Parse(data, ".yaml")
	if err != nil {
		return err
	}
	_, err = CompileSnapshot(cfg)
	return err
}

// ApplyConfig parses, validates, compiles, and atomically swaps in a new configuration.
func (g *Gateway) ApplyConfig(data []byte) error {
	cfg, err := config.Parse(data, ".yaml")
	if err != nil {
		return err
	}
	snap, err := CompileSnapshot(cfg)
	if err != nil {
		return err
	}
	g.Reload(snap)
	g.history.record(data, len(cfg.Services), len(cfg.Routes))
	g.logger.Info("configuration reloaded", "services", len(cfg.Services), "routes", len(cfg.Routes))
	return nil
}

// ConfigHistory returns recorded configuration snapshot metadata.
func (g *Gateway) ConfigHistory() any {
	return g.history.list()
}

// RollbackConfig restores the previous snapshot or a specific snapshot ID.
func (g *Gateway) RollbackConfig(id string) error {
	raw, ok := g.history.find(id)
	if !ok {
		return fmt.Errorf("snapshot %q not found", id)
	}
	return g.ApplyConfig(raw)
}

// Ready reports whether the gateway has a valid compiled snapshot loaded.
func (g *Gateway) Ready() bool {
	return g.snapshot.Load() != nil
}

// RoutesSummary returns a read-only summary of active routes for the Admin API.
func (g *Gateway) RoutesSummary() any {
	snap := g.snapshot.Load()
	if snap == nil {
		return []any{}
	}
	return snap.Config.Routes
}

// ServicesSummary returns a read-only summary of active services and breaker states.
func (g *Gateway) ServicesSummary() any {
	snap := g.snapshot.Load()
	if snap == nil {
		return []any{}
	}
	type serviceStatus struct {
		Name           string `json:"name"`
		LoadBalancer   string `json:"load_balancer"`
		CircuitBreaker string `json:"circuit_breaker"`
		Upstreams      int    `json:"upstreams"`
	}
	out := make([]serviceStatus, 0, len(snap.Config.Services))
	for _, svc := range snap.Config.Services {
		cbState := string(resilience.StateClosed)
		if cb := snap.Breakers[svc.Name]; cb != nil {
			cbState = string(cb.State())
		}
		out = append(out, serviceStatus{
			Name:           svc.Name,
			LoadBalancer:   svc.LoadBalancer,
			CircuitBreaker: cbState,
			Upstreams:      len(svc.Upstreams),
		})
	}
	return out
}

// ServeHTTP executes the core Phase 1 request pipeline.
func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	snap := g.snapshot.Load()
	if snap == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "no_snapshot", "gateway has no active configuration")
		return
	}

	reqID := r.Header.Get("X-Request-Id")
	if reqID == "" {
		reqID = generateRequestID()
	}
	w.Header().Set("X-Request-Id", reqID)
	telemetry.EnsureTraceparent(r)
	security.ApplySecurityHeaders(w)

	if security.HasAmbiguousFraming(r) {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "ambiguous Content-Length and Transfer-Encoding headers")
		g.logRequest(reqID, r, http.StatusBadRequest, start, "", "")
		return
	}
	if blocked, rule := security.CheckWAF(r); blocked {
		g.logger.Warn("waf blocked request", "request_id", reqID, "rule", rule, "path", r.URL.Path)
		writeJSONError(w, http.StatusForbidden, "waf_blocked", "request blocked by security rule")
		g.logRequest(reqID, r, http.StatusForbidden, start, "", "")
		return
	}

	// Enforce maximum request body size.
	r.Body = http.MaxBytesReader(w, r.Body, snap.Config.Server.MaxBodyBytes)

	// Match route.
	rt, ok := snap.Router.Match(r)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "route_not_found", "no route matched this request")
		g.logRequest(reqID, r, http.StatusNotFound, start, "", "")
		return
	}

	// Execute route security & traffic plugins.
	if rp := snap.Plugins[rt.Name]; rp != nil {
		if !rp.IPFilter.Allowed(r.RemoteAddr) {
			writeJSONError(w, http.StatusForbidden, "ip_forbidden", "client IP is not allowed")
			g.logRequest(reqID, r, http.StatusForbidden, start, rt.Name, "")
			return
		}
		if security.HandleCORS(w, r, rp.CORS) {
			g.logRequest(reqID, r, http.StatusNoContent, start, rt.Name, "")
			return
		}
		if !rp.APIKey.Verify(r) {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "invalid or missing API key")
			g.logRequest(reqID, r, http.StatusUnauthorized, start, rt.Name, "")
			return
		}
		if rp.JWT != nil {
			if _, err := rp.JWT.Verify(r); err != nil {
				status := http.StatusUnauthorized
				if err == authentication.ErrMissingScope {
					status = http.StatusForbidden
				}
				writeJSONError(w, status, "jwt_error", err.Error())
				g.logRequest(reqID, r, status, start, rt.Name, "")
				return
			}
		}
		if rp.RateLimit != nil {
			res := rp.RateLimit.Allow(r.RemoteAddr)
			if !res.Allowed {
				secs := int(res.RetryAfter.Seconds()) + 1
				w.Header().Set("Retry-After", strconv.Itoa(secs))
				writeJSONError(w, http.StatusTooManyRequests, "rate_limited", "too many requests")
				g.logRequest(reqID, r, http.StatusTooManyRequests, start, rt.Name, "")
				return
			}
		}
	}

	// Select upstream target (sticky for Socket.IO sid query param or io cookie).
	pool, ok := snap.Pools[rt.Service]
	if !ok {
		writeJSONError(w, http.StatusBadGateway, "service_unavailable", "target service not found")
		g.logRequest(reqID, r, http.StatusBadGateway, start, rt.Name, "")
		return
	}
	stickyKey := r.URL.Query().Get("sid")
	if stickyKey == "" {
		if c, err := r.Cookie("io"); err == nil {
			stickyKey = c.Value
		}
	}
	target := pool.NextWithKey(stickyKey)
	if target == nil {
		writeJSONError(w, http.StatusBadGateway, "no_healthy_upstream", "no healthy upstream available")
		g.logRequest(reqID, r, http.StatusBadGateway, start, rt.Name, "")
		return
	}

	// Check circuit breaker before forwarding.
	cb := snap.Breakers[rt.Service]
	if !cb.Allow() {
		g.metrics.CircuitOpen.Add(1)
		w.Header().Set("X-Blossam-CB-State", string(resilience.StateOpen))
		writeJSONError(w, http.StatusServiceUnavailable, "circuit_open", "service circuit breaker is open")
		g.logRequest(reqID, r, http.StatusServiceUnavailable, start, rt.Name, "")
		return
	}

	target.ActiveConns.Add(1)
	defer target.ActiveConns.Add(-1)

	sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
	proxy.Forward(sw, r, target.URL, snap.Transport, reqID)

	if sw.status >= http.StatusInternalServerError {
		cb.RecordFailure()
	} else {
		cb.RecordSuccess()
	}

	g.logRequest(reqID, r, sw.status, start, rt.Name, target.URL.String())
}

// ListenAndServe starts the HTTP server and blocks until ctx is cancelled.
func (g *Gateway) ListenAndServe(ctx context.Context) error {
	snap := g.snapshot.Load()
	cfg := snap.Config.Server

	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           g,
		ReadHeaderTimeout: config.ParsedDuration(cfg.ReadHeaderTimeout, 5*time.Second),
		IdleTimeout:       config.ParsedDuration(cfg.IdleTimeout, 60*time.Second),
		MaxHeaderBytes:    1 << 20, // 1 MB
	}

	errCh := make(chan error, 1)
	go func() {
		if cfg.TLS != nil && cfg.TLS.CertFile != "" && cfg.TLS.KeyFile != "" {
			srv.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
			g.logger.Info("gateway listening (TLS)", "addr", cfg.Listen)
			if err := srv.ListenAndServeTLS(cfg.TLS.CertFile, cfg.TLS.KeyFile); err != nil && err != http.ErrServerClosed {
				errCh <- err
			}
		} else {
			g.logger.Info("gateway listening", "addr", cfg.Listen)
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				errCh <- err
			}
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownTimeout := config.ParsedDuration(cfg.ShutdownTimeout, 30*time.Second)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		g.logger.Info("shutting down gateway", "timeout", shutdownTimeout.String())
		return srv.Shutdown(shutdownCtx)
	}
}

func (g *Gateway) logRequest(reqID string, r *http.Request, status int, start time.Time, route, upstream string) {
	latencyMS := time.Since(start).Milliseconds()
	g.metrics.Record(status, latencyMS)
	g.logger.Info("request",
		"request_id", reqID,
		"method", r.Method,
		"path", r.URL.Path,
		"status", status,
		"latency_ms", latencyMS,
		"route", route,
		"upstream", upstream,
		"client_ip", r.RemoteAddr,
	)
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func writeJSONError(w http.ResponseWriter, status int, code, msg string) {
	reqID := w.Header().Get("X-Request-Id")
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, `{"type":"urn:blossam:%s","title":%q,"status":%d,"request_id":%q}`, code, msg, status, reqID)
}

func generateRequestID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}
