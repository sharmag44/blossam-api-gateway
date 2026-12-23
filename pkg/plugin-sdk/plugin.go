package pluginsdk

import "net/http"

// RequestContext is passed to plugins before forwarding to an upstream.
type RequestContext struct {
	RequestID string
	RouteName string
	Service   string
	Request   *http.Request
	Metadata  map[string]any
}

// ResponseContext is passed to plugins after receiving an upstream response.
type ResponseContext struct {
	RequestID  string
	StatusCode int
	Headers    http.Header
}

// Plugin defines the lifecycle contract for Blossam Gateway extensions
// (native Go modules or sandboxed WebAssembly plugins).
type Plugin interface {
	Name() string
	Priority() int // Lower values execute earlier
	OnRequest(ctx *RequestContext) error
	OnResponse(ctx *ResponseContext) error
}
