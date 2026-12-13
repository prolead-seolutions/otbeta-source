package httpadapter

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/otbeta/cdi-platform/internal/domain"
	"github.com/otbeta/cdi-platform/internal/infrastructure/fhir"
	"github.com/otbeta/cdi-platform/internal/usecase"
	"golang.org/x/crypto/bcrypt"
)

// Handler exposes REST endpoints mapped onto Clean Architecture usecases.
type Handler struct {
	audits     *usecase.AuditUsecase
	queries    *usecase.QueryUsecase
	rules      *usecase.RuleUsecase
	guidelines *usecase.GuidelineUsecase
	aiAnalysis *usecase.AIAnalysisUsecase
	phiLogs      usecase.PHIAccessRepository
	users        usecase.UserRepository
	jwtSecret    string
	authMode     string
	oidcVerifier *OIDCVerifier
}

func NewHandler(
	audits *usecase.AuditUsecase,
	queries *usecase.QueryUsecase,
	rules *usecase.RuleUsecase,
	guidelines *usecase.GuidelineUsecase,
	aiAnalysis *usecase.AIAnalysisUsecase,
	phiLogs usecase.PHIAccessRepository,
	authMode string,
	jwtSecret string,
) *Handler {
	return &Handler{
		audits:     audits,
		queries:    queries,
		rules:      rules,
		guidelines: guidelines,
		aiAnalysis: aiAnalysis,
		phiLogs:    phiLogs,
		authMode:   authMode,
		jwtSecret:  jwtSecret,
	}
}

func (h *Handler) SetOIDCConfig(issuer, audience string) {
	if strings.TrimSpace(issuer) != "" {
		h.oidcVerifier = NewOIDCVerifier(issuer, audience)
	}
}

func (h *Handler) SetUserRepository(users usecase.UserRepository) {
	h.users = users
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "ok",
		"guidelineCycle": "FY 2027 (2026-10-01 to 2027-09-30)",
	})
}

func (h *Handler) ListAudits(w http.ResponseWriter, r *http.Request) {
	items, err := h.audits.ListAuditsByOwner(r.Context(), h.currentOwnerKey(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) CreateAudit(w http.ResponseWriter, r *http.Request) {
	var payload domain.CDIAudit
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: err.Error()})
		return
	}
	payload.OwnerUserID = h.currentOwnerKey(r)
	created, err := h.audits.CreateAudit(r.Context(), &payload)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) GetAudit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, err := h.requireOwnedAudit(r, id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) UpdateAudit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	existing, err := h.requireOwnedAudit(r, id)
	if err != nil {
		writeError(w, err)
		return
	}
	var payload domain.CDIAudit
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: err.Error()})
		return
	}
	payload.ID = id
	payload.OwnerUserID = existing.OwnerUserID
	updated, err := h.audits.UpdateAudit(r.Context(), &payload)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) DeleteAudit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := h.requireOwnedAudit(r, id); err != nil {
		writeError(w, err)
		return
	}
	if err := h.audits.DeleteAudit(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) EvaluateAudit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := h.requireOwnedAudit(r, id); err != nil {
		writeError(w, err)
		return
	}
	result, err := h.audits.EvaluateAudit(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) ListQueries(w http.ResponseWriter, r *http.Request) {
	auditID := r.URL.Query().Get("auditId")
	status := r.URL.Query().Get("status")
	if strings.TrimSpace(auditID) != "" {
		if _, err := h.requireOwnedAudit(r, auditID); err != nil {
			writeError(w, err)
			return
		}
	}
	items, err := h.queries.ListQueriesByOwner(r.Context(), h.currentOwnerKey(r), auditID, status)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) CreateQuery(w http.ResponseWriter, r *http.Request) {
	var payload domain.PhysicianQuery
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: err.Error()})
		return
	}
	if strings.TrimSpace(payload.AuditID) != "" {
		if _, err := h.requireOwnedAudit(r, payload.AuditID); err != nil {
			writeError(w, err)
			return
		}
	}
	payload.OwnerUserID = h.currentOwnerKey(r)
	created, err := h.queries.CreateManualQuery(r.Context(), &payload)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) ValidateQueryDraft(w http.ResponseWriter, r *http.Request) {
	var payload domain.PhysicianQuery
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: err.Error()})
		return
	}
	check, err := h.queries.ValidateDraft(r.Context(), payload)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, check)
}

type reviewRequest struct {
	Action      string `json:"action"` // approve, send, suppress, cancel
	CDIReviewer string `json:"cdiReviewer"`
	Notes       string `json:"notes"`
	UpdatedText string `json:"updatedText"`
}

func (h *Handler) ReviewQuery(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := h.requireOwnedQuery(r, id); err != nil {
		writeError(w, err)
		return
	}
	var req reviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: err.Error()})
		return
	}
	updated, err := h.queries.ReviewQuery(r.Context(), id, req.Action, req.CDIReviewer, req.Notes, req.UpdatedText)
	if err != nil {
		if errors.Is(err, domain.ErrComplianceBlocked) && updated != nil {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
				"error": err.Error(),
				"query": updated,
			})
			return
		}
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

type providerResponseRequest struct {
	ProviderResponse string `json:"providerResponse"`
}

func (h *Handler) RecordProviderResponse(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := h.requireOwnedQuery(r, id); err != nil {
		writeError(w, err)
		return
	}
	var req providerResponseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: err.Error()})
		return
	}
	updated, err := h.queries.RecordProviderResponse(r.Context(), id, req.ProviderResponse)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) ListRules(w http.ResponseWriter, r *http.Request) {
	activeOnly := strings.EqualFold(r.URL.Query().Get("activeOnly"), "true")
	items, err := h.rules.ListRules(r.Context(), activeOnly)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) SaveRule(w http.ResponseWriter, r *http.Request) {
	var payload domain.CDIRule
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: err.Error()})
		return
	}
	saved, err := h.rules.SaveRule(r.Context(), &payload)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (h *Handler) ListGuidelines(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	items, err := h.guidelines.ListGuidelines(r.Context(), search)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) ValidateAuditCoding(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := h.requireOwnedAudit(r, id); err != nil {
		writeError(w, err)
		return
	}
	report, err := h.audits.ValidateAuditCoding(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (h *Handler) ValidateCodingDraft(w http.ResponseWriter, r *http.Request) {
	var payload domain.CDIAudit
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: err.Error()})
		return
	}
	report := h.audits.ValidateCodingDraft(&payload)
	writeJSON(w, http.StatusOK, report)
}

func (h *Handler) GetQueryHistory(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := h.requireOwnedQuery(r, id); err != nil {
		writeError(w, err)
		return
	}
	events, err := h.queries.GetQueryHistory(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (h *Handler) ListPHIAccessLogs(w http.ResponseWriter, r *http.Request) {
	if h.phiLogs == nil {
		writeJSON(w, http.StatusOK, []domain.PHIAccessLog{})
		return
	}
	actor := strings.TrimSpace(PrincipalFromContext(r.Context()).Actor)
	if lister, ok := h.phiLogs.(usecase.PHIAccessActorLister); ok {
		items, err := lister.ListRecentByActor(r.Context(), actor, 100)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, items)
		return
	}
	items, err := h.phiLogs.ListRecent(r.Context(), 100)
	if err != nil {
		writeError(w, err)
		return
	}
	filtered := make([]domain.PHIAccessLog, 0, len(items))
	for _, it := range items {
		if strings.EqualFold(strings.TrimSpace(it.Actor), actor) {
			filtered = append(filtered, it)
		}
	}
	writeJSON(w, http.StatusOK, filtered)
}

type devTokenRequest struct {
	Actor string `json:"actor"`
	Role  string `json:"role"`
}

func (h *Handler) IssueDevToken(w http.ResponseWriter, r *http.Request) {
	if strings.EqualFold(h.authMode, "enforced") {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "dev tokens are disabled when CDI_AUTH_MODE=enforced"})
		return
	}
	var req devTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Actor) == "" || strings.TrimSpace(req.Role) == "" {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "actor and role are required"})
		return
	}
	token, err := SignHS256Token(h.jwtSecret, req.Actor, req.Role, 12*time.Hour)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"actor": req.Actor,
		"role":  strings.ToUpper(req.Role),
	})
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	TOTPCode string `json:"totpCode"`
}

type loginAttemptState struct {
	failures    int
	lockedUntil time.Time
}

var (
	loginMu       sync.Mutex
	loginAttempts = make(map[string]*loginAttemptState)
)

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if h.users == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "user authentication repository is not configured"})
		return
	}
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Username) == "" || req.Password == "" {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "username and password are required"})
		return
	}

	ident := strings.TrimSpace(req.Username)
	lockKey := strings.ToLower(ident)
	now := time.Now()
	loginMu.Lock()
	st, ok := loginAttempts[lockKey]
	if ok && now.Before(st.lockedUntil) {
		loginMu.Unlock()
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "account temporarily locked due to repeated failed login attempts; try again later"})
		return
	}
	loginMu.Unlock()

	user, err := h.users.GetByUsername(r.Context(), ident)
	if err != nil && strings.Contains(ident, "@") {
		user, err = h.users.GetByEmail(r.Context(), strings.ToLower(ident))
	}
	validPass := err == nil && user != nil && user.Active && bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) == nil
	if !validPass {
		loginMu.Lock()
		st, exists := loginAttempts[lockKey]
		if !exists {
			st = &loginAttemptState{}
			loginAttempts[lockKey] = st
		}
		st.failures++
		if st.failures >= 5 {
			st.lockedUntil = now.Add(15 * time.Minute)
			st.failures = 0
		}
		loginMu.Unlock()
		h.recordAuthEvent(r, ident, "UNKNOWN", "LOGIN_FAILED", http.StatusUnauthorized)
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid username or password"})
		return
	}

	loginMu.Lock()
	delete(loginAttempts, lockKey)
	loginMu.Unlock()

	if user.TOTPEnabled {
		if strings.TrimSpace(req.TOTPCode) == "" {
			writeJSON(w, http.StatusOK, map[string]any{
				"requires2fa": true,
				"message":     "Enter the 6-digit code from your authenticator app or a recovery backup code.",
			})
			return
		}
		plainSecret, decErr := DecryptTOTPSecret(h.jwtSecret, user.TOTPSecret)
		totpOK := decErr == nil && VerifyTOTPCode(plainSecret, req.TOTPCode, time.Now())
		if !totpOK {
			var hashes []string
			if user.RecoveryCodesJSON != "" {
				_ = json.Unmarshal([]byte(user.RecoveryCodesJSON), &hashes)
			}
			matched, remaining := ConsumeRecoveryCode(req.TOTPCode, hashes)
			if !matched {
				h.recordAuthEvent(r, user.FullName, user.Role, "LOGIN_2FA_FAILED", http.StatusUnauthorized)
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid 2FA or recovery code"})
				return
			}
			remJSON, _ := json.Marshal(remaining)
			_ = h.users.UpdateRecoveryCodes(r.Context(), user.ID, string(remJSON))
		}
	}

	token, err := SignHS256UserToken(h.jwtSecret, user.ID, user.FullName, user.Role, 1*time.Hour)
	if err != nil {
		writeError(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "cdi_auth_token",
		Value:    token,
		Path:     "/api",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https"),
		MaxAge:   3600,
	})
	h.recordAuthEvent(r, user.FullName, user.Role, "LOGIN_SUCCESS", http.StatusOK)

	writeJSON(w, http.StatusOK, map[string]any{
		"token":       token,
		"actor":       user.FullName,
		"username":    user.Username,
		"role":        strings.ToUpper(user.Role),
		"isSuperuser": user.IsSuperuser,
		"totpEnabled": user.TOTPEnabled,
	})
}

func (h *Handler) findAuthenticatedUser(r *http.Request) (*domain.User, error) {
	if h.users == nil {
		return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "user repository not configured"}
	}
	p := PrincipalFromContext(r.Context())
	users, err := h.users.List(r.Context())
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.UserID) != "" {
		for i := range users {
			if users[i].ID == p.UserID {
				return &users[i], nil
			}
		}
	}
	for i := range users {
		u := &users[i]
		if strings.EqualFold(u.Username, p.Actor) || strings.EqualFold(u.FullName, p.Actor) || strings.EqualFold(u.Email, p.Actor) {
			return u, nil
		}
	}
	return nil, &domain.DomainError{Sentinel: domain.ErrNotFound, Message: "authenticated user record not found"}
}

func (h *Handler) AuthMe(w http.ResponseWriter, r *http.Request) {
	u, err := h.findAuthenticatedUser(r)
	if err != nil {
		p := PrincipalFromContext(r.Context())
		writeJSON(w, http.StatusOK, map[string]any{
			"id":          p.UserID,
			"username":    p.Actor,
			"fullName":    p.Actor,
			"role":        p.Role,
			"totpEnabled": false,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":          u.ID,
		"username":    u.Username,
		"fullName":    u.FullName,
		"email":       u.Email,
		"role":        strings.ToUpper(u.Role),
		"isSuperuser": u.IsSuperuser,
		"totpEnabled": u.TOTPEnabled,
	})
}

func (h *Handler) currentOwnerKey(r *http.Request) string {
	p := PrincipalFromContext(r.Context())
	if strings.TrimSpace(p.UserID) != "" {
		return strings.TrimSpace(p.UserID)
	}
	if h.users != nil {
		if u, err := h.findAuthenticatedUser(r); err == nil && u != nil && strings.TrimSpace(u.ID) != "" {
			return u.ID
		}
	}
	actor := strings.ToLower(strings.TrimSpace(p.Actor))
	if actor == "" {
		return "actor:anonymous"
	}
	return "actor:" + actor
}

func (h *Handler) requireOwnedAudit(r *http.Request, auditID string) (*domain.CDIAudit, error) {
	item, err := h.audits.GetAudit(r.Context(), auditID)
	if err != nil {
		return nil, err
	}
	if item.OwnerUserID != h.currentOwnerKey(r) {
		return nil, &domain.DomainError{Sentinel: domain.ErrNotFound, Message: "audit not found"}
	}
	return item, nil
}

func (h *Handler) requireOwnedQuery(r *http.Request, queryID string) (*domain.PhysicianQuery, error) {
	items, err := h.queries.ListQueries(r.Context(), "", "")
	if err != nil {
		return nil, err
	}
	ownerKey := h.currentOwnerKey(r)
	for i := range items {
		if items[i].ID == queryID {
			if items[i].OwnerUserID != ownerKey {
				return nil, &domain.DomainError{Sentinel: domain.ErrNotFound, Message: "query not found"}
			}
			return &items[i], nil
		}
	}
	return nil, &domain.DomainError{Sentinel: domain.ErrNotFound, Message: "query not found"}
}

func (h *Handler) Setup2FA(w http.ResponseWriter, r *http.Request) {
	u, err := h.findAuthenticatedUser(r)
	if err != nil {
		writeError(w, err)
		return
	}
	secret, err := GenerateTOTPSecret()
	if err != nil {
		writeError(w, err)
		return
	}
	encryptedSecret, err := EncryptTOTPSecret(h.jwtSecret, secret)
	if err != nil {
		writeError(w, err)
		return
	}
	if err := h.users.UpdateTOTP(r.Context(), u.ID, encryptedSecret, false); err != nil {
		writeError(w, err)
		return
	}
	account := u.Email
	if account == "" {
		account = u.Username
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"secret":     secret,
		"otpauthUri": BuildOTPAuthURI("OT Beta CDI", account, secret),
	})
}

func (h *Handler) Enable2FA(w http.ResponseWriter, r *http.Request) {
	u, err := h.findAuthenticatedUser(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: err.Error()})
		return
	}
	if strings.TrimSpace(u.TOTPSecret) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "no 2FA secret found; click 'Generate 2FA Secret' first"})
		return
	}
	plainSecret, err := DecryptTOTPSecret(h.jwtSecret, u.TOTPSecret)
	if err != nil || strings.TrimSpace(plainSecret) == "" || !VerifyTOTPCode(plainSecret, req.Code, time.Now()) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid 2FA code; ensure device clock is synced and retry"})
		return
	}
	if err := h.users.UpdateTOTP(r.Context(), u.ID, u.TOTPSecret, true); err != nil {
		writeError(w, err)
		return
	}
	plainCodes, hashedCodes, err := GenerateRecoveryCodes(8)
	if err == nil {
		hashesJSON, _ := json.Marshal(hashedCodes)
		_ = h.users.UpdateRecoveryCodes(r.Context(), u.ID, string(hashesJSON))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"totpEnabled":   true,
		"recoveryCodes": plainCodes,
	})
}

func (h *Handler) Disable2FA(w http.ResponseWriter, r *http.Request) {
	u, err := h.findAuthenticatedUser(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: err.Error()})
		return
	}
	if u.TOTPEnabled {
		plainSecret, decErr := DecryptTOTPSecret(h.jwtSecret, u.TOTPSecret)
		if decErr != nil || !VerifyTOTPCode(plainSecret, req.Code, time.Now()) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid 2FA code"})
			return
		}
	}
	if err := h.users.UpdateTOTP(r.Context(), u.ID, "", false); err != nil {
		writeError(w, err)
		return
	}
	_ = h.users.UpdateRecoveryCodes(r.Context(), u.ID, "")
	writeJSON(w, http.StatusOK, map[string]any{"totpEnabled": false})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		RevokeToken(strings.TrimSpace(authHeader[7:]))
	} else if c, err := r.Cookie("cdi_auth_token"); err == nil && c.Value != "" {
		RevokeToken(c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "cdi_auth_token",
		Value:    "",
		Path:     "/api",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})
	writeJSON(w, http.StatusOK, map[string]string{"status": "logged_out"})
}

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	if h.users == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "user repository not configured"})
		return
	}
	users, err := h.users.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, users)
}

type createUserRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	FullName string `json:"fullName"`
	Role     string `json:"role"`
	Password string `json:"password"`
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	if h.users == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "user repository not configured"})
		return
	}
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: err.Error()})
		return
	}
	if strings.TrimSpace(req.Username) == "" || !strings.Contains(req.Email, "@") || len(req.Password) < 8 {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "valid username, email, and password (>=8 chars) are required"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, err)
		return
	}
	role := strings.ToUpper(strings.TrimSpace(req.Role))
	if role == "" {
		role = "CDI_SPECIALIST"
	}
	fullName := strings.TrimSpace(req.FullName)
	if fullName == "" {
		fullName = strings.TrimSpace(req.Username)
	}
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	now := time.Now().UTC()
	u := &domain.User{
		ID:           "usr_" + hex.EncodeToString(b),
		Username:     strings.TrimSpace(req.Username),
		Email:        strings.ToLower(strings.TrimSpace(req.Email)),
		FullName:     fullName,
		Role:         role,
		PasswordHash: string(hash),
		IsSuperuser:  role == "ADMIN",
		Active:       true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := h.users.Create(r.Context(), u); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, u)
}

func (h *Handler) UpdateUserStatus(w http.ResponseWriter, r *http.Request) {
	if h.users == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "user repository not configured"})
		return
	}
	id := r.PathValue("id")
	var req struct {
		Active bool `json:"active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: err.Error()})
		return
	}
	if err := h.users.UpdateActive(r.Context(), id, req.Active); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "active": req.Active})
}

func (h *Handler) AdminResetUserPassword(w http.ResponseWriter, r *http.Request) {
	if h.users == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "user repository not configured"})
		return
	}
	id := r.PathValue("id")
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Password) < 8 {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "password must be at least 8 characters"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, err)
		return
	}
	if err := h.users.UpdatePasswordHash(r.Context(), id, string(hash)); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "passwordReset": true})
}

func (h *Handler) AdminResetUser2FA(w http.ResponseWriter, r *http.Request) {
	if h.users == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "user repository not configured"})
		return
	}
	id := r.PathValue("id")
	if err := h.users.UpdateTOTP(r.Context(), id, "", false); err != nil {
		writeError(w, err)
		return
	}
	_ = h.users.UpdateRecoveryCodes(r.Context(), id, "")
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "totpEnabled": false})
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	u, err := h.findAuthenticatedUser(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var req struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.NewPassword) < 8 {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "newPassword must be at least 8 characters"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "current password is incorrect"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, err)
		return
	}
	if err := h.users.UpdatePasswordHash(r.Context(), u.ID, string(hash)); err != nil {
		writeError(w, err)
		return
	}
	h.recordAuthEvent(r, u.FullName, u.Role, "PASSWORD_CHANGED", http.StatusOK)
	writeJSON(w, http.StatusOK, map[string]any{"passwordChanged": true})
}

func (h *Handler) recordAuthEvent(r *http.Request, actor, role, eventType string, status int) {
	if h.phiLogs == nil {
		return
	}
	_ = h.phiLogs.Record(r.Context(), &domain.PHIAccessLog{
		ID:           newAuditLogID("auth"),
		Method:       r.Method,
		Path:         r.URL.Path,
		Actor:        actor,
		ActorRole:    role,
		ResourceType: eventType,
		StatusCode:   status,
		AccessedAt:   time.Now().UTC(),
	})
}

type analyzeTextRequest struct {
	RawText      string `json:"rawText"`
	ApplyToAudit bool   `json:"applyToAudit"`
}

func (h *Handler) AnalyzeRawText(w http.ResponseWriter, r *http.Request) {
	if h.aiAnalysis == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "AI analysis service is not configured"})
		return
	}
	id := r.PathValue("id")
	if strings.TrimSpace(id) != "" {
		if _, err := h.requireOwnedAudit(r, id); err != nil {
			writeError(w, err)
			return
		}
	}
	var req analyzeTextRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: err.Error()})
		return
	}
	res, err := h.aiAnalysis.AnalyzeRawClinicalText(r.Context(), id, req.RawText, req.ApplyToAudit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) ImportFHIRBundle(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "failed to read FHIR bundle payload"})
		return
	}
	audit, err := fhir.ParseFHIRBundleToAudit(body)
	if err != nil {
		writeError(w, err)
		return
	}
	audit.OwnerUserID = h.currentOwnerKey(r)
	created, err := h.audits.CreateAudit(r.Context(), audit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

type ocrScanImageItem struct {
	FileName    string `json:"fileName"`
	ImageBase64 string `json:"imageBase64"`
	MimeType    string `json:"mimeType"`
}

type ocrScanRequest struct {
	ImageBase64  string             `json:"imageBase64"`
	MimeType     string             `json:"mimeType"`
	Images       []ocrScanImageItem `json:"images"`
	ApplyToAudit bool               `json:"applyToAudit"`
}

func (h *Handler) ScanOCRImage(w http.ResponseWriter, r *http.Request) {
	if h.aiAnalysis == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "OCR analysis service is not configured"})
		return
	}
	id := r.PathValue("id")
	if strings.TrimSpace(id) != "" {
		if _, err := h.requireOwnedAudit(r, id); err != nil {
			writeError(w, err)
			return
		}
	}
	var req ocrScanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: err.Error()})
		return
	}

	inputs := make([]usecase.OCRImageInput, 0, len(req.Images)+1)
	for _, item := range req.Images {
		if strings.TrimSpace(item.ImageBase64) != "" {
			inputs = append(inputs, usecase.OCRImageInput{
				FileName:    item.FileName,
				MimeType:    item.MimeType,
				ImageBase64: item.ImageBase64,
			})
		}
	}
	if len(inputs) == 0 && strings.TrimSpace(req.ImageBase64) != "" {
		inputs = append(inputs, usecase.OCRImageInput{
			FileName:    "page-1",
			MimeType:    req.MimeType,
			ImageBase64: req.ImageBase64,
		})
	}

	res, err := h.aiAnalysis.AnalyzeClinicalImages(r.Context(), id, inputs, req.ApplyToAudit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) RefineQueryWithAI(w http.ResponseWriter, r *http.Request) {
	if h.aiAnalysis == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "AI refinement service is not configured"})
		return
	}
	id := r.PathValue("id")
	if _, err := h.requireOwnedQuery(r, id); err != nil {
		writeError(w, err)
		return
	}
	p := PrincipalFromContext(r.Context())
	updated, err := h.aiAnalysis.RefineQueryWithAI(r.Context(), id, p.Actor)
	if err != nil {
		if errors.Is(err, domain.ErrComplianceBlocked) && updated != nil {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
				"error": err.Error(),
				"query": updated,
			})
			return
		}
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) GenerateAuditReport(w http.ResponseWriter, r *http.Request) {
	if h.aiAnalysis == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "AI report generator is not configured"})
		return
	}
	id := r.PathValue("id")
	if _, err := h.requireOwnedAudit(r, id); err != nil {
		writeError(w, err)
		return
	}
	report, err := h.aiAnalysis.GenerateAuditReport(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (h *Handler) ExportAuditReport(w http.ResponseWriter, r *http.Request) {
	if h.aiAnalysis == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "AI report generator is not configured"})
		return
	}
	id := r.PathValue("id")
	if _, err := h.requireOwnedAudit(r, id); err != nil {
		writeError(w, err)
		return
	}
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		format = "pdf"
	}
	if format != "pdf" && format != "docx" {
		writeError(w, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "format must be 'pdf' or 'docx'"})
		return
	}

	report, err := h.aiAnalysis.GenerateAuditReport(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}

	fileBase := report.EncounterID
	if strings.TrimSpace(fileBase) == "" {
		fileBase = report.AuditID
	}
	fileBase = strings.ReplaceAll(fileBase, " ", "_")

	if format == "docx" {
		data, err := usecase.RenderAuditReportDOCX(report)
		if err != nil {
			writeError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
		w.Header().Set("Content-Disposition", "attachment; filename=\"cdi-report-"+fileBase+".docx\"")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
		return
	}

	data, err := usecase.RenderAuditReportPDF(report)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=\"cdi-report-"+fileBase+".pdf\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrInvalidInput):
		status = http.StatusBadRequest
	case errors.Is(err, domain.ErrComplianceBlocked):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, domain.ErrDuplicateQuery):
		status = http.StatusConflict
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
