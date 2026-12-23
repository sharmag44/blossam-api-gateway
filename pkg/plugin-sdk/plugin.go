package pluginsdk

import (
	"context"
	"encoding/json"
	"net/http"
)

// Phase defines the fixed execution order for gateway plugins.
type Phase uint8

const (
	Authenticate Phase = iota + 1
	Authorize
	Limit
	BeforeProxy
	AfterResponse
)

// Decision is returned by a plugin execution.
type Decision struct {
	Allow  bool
	Code   string
	Status int
}

// Call exposes phase-specific read-only route metadata and controlled request access.
type Call struct {
	RequestID string
	RouteName string
	Service   string
	Phase     Phase
	Request   *http.Request
	Headers   http.Header
	Metadata  map[string]any
}

// Plugin defines the versioned lifecycle contract for Blossam Gateway extensions
// (native Go modules or sandboxed WebAssembly plugins).
type Plugin interface {
	Name() string
	Version() string
	Validate(raw json.RawMessage) error
	Execute(ctx context.Context, call Call) (Decision, error)
	Close(ctx context.Context) error
}
