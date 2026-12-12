package httpadapter_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	httpadapter "github.com/otbeta/cdi-platform/internal/adapter/http"
	"github.com/otbeta/cdi-platform/internal/domain"
	aiadapter "github.com/otbeta/cdi-platform/internal/infrastructure/ai"
	gormpersistence "github.com/otbeta/cdi-platform/internal/infrastructure/persistence/gorm"
	"github.com/otbeta/cdi-platform/internal/infrastructure/seed"
	"github.com/otbeta/cdi-platform/internal/usecase"
)

func setupTestRouter(t *testing.T, authMode string) http.Handler {
	t.Helper()
	db, err := gormpersistence.OpenDatabase("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite via GORM: %v", err)
	}

	auditRepo := gormpersistence.NewGormAuditRepository(db)
	ruleRepo := gormpersistence.NewGormRuleRepository(db)
	queryRepo := gormpersistence.NewGormQueryRepository(db)
	queryAuditRepo := gormpersistence.NewGormQueryAuditRepository(db)
	phiRepo := gormpersistence.NewGormPHIAccessRepository(db)
	guidelineRepo := gormpersistence.NewGormGuidelineRepository(db)

	if err := seed.SeedFY2027Data(context.Background(), auditRepo, ruleRepo, guidelineRepo); err != nil {
		t.Fatalf("failed to seed FY2027 data: %v", err)
	}

	firewall := usecase.NewComplianceFirewall()
	engine := usecase.NewCDIEngine(firewall)
	validator := usecase.NewCodingValidator()
	aiProvider := aiadapter.NewMultiProviderAIAdapter("offline", "", "", "")
	aiUC := usecase.NewAIAnalysisUsecase(auditRepo, ruleRepo, queryRepo, queryAuditRepo, engine, validator, firewall, aiProvider)

	h := httpadapter.NewHandler(
		usecase.NewAuditUsecase(auditRepo, ruleRepo, queryRepo, queryAuditRepo, engine, validator),
		usecase.NewQueryUsecase(queryRepo, auditRepo, queryAuditRepo, firewall),
		usecase.NewRuleUsecase(ruleRepo),
		usecase.NewGuidelineUsecase(guidelineRepo),
		aiUC,
		phiRepo,
		authMode,
		"test-jwt-secret",
	)
	return httpadapter.NewRouter(h, "http://localhost:4200")
}

func TestEndToEndAuditEvaluateAndComplianceGovernance(t *testing.T) {
	router := setupTestRouter(t, "optional")

	// 1. Health endpoint
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from health, got %d", rec.Code)
	}

	// 2. Evaluate seeded sample audit
	evalReq := httptest.NewRequest(http.MethodPost, "/api/v1/audits/aud_sample_001/evaluate", nil)
	evalRec := httptest.NewRecorder()
	router.ServeHTTP(evalRec, evalReq)
	if evalRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from evaluate, got %d: %s", evalRec.Code, evalRec.Body.String())
	}

	var runResult domain.PipelineRunResult
	if err := json.Unmarshal(evalRec.Body.Bytes(), &runResult); err != nil {
		t.Fatalf("failed to decode pipeline result: %v", err)
	}
	if len(runResult.Evaluations) == 0 || len(runResult.GeneratedQueries) == 0 {
		t.Fatalf("expected triggered evaluations and generated queries, got evals=%d queries=%d",
			len(runResult.Evaluations), len(runResult.GeneratedQueries))
	}

	// Verify urosepsis rule generated a pending CDI review query
	var targetQueryID string
	for _, q := range runResult.GeneratedQueries {
		if q.RuleID == "SEPSIS_UROSEPSIS_001" {
			targetQueryID = q.ID
			break
		}
	}
	if targetQueryID == "" {
		t.Fatalf("expected SEPSIS_UROSEPSIS_001 query to be generated for aud_sample_001")
	}

	// 3. Compliance Firewall must reject an edit introducing leading/DRG language on review
	badReviewBody := []byte(`{
		"action": "approve",
		"cdiReviewer": "Reviewer A",
		"notes": "testing block",
		"updatedText": "Please confirm the patient has severe sepsis to capture MCC and higher DRG weight."
	}`)
	badReviewReq := httptest.NewRequest(http.MethodPost, "/api/v1/queries/"+targetQueryID+"/review", bytes.NewReader(badReviewBody))
	badReviewRec := httptest.NewRecorder()
	router.ServeHTTP(badReviewRec, badReviewReq)
	if badReviewRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 compliance block for leading query edit, got %d: %s", badReviewRec.Code, badReviewRec.Body.String())
	}

	// 4. Compliant edit + send succeeds, then provider response closes the query
	goodReviewBody := []byte(`{
		"action": "send",
		"cdiReviewer": "Senior CDI Specialist",
		"notes": "Verified clinical indicators",
		"updatedText": "Urosepsis is documented with WBC 15.8, lactate 3.1, and positive E. coli urine culture. Per coding guidelines, urosepsis has no default code; could you please clarify the definitive diagnosis?"
	}`)
	goodReviewReq := httptest.NewRequest(http.MethodPost, "/api/v1/queries/"+targetQueryID+"/review", bytes.NewReader(goodReviewBody))
	goodReviewRec := httptest.NewRecorder()
	router.ServeHTTP(goodReviewRec, goodReviewReq)
	if goodReviewRec.Code != http.StatusOK {
		t.Fatalf("expected 200 when sending compliant query, got %d: %s", goodReviewRec.Code, goodReviewRec.Body.String())
	}

	respBody := []byte(`{"providerResponse": "Sepsis due to E. coli urinary tract infection with associated acute lactic acidosis (POA = Y)."}`)
	respReq := httptest.NewRequest(http.MethodPost, "/api/v1/queries/"+targetQueryID+"/response", bytes.NewReader(respBody))
	respRec := httptest.NewRecorder()
	router.ServeHTTP(respRec, respReq)
	if respRec.Code != http.StatusOK {
		t.Fatalf("expected 200 recording provider response, got %d: %s", respRec.Code, respRec.Body.String())
	}
	var answered domain.PhysicianQuery
	if err := json.Unmarshal(respRec.Body.Bytes(), &answered); err != nil {
		t.Fatalf("decode answered query: %v", err)
	}
	if answered.Status != domain.QueryStatusAnswered {
		t.Fatalf("expected query status answered, got %s", answered.Status)
	}

	// 5. Verify immutable QueryAuditEvent history recorded all transitions
	histReq := httptest.NewRequest(http.MethodGet, "/api/v1/queries/"+targetQueryID+"/history", nil)
	histRec := httptest.NewRecorder()
	router.ServeHTTP(histRec, histReq)
	if histRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from query history, got %d", histRec.Code)
	}
	var events []domain.QueryAuditEvent
	if err := json.Unmarshal(histRec.Body.Bytes(), &events); err != nil {
		t.Fatalf("decode history: %v", err)
	}
	if len(events) < 4 {
		t.Fatalf("expected at least 4 audit events (created, blocked, sent, responded), got %d", len(events))
	}

	// 6. Verify FY 2027 Coding Validation endpoint & PHI audit logs
	valReq := httptest.NewRequest(http.MethodPost, "/api/v1/audits/aud_sample_001/validate-coding", nil)
	valRec := httptest.NewRecorder()
	router.ServeHTTP(valRec, valReq)
	if valRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from validate-coding, got %d: %s", valRec.Code, valRec.Body.String())
	}

	phiReq := httptest.NewRequest(http.MethodGet, "/api/v1/audit-logs", nil)
	phiRec := httptest.NewRecorder()
	router.ServeHTTP(phiRec, phiReq)
	if phiRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from audit-logs, got %d", phiRec.Code)
	}
	var logs []domain.PHIAccessLog
	if err := json.Unmarshal(phiRec.Body.Bytes(), &logs); err != nil || len(logs) == 0 {
		t.Fatalf("expected non-empty PHI access logs, err=%v count=%d", err, len(logs))
	}

	// 7. AI raw text extraction (PHI-redacted) + AI query refine + Grounded Audit Report generation
	analyzeBody := []byte(`{"rawText": "Patient: Jane Doe\nMRN: 123456\nChief Complaint: Shortness of breath\nLabs: Creatinine 2.1 (baseline 1.0)\nEcho: LVEF 35%", "applyToAudit": false}`)
	analyzeReq := httptest.NewRequest(http.MethodPost, "/api/v1/audits/aud_sample_001/analyze-text", bytes.NewReader(analyzeBody))
	analyzeRec := httptest.NewRecorder()
	router.ServeHTTP(analyzeRec, analyzeReq)
	if analyzeRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from analyze-text, got %d: %s", analyzeRec.Code, analyzeRec.Body.String())
	}
	var ext domain.StructuredExtractionOutput
	if err := json.Unmarshal(analyzeRec.Body.Bytes(), &ext); err != nil || !ext.PHIRedacted || ext.RedactedEntityCount < 2 {
		t.Fatalf("expected PHI-redacted extraction, got %+v err=%v", ext, err)
	}

	refineReq := httptest.NewRequest(http.MethodPost, "/api/v1/queries/"+targetQueryID+"/ai-refine", nil)
	refineRec := httptest.NewRecorder()
	router.ServeHTTP(refineRec, refineReq)
	if refineRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from ai-refine, got %d: %s", refineRec.Code, refineRec.Body.String())
	}

	repReq := httptest.NewRequest(http.MethodPost, "/api/v1/audits/aud_sample_001/report", nil)
	repRec := httptest.NewRecorder()
	router.ServeHTTP(repRec, repReq)
	if repRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from report generation, got %d: %s", repRec.Code, repRec.Body.String())
	}
	var report domain.CDIAuditReport
	if err := json.Unmarshal(repRec.Body.Bytes(), &report); err != nil || report.MarkdownReport == "" || len(report.IdentifiedGaps) == 0 {
		t.Fatalf("expected grounded CDI audit report with gaps and markdown, got err=%v gaps=%d", err, len(report.IdentifiedGaps))
	}
}

func TestEnforcedRBACAndJWTAuth(t *testing.T) {
	router := setupTestRouter(t, "enforced")

	// Missing token -> 401
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/v1/audits", nil)
	unauthRec := httptest.NewRecorder()
	router.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when auth enforced without token, got %d", unauthRec.Code)
	}

	// AUDITOR role cannot save rules -> 403
	auditorToken, _ := httpadapter.SignHS256Token("test-jwt-secret", "auditor_1", "AUDITOR", 60*1e9)
	forbidReq := httptest.NewRequest(http.MethodPost, "/api/v1/rules", bytes.NewReader([]byte(`{"ruleId":"X","ruleName":"Y"}`)))
	forbidReq.Header.Set("Authorization", "Bearer "+auditorToken)
	forbidRec := httptest.NewRecorder()
	router.ServeHTTP(forbidRec, forbidReq)
	if forbidRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for AUDITOR posting rules, got %d", forbidRec.Code)
	}

	// AUDITOR can list audits -> 200
	okReq := httptest.NewRequest(http.MethodGet, "/api/v1/audits", nil)
	okReq.Header.Set("Authorization", "Bearer "+auditorToken)
	okRec := httptest.NewRecorder()
	router.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for AUDITOR listing audits, got %d", okRec.Code)
	}
}
