package security

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidateUpstreamURL(t *testing.T) {
	if err := ValidateUpstreamURL("http://169.254.169.254/latest/meta-data/"); err == nil {
		t.Fatal("expected metadata IP to be blocked")
	}
	if err := ValidateUpstreamURL("http://127.0.0.1:3001"); err != nil {
		t.Fatalf("expected localhost upstream allowed, got: %v", err)
	}
}

func TestHasAmbiguousFraming(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api", nil)
	req.Header.Set("Content-Length", "10")
	req.Header.Set("Transfer-Encoding", "chunked")
	if !HasAmbiguousFraming(req) {
		t.Fatal("expected ambiguous CL+TE request to be flagged")
	}
}
