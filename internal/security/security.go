package security

import (
	"net"
	"net/http"
	"strings"

	"github.com/blossam/blossam-api-gateway/internal/config"
)

// ApplySecurityHeaders sets safe default HTTP response headers.
func ApplySecurityHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
}

// IPFilter checks client IPs against optional allow and deny CIDR/IP lists.
type IPFilter struct {
	allow []*net.IPNet
	deny  []*net.IPNet
}

// NewIPFilter compiles an IPFilter from config.
func NewIPFilter(cfg *config.IPFilterCfg) (*IPFilter, error) {
	if cfg == nil {
		return nil, nil
	}
	f := &IPFilter{}
	for _, raw := range cfg.Allow {
		n, err := parseIPOrCIDR(raw)
		if err != nil {
			return nil, err
		}
		f.allow = append(f.allow, n)
	}
	for _, raw := range cfg.Deny {
		n, err := parseIPOrCIDR(raw)
		if err != nil {
			return nil, err
		}
		f.deny = append(f.deny, n)
	}
	return f, nil
}

// Allowed returns true if the request's client IP is permitted.
func (f *IPFilter) Allowed(remoteAddr string) bool {
	if f == nil {
		return true
	}
	ip := extractIP(remoteAddr)
	if ip == nil {
		return false
	}
	for _, n := range f.deny {
		if n.Contains(ip) {
			return false
		}
	}
	if len(f.allow) == 0 {
		return true
	}
	for _, n := range f.allow {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// HandleCORS applies CORS headers and returns true if the request was a preflight OPTIONS handled completely.
func HandleCORS(w http.ResponseWriter, r *http.Request, cfg *config.CORSCfg) bool {
	if cfg == nil {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return false
	}

	allowed := false
	for _, o := range cfg.Origins {
		if o == "*" || strings.EqualFold(o, origin) {
			allowed = true
			w.Header().Set("Access-Control-Allow-Origin", o)
			break
		}
	}
	if !allowed {
		return false
	}

	if len(cfg.Methods) > 0 {
		w.Header().Set("Access-Control-Allow-Methods", strings.Join(cfg.Methods, ", "))
	} else {
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
	}
	if len(cfg.Headers) > 0 {
		w.Header().Set("Access-Control-Allow-Headers", strings.Join(cfg.Headers, ", "))
	} else {
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Api-Key, X-Request-Id")
	}

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

func extractIP(remoteAddr string) net.IP {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	return net.ParseIP(host)
}

func parseIPOrCIDR(raw string) (*net.IPNet, error) {
	if strings.Contains(raw, "/") {
		_, n, err := net.ParseCIDR(raw)
		return n, err
	}
	ip := net.ParseIP(raw)
	if ip == nil {
		return nil, &net.ParseError{Type: "IP address", Text: raw}
	}
	bits := 32
	if ip.To4() == nil {
		bits = 128
	}
	return &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)}, nil
}
