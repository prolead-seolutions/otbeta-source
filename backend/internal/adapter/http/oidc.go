package httpadapter

import (
	"context"
	"crypto"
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
)

// OIDCVerifier validates RS256 OIDC JWTs against an issuer's JWKS endpoint.
type OIDCVerifier struct {
	issuer     string
	audience   string
	httpClient *http.Client

	mu        sync.RWMutex
	jwksURI   string
	keys      map[string]*rsa.PublicKey
	fetchedAt time.Time
}

func NewOIDCVerifier(issuer, audience string) *OIDCVerifier {
	return &OIDCVerifier{
		issuer:     strings.TrimRight(strings.TrimSpace(issuer), "/"),
		audience:   strings.TrimSpace(audience),
		httpClient: &http.Client{Timeout: 8 * time.Second},
		keys:       make(map[string]*rsa.PublicKey),
	}
}

func (v *OIDCVerifier) VerifyToken(ctx context.Context, token string) (*Principal, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed JWT")
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, errors.New("invalid JWT header")
	}
	var hdr struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(headerBytes, &hdr); err != nil {
		return nil, errors.New("invalid JWT header JSON")
	}
	if hdr.Alg != "RS256" {
		return nil, fmt.Errorf("unsupported OIDC alg %q (expected RS256)", hdr.Alg)
	}

	pubKey, err := v.getKey(ctx, hdr.Kid)
	if err != nil {
		return nil, err
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, errors.New("invalid JWT signature encoding")
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(pubKey, crypto.SHA256, digest[:], sig); err != nil {
		return nil, errors.New("invalid OIDC RS256 signature")
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("invalid JWT payload")
	}
	var claims struct {
		Iss   string   `json:"iss"`
		Sub   string   `json:"sub"`
		Email string   `json:"email"`
		Role  string   `json:"role"`
		Roles []string `json:"roles"`
		Aud   any      `json:"aud"`
		Exp   int64    `json:"exp"`
	}
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, errors.New("invalid OIDC claims")
	}
	if claims.Exp > 0 && time.Now().Unix() > claims.Exp {
		return nil, errors.New("OIDC token expired")
	}
	if v.issuer != "" && strings.TrimRight(claims.Iss, "/") != v.issuer {
		return nil, errors.New("OIDC issuer mismatch")
	}
	if v.audience != "" && !audMatches(claims.Aud, v.audience) {
		return nil, errors.New("OIDC audience mismatch")
	}

	actor := strings.TrimSpace(claims.Email)
	if actor == "" {
		actor = strings.TrimSpace(claims.Sub)
	}
	role := strings.ToUpper(strings.TrimSpace(claims.Role))
	if role == "" && len(claims.Roles) > 0 {
		role = strings.ToUpper(strings.TrimSpace(claims.Roles[0]))
	}
	if role == "" {
		role = "CDI_SPECIALIST"
	}
	return &Principal{Actor: actor, Role: role}, nil
}

func (v *OIDCVerifier) getKey(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	v.mu.RLock()
	if time.Since(v.fetchedAt) < 15*time.Minute {
		if k, ok := v.keys[kid]; ok {
			v.mu.RUnlock()
			return k, nil
		}
	}
	v.mu.RUnlock()

	if err := v.refreshJWKS(ctx); err != nil {
		return nil, err
	}

	v.mu.RLock()
	defer v.mu.RUnlock()
	if k, ok := v.keys[kid]; ok {
		return k, nil
	}
	for _, k := range v.keys {
		return k, nil
	}
	return nil, errors.New("no matching RSA JWK found")
}

func (v *OIDCVerifier) refreshJWKS(ctx context.Context) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.jwksURI == "" {
		discURL := v.issuer + "/.well-known/openid-configuration"
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, discURL, nil)
		if err != nil {
			return err
		}
		resp, err := v.httpClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		var disc struct {
			JWKSURI string `json:"jwks_uri"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&disc); err != nil || disc.JWKSURI == "" {
			return errors.New("failed to discover OIDC jwks_uri")
		}
		v.jwksURI = disc.JWKSURI
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.jwksURI, nil)
	if err != nil {
		return err
	}
	resp, err := v.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var jwks struct {
		Keys []struct {
			Kty string `json:"kty"`
			Kid string `json:"kid"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return err
	}

	parsed := make(map[string]*rsa.PublicKey)
	for _, k := range jwks.Keys {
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
		eInt := 0
		for _, b := range eBytes {
			eInt = eInt<<8 + int(b)
		}
		parsed[k.Kid] = &rsa.PublicKey{
			N: new(big.Int).SetBytes(nBytes),
			E: eInt,
		}
	}
	v.keys = parsed
	v.fetchedAt = time.Now()
	return nil
}

func audMatches(aud any, expected string) bool {
	switch val := aud.(type) {
	case string:
		return val == expected
	case []any:
		for _, item := range val {
			if s, ok := item.(string); ok && s == expected {
				return true
			}
		}
	}
	return false
}
