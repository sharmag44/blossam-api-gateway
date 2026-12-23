package authentication

import (
	"crypto/subtle"
	"net/http"

	"github.com/blossam/blossam-api-gateway/internal/config"
)

// APIKeyAuth validates incoming requests against a set of configured API keys.
type APIKeyAuth struct {
	header string
	keys   [][]byte
}

// NewAPIKeyAuth constructs an APIKeyAuth evaluator from config.
func NewAPIKeyAuth(cfg *config.APIKeyCfg) *APIKeyAuth {
	if cfg == nil || len(cfg.Keys) == 0 {
		return nil
	}
	header := cfg.Header
	if header == "" {
		header = "X-Api-Key"
	}
	keys := make([][]byte, 0, len(cfg.Keys))
	for _, k := range cfg.Keys {
		keys = append(keys, []byte(k))
	}
	return &APIKeyAuth{
		header: header,
		keys:   keys,
	}
}

// Verify returns true if the request carries a valid API key (constant-time compare).
func (a *APIKeyAuth) Verify(r *http.Request) bool {
	if a == nil {
		return true
	}
	provided := []byte(r.Header.Get(a.header))
	if len(provided) == 0 {
		return false
	}
	for _, expected := range a.keys {
		if subtle.ConstantTimeCompare(provided, expected) == 1 {
			return true
		}
	}
	return false
}
