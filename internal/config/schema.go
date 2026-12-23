package config

import "time"

// Config is the top-level declarative configuration for Blossam Gateway.
type Config struct {
	Version  string     `yaml:"version" json:"version"`
	Server   ServerCfg  `yaml:"server" json:"server"`
	Admin    AdminCfg   `yaml:"admin" json:"admin"`
	Cluster  ClusterCfg `yaml:"cluster,omitempty" json:"cluster,omitempty"`
	Services []Service  `yaml:"services" json:"services"`
	Routes   []Route    `yaml:"routes" json:"routes"`
	Logging  LogCfg     `yaml:"logging" json:"logging"`
}

// ClusterCfg configures optional external stores for multi-node deployments.
type ClusterCfg struct {
	RedisURL    string `yaml:"redis_url,omitempty" json:"redis_url,omitempty"`
	PostgresDSN string `yaml:"postgres_dsn,omitempty" json:"postgres_dsn,omitempty"`
}

// ServerCfg controls the public data-plane listener and HTTP protections.
type ServerCfg struct {
	Listen            string  `yaml:"listen" json:"listen"`
	ReadHeaderTimeout string  `yaml:"read_header_timeout" json:"read_header_timeout"`
	IdleTimeout       string  `yaml:"idle_timeout" json:"idle_timeout"`
	MaxBodyBytes      int64   `yaml:"max_body_bytes" json:"max_body_bytes"`
	ShutdownTimeout   string  `yaml:"shutdown_timeout" json:"shutdown_timeout"`
	TLS               *TLSCfg `yaml:"tls,omitempty" json:"tls,omitempty"`
}

// TLSCfg configures TLS 1.2/1.3 termination on the data-plane listener.
type TLSCfg struct {
	CertFile string `yaml:"cert_file" json:"cert_file"`
	KeyFile  string `yaml:"key_file" json:"key_file"`
}

// AdminCfg controls the private control-plane admin listener.
type AdminCfg struct {
	Listen  string `yaml:"listen" json:"listen"`
	Enabled bool   `yaml:"enabled" json:"enabled"`
	Token   string `yaml:"token,omitempty" json:"token,omitempty"` // optional Bearer token (or BLOSSAM_ADMIN_TOKEN env)
}

// Service defines a logical backend with one or more upstream targets.
type Service struct {
	Name           string             `yaml:"name" json:"name"`
	Upstreams      []Upstream         `yaml:"upstreams" json:"upstreams"`
	LoadBalancer   string             `yaml:"load_balancer" json:"load_balancer"`
	HealthCheck    *HealthCheck       `yaml:"health_check,omitempty" json:"health_check,omitempty"`
	CircuitBreaker *CircuitBreakerCfg `yaml:"circuit_breaker,omitempty" json:"circuit_breaker,omitempty"`
	Retry          *RetryCfg          `yaml:"retry,omitempty" json:"retry,omitempty"`
}

// RetryCfg configures idempotency-aware retries with exponential backoff and jitter.
type RetryCfg struct {
	Attempts int      `yaml:"attempts" json:"attempts"`
	Backoff  string   `yaml:"backoff,omitempty" json:"backoff,omitempty"` // e.g. "100ms"
	Methods  []string `yaml:"methods,omitempty" json:"methods,omitempty"` // default: GET, HEAD, OPTIONS
}

// CircuitBreakerCfg configures failure isolation for a service.
type CircuitBreakerCfg struct {
	FailureThreshold int    `yaml:"failure_threshold" json:"failure_threshold"`
	RecoveryTimeout  string `yaml:"recovery_timeout" json:"recovery_timeout"` // e.g. "30s"
}

// Upstream represents a single backend server URL and optional weight.
type Upstream struct {
	URL    string `yaml:"url" json:"url"`
	Weight int    `yaml:"weight,omitempty" json:"weight,omitempty"`
}

// HealthCheck configures active health probing for a service.
type HealthCheck struct {
	Path     string `yaml:"path" json:"path"`
	Interval string `yaml:"interval" json:"interval"`
}

// Route maps incoming HTTP requests to a target service.
type Route struct {
	Name    string            `yaml:"name" json:"name"`
	Host    string            `yaml:"host,omitempty" json:"host,omitempty"`
	Path    string            `yaml:"path" json:"path"`
	Match   string            `yaml:"match" json:"match"` // exact | prefix | regex
	Methods []string          `yaml:"methods,omitempty" json:"methods,omitempty"`
	Headers map[string]string `yaml:"headers,omitempty" json:"headers,omitempty"`
	Service string            `yaml:"service" json:"service"`
	Plugins PluginCfg         `yaml:"plugins,omitempty" json:"plugins,omitempty"`
}

// PluginCfg holds per-route security, auth, and traffic protection settings.
type PluginCfg struct {
	APIKey    *APIKeyCfg    `yaml:"api_key,omitempty" json:"api_key,omitempty"`
	JWT       *JWTCfg       `yaml:"jwt,omitempty" json:"jwt,omitempty"`
	CORS      *CORSCfg      `yaml:"cors,omitempty" json:"cors,omitempty"`
	IPFilter  *IPFilterCfg  `yaml:"ip_filter,omitempty" json:"ip_filter,omitempty"`
	RateLimit *RateLimitCfg `yaml:"rate_limit,omitempty" json:"rate_limit,omitempty"`
}

// JWTCfg configures JWT bearer verification (static HMAC secret or JWKS URL) and RBAC scopes.
type JWTCfg struct {
	Issuer         string   `yaml:"issuer,omitempty" json:"issuer,omitempty"`
	Audience       string   `yaml:"audience,omitempty" json:"audience,omitempty"`
	JWKSURL        string   `yaml:"jwks_url,omitempty" json:"jwks_url,omitempty"`
	Secret         string   `yaml:"secret,omitempty" json:"secret,omitempty"` // HS256 shared secret
	RequiredScopes []string `yaml:"required_scopes,omitempty" json:"required_scopes,omitempty"`
}

// APIKeyCfg configures header-based API key authentication.
type APIKeyCfg struct {
	Header string   `yaml:"header" json:"header"` // default: X-Api-Key
	Keys   []string `yaml:"keys" json:"keys"`
}

// CORSCfg configures Cross-Origin Resource Sharing headers.
type CORSCfg struct {
	Origins []string `yaml:"origins" json:"origins"`
	Methods []string `yaml:"methods,omitempty" json:"methods,omitempty"`
	Headers []string `yaml:"headers,omitempty" json:"headers,omitempty"`
}

// IPFilterCfg restricts access by client IP/CIDR.
type IPFilterCfg struct {
	Allow []string `yaml:"allow,omitempty" json:"allow,omitempty"`
	Deny  []string `yaml:"deny,omitempty" json:"deny,omitempty"`
}

// RateLimitCfg configures per-route token bucket rate limiting.
type RateLimitCfg struct {
	Requests int    `yaml:"requests" json:"requests"`
	Interval string `yaml:"interval" json:"interval"` // e.g. "1s", "1m"
	Burst    int    `yaml:"burst,omitempty" json:"burst,omitempty"`
}

// LogCfg controls structured logging and credential redaction.
type LogCfg struct {
	Level         string   `yaml:"level" json:"level"`
	RedactHeaders []string `yaml:"redact_headers,omitempty" json:"redact_headers,omitempty"`
}

// ParsedDuration parses a duration string with a fallback default.
func ParsedDuration(raw string, fallback time.Duration) time.Duration {
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return d
}
