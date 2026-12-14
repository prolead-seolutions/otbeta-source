package usecase

import (
	"context"
	"time"

	"github.com/otbeta/cdi-platform/internal/domain"
)

// AuditRepository persists and retrieves CDI Documentation Audits.
type AuditRepository interface {
	Create(ctx context.Context, audit *domain.CDIAudit) error
	Update(ctx context.Context, audit *domain.CDIAudit) error
	GetByID(ctx context.Context, id string) (*domain.CDIAudit, error)
	List(ctx context.Context) ([]domain.CDIAudit, error)
	Delete(ctx context.Context, id string) error
}

// RuleRepository persists and retrieves version-controlled CDI rules.
type RuleRepository interface {
	List(ctx context.Context, activeOnly bool) ([]domain.CDIRule, error)
	GetByRuleID(ctx context.Context, ruleID string) (*domain.CDIRule, error)
	Upsert(ctx context.Context, rule *domain.CDIRule) error
}

// QueryRepository persists and retrieves Physician Queries and their review history.
type QueryRepository interface {
	Create(ctx context.Context, query *domain.PhysicianQuery) error
	Update(ctx context.Context, query *domain.PhysicianQuery) error
	GetByID(ctx context.Context, id string) (*domain.PhysicianQuery, error)
	ListByAuditID(ctx context.Context, auditID string) ([]domain.PhysicianQuery, error)
	ListAll(ctx context.Context, status string) ([]domain.PhysicianQuery, error)
}

// GuidelineRepository provides FY 2027 ICD-10-CM Official Guidelines reference records.
type GuidelineRepository interface {
	List(ctx context.Context, search string) ([]domain.GuidelineReference, error)
	GetBySectionCode(ctx context.Context, sectionCode string) (*domain.GuidelineReference, error)
}

// QueryAuditRepository stores immutable append-only compliance and review audit events.
type QueryAuditRepository interface {
	Append(ctx context.Context, event *domain.QueryAuditEvent) error
	ListByQueryID(ctx context.Context, queryID string) ([]domain.QueryAuditEvent, error)
}

// PHIAccessRepository records HIPAA-aligned PHI endpoint access logs.
type PHIAccessRepository interface {
	Record(ctx context.Context, entry *domain.PHIAccessLog) error
	ListRecent(ctx context.Context, limit int) ([]domain.PHIAccessLog, error)
}

// AuditOwnerLister is an optional capability for SQL-level owner-scoped audit listing.
type AuditOwnerLister interface {
	ListByOwner(ctx context.Context, ownerUserID string) ([]domain.CDIAudit, error)
}

// QueryOwnerLister is an optional capability for SQL-level owner-scoped query listing.
type QueryOwnerLister interface {
	ListByOwner(ctx context.Context, ownerUserID, auditID, status string) ([]domain.PhysicianQuery, error)
}

// PHIAccessActorLister is an optional capability for SQL-level actor-scoped PHI log listing.
type PHIAccessActorLister interface {
	ListRecentByActor(ctx context.Context, actor string, limit int) ([]domain.PHIAccessLog, error)
}

// ClinicalAIProvider abstracts external/local LLM adapters for PHI-safe extraction, query wording refinement, and report synthesis.
type ClinicalAIProvider interface {
	ProviderMode() string
	ExtractStructuredChart(ctx context.Context, redactedText string) (*domain.StructuredExtractionOutput, error)
	RefineNonleadingQuery(ctx context.Context, query domain.PhysicianQuery) (string, error)
	SynthesizeReportNarrative(ctx context.Context, report domain.CDIAuditReport) (*domain.NarrativeSynthesis, error)
}

// ClinicalImageOCRProvider is an optional capability for providers that support image OCR transcription.
type ClinicalImageOCRProvider interface {
	ExtractChartFromImage(ctx context.Context, imageBytes []byte, mimeType string) (string, error)
}

// ClinicalReportClarificationRefiner is an optional capability for LLM providers to refine
// deterministic Documentation Clarifications and Physician Queries against Clinical Indicators.
type ClinicalReportClarificationRefiner interface {
	RefineClarificationsAndQueries(ctx context.Context, indicators domain.ClinicalIndicatorsSummary, clarifications, queries []string) ([]string, []string, error)
}

// UserRepository persists authenticated CDI platform users and superusers.
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	List(ctx context.Context) ([]domain.User, error)
	UpdateActive(ctx context.Context, id string, active bool) error
	UpdatePasswordHash(ctx context.Context, id, passwordHash string) error
	UpdateTOTP(ctx context.Context, id, secret string, enabled bool) error
	UpdateRecoveryCodes(ctx context.Context, id, recoveryCodesJSON string) error
}

// RevokedTokenRepository persists revoked JWT JTIs across worker instances.
type RevokedTokenRepository interface {
	Revoke(ctx context.Context, jti string, expiresAt time.Time) error
	IsRevoked(ctx context.Context, jti string) bool
}
