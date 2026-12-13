package gormpersistence

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/otbeta/cdi-platform/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GormAuditRepository implements usecase.AuditRepository using GORM.
type GormAuditRepository struct {
	db *gorm.DB
}

func NewGormAuditRepository(db *gorm.DB) *GormAuditRepository {
	return &GormAuditRepository{db: db}
}

func (r *GormAuditRepository) Create(ctx context.Context, audit *domain.CDIAudit) error {
	m, err := auditToModel(audit)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *GormAuditRepository) Update(ctx context.Context, audit *domain.CDIAudit) error {
	m, err := auditToModel(audit)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Save(m).Error
}

func (r *GormAuditRepository) GetByID(ctx context.Context, id string) (*domain.CDIAudit, error) {
	var m AuditModel
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &domain.DomainError{Sentinel: domain.ErrNotFound, Message: "audit " + id}
	}
	if err != nil {
		return nil, err
	}
	return auditToDomain(&m)
}

func (r *GormAuditRepository) List(ctx context.Context) ([]domain.CDIAudit, error) {
	var models []AuditModel
	if err := r.db.WithContext(ctx).Order("updated_at desc").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.CDIAudit, 0, len(models))
	for i := range models {
		d, err := auditToDomain(&models[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	return out, nil
}

func (r *GormAuditRepository) ListByOwner(ctx context.Context, ownerUserID string) ([]domain.CDIAudit, error) {
	var models []AuditModel
	if err := r.db.WithContext(ctx).
		Where("owner_user_id = ?", ownerUserID).
		Order("updated_at desc").
		Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.CDIAudit, 0, len(models))
	for i := range models {
		d, err := auditToDomain(&models[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	return out, nil
}

func (r *GormAuditRepository) Delete(ctx context.Context, id string) error {
	res := r.db.WithContext(ctx).Delete(&AuditModel{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return &domain.DomainError{Sentinel: domain.ErrNotFound, Message: "audit " + id}
	}
	return nil
}

// GormRuleRepository implements usecase.RuleRepository using GORM.
type GormRuleRepository struct {
	db *gorm.DB
}

func NewGormRuleRepository(db *gorm.DB) *GormRuleRepository {
	return &GormRuleRepository{db: db}
}

func (r *GormRuleRepository) List(ctx context.Context, activeOnly bool) ([]domain.CDIRule, error) {
	var models []RuleModel
	q := r.db.WithContext(ctx).Order("rule_layer asc, rule_id asc")
	if activeOnly {
		q = q.Where("active = ?", true)
	}
	if err := q.Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.CDIRule, 0, len(models))
	for i := range models {
		d, err := ruleToDomain(&models[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	return out, nil
}

func (r *GormRuleRepository) GetByRuleID(ctx context.Context, ruleID string) (*domain.CDIRule, error) {
	var m RuleModel
	err := r.db.WithContext(ctx).First(&m, "rule_id = ?", ruleID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &domain.DomainError{Sentinel: domain.ErrNotFound, Message: "rule " + ruleID}
	}
	if err != nil {
		return nil, err
	}
	return ruleToDomain(&m)
}

func (r *GormRuleRepository) Upsert(ctx context.Context, rule *domain.CDIRule) error {
	m, err := ruleToModel(rule)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "rule_id"}},
		UpdateAll: true,
	}).Create(m).Error
}

// GormQueryRepository implements usecase.QueryRepository using GORM.
type GormQueryRepository struct {
	db *gorm.DB
}

func NewGormQueryRepository(db *gorm.DB) *GormQueryRepository {
	return &GormQueryRepository{db: db}
}

func (r *GormQueryRepository) Create(ctx context.Context, query *domain.PhysicianQuery) error {
	m, err := queryToModel(query)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *GormQueryRepository) Update(ctx context.Context, query *domain.PhysicianQuery) error {
	m, err := queryToModel(query)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Save(m).Error
}

func (r *GormQueryRepository) GetByID(ctx context.Context, id string) (*domain.PhysicianQuery, error) {
	var m PhysicianQueryModel
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &domain.DomainError{Sentinel: domain.ErrNotFound, Message: "query " + id}
	}
	if err != nil {
		return nil, err
	}
	return queryToDomain(&m)
}

func (r *GormQueryRepository) ListByAuditID(ctx context.Context, auditID string) ([]domain.PhysicianQuery, error) {
	var models []PhysicianQueryModel
	if err := r.db.WithContext(ctx).Where("audit_id = ?", auditID).Order("created_at desc").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.PhysicianQuery, 0, len(models))
	for i := range models {
		d, err := queryToDomain(&models[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	return out, nil
}

func (r *GormQueryRepository) ListAll(ctx context.Context, status string) ([]domain.PhysicianQuery, error) {
	var models []PhysicianQueryModel
	q := r.db.WithContext(ctx).Order("created_at desc")
	if strings.TrimSpace(status) != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.PhysicianQuery, 0, len(models))
	for i := range models {
		d, err := queryToDomain(&models[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	return out, nil
}

func (r *GormQueryRepository) ListByOwner(ctx context.Context, ownerUserID, auditID, status string) ([]domain.PhysicianQuery, error) {
	var models []PhysicianQueryModel
	q := r.db.WithContext(ctx).Where("owner_user_id = ?", ownerUserID).Order("created_at desc")
	if strings.TrimSpace(auditID) != "" {
		q = q.Where("audit_id = ?", auditID)
	}
	if strings.TrimSpace(status) != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.PhysicianQuery, 0, len(models))
	for i := range models {
		d, err := queryToDomain(&models[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	return out, nil
}

// GormGuidelineRepository implements usecase.GuidelineRepository using GORM.
type GormGuidelineRepository struct {
	db *gorm.DB
}

func NewGormGuidelineRepository(db *gorm.DB) *GormGuidelineRepository {
	return &GormGuidelineRepository{db: db}
}

func (r *GormGuidelineRepository) List(ctx context.Context, search string) ([]domain.GuidelineReference, error) {
	var models []GuidelineModel
	q := r.db.WithContext(ctx).Order("section_code asc")
	if s := strings.TrimSpace(search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(section_code) LIKE ? OR LOWER(title) LIKE ? OR LOWER(summary) LIKE ?", like, like, like)
	}
	if err := q.Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.GuidelineReference, 0, len(models))
	for i := range models {
		d, err := guidelineToDomain(&models[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	return out, nil
}

func (r *GormGuidelineRepository) GetBySectionCode(ctx context.Context, sectionCode string) (*domain.GuidelineReference, error) {
	var m GuidelineModel
	err := r.db.WithContext(ctx).First(&m, "section_code = ?", sectionCode).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &domain.DomainError{Sentinel: domain.ErrNotFound, Message: "guideline " + sectionCode}
	}
	if err != nil {
		return nil, err
	}
	return guidelineToDomain(&m)
}

func (r *GormGuidelineRepository) Upsert(ctx context.Context, g *domain.GuidelineReference) error {
	m, err := guidelineToModel(g)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "section_code"}},
		UpdateAll: true,
	}).Create(m).Error
}

// GormQueryAuditRepository implements usecase.QueryAuditRepository using GORM.
type GormQueryAuditRepository struct {
	db *gorm.DB
}

func NewGormQueryAuditRepository(db *gorm.DB) *GormQueryAuditRepository {
	return &GormQueryAuditRepository{db: db}
}

func (r *GormQueryAuditRepository) Append(ctx context.Context, event *domain.QueryAuditEvent) error {
	m := &QueryAuditEventModel{
		ID:                event.ID,
		QueryID:           event.QueryID,
		AuditID:           event.AuditID,
		EventType:         event.EventType,
		Actor:             event.Actor,
		ActorRole:         event.ActorRole,
		PreviousStatus:    string(event.PreviousStatus),
		NewStatus:         string(event.NewStatus),
		Notes:             event.Notes,
		QueryTextSnapshot: event.QueryTextSnapshot,
		FirewallDecision:  string(event.FirewallDecision),
		ViolationCount:    event.ViolationCount,
		CreatedAt:         event.CreatedAt,
	}
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *GormQueryAuditRepository) ListByQueryID(ctx context.Context, queryID string) ([]domain.QueryAuditEvent, error) {
	var models []QueryAuditEventModel
	if err := r.db.WithContext(ctx).Where("query_id = ?", queryID).Order("created_at asc").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.QueryAuditEvent, 0, len(models))
	for i := range models {
		m := &models[i]
		out = append(out, domain.QueryAuditEvent{
			ID:                m.ID,
			QueryID:           m.QueryID,
			AuditID:           m.AuditID,
			EventType:         m.EventType,
			Actor:             m.Actor,
			ActorRole:         m.ActorRole,
			PreviousStatus:    domain.QueryStatus(m.PreviousStatus),
			NewStatus:         domain.QueryStatus(m.NewStatus),
			Notes:             m.Notes,
			QueryTextSnapshot: m.QueryTextSnapshot,
			FirewallDecision:  domain.FirewallDecision(m.FirewallDecision),
			ViolationCount:    m.ViolationCount,
			CreatedAt:         m.CreatedAt,
		})
	}
	return out, nil
}

// GormPHIAccessRepository implements usecase.PHIAccessRepository using GORM.
type GormPHIAccessRepository struct {
	db *gorm.DB
}

func NewGormPHIAccessRepository(db *gorm.DB) *GormPHIAccessRepository {
	return &GormPHIAccessRepository{db: db}
}

func (r *GormPHIAccessRepository) Record(ctx context.Context, entry *domain.PHIAccessLog) error {
	m := &PHIAccessLogModel{
		ID:           entry.ID,
		Method:       entry.Method,
		Path:         entry.Path,
		Actor:        entry.Actor,
		ActorRole:    entry.ActorRole,
		ResourceType: entry.ResourceType,
		ResourceID:   entry.ResourceID,
		StatusCode:   entry.StatusCode,
		AccessedAt:   entry.AccessedAt,
	}
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *GormPHIAccessRepository) ListRecent(ctx context.Context, limit int) ([]domain.PHIAccessLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var models []PHIAccessLogModel
	if err := r.db.WithContext(ctx).Order("accessed_at desc").Limit(limit).Find(&models).Error; err != nil {
		return nil, err
	}
	return mapPHIAccessModels(models), nil
}

func (r *GormPHIAccessRepository) ListRecentByActor(ctx context.Context, actor string, limit int) ([]domain.PHIAccessLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var models []PHIAccessLogModel
	if err := r.db.WithContext(ctx).
		Where("LOWER(TRIM(actor)) = LOWER(TRIM(?))", actor).
		Order("accessed_at desc").
		Limit(limit).
		Find(&models).Error; err != nil {
		return nil, err
	}
	return mapPHIAccessModels(models), nil
}

func mapPHIAccessModels(models []PHIAccessLogModel) []domain.PHIAccessLog {
	out := make([]domain.PHIAccessLog, 0, len(models))
	for i := range models {
		m := &models[i]
		out = append(out, domain.PHIAccessLog{
			ID:           m.ID,
			Method:       m.Method,
			Path:         m.Path,
			Actor:        m.Actor,
			ActorRole:    m.ActorRole,
			ResourceType: m.ResourceType,
			ResourceID:   m.ResourceID,
			StatusCode:   m.StatusCode,
			AccessedAt:   m.AccessedAt,
		})
	}
	return out
}

// GormUserRepository implements usecase.UserRepository using GORM.
type GormUserRepository struct {
	db *gorm.DB
}

func NewGormUserRepository(db *gorm.DB) *GormUserRepository {
	return &GormUserRepository{db: db}
}

func (r *GormUserRepository) Create(ctx context.Context, user *domain.User) error {
	m := &UserModel{
		ID:           user.ID,
		Username:     user.Username,
		Email:        user.Email,
		FullName:     user.FullName,
		Role:         user.Role,
		PasswordHash: user.PasswordHash,
		IsSuperuser:  user.IsSuperuser,
		Active:       user.Active,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
	}
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *GormUserRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	var m UserModel
	err := r.db.WithContext(ctx).First(&m, "username = ?", username).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &domain.DomainError{Sentinel: domain.ErrNotFound, Message: "user " + username}
	}
	if err != nil {
		return nil, err
	}
	return userToDomain(&m), nil
}

func (r *GormUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var m UserModel
	err := r.db.WithContext(ctx).First(&m, "email = ?", email).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &domain.DomainError{Sentinel: domain.ErrNotFound, Message: "user " + email}
	}
	if err != nil {
		return nil, err
	}
	return userToDomain(&m), nil
}

func (r *GormUserRepository) List(ctx context.Context) ([]domain.User, error) {
	var models []UserModel
	if err := r.db.WithContext(ctx).Order("created_at desc").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.User, 0, len(models))
	for i := range models {
		out = append(out, *userToDomain(&models[i]))
	}
	return out, nil
}

func (r *GormUserRepository) UpdateActive(ctx context.Context, id string, active bool) error {
	res := r.db.WithContext(ctx).Model(&UserModel{}).Where("id = ?", id).Updates(map[string]any{
		"active":     active,
		"updated_at": time.Now().UTC(),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return &domain.DomainError{Sentinel: domain.ErrNotFound, Message: "user " + id}
	}
	return nil
}

func (r *GormUserRepository) UpdatePasswordHash(ctx context.Context, id, passwordHash string) error {
	res := r.db.WithContext(ctx).Model(&UserModel{}).Where("id = ?", id).Updates(map[string]any{
		"password_hash": passwordHash,
		"updated_at":    time.Now().UTC(),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return &domain.DomainError{Sentinel: domain.ErrNotFound, Message: "user " + id}
	}
	return nil
}

func (r *GormUserRepository) UpdateTOTP(ctx context.Context, id, secret string, enabled bool) error {
	res := r.db.WithContext(ctx).Model(&UserModel{}).Where("id = ?", id).Updates(map[string]any{
		"totp_secret":  secret,
		"totp_enabled": enabled,
		"updated_at":   time.Now().UTC(),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return &domain.DomainError{Sentinel: domain.ErrNotFound, Message: "user " + id}
	}
	return nil
}

func (r *GormUserRepository) UpdateRecoveryCodes(ctx context.Context, id, recoveryCodesJSON string) error {
	res := r.db.WithContext(ctx).Model(&UserModel{}).Where("id = ?", id).Updates(map[string]any{
		"recovery_codes_json": recoveryCodesJSON,
		"updated_at":          time.Now().UTC(),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return &domain.DomainError{Sentinel: domain.ErrNotFound, Message: "user " + id}
	}
	return nil
}

func userToDomain(m *UserModel) *domain.User {
	return &domain.User{
		ID:                m.ID,
		Username:          m.Username,
		Email:             m.Email,
		FullName:          m.FullName,
		Role:              m.Role,
		PasswordHash:      m.PasswordHash,
		TOTPSecret:        m.TOTPSecret,
		TOTPEnabled:       m.TOTPEnabled,
		RecoveryCodesJSON: m.RecoveryCodesJSON,
		IsSuperuser:       m.IsSuperuser,
		Active:            m.Active,
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
	}
}

// GormRevokedTokenRepository implements usecase.RevokedTokenRepository using GORM.
type GormRevokedTokenRepository struct {
	db *gorm.DB
}

func NewGormRevokedTokenRepository(db *gorm.DB) *GormRevokedTokenRepository {
	return &GormRevokedTokenRepository{db: db}
}

func (r *GormRevokedTokenRepository) Revoke(ctx context.Context, jti string, expiresAt time.Time) error {
	// Periodically prune expired revocations
	_ = r.db.WithContext(ctx).Where("expires_at < ?", time.Now().UTC()).Delete(&RevokedTokenModel{}).Error
	m := &RevokedTokenModel{JTI: jti, ExpiresAt: expiresAt.UTC()}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(m).Error
}

func (r *GormRevokedTokenRepository) IsRevoked(ctx context.Context, jti string) bool {
	var count int64
	if err := r.db.WithContext(ctx).Model(&RevokedTokenModel{}).Where("jti = ? AND expires_at >= ?", jti, time.Now().UTC()).Count(&count).Error; err != nil {
		return false
	}
	return count > 0
}
