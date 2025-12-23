package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"

	"project-app-portfolio-golang-andre/internal/dto"
	"project-app-portfolio-golang-andre/internal/model"
	"project-app-portfolio-golang-andre/internal/service"
	"project-app-portfolio-golang-andre/internal/util"
)

// mock contact service
type mockContactService struct {
	shouldError bool
}

func (m *mockContactService) CreateContact(_ context.Context, _ *dto.ContactRequest) (*model.Contact, error) {
	if m.shouldError { return nil, errors.New("error") }
	return &model.Contact{ID: 1}, nil
}
func (m *mockContactService) GetAllContacts(_ context.Context) ([]model.Contact, error) {
	if m.shouldError { return nil, errors.New("error") }
	return []model.Contact{{ID: 1}}, nil
}
func (m *mockContactService) GetContactByID(_ context.Context, id int) (*model.Contact, error) {
	if m.shouldError { return nil, errors.New("error") }
	return &model.Contact{ID: id}, nil
}
func (m *mockContactService) DeleteContact(_ context.Context, _ int) error {
	if m.shouldError { return errors.New("error") }
	return nil
}

var _ service.ContactService = (*mockContactService)(nil)

func TestAPIContactHandler_Create(t *testing.T) {
	logger := zap.NewNop()
	validator := util.NewValidator()
	svc := &mockContactService{}
	h := NewAPIContactHandler(svc, validator, logger)

	reqBody := dto.ContactRequest{
		Name: "John", Email: "john@test.com", Subject: "Hello", Message: "Test message",
	}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/contacts", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	h.CreateContact(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestAPIContactHandler_GetAll(t *testing.T) {
	logger := zap.NewNop()
	validator := util.NewValidator()
	svc := &mockContactService{}
	h := NewAPIContactHandler(svc, validator, logger)

	req := httptest.NewRequest(http.MethodGet, "/api/contacts", nil)
	rec := httptest.NewRecorder()
	h.GetAllContacts(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestAPIContactHandler_ValidationError(t *testing.T) {
	logger := zap.NewNop()
	validator := util.NewValidator()
	svc := &mockContactService{}
	h := NewAPIContactHandler(svc, validator, logger)

	req := httptest.NewRequest(http.MethodPost, "/api/contacts", bytes.NewReader([]byte(`{}`)))
	rec := httptest.NewRecorder()
	h.CreateContact(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
