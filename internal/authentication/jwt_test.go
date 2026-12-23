package authentication

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/blossam/blossam-api-gateway/internal/config"
)

func signHS256(t *testing.T, secret string, claims map[string]any) string {
	t.Helper()
	hdr, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	pay, _ := json.Marshal(claims)
	input := base64.RawURLEncoding.EncodeToString(hdr) + "." + base64.RawURLEncoding.EncodeToString(pay)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(input))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return input + "." + sig
}

func TestJWTAuthAndRBACScopes(t *testing.T) {
	secret := "test-secret"
	auth := NewJWTAuth(&config.JWTCfg{
		Issuer:         "https://auth.example.com",
		Audience:       "users-api",
		Secret:         secret,
		RequiredScopes: []string{"users:read"},
	})

	// Valid token with required scope
	tok := signHS256(t, secret, map[string]any{
		"iss":   "https://auth.example.com",
		"aud":   "users-api",
		"scope": "users:read profile",
		"exp":   time.Now().Add(time.Minute).Unix(),
	})
	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	if _, err := auth.Verify(req); err != nil {
		t.Fatalf("expected valid token, got error: %v", err)
	}

	// Missing required scope
	tokNoScope := signHS256(t, secret, map[string]any{
		"iss":   "https://auth.example.com",
		"aud":   "users-api",
		"scope": "profile",
		"exp":   time.Now().Add(time.Minute).Unix(),
	})
	req2 := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	req2.Header.Set("Authorization", "Bearer "+tokNoScope)
	if _, err := auth.Verify(req2); err != ErrMissingScope {
		t.Fatalf("expected ErrMissingScope, got %v", err)
	}
}
