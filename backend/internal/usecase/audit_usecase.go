package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"github.com/otbeta/cdi-platform/internal/domain"
)

// AuditUsecase orchestrates CDI Documentation Audit lifecycle, pipeline execution, and FY 2027 coding validation.
type AuditUsecase struct {
	auditRepo      AuditRepository
	ruleRepo       RuleRepository
	queryRepo      QueryRepository
	queryAuditRepo QueryAuditRepository
	engine         *CDIEngine
	validator      *CodingValidator
}

// NewAuditUsecase constructs an AuditUsecase.
func NewAuditUsecase(
	auditRepo AuditRepository,
	ruleRepo RuleRepository,
	queryRepo QueryRepository,
	queryAuditRepo QueryAuditRepository,
	engine *CDIEngine,
	validator *CodingValidator,
) *AuditUsecase {
	return &AuditUsecase{
		auditRepo:      auditRepo,
		ruleRepo:       ruleRepo,
		queryRepo:      queryRepo,
		queryAuditRepo: queryAuditRepo,
		engine:         engine,
		validator:      validator,
	}
}

func (u *AuditUsecase) CreateAudit(ctx context.Context, audit *domain.CDIAudit) (*domain.CDIAudit, error) {
	if audit == nil {
		return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "audit payload is required"}
	}
	now := time.Now().UTC()
	if strings.TrimSpace(audit.ID) == "" {
		audit.ID = generateID("aud")
	}
	if audit.AuditInfo.Status == "" {
		audit.AuditInfo.Status = domain.AuditStatusDraft
	}
	audit.CreatedAt = now
	audit.UpdatedAt = now
	if err := u.auditRepo.Create(ctx, audit); err != nil {
		return nil, err
	}
	return audit, nil
}

func (u *AuditUsecase) UpdateAudit(ctx context.Context, audit *domain.CDIAudit) (*domain.CDIAudit, error) {
	if audit == nil || strings.TrimSpace(audit.ID) == "" {
		return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "audit id is required"}
	}
	existing, err := u.auditRepo.GetByID(ctx, audit.ID)
	if err != nil {
		return nil, err
	}
	audit.CreatedAt = existing.CreatedAt
	audit.UpdatedAt = time.Now().UTC()
	if err := u.auditRepo.Update(ctx, audit); err != nil {
		return nil, err
	}
	return audit, nil
}

func (u *AuditUsecase) GetAudit(ctx context.Context, id string) (*domain.CDIAudit, error) {
	return u.auditRepo.GetByID(ctx, id)
}

func (u *AuditUsecase) ListAudits(ctx context.Context) ([]domain.CDIAudit, error) {
	return u.auditRepo.List(ctx)
}

// ListAuditsByOwner returns only audits owned by ownerUserID, using SQL filtering when supported.
func (u *AuditUsecase) ListAuditsByOwner(ctx context.Context, ownerUserID string) ([]domain.CDIAudit, error) {
	if lister, ok := u.auditRepo.(AuditOwnerLister); ok {
		return lister.ListByOwner(ctx, ownerUserID)
	}
	items, err := u.auditRepo.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.CDIAudit, 0, len(items))
	for _, it := range items {
		if it.OwnerUserID == ownerUserID {
			out = append(out, it)
		}
	}
	return out, nil
}

func (u *AuditUsecase) DeleteAudit(ctx context.Context, id string) error {
	return u.auditRepo.Delete(ctx, id)
}

// EvaluateAudit runs the full 11-stage CDI rule pipeline and persists newly generated query drafts.
func (u *AuditUsecase) EvaluateAudit(ctx context.Context, auditID string) (*domain.PipelineRunResult, error) {
	audit, err := u.auditRepo.GetByID(ctx, auditID)
	if err != nil {
		return nil, err
	}
	rules, err := u.ruleRepo.List(ctx, true)
	if err != nil {
		return nil, err
	}
	existingQueries, err := u.queryRepo.ListByAuditID(ctx, auditID)
	if err != nil {
		return nil, err
	}

	result := u.engine.RunPipeline(audit, rules, existingQueries)
	for i := range result.GeneratedQueries {
		q := &result.GeneratedQueries[i]
		q.OwnerUserID = audit.OwnerUserID
		if q.ID == "" {
			q.ID = generateID("qry")
		}
		if err := u.queryRepo.Create(ctx, q); err != nil {
			return nil, err
		}
		if u.queryAuditRepo != nil {
			_ = u.queryAuditRepo.Append(ctx, &domain.QueryAuditEvent{
				ID:                generateID("qev"),
				QueryID:           q.ID,
				AuditID:           q.AuditID,
				EventType:         "CREATED_BY_ENGINE",
				Actor:             "CDI_ENGINE",
				ActorRole:         "SYSTEM",
				NewStatus:         q.Status,
				Notes:             q.DocumentationIssue,
				QueryTextSnapshot: q.NonleadingQueryText,
				FirewallDecision:  q.ComplianceResult.FirewallDecision,
				ViolationCount:    len(q.ComplianceResult.Violations),
				CreatedAt:         time.Now().UTC(),
			})
		}
	}

	if len(result.GeneratedQueries) > 0 && audit.AuditInfo.Status == domain.AuditStatusDraft {
		audit.AuditInfo.Status = domain.AuditStatusQueryPending
		audit.UpdatedAt = time.Now().UTC()
		_ = u.auditRepo.Update(ctx, audit)
	}

	return &result, nil
}

// ValidateAuditCoding runs FY 2027 ICD-10-CM tabular, sequencing, and POA validation on a stored audit.
func (u *AuditUsecase) ValidateAuditCoding(ctx context.Context, auditID string) (*domain.CodingValidationReport, error) {
	audit, err := u.auditRepo.GetByID(ctx, auditID)
	if err != nil {
		return nil, err
	}
	report := u.validator.ValidateAuditCoding(audit)
	return &report, nil
}

// ValidateCodingDraft validates an unsaved audit payload directly.
func (u *AuditUsecase) ValidateCodingDraft(audit *domain.CDIAudit) domain.CodingValidationReport {
	return u.validator.ValidateAuditCoding(audit)
}

func generateID(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}
