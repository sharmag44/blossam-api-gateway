package admin

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"
)

//go:embed all:dist
var dashboardFS embed.FS

// SnapshotProvider supplies read-only runtime state and hot-reload hooks to the Admin API.
type SnapshotProvider interface {
	Ready() bool
	RoutesSummary() any
	ServicesSummary() any
	MetricsText() string
	ValidateConfig(data []byte) error
	ApplyConfig(data []byte) error
	ConfigHistory() any
	RollbackConfig(id string) error
}

// NewHandler creates the Admin API HTTP handler with optional Bearer token protection.
func NewHandler(provider SnapshotProvider, adminToken ...string) http.Handler {
	var token string
	if len(adminToken) > 0 {
		token = adminToken[0]
	}
	requireAuth := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if token != "" {
				got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
				if subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
					writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized", "message": "invalid or missing admin token"})
					return
				}
			}
			next(w, r)
		}
	}

	mux := http.NewServeMux()

	if sub, err := fs.Sub(dashboardFS, "dist"); err == nil {
		mux.Handle("/", http.FileServer(http.FS(sub)))
	}

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if !provider.Ready() {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	mux.HandleFunc("/api/v1/routes", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, provider.RoutesSummary())
	}))

	mux.HandleFunc("/api/v1/services", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, provider.ServicesSummary())
	}))

	mux.HandleFunc("/metrics", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(provider.MetricsText()))
	}))

	mux.HandleFunc("/api/v1/config/validate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<20))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_body", "message": err.Error()})
			return
		}
		if err := provider.ValidateConfig(body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_config", "message": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "valid"})
	})

	mux.HandleFunc("/api/v1/config/apply", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<20))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_body", "message": err.Error()})
			return
		}
		if err := provider.ApplyConfig(body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "apply_failed", "message": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "applied"})
	})

	mux.HandleFunc("/api/v1/config/history", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, provider.ConfigHistory())
	})

	mux.HandleFunc("/api/v1/config/rollback", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
			return
		}
		id := r.URL.Query().Get("id")
		if err := provider.RollbackConfig(id); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "rollback_failed", "message": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "rolled_back"})
	})

	mux.HandleFunc("/api/v1/stream", func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "streaming_unsupported"})
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		send := func() {
			payload := map[string]any{
				"ready":    provider.Ready(),
				"metrics":  parsePromMap(provider.MetricsText()),
				"services": provider.ServicesSummary(),
				"routes":   provider.RoutesSummary(),
				"history":  provider.ConfigHistory(),
				"ts":       time.Now().UTC().Format(time.RFC3339),
			}
			b, err := json.Marshal(payload)
			if err != nil {
				return
			}
			_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
			flusher.Flush()
		}

		send()
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case <-ticker.C:
				send()
			}
		}
	})

	return mux
}

func parsePromMap(text string) map[string]int64 {
	out := make(map[string]int64)
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		var k string
		var v int64
		if _, err := fmt.Sscanf(line, "%s %d", &k, &v); err == nil {
			out[k] = v
		}
	}
	return out
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
