package server

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/blossam/blossam-api-gateway/internal/config"
)

func TestGatewayProxyAndRouting(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Request-Id") == "" {
			t.Error("expected X-Request-Id to be forwarded")
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok:" + r.URL.Path))
	}))
	defer backend.Close()

	cfg := &config.Config{
		Version: "1",
		Services: []config.Service{
			{
				Name:         "api",
				LoadBalancer: "round_robin",
				Upstreams:    []config.Upstream{{URL: backend.URL}},
			},
		},
		Routes: []config.Route{
			{
				Name:    "api-route",
				Path:    "/api",
				Match:   "prefix",
				Service: "api",
			},
		},
	}
	config.ApplyDefaults(cfg)
	if err := config.Validate(cfg); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}

	snap, err := CompileSnapshot(cfg)
	if err != nil {
		t.Fatalf("compile snapshot: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	gw := NewGateway(snap, logger)

	// Matched route
	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "ok:/api/users" {
		t.Fatalf("unexpected body %q", rec.Body.String())
	}

	// Unmatched route
	req404 := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	rec404 := httptest.NewRecorder()
	gw.ServeHTTP(rec404, req404)
	if rec404.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec404.Code)
	}
}

func TestPhase2SecurityMiddleware(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("secured"))
	}))
	defer backend.Close()

	cfg := &config.Config{
		Version: "1",
		Services: []config.Service{
			{
				Name:         "api",
				LoadBalancer: "round_robin",
				Upstreams:    []config.Upstream{{URL: backend.URL}},
			},
		},
		Routes: []config.Route{
			{
				Name:    "secure",
				Path:    "/secure",
				Match:   "prefix",
				Service: "api",
				Plugins: config.PluginCfg{
					APIKey: &config.APIKeyCfg{
						Keys: []string{"secret-123"},
					},
					RateLimit: &config.RateLimitCfg{
						Requests: 1,
						Interval: "1m",
						Burst:    1,
					},
					CORS: &config.CORSCfg{
						Origins: []string{"https://app.example.com"},
					},
				},
			},
		},
	}
	config.ApplyDefaults(cfg)
	snap, err := CompileSnapshot(cfg)
	if err != nil {
		t.Fatalf("compile snapshot: %v", err)
	}
	gw := NewGateway(snap, slog.New(slog.NewTextHandler(io.Discard, nil)))

	// 1. CORS preflight
	optReq := httptest.NewRequest(http.MethodOptions, "/secure/data", nil)
	optReq.Header.Set("Origin", "https://app.example.com")
	optRec := httptest.NewRecorder()
	gw.ServeHTTP(optRec, optReq)
	if optRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 for CORS preflight, got %d", optRec.Code)
	}
	if optRec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("expected security header X-Content-Type-Options: nosniff")
	}

	// 2. Missing API key -> 401
	unauthReq := httptest.NewRequest(http.MethodGet, "/secure/data", nil)
	unauthRec := httptest.NewRecorder()
	gw.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", unauthRec.Code)
	}

	// 3. Valid API key -> 200
	okReq := httptest.NewRequest(http.MethodGet, "/secure/data", nil)
	okReq.Header.Set("X-Api-Key", "secret-123")
	okRec := httptest.NewRecorder()
	gw.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", okRec.Code)
	}

	// 4. Second request exceeds rate limit -> 429
	rlReq := httptest.NewRequest(http.MethodGet, "/secure/data", nil)
	rlReq.Header.Set("X-Api-Key", "secret-123")
	rlRec := httptest.NewRecorder()
	gw.ServeHTTP(rlRec, rlReq)
	if rlRec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", rlRec.Code)
	}
}
