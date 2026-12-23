package healthcheck

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/blossam/blossam-api-gateway/internal/loadbalancer"
)

// StartProber periodically probes a target's HTTP health endpoint until ctx is cancelled.
func StartProber(ctx context.Context, target *loadbalancer.Target, path string, interval time.Duration) {
	if path == "" || interval <= 0 {
		return
	}
	client := &http.Client{Timeout: 5 * time.Second}
	probeURL := strings.TrimRight(target.URL.String(), "/") + "/" + strings.TrimLeft(path, "/")

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				req, err := http.NewRequestWithContext(ctx, http.MethodGet, probeURL, nil)
				if err != nil {
					target.Healthy.Store(false)
					continue
				}
				resp, err := client.Do(req)
				if err != nil {
					target.Healthy.Store(false)
					continue
				}
				_ = resp.Body.Close()
				target.Healthy.Store(resp.StatusCode >= 200 && resp.StatusCode < 400)
			}
		}
	}()
}
