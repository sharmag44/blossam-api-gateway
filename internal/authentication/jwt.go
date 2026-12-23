package authentication

import (
	"crypto"
	"crypto/hmac"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/blossam/blossam-api-gateway/internal/config"
)

var (
	ErrMissingToken = errors.New("missing bearer token")
	ErrInvalidToken = errors.New("invalid jwt token")
	ErrExpiredToken = errors.New("jwt token expired")
	ErrInvalidClaim = errors.New("invalid jwt issuer or audience")
	ErrMissingScope = errors.New("insufficient scope")
)

type jwtHeader struct {
	Alg string `json:"alg"`
	Kid string `json:"kid"`
}

type jwksDoc struct {
	Keys []jwkKey `json:"keys"`
}

type jwkKey struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// JWTAuth verifies Bearer JWT tokens using either HS256 secret or cached JWKS RSA keys,
// and enforces optional RBAC scopes.
type JWTAuth struct {
	cfg *config.JWTCfg

	mu        sync.RWMutex
	rsaKeys   map[string]*rsa.PublicKey
	fetchedAt time.Time
	client    *http.Client
}

// NewJWTAuth constructs a JWTAuth verifier from config.
func NewJWTAuth(cfg *config.JWTCfg) *JWTAuth {
	if cfg == nil {
		return nil
	}
	return &JWTAuth{
		cfg:     cfg,
		rsaKeys: make(map[string]*rsa.PublicKey),
		client:  &http.Client{Timeout: 5 * time.Second},
	}
}

// Verify checks the Authorization: Bearer token and returns verified claims or an error.
func (j *JWTAuth) Verify(r *http.Request) (map[string]any, error) {
	if j == nil {
		return nil, nil
	}
	authz := r.Header.Get("Authorization")
	if !strings.HasPrefix(authz, "Bearer ") {
		return nil, ErrMissingToken
	}
	raw := strings.TrimPrefix(authz, "Bearer ")
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var hdr jwtHeader
	if err := json.Unmarshal(headerBytes, &hdr); err != nil {
		return nil, ErrInvalidToken
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, ErrInvalidToken
	}

	signingInput := []byte(parts[0] + "." + parts[1])
	if err := j.verifySignature(hdr, signingInput, sig); err != nil {
		return nil, err
	}

	var claims map[string]any
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, ErrInvalidToken
	}

	if exp, ok := claims["exp"].(float64); ok && time.Now().Unix() > int64(exp) {
		return nil, ErrExpiredToken
	}
	if j.cfg.Issuer != "" {
		if iss, _ := claims["iss"].(string); iss != j.cfg.Issuer {
			return nil, ErrInvalidClaim
		}
	}
	if j.cfg.Audience != "" && !matchAudience(claims["aud"], j.cfg.Audience) {
		return nil, ErrInvalidClaim
	}
	if len(j.cfg.RequiredScopes) > 0 && !hasScopes(claims, j.cfg.RequiredScopes) {
		return nil, ErrMissingScope
	}

	return claims, nil
}

func (j *JWTAuth) verifySignature(hdr jwtHeader, input, sig []byte) error {
	switch hdr.Alg {
	case "HS256":
		if j.cfg.Secret == "" {
			return ErrInvalidToken
		}
		mac := hmac.New(sha256.New, []byte(j.cfg.Secret))
		mac.Write(input)
		if !hmac.Equal(mac.Sum(nil), sig) {
			return ErrInvalidToken
		}
		return nil

	case "RS256":
		if j.cfg.JWKSURL == "" {
			return ErrInvalidToken
		}
		key, err := j.getRSAKey(hdr.Kid)
		if err != nil {
			return err
		}
		digest := sha256.Sum256(input)
		if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], sig); err != nil {
			return ErrInvalidToken
		}
		return nil

	default:
		return ErrInvalidToken
	}
}

func (j *JWTAuth) getRSAKey(kid string) (*rsa.PublicKey, error) {
	j.mu.RLock()
	k, ok := j.rsaKeys[kid]
	stale := time.Since(j.fetchedAt) > 15*time.Minute
	j.mu.RUnlock()

	if ok && !stale {
		return k, nil
	}

	if err := j.refreshJWKS(); err != nil {
		if ok {
			return k, nil // serve stale key on transient JWKS outage
		}
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	j.mu.RLock()
	defer j.mu.RUnlock()
	k, ok = j.rsaKeys[kid]
	if !ok {
		return nil, ErrInvalidToken
	}
	return k, nil
}

func (j *JWTAuth) refreshJWKS() error {
	resp, err := j.client.Get(j.cfg.JWKSURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var doc jwksDoc
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return err
	}

	keys := make(map[string]*rsa.PublicKey, len(doc.Keys))
	for _, k := range doc.Keys {
		if k.Kty != "RSA" || k.N == "" || k.E == "" {
			continue
		}
		nBytes, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			continue
		}
		eBytes, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil {
			continue
		}
		n := new(big.Int).SetBytes(nBytes)
		e := int(new(big.Int).SetBytes(eBytes).Int64())
		if e <= 0 {
			continue
		}
		keys[k.Kid] = &rsa.PublicKey{N: n, E: e}
	}

	j.mu.Lock()
	j.rsaKeys = keys
	j.fetchedAt = time.Now()
	j.mu.Unlock()
	return nil
}

func matchAudience(aud any, want string) bool {
	switch v := aud.(type) {
	case string:
		return v == want
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok && s == want {
				return true
			}
		}
	}
	return false
}

func hasScopes(claims map[string]any, required []string) bool {
	granted := make(map[string]struct{})
	if s, ok := claims["scope"].(string); ok {
		for _, part := range strings.Fields(s) {
			granted[part] = struct{}{}
		}
	}
	if arr, ok := claims["scopes"].([]any); ok {
		for _, item := range arr {
			if s, ok := item.(string); ok {
				granted[s] = struct{}{}
			}
		}
	}
	for _, req := range required {
		if _, ok := granted[req]; !ok {
			return false
		}
	}
	return true
}
