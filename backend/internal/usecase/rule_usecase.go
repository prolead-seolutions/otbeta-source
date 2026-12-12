package usecase

import (
	"context"
	"strings"

	"github.com/otbeta/cdi-platform/internal/domain"
)

// RuleUsecase manages version-controlled CDI rules.
type RuleUsecase struct {
	ruleRepo RuleRepository
}

func NewRuleUsecase(ruleRepo RuleRepository) *RuleUsecase {
	return &RuleUsecase{ruleRepo: ruleRepo}
}

func (u *RuleUsecase) ListRules(ctx context.Context, activeOnly bool) ([]domain.CDIRule, error) {
	return u.ruleRepo.List(ctx, activeOnly)
}

func (u *RuleUsecase) GetRule(ctx context.Context, ruleID string) (*domain.CDIRule, error) {
	return u.ruleRepo.GetByRuleID(ctx, ruleID)
}

func (u *RuleUsecase) SaveRule(ctx context.Context, rule *domain.CDIRule) (*domain.CDIRule, error) {
	if rule == nil || strings.TrimSpace(rule.RuleID) == "" || strings.TrimSpace(rule.RuleName) == "" {
		return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "ruleId and ruleName are required"}
	}
	if strings.TrimSpace(rule.ID) == "" {
		rule.ID = generateID("rul")
	}
	if err := u.ruleRepo.Upsert(ctx, rule); err != nil {
		return nil, err
	}
	return rule, nil
}

// GuidelineUsecase exposes FY 2027 ICD-10-CM Official Guidelines reference entries.
type GuidelineUsecase struct {
	repo GuidelineRepository
}

func NewGuidelineUsecase(repo GuidelineRepository) *GuidelineUsecase {
	return &GuidelineUsecase{repo: repo}
}

func (u *GuidelineUsecase) ListGuidelines(ctx context.Context, search string) ([]domain.GuidelineReference, error) {
	return u.repo.List(ctx, search)
}
