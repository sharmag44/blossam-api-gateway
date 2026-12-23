package certificates

import (
	"crypto/tls"
	"errors"
)

// ACMEConfig configures automatic TLS certificate provisioning (Let's Encrypt / ACME).
type ACMEConfig struct {
	Enabled  bool     `yaml:"enabled" json:"enabled"`
	Email    string   `yaml:"email,omitempty" json:"email,omitempty"`
	Domains  []string `yaml:"domains,omitempty" json:"domains,omitempty"`
	CacheDir string   `yaml:"cache_dir,omitempty" json:"cache_dir,omitempty"`
}

// Manager provides TLS configs for automatic certificate renewal.
type Manager interface {
	TLSConfig() (*tls.Config, error)
}

// ErrACMENotInitialized is returned when ACME is enabled without a live provider wired.
var ErrACMENotInitialized = errors.New("ACME certificate manager requires golang.org/x/crypto/acme/autocert provider")
