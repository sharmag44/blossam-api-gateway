package security

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
)

var blockedCIDRs []*net.IPNet

func init() {
	for _, raw := range []string{
		"169.254.0.0/16", // IPv4 link-local / cloud metadata (e.g. AWS 169.254.169.254)
		"fe80::/10",      // IPv6 link-local
	} {
		_, n, err := net.ParseCIDR(raw)
		if err == nil {
			blockedCIDRs = append(blockedCIDRs, n)
		}
	}
}

// ValidateUpstreamURL rejects upstream URLs targeting link-local / cloud metadata addresses (SSRF protection).
func ValidateUpstreamURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid upstream url %q: %w", raw, err)
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("upstream url %q missing host", raw)
	}
	if ip := net.ParseIP(host); ip != nil {
		for _, n := range blockedCIDRs {
			if n.Contains(ip) {
				return fmt.Errorf("upstream url %q targets blocked link-local/metadata range %s", raw, n.String())
			}
		}
	}
	return nil
}

// HasAmbiguousFraming detects HTTP request smuggling attempts carrying both
// Content-Length and Transfer-Encoding headers.
func HasAmbiguousFraming(r *http.Request) bool {
	hasCL := r.Header.Get("Content-Length") != ""
	hasTE := r.Header.Get("Transfer-Encoding") != ""
	return hasCL && hasTE
}
