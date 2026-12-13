package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/otbeta/cdi-platform/internal/domain"
)

// QueryUsecase enforces human-in-the-loop CDI review and compliance validation for physician queries.
type QueryUsecase struct {
	queryRepo      QueryRepository
	auditRepo      AuditRepository
	queryAuditRepo QueryAuditRepository
	firewall       *ComplianceFirewall
}

// NewQueryUsecase constructs a QueryUsecase.
func NewQueryUsecase(
	queryRepo QueryRepository,
	auditRepo AuditRepository,
	queryAuditRepo QueryAuditRepository,
	firewall *ComplianceFirewall,
) *QueryUsecase {
	return &QueryUsecase{
		queryRepo:      queryRepo,
		auditRepo:      auditRepo,
		queryAuditRepo: queryAuditRepo,
		firewall:       firewall,
	}
}

func (u *QueryUsecase) ListQueries(ctx context.Context, auditID string, status string) ([]domain.PhysicianQuery, error) {
	if strings.TrimSpace(auditID) != "" {
		return u.queryRepo.ListByAuditID(ctx, auditID)
	}
	return u.queryRepo.ListAll(ctx, status)
}

// ListQueriesByOwner returns only queries owned by ownerUserID, using SQL filtering when supported.
func (u *QueryUsecase) ListQueriesByOwner(ctx context.Context, ownerUserID, auditID, status string) ([]domain.PhysicianQuery, error) {
	if lister, ok := u.queryRepo.(QueryOwnerLister); ok {
		return lister.ListByOwner(ctx, ownerUserID, auditID, status)
	}
	items, err := u.ListQueries(ctx, auditID, status)
	if err != nil {
		return nil, err
	}
	out := make([]domain.PhysicianQuery, 0, len(items))
	for _, q := range items {
		if q.OwnerUserID == ownerUserID && (strings.TrimSpace(status) == "" || string(q.Status) == status) {
			out = append(out, q)
		}
	}
	return out, nil
}

func (u *QueryUsecase) CreateManualQuery(ctx context.Context, query *domain.PhysicianQuery) (*domain.PhysicianQuery, error) {
	if query == nil || strings.TrimSpace(query.AuditID) == "" {
		return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "auditId is required"}
	}
	if _, err := u.auditRepo.GetByID(ctx, query.AuditID); err != nil {
		return nil, err
	}
	existing, err := u.queryRepo.ListByAuditID(ctx, query.AuditID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if strings.TrimSpace(query.ID) == "" {
		query.ID = generateID("qry")
	}
	query.CreatedAt = now
	query.UpdatedAt = now
	check := u.firewall.CheckQuery(*query, nil, existing)
	query.ComplianceResult = check
	if !check.Passed {
		query.Status = domain.QueryStatusComplianceBlocked
	} else {
		query.Status = domain.QueryStatusPendingCDIReview
	}
	if err := u.queryRepo.Create(ctx, query); err != nil {
		return nil, err
	}
	u.appendAuditEvent(ctx, query, "CREATED_MANUAL", "CDI Specialist", "CDI_SPECIALIST", "", query.Status, "Manual query created")
	return query, nil
}

// ValidateDraft checks an edited query text/options against the Compliance Firewall without saving.
func (u *QueryUsecase) ValidateDraft(ctx context.Context, query domain.PhysicianQuery) (domain.ComplianceCheckResult, error) {
	var existing []domain.PhysicianQuery
	if strings.TrimSpace(query.AuditID) != "" {
		var err error
		existing, err = u.queryRepo.ListByAuditID(ctx, query.AuditID)
		if err != nil {
			return domain.ComplianceCheckResult{}, err
		}
	}
	return u.firewall.CheckQuery(query, nil, existing), nil
}

// ReviewQuery lets a CDI specialist edit, approve, send, or suppress a query.
func (u *QueryUsecase) ReviewQuery(
	ctx context.Context,
	queryID string,
	action string,
	reviewer string,
	notes string,
	updatedText string,
) (*domain.PhysicianQuery, error) {
	q, err := u.queryRepo.GetByID(ctx, queryID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(updatedText) != "" {
		q.NonleadingQueryText = updatedText
	}
	if strings.TrimSpace(reviewer) != "" {
		q.CDIReviewer = reviewer
	}
	if strings.TrimSpace(notes) != "" {
		q.CDIReviewNotes = notes
	}

	existing, err := u.queryRepo.ListByAuditID(ctx, q.AuditID)
	if err != nil {
		return nil, err
	}

	prevStatus := q.Status
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "approve", "send":
		check := u.firewall.CheckQuery(*q, nil, existing)
		q.ComplianceResult = check
		if !check.Passed {
			q.Status = domain.QueryStatusComplianceBlocked
			q.UpdatedAt = time.Now().UTC()
			_ = u.queryRepo.Update(ctx, q)
			u.appendAuditEvent(ctx, q, "FIREWALL_BLOCKED", reviewer, "CDI_SPECIALIST", prevStatus, q.Status, notes)
			return q, &domain.DomainError{
				Sentinel: domain.ErrComplianceBlocked,
				Message:  "resolve compliance firewall violations before approving",
			}
		}
		if strings.ToLower(strings.TrimSpace(action)) == "send" {
			q.Status = domain.QueryStatusSentToProvider
		} else {
			q.Status = domain.QueryStatusApproved
		}
	case "suppress":
		q.Status = domain.QueryStatusSuppressed
	case "cancel":
		q.Status = domain.QueryStatusCancelled
	default:
		return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "unsupported review action: " + action}
	}

	q.UpdatedAt = time.Now().UTC()
	if err := u.queryRepo.Update(ctx, q); err != nil {
		return nil, err
	}
	u.appendAuditEvent(ctx, q, "REVIEW_"+strings.ToUpper(action), reviewer, "CDI_SPECIALIST", prevStatus, q.Status, notes)
	return q, nil
}

// RecordProviderResponse stores the physician's diagnostic clarification response.
func (u *QueryUsecase) RecordProviderResponse(ctx context.Context, queryID, response string) (*domain.PhysicianQuery, error) {
	if strings.TrimSpace(response) == "" {
		return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "provider response text is required"}
	}
	q, err := u.queryRepo.GetByID(ctx, queryID)
	if err != nil {
		return nil, err
	}
	prevStatus := q.Status
	now := time.Now().UTC()
	q.ProviderResponse = response
	q.ProviderResponseAt = &now
	q.Status = domain.QueryStatusAnswered
	q.UpdatedAt = now
	if err := u.queryRepo.Update(ctx, q); err != nil {
		return nil, err
	}
	u.appendAuditEvent(ctx, q, "PROVIDER_RESPONDED", "Attending Provider", "PROVIDER", prevStatus, q.Status, response)
	return q, nil
}

// GetQueryHistory retrieves the immutable compliance/review audit trail for a query.
func (u *QueryUsecase) GetQueryHistory(ctx context.Context, queryID string) ([]domain.QueryAuditEvent, error) {
	if _, err := u.queryRepo.GetByID(ctx, queryID); err != nil {
		return nil, err
	}
	if u.queryAuditRepo == nil {
		return []domain.QueryAuditEvent{}, nil
	}
	return u.queryAuditRepo.ListByQueryID(ctx, queryID)
}

func (u *QueryUsecase) appendAuditEvent(
	ctx context.Context,
	q *domain.PhysicianQuery,
	eventType, actor, actorRole string,
	prevStatus, newStatus domain.QueryStatus,
	notes string,
) {
	if u.queryAuditRepo == nil || q == nil {
		return
	}
	if strings.TrimSpace(actor) == "" {
		actor = "CDI Specialist"
	}
	_ = u.queryAuditRepo.Append(ctx, &domain.QueryAuditEvent{
		ID:                generateID("qev"),
		QueryID:           q.ID,
		AuditID:           q.AuditID,
		EventType:         eventType,
		Actor:             actor,
		ActorRole:         actorRole,
		PreviousStatus:    prevStatus,
		NewStatus:         newStatus,
		Notes:             notes,
		QueryTextSnapshot: q.NonleadingQueryText,
		FirewallDecision:  q.ComplianceResult.FirewallDecision,
		ViolationCount:    len(q.ComplianceResult.Violations),
		CreatedAt:         time.Now().UTC(),
	})
}
