package httpadapter

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/otbeta/cdi-platform/internal/domain"
	"github.com/otbeta/cdi-platform/internal/usecase"
)

type memAuditRepo struct {
	items map[string]*domain.CDIAudit
}

func (m *memAuditRepo) Create(_ context.Context, a *domain.CDIAudit) error {
	cp := *a
	m.items[a.ID] = &cp
	return nil
}
func (m *memAuditRepo) Update(_ context.Context, a *domain.CDIAudit) error {
	cp := *a
	m.items[a.ID] = &cp
	return nil
}
func (m *memAuditRepo) GetByID(_ context.Context, id string) (*domain.CDIAudit, error) {
	a, ok := m.items[id]
	if !ok {
		return nil, &domain.DomainError{Sentinel: domain.ErrNotFound, Message: "not found"}
	}
	cp := *a
	return &cp, nil
}
func (m *memAuditRepo) List(_ context.Context) ([]domain.CDIAudit, error) {
	out := make([]domain.CDIAudit, 0, len(m.items))
	for _, a := range m.items {
		out = append(out, *a)
	}
	return out, nil
}
func (m *memAuditRepo) Delete(_ context.Context, id string) error {
	delete(m.items, id)
	return nil
}

func TestJWTUserIDAndStrictAdminIsolation(t *testing.T) {
	secret := "test-secret-key"
	tok, err := SignHS256UserToken(secret, "usr_admin_1", "Admin One", "ADMIN", time.Hour)
	if err != nil {
		t.Fatalf("SignHS256UserToken failed: %v", err)
	}
	p, err := VerifyHS256Token(secret, tok)
	if err != nil {
		t.Fatalf("VerifyHS256Token failed: %v", err)
	}
	if p.UserID != "usr_admin_1" || p.Role != "ADMIN" {
		t.Fatalf("unexpected principal: %+v", p)
	}

	repo := &memAuditRepo{
		items: map[string]*domain.CDIAudit{
			"aud_u1": {ID: "aud_u1", OwnerUserID: "usr_admin_1", Demographics: domain.PatientDemographics{EncounterID: "ENC-1"}},
			"aud_u2": {ID: "aud_u2", OwnerUserID: "usr_other_2", Demographics: domain.PatientDemographics{EncounterID: "ENC-2"}},
		},
	}
	auditUC := usecase.NewAuditUsecase(repo, nil, nil, nil, nil, nil)
	h := NewHandler(auditUC, nil, nil, nil, nil, nil, nil, "jwt", secret)

	// Even as ADMIN (usr_admin_1), ListAudits must only return aud_u1
	req := httptest.NewRequest(http.MethodGet, "/api/v1/audits", nil)
	req = req.WithContext(context.WithValue(req.Context(), principalContextKey, *p))
	rec := httptest.NewRecorder()
	h.ListAudits(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var got []domain.CDIAudit
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if len(got) != 1 || got[0].ID != "aud_u1" {
		t.Fatalf("expected only aud_u1, got %+v", got)
	}

	// ADMIN (usr_admin_1) requesting usr_other_2's audit must receive 404
	reqGet := httptest.NewRequest(http.MethodGet, "/api/v1/audits/aud_u2", nil)
	reqGet.SetPathValue("id", "aud_u2")
	reqGet = reqGet.WithContext(context.WithValue(reqGet.Context(), principalContextKey, *p))
	recGet := httptest.NewRecorder()
	h.GetAudit(recGet, reqGet)

	if recGet.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when accessing another user's audit, got %d", recGet.Code)
	}
}
