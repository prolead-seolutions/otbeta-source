package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/otbeta/cdi-platform/internal/domain"
)

type stubQueryRepo struct {
	queries map[string]*domain.PhysicianQuery
}

func (s *stubQueryRepo) Create(_ context.Context, q *domain.PhysicianQuery) error {
	s.queries[q.ID] = q
	return nil
}
func (s *stubQueryRepo) Update(_ context.Context, q *domain.PhysicianQuery) error {
	s.queries[q.ID] = q
	return nil
}
func (s *stubQueryRepo) GetByID(_ context.Context, id string) (*domain.PhysicianQuery, error) {
	q, ok := s.queries[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copyQ := *q
	return &copyQ, nil
}
func (s *stubQueryRepo) ListByAuditID(_ context.Context, auditID string) ([]domain.PhysicianQuery, error) {
	var out []domain.PhysicianQuery
	for _, q := range s.queries {
		if q.AuditID == auditID {
			out = append(out, *q)
		}
	}
	return out, nil
}
func (s *stubQueryRepo) ListAll(_ context.Context, _ string) ([]domain.PhysicianQuery, error) {
	return nil, nil
}

type stubQueryAuditRepo struct {
	events []domain.QueryAuditEvent
}

func (s *stubQueryAuditRepo) Append(_ context.Context, e *domain.QueryAuditEvent) error {
	s.events = append(s.events, *e)
	return nil
}
func (s *stubQueryAuditRepo) ListByQueryID(_ context.Context, queryID string) ([]domain.QueryAuditEvent, error) {
	return s.events, nil
}

type mockAIProvider struct {
	lastPromptedText string
	refinedOutput    string
}

func (m *mockAIProvider) ProviderMode() string { return "mock_ai" }
func (m *mockAIProvider) ExtractStructuredChart(_ context.Context, redactedText string) (*domain.StructuredExtractionOutput, error) {
	m.lastPromptedText = redactedText
	return &domain.StructuredExtractionOutput{
		ProviderMode:   "mock_ai",
		ChiefComplaint: "Shortness of breath",
	}, nil
}
func (m *mockAIProvider) RefineNonleadingQuery(_ context.Context, _ domain.PhysicianQuery) (string, error) {
	return m.refinedOutput, nil
}
func (m *mockAIProvider) SynthesizeReportNarrative(_ context.Context, r domain.CDIAuditReport) (*domain.NarrativeSynthesis, error) {
	return &domain.NarrativeSynthesis{
		ProviderMode:              "mock_ai",
		ExecutiveSummary:          "Summary for " + r.EncounterID,
		ClinicalTimelineNarrative: "Timeline narrative",
		RecommendationsNarrative:  "- Clarify HF",
	}, nil
}

func TestPHIRedactionBeforeAIExtraction(t *testing.T) {
	mockAI := &mockAIProvider{}
	uc := NewAIAnalysisUsecase(nil, nil, nil, nil, nil, nil, NewComplianceFirewall(), mockAI)

	raw := "Patient: John Doe\nMRN: 99887766\nDOB: 01/15/1955\nSSN: 123-45-6789\nPhone: 555-234-5678\nEmail: john@example.com\nChief Complaint: Dyspnea"
	res, err := uc.AnalyzeRawClinicalText(context.Background(), "", raw, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.PHIRedacted || res.RedactedEntityCount < 5 {
		t.Fatalf("expected PHI redaction >=5 entities, got %d", res.RedactedEntityCount)
	}
	for _, secret := range []string{"John Doe", "99887766", "123-45-6789", "john@example.com"} {
		if strings.Contains(mockAI.lastPromptedText, secret) {
			t.Fatalf("PHI %q leaked to AI provider: %s", secret, mockAI.lastPromptedText)
		}
	}
}

func TestComplianceFirewallBlocksLeadingAIQueryRefinement(t *testing.T) {
	qRepo := &stubQueryRepo{
		queries: map[string]*domain.PhysicianQuery{
			"qry_1": {
				ID:                        "qry_1",
				AuditID:                   "aud_1",
				RuleID:                    "HF_SPECIFICITY_001",
				ClinicalEvidenceAndSource: "[Echo] LVEF 30%",
				NonleadingQueryText:       "Could you clarify the acuity and type of heart failure?",
				QueryType:                 domain.QueryTypeMultipleChoice,
				Options: []domain.QueryOption{
					{Label: "Acute systolic heart failure", EvidenceCitation: "[Echo] LVEF 30%"},
					{Label: "Other (please specify)", IsEscapeOption: true},
					{Label: "Clinically unable to determine", IsEscapeOption: true},
				},
				Status: domain.QueryStatusPendingCDIReview,
			},
		},
	}
	auditTrail := &stubQueryAuditRepo{}
	mockAI := &mockAIProvider{
		refinedOutput: "Please confirm the patient has acute systolic heart failure to capture MCC and boost DRG weight.",
	}

	uc := NewAIAnalysisUsecase(nil, nil, qRepo, auditTrail, nil, nil, NewComplianceFirewall(), mockAI)
	_, err := uc.RefineQueryWithAI(context.Background(), "qry_1", "CDI Tester")
	if !errors.Is(err, domain.ErrComplianceBlocked) {
		t.Fatalf("expected ErrComplianceBlocked when AI produced leading DRG query, got %v", err)
	}
	// Ensure original compliant text in repository remained untouched
	if qRepo.queries["qry_1"].NonleadingQueryText != "Could you clarify the acuity and type of heart failure?" {
		t.Fatalf("expected repository query text to remain unchanged after firewall block")
	}
	if len(auditTrail.events) != 1 || auditTrail.events[0].EventType != "AI_REFINEMENT_BLOCKED" {
		t.Fatalf("expected AI_REFINEMENT_BLOCKED audit event, got %+v", auditTrail.events)
	}
}
