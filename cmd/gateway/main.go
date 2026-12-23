package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/blossam/blossam-api-gateway/internal/admin"
	"github.com/blossam/blossam-api-gateway/internal/config"
	"github.com/blossam/blossam-api-gateway/internal/server"
	"github.com/blossam/blossam-api-gateway/internal/telemetry"
)

const starterConfig = `version: "1"

server:
  listen: ":8080"
  read_header_timeout: "5s"
  idle_timeout: "60s"
  max_body_bytes: 10485760
  shutdown_timeout: "30s"

admin:
  enabled: true
  listen: "127.0.0.1:9090"

services:
  - name: example-service
    load_balancer: round_robin
    upstreams:
      - url: "http://127.0.0.1:3001"

routes:
  - name: example-route
    path: "/api"
    match: prefix
    service: example-service

logging:
  level: info
  redact_headers:
    - Authorization
    - Cookie
    - Set-Cookie
    - X-Api-Key
`

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "init":
		if err := runInit(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "validate":
		if err := runValidate(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "start":
		if err := runStart(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	default:
		printUsage()
		os.Exit(1)
	}
}

func runInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	out := fs.String("out", "gateway.yaml", "path to write starter configuration")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if _, err := os.Stat(*out); err == nil {
		return fmt.Errorf("%s already exists", *out)
	}
	if err := os.WriteFile(*out, []byte(starterConfig), 0o644); err != nil {
		return err
	}
	fmt.Printf("Created %s\n", *out)
	return nil
}

func runValidate(args []string) error {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	cfgPath := fs.String("config", "gateway.yaml", "path to gateway configuration file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := config.LoadFile(*cfgPath)
	if err != nil {
		return err
	}
	if _, err := server.CompileSnapshot(cfg); err != nil {
		return err
	}
	fmt.Printf("Config OK (%d services, %d routes)\n", len(cfg.Services), len(cfg.Routes))
	return nil
}

func runStart(args []string) error {
	fs := flag.NewFlagSet("start", flag.ContinueOnError)
	cfgPath := fs.String("config", "gateway.yaml", "path to gateway configuration file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := config.LoadFile(*cfgPath)
	if err != nil {
		return err
	}
	snap, err := server.CompileSnapshot(cfg)
	if err != nil {
		return err
	}

	logger := telemetry.NewLogger(cfg.Logging.Level)
	if cfg.Cluster.RedisURL != "" || os.Getenv("BLOSSAM_REDIS_URL") != "" {
		logger.Info("cluster redis configured (distributed limiter ready)")
	}
	if cfg.Cluster.PostgresDSN != "" || os.Getenv("BLOSSAM_POSTGRES_DSN") != "" {
		logger.Info("cluster postgres configured (snapshot persistence ready)")
	}
	gw := server.NewGateway(snap, logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.Admin.Enabled {
		adminSrv := &http.Server{
			Addr:              cfg.Admin.Listen,
			Handler:           admin.NewHandler(gw),
			ReadHeaderTimeout: 5 * time.Second,
		}
		go func() {
			logger.Info("admin api listening", "addr", cfg.Admin.Listen)
			if err := adminSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				logger.Error("admin api failed", "error", err)
			}
		}()
		go func() {
			<-ctx.Done()
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = adminSrv.Shutdown(shutdownCtx)
		}()
	}

	return gw.ListenAndServe(ctx)
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage: gateway <init|validate|start> [flags]")
}
