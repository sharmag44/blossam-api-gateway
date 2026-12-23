package discovery

import (
	"context"

	"github.com/blossam/blossam-api-gateway/internal/config"
)

// Provider watches an external orchestrator (Kubernetes Gateway API, Docker, PM2)
// and emits updated gateway configurations for atomic hot reload.
type Provider interface {
	Name() string
	Watch(ctx context.Context) (<-chan *config.Config, error)
}
