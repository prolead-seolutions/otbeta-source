package httpadapter

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/otbeta/cdi-platform/internal/domain"
	"github.com/otbeta/cdi-platform/internal/usecase"
)

type contextKey string

const principalContextKey contextKey = "cdi_principal"

// Principal represents the authenticated actor and RBAC role.
type Principal struct {
	UserID string `json:"userId,omitempty"`
	Actor  string `json:"actor"`
	Role   string `json:"role"`
}

type jwtClaims struct {
	Jti  string `json:"jti,omitempty"`
	Uid  string `json:"uid,omitempty"`
	Sub  string `json:"sub"`
	Role string `json:"role"`
	Exp  int64  `json:"exp"`
}

var (
	revokeMu     sync.Mutex
	revokedJTIs  = make(map[string]int64)
	revokedStore usecase.RevokedTokenRepository
)

// SetRevokedTokenRepository configures shared DB persistence for JWT revocations across cluster workers.
func SetRevokedTokenRepository(repo usecase.RevokedTokenRepository) {
	revokeMu.Lock()
	revokedStore = repo
	revokeMu.Unlock()
}

// RevokeToken adds a JWT's jti (or token digest) to the server-side revocation blocklist until expiration.
func RevokeToken(rawToken string) {
	parts := strings.Split(strings.TrimSpace(rawToken), ".")
	if len(parts) < 2 {
		return
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return
	}
	var claims jwtClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return
	}
	key := claims.Jti
	if key == "" {
		sum := sha256.Sum256([]byte(rawToken))
		key = hex.EncodeToString(sum[:])
	}
	exp := claims.Exp
	if exp == 0 {
		exp = time.Now().Add(2 * time.Hour).Unix()
	}
	revokeMu.Lock()
	now := time.Now().Unix()
	for k, e := range revokedJTIs {
		if now > e {
			delete(revokedJTIs, k)
		}
	}
	revokedJTIs[key] = exp
	store := revokedStore
	revokeMu.Unlock()
	if store != nil {
		_ = store.Revoke(context.Background(), key, time.Unix(exp, 0).UTC())
	}
}

func isTokenRevoked(jti, rawToken string) bool {
	key := jti
	if key == "" {
		sum := sha256.Sum256([]byte(rawToken))
		key = hex.EncodeToString(sum[:])
	}
	revokeMu.Lock()
	exp, ok := revokedJTIs[key]
	store := revokedStore
	if ok {
		if time.Now().Unix() > exp {
			delete(revokedJTIs, key)
			revokeMu.Unlock()
			return false
		}
		revokeMu.Unlock()
		return true
	}
	revokeMu.Unlock()
	if store != nil && store.IsRevoked(context.Background(), key) {
		return true
	}
	return false
}

// SignHS256Token issues a standard HS256 JWT without third-party dependencies.
func SignHS256Token(secret, actor, role string, ttl time.Duration) (string, error) {
	return SignHS256UserToken(secret, "", actor, role, ttl)
}

// SignHS256UserToken issues an HS256 JWT bound to an immutable userID, actor display name, and role.
func SignHS256UserToken(secret, userID, actor, role string, ttl time.Duration) (string, error) {
	headerJSON, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	jtiBytes := make([]byte, 8)
	_, _ = rand.Read(jtiBytes)
	claimsJSON, _ := json.Marshal(jwtClaims{
		Jti:  hex.EncodeToString(jtiBytes),
		Uid:  strings.TrimSpace(userID),
		Sub:  actor,
		Role: strings.ToUpper(role),
		Exp:  time.Now().Add(ttl).Unix(),
	})
	hEnc := base64.RawURLEncoding.EncodeToString(headerJSON)
	pEnc := base64.RawURLEncoding.EncodeToString(claimsJSON)
	unsigned := hEnc + "." + pEnc

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(unsigned))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return unsigned + "." + sig, nil
}

// VerifyHS256Token verifies signature and expiration of an HS256 JWT.
func VerifyHS256Token(secret, token string) (*Principal, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed JWT")
	}
	unsigned := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(unsigned))
	expectedSig := mac.Sum(nil)
	actualSig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(expectedSig, actualSig) {
		return nil, errors.New("invalid JWT signature")
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("invalid JWT payload encoding")
	}
	var claims jwtClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, errors.New("invalid JWT claims")
	}
	if claims.Exp > 0 && time.Now().Unix() > claims.Exp {
		return nil, errors.New("JWT expired")
	}
	if isTokenRevoked(claims.Jti, token) {
		return nil, errors.New("JWT has been revoked")
	}
	if strings.TrimSpace(claims.Sub) == "" || strings.TrimSpace(claims.Role) == "" {
		return nil, errors.New("JWT missing sub or role claim")
	}
	return &Principal{UserID: claims.Uid, Actor: claims.Sub, Role: strings.ToUpper(claims.Role)}, nil
}

// PrincipalFromContext extracts the authenticated Principal if present.
func PrincipalFromContext(ctx context.Context) Principal {
	if p, ok := ctx.Value(principalContextKey).(Principal); ok {
		return p
	}
	return Principal{Actor: "anonymous", Role: "GUEST"}
}

// AuthMiddleware verifies Bearer JWTs and supports optional dev headers when authMode != "enforced".
func AuthMiddleware(authMode, jwtSecret string, next http.Handler) http.Handler {
	return AuthMiddlewareWithOIDC(authMode, jwtSecret, nil, next)
}

// AuthMiddlewareWithOIDC verifies Bearer JWTs using OIDC RS256 JWKS when configured, falling back to HS256.
func AuthMiddlewareWithOIDC(authMode, jwtSecret string, oidc *OIDCVerifier, next http.Handler) http.Handler {
	enforced := strings.EqualFold(strings.TrimSpace(authMode), "enforced")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Health, metrics, login, logout, and dev-token endpoints remain accessible without prior auth
		if r.URL.Path == "/api/v1/health" || r.URL.Path == "/api/v1/metrics" || r.URL.Path == "/api/v1/auth/login" || r.URL.Path == "/api/v1/auth/logout" || (!enforced && r.URL.Path == "/api/v1/auth/dev-token") {
			next.ServeHTTP(w, r)
			return
		}

		var rawToken string
		authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
		if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			rawToken = strings.TrimSpace(authHeader[7:])
		} else if c, err := r.Cookie("cdi_auth_token"); err == nil && strings.TrimSpace(c.Value) != "" {
			rawToken = strings.TrimSpace(c.Value)
		}

		if rawToken != "" {
			alg := extractJWTAlg(rawToken)
			var (
				p   *Principal
				err error
			)
			if alg == "RS256" {
				if oidc == nil {
					writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized: OIDC verifier not configured for RS256 token"})
					return
				}
				p, err = oidc.VerifyToken(r.Context(), rawToken)
			} else {
				p, err = VerifyHS256Token(jwtSecret, rawToken)
			}
			if err != nil {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized: " + err.Error()})
				return
			}
			ctx := context.WithValue(r.Context(), principalContextKey, *p)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		if enforced {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing Bearer JWT token"})
			return
		}

		// Optional/dev mode: accept explicit dev role headers or default to CDI_SPECIALIST
		actor := strings.TrimSpace(r.Header.Get("X-CDI-Actor"))
		role := strings.ToUpper(strings.TrimSpace(r.Header.Get("X-CDI-Role")))
		if actor == "" {
			actor = "Senior CDI Specialist"
		}
		if role == "" {
			role = "CDI_SPECIALIST"
		}
		ctx := context.WithValue(r.Context(), principalContextKey, Principal{Actor: actor, Role: role})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireRoles wraps an HTTP handler with RBAC role verification.
func RequireRoles(handler http.HandlerFunc, allowedRoles ...string) http.HandlerFunc {
	allowed := make(map[string]bool, len(allowedRoles))
	for _, role := range allowedRoles {
		allowed[strings.ToUpper(role)] = true
	}
	return func(w http.ResponseWriter, r *http.Request) {
		p := PrincipalFromContext(r.Context())
		if !allowed[strings.ToUpper(p.Role)] {
			writeJSON(w, http.StatusForbidden, map[string]string{
				"error": "forbidden: role " + p.Role + " cannot perform this action",
			})
			return
		}
		handler(w, r)
	}
}

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.statusCode = code
	sr.ResponseWriter.WriteHeader(code)
}

// PHIAccessMiddleware logs access to patient encounter/audit/query endpoints for HIPAA auditing.
func PHIAccessMiddleware(phiRepo usecase.PHIAccessRepository, next http.Handler) http.Handler {
	if phiRepo == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(rec, r)

		if strings.HasPrefix(r.URL.Path, "/api/v1/audits") || strings.HasPrefix(r.URL.Path, "/api/v1/queries") {
			p := PrincipalFromContext(r.Context())
			resType := "AUDIT"
			if strings.HasPrefix(r.URL.Path, "/api/v1/queries") {
				resType = "QUERY"
			}
			_ = phiRepo.Record(r.Context(), &domain.PHIAccessLog{
				ID:           newAuditLogID("phi"),
				Method:       r.Method,
				Path:         r.URL.Path,
				Actor:        p.Actor,
				ActorRole:    p.Role,
				ResourceType: resType,
				ResourceID:   r.PathValue("id"),
				StatusCode:   rec.statusCode,
				AccessedAt:   time.Now().UTC(),
			})
		}
	})
}

func newAuditLogID(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}

func extractJWTAlg(rawToken string) string {
	parts := strings.Split(rawToken, ".")
	if len(parts) < 2 {
		return ""
	}
	hdrBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return ""
	}
	var hdr struct {
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(hdrBytes, &hdr); err != nil {
		return ""
	}
	return strings.ToUpper(strings.TrimSpace(hdr.Alg))
}
