package httpadapter

import (
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	httpRequestsTotal atomic.Int64
	httpErrorsTotal   atomic.Int64
	structuredLogger  = slog.New(slog.NewJSONHandler(os.Stdout, nil))
)

// NewRouter wires all HTTP endpoints with CORS, RBAC Auth, PHI Access Logging, and request logging middleware.
func NewRouter(h *Handler, allowedOrigins string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/health", h.Health)
	mux.HandleFunc("GET /api/v1/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = fmt.Fprintf(w, "# TYPE cdi_http_requests_total counter\ncdi_http_requests_total %d\n# TYPE cdi_http_errors_total counter\ncdi_http_errors_total %d\n",
			httpRequestsTotal.Load(), httpErrorsTotal.Load())
	})
	mux.HandleFunc("POST /api/v1/auth/login", h.Login)
	mux.HandleFunc("POST /api/v1/auth/logout", h.Logout)
	mux.HandleFunc("GET /api/v1/auth/me", RequireRoles(h.AuthMe, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "PROVIDER", "ADMIN"))
	mux.HandleFunc("POST /api/v1/auth/change-password", RequireRoles(h.ChangePassword, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "PROVIDER", "ADMIN"))
	mux.HandleFunc("POST /api/v1/auth/dev-token", h.IssueDevToken)
	mux.HandleFunc("POST /api/v1/auth/2fa/setup", RequireRoles(h.Setup2FA, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "PROVIDER", "ADMIN"))
	mux.HandleFunc("POST /api/v1/auth/2fa/enable", RequireRoles(h.Enable2FA, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "PROVIDER", "ADMIN"))
	mux.HandleFunc("POST /api/v1/auth/2fa/disable", RequireRoles(h.Disable2FA, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "PROVIDER", "ADMIN"))
	mux.HandleFunc("GET /api/v1/users", RequireRoles(h.ListUsers, "ADMIN"))
	mux.HandleFunc("POST /api/v1/users", RequireRoles(h.CreateUser, "ADMIN"))
	mux.HandleFunc("PATCH /api/v1/users/{id}/status", RequireRoles(h.UpdateUserStatus, "ADMIN"))
	mux.HandleFunc("POST /api/v1/users/{id}/reset-password", RequireRoles(h.AdminResetUserPassword, "ADMIN"))
	mux.HandleFunc("POST /api/v1/users/{id}/reset-2fa", RequireRoles(h.AdminResetUser2FA, "ADMIN"))

	mux.HandleFunc("GET /api/v1/audits", RequireRoles(h.ListAudits, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "PROVIDER", "ADMIN"))
	mux.HandleFunc("POST /api/v1/audits", RequireRoles(h.CreateAudit, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "ADMIN"))
	mux.HandleFunc("GET /api/v1/audits/{id}", RequireRoles(h.GetAudit, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "PROVIDER", "ADMIN"))
	mux.HandleFunc("PUT /api/v1/audits/{id}", RequireRoles(h.UpdateAudit, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "ADMIN"))
	mux.HandleFunc("DELETE /api/v1/audits/{id}", RequireRoles(h.DeleteAudit, "CDI_SPECIALIST", "CODING_LEAD", "ADMIN"))
	mux.HandleFunc("POST /api/v1/audits/{id}/evaluate", RequireRoles(h.EvaluateAudit, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "ADMIN"))
	mux.HandleFunc("POST /api/v1/audits/{id}/analyze-text", RequireRoles(h.AnalyzeRawText, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "ADMIN"))
	mux.HandleFunc("POST /api/v1/audits/{id}/ocr-scan", RequireRoles(h.ScanOCRImage, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "ADMIN"))
	mux.HandleFunc("POST /api/v1/ocr/scan", RequireRoles(h.ScanOCRImage, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "ADMIN"))
	mux.HandleFunc("POST /api/v1/fhir/import", RequireRoles(h.ImportFHIRBundle, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "ADMIN"))
	mux.HandleFunc("POST /api/v1/audits/{id}/report", RequireRoles(h.GenerateAuditReport, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "PROVIDER", "ADMIN"))
	mux.HandleFunc("GET /api/v1/audits/{id}/report/export", RequireRoles(h.ExportAuditReport, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "PROVIDER", "ADMIN"))
	mux.HandleFunc("POST /api/v1/audits/{id}/validate-coding", RequireRoles(h.ValidateAuditCoding, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "ADMIN"))
	mux.HandleFunc("POST /api/v1/coding/validate", RequireRoles(h.ValidateCodingDraft, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "ADMIN"))

	mux.HandleFunc("GET /api/v1/queries", RequireRoles(h.ListQueries, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "PROVIDER", "ADMIN"))
	mux.HandleFunc("POST /api/v1/queries", RequireRoles(h.CreateQuery, "CDI_SPECIALIST", "CODING_LEAD", "ADMIN"))
	mux.HandleFunc("POST /api/v1/queries/validate", RequireRoles(h.ValidateQueryDraft, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "ADMIN"))
	mux.HandleFunc("POST /api/v1/queries/{id}/review", RequireRoles(h.ReviewQuery, "CDI_SPECIALIST", "CODING_LEAD", "ADMIN"))
	mux.HandleFunc("POST /api/v1/queries/{id}/ai-refine", RequireRoles(h.RefineQueryWithAI, "CDI_SPECIALIST", "CODING_LEAD", "ADMIN"))
	mux.HandleFunc("POST /api/v1/queries/{id}/response", RequireRoles(h.RecordProviderResponse, "PROVIDER", "CDI_SPECIALIST", "ADMIN"))
	mux.HandleFunc("GET /api/v1/queries/{id}/history", RequireRoles(h.GetQueryHistory, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "ADMIN"))

	mux.HandleFunc("GET /api/v1/rules", RequireRoles(h.ListRules, "CDI_SPECIALIST", "AUDITOR", "CODING_LEAD", "PROVIDER", "ADMIN"))
	mux.HandleFunc("POST /api/v1/rules", RequireRoles(h.SaveRule, "CDI_SPECIALIST", "CODING_LEAD", "ADMIN"))

	mux.HandleFunc("GET /api/v1/guidelines", h.ListGuidelines)
	mux.HandleFunc("GET /api/v1/audit-logs", RequireRoles(h.ListPHIAccessLogs, "CDI_SPECIALIST", "CODING_LEAD", "ADMIN"))

	wrapped := PHIAccessMiddleware(h.phiLogs, mux)
	wrapped = AuthMiddlewareWithOIDC(h.authMode, h.jwtSecret, h.oidcVerifier, wrapped)
	wrapped = bodyLimitMiddleware(wrapped, 32<<20) // 32 MiB max request body (supports multi-page base64 OCR images)
	wrapped = rateLimitMiddleware(wrapped, 120, time.Minute)
	wrapped = securityHeadersMiddleware(wrapped)
	wrapped = corsMiddleware(wrapped, allowedOrigins)
	return loggingMiddleware(wrapped)
}

func corsMiddleware(next http.Handler, allowedOrigins string) http.Handler {
	origins := strings.Split(allowedOrigins, ",")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			for _, allowed := range origins {
				a := strings.TrimSpace(allowed)
				if a == "*" || a == origin {
					w.Header().Set("Access-Control-Allow-Origin", origin)
					break
				}
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-CDI-Actor, X-CDI-Role")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type statusCapturingWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *statusCapturingWriter) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		cw := &statusCapturingWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(cw, r)
		httpRequestsTotal.Add(1)
		if cw.statusCode >= 400 {
			httpErrorsTotal.Add(1)
		}
		structuredLogger.Info("http_request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", cw.statusCode,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

func bodyLimitMiddleware(next http.Handler, maxBytes int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
		}
		next.ServeHTTP(w, r)
	})
}

func rateLimitMiddleware(next http.Handler, maxRequests int, window time.Duration) http.Handler {
	type clientBucket struct {
		count     int
		windowEnd time.Time
	}
	var (
		mu          sync.Mutex
		buckets     = make(map[string]*clientBucket)
		lastPruned  = time.Now()
	)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions || r.URL.Path == "/api/v1/health" {
			next.ServeHTTP(w, r)
			return
		}
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		now := time.Now()
		mu.Lock()
		if now.Sub(lastPruned) >= window {
			for k, v := range buckets {
				if now.After(v.windowEnd) {
					delete(buckets, k)
				}
			}
			lastPruned = now
		}
		b, ok := buckets[ip]
		if !ok || now.After(b.windowEnd) {
			b = &clientBucket{count: 0, windowEnd: now.Add(window)}
			buckets[ip] = b
		}
		b.count++
		exceeded := b.count > maxRequests
		mu.Unlock()
		if exceeded {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate limit exceeded"})
			return
		}
		next.ServeHTTP(w, r)
	})
}
