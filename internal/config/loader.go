package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	DefaultListen            = ":8080"
	DefaultAdminListen       = "127.0.0.1:9090"
	DefaultReadHeaderTimeout = "5s"
	DefaultIdleTimeout       = "60s"
	DefaultShutdownTimeout   = "30s"
	DefaultMaxBodyBytes      = int64(10 << 20) // 10 MB
	DefaultLogLevel          = "info"
)

// DefaultRedactHeaders are always redacted from access logs unless overridden.
var DefaultRedactHeaders = []string{
	"Authorization",
	"Cookie",
	"Set-Cookie",
	"X-Api-Key",
}

// LoadFile reads a YAML or JSON configuration file, applies defaults, and validates it.
func LoadFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}
	return Parse(data, filepath.Ext(path))
}

// Parse decodes raw YAML or JSON bytes, applies defaults, and validates the configuration.
func Parse(data []byte, ext string) (*Config, error) {
	var cfg Config
	switch strings.ToLower(ext) {
	case ".json":
		if err := json.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("parse json config: %w", err)
		}
	default:
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("parse yaml config: %w", err)
		}
	}

	ApplyDefaults(&cfg)
	if err := Validate(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// ApplyDefaults fills missing optional fields with safe defaults.
func ApplyDefaults(cfg *Config) {
	if cfg.Version == "" {
		cfg.Version = "1"
	}
	if cfg.Server.Listen == "" {
		cfg.Server.Listen = DefaultListen
	}
	if cfg.Server.ReadHeaderTimeout == "" {
		cfg.Server.ReadHeaderTimeout = DefaultReadHeaderTimeout
	}
	if cfg.Server.IdleTimeout == "" {
		cfg.Server.IdleTimeout = DefaultIdleTimeout
	}
	if cfg.Server.ShutdownTimeout == "" {
		cfg.Server.ShutdownTimeout = DefaultShutdownTimeout
	}
	if cfg.Server.MaxBodyBytes <= 0 {
		cfg.Server.MaxBodyBytes = DefaultMaxBodyBytes
	}
	if cfg.Admin.Listen == "" {
		cfg.Admin.Listen = DefaultAdminListen
	}
	if cfg.Logging.Level == "" {
		cfg.Logging.Level = DefaultLogLevel
	}
	if len(cfg.Logging.RedactHeaders) == 0 {
		cfg.Logging.RedactHeaders = append([]string(nil), DefaultRedactHeaders...)
	}

	for i := range cfg.Services {
		if cfg.Services[i].LoadBalancer == "" {
			cfg.Services[i].LoadBalancer = "round_robin"
		}
		for j := range cfg.Services[i].Upstreams {
			if cfg.Services[i].Upstreams[j].Weight <= 0 {
				cfg.Services[i].Upstreams[j].Weight = 1
			}
		}
	}

	for i := range cfg.Routes {
		if cfg.Routes[i].Match == "" {
			cfg.Routes[i].Match = "prefix"
		}
	}
}

// Validate checks semantic correctness of the configuration.
func Validate(cfg *Config) error {
	if cfg.Version != "1" {
		return fmt.Errorf("unsupported config version %q (expected \"1\")", cfg.Version)
	}

	if _, err := time.ParseDuration(cfg.Server.ReadHeaderTimeout); err != nil {
		return fmt.Errorf("invalid server.read_header_timeout %q: %w", cfg.Server.ReadHeaderTimeout, err)
	}
	if _, err := time.ParseDuration(cfg.Server.IdleTimeout); err != nil {
		return fmt.Errorf("invalid server.idle_timeout %q: %w", cfg.Server.IdleTimeout, err)
	}
	if _, err := time.ParseDuration(cfg.Server.ShutdownTimeout); err != nil {
		return fmt.Errorf("invalid server.shutdown_timeout %q: %w", cfg.Server.ShutdownTimeout, err)
	}

	if len(cfg.Services) == 0 {
		return fmt.Errorf("at least one service must be defined")
	}

	services := make(map[string]struct{}, len(cfg.Services))
	for _, svc := range cfg.Services {
		if svc.Name == "" {
			return fmt.Errorf("service name cannot be empty")
		}
		if _, dup := services[svc.Name]; dup {
			return fmt.Errorf("duplicate service name %q", svc.Name)
		}
		services[svc.Name] = struct{}{}

		switch svc.LoadBalancer {
		case "round_robin", "weighted", "least_conn":
		default:
			return fmt.Errorf("service %q: unsupported load_balancer %q", svc.Name, svc.LoadBalancer)
		}

		if len(svc.Upstreams) == 0 {
			return fmt.Errorf("service %q: must define at least one upstream", svc.Name)
		}
		for _, up := range svc.Upstreams {
			u, err := url.Parse(up.URL)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
				return fmt.Errorf("service %q: invalid upstream url %q (must be http/https with host)", svc.Name, up.URL)
			}
		}
	}

	if len(cfg.Routes) == 0 {
		return fmt.Errorf("at least one route must be defined")
	}

	routes := make(map[string]struct{}, len(cfg.Routes))
	for _, rt := range cfg.Routes {
		if rt.Name == "" {
			return fmt.Errorf("route name cannot be empty")
		}
		if _, dup := routes[rt.Name]; dup {
			return fmt.Errorf("duplicate route name %q", rt.Name)
		}
		routes[rt.Name] = struct{}{}

		if rt.Path == "" {
			return fmt.Errorf("route %q: path cannot be empty", rt.Name)
		}
		switch rt.Match {
		case "exact", "prefix":
		case "regex":
			if _, err := regexp.Compile(rt.Path); err != nil {
				return fmt.Errorf("route %q: invalid regex path %q: %w", rt.Name, rt.Path, err)
			}
		default:
			return fmt.Errorf("route %q: unsupported match mode %q", rt.Name, rt.Match)
		}

		if _, ok := services[rt.Service]; !ok {
			return fmt.Errorf("route %q: references unknown service %q", rt.Name, rt.Service)
		}
	}

	return nil
}
