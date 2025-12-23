package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"project-app-portfolio-golang-andre/internal/dto"
	"project-app-portfolio-golang-andre/internal/model"
	"project-app-portfolio-golang-andre/internal/service"
	"project-app-portfolio-golang-andre/internal/util"
)

// mock experience service
type mockExpService struct {
	shouldError bool
}

func (m *mockExpService) CreateExperience(_ context.Context, _ *dto.ExperienceRequest) (*model.Experience, error) {
	if m.shouldError { return nil, errors.New("error") }
	return &model.Experience{ID: 1}, nil
}
func (m *mockExpService) GetAllExperiences(_ context.Context) ([]model.Experience, error) {
	if m.shouldError { return nil, errors.New("error") }
	return []model.Experience{{ID: 1}}, nil
}
func (m *mockExpService) GetExperienceByID(_ context.Context, id int) (*model.Experience, error) {
	if m.shouldError { return nil, errors.New("error") }
	return &model.Experience{ID: id}, nil
}
func (m *mockExpService) UpdateExperience(_ context.Context, _ int, _ *dto.ExperienceRequest) (*model.Experience, error) {
	if m.shouldError { return nil, errors.New("error") }
	return &model.Experience{ID: 1}, nil
}
func (m *mockExpService) DeleteExperience(_ context.Context, _ int) error {
	if m.shouldError { return errors.New("error") }
	return nil
}

var _ service.ExperienceService = (*mockExpService)(nil)

func TestAPIExperienceHandler_GetAll(t *testing.T) {
	logger := zap.NewNop()
	validator := util.NewValidator()
	svc := &mockExpService{}
	h := NewAPIExperienceHandler(svc, validator, logger)

	req := httptest.NewRequest(http.MethodGet, "/api/experiences", nil)
	rec := httptest.NewRecorder()
	h.GetAllExperiences(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestAPIExperienceHandler_GetByID(t *testing.T) {
	logger := zap.NewNop()
	validator := util.NewValidator()
	svc := &mockExpService{}
	h := NewAPIExperienceHandler(svc, validator, logger)

	r := chi.NewRouter()
	r.Get("/api/experiences/{id}", h.GetExperienceByID)
	
	req := httptest.NewRequest(http.MethodGet, "/api/experiences/1", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestAPIExperienceHandler_Create(t *testing.T) {
	logger := zap.NewNop()
	validator := util.NewValidator()
	svc := &mockExpService{}
	h := NewAPIExperienceHandler(svc, validator, logger)

	reqBody := dto.ExperienceRequest{
		Company: "Tech Company", Position: "Developer", Description: "Did various development tasks",
		StartDate: "2023-01-01", EndDate: "2023-12-31",
	}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/experiences", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	h.CreateExperience(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestAPIExperienceHandler_Update(t *testing.T) {
	logger := zap.NewNop()
	validator := util.NewValidator()
	svc := &mockExpService{}
	h := NewAPIExperienceHandler(svc, validator, logger)

	r := chi.NewRouter()
	r.Put("/api/experiences/{id}", h.UpdateExperience)
	
	reqBody := dto.ExperienceRequest{
		Company: "Updated Company", Position: "Lead Developer", Description: "Updated description text",
		StartDate: "2023-01-01",
	}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/api/experiences/1", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestAPIExperienceHandler_Delete(t *testing.T) {
	logger := zap.NewNop()
	validator := util.NewValidator()
	svc := &mockExpService{}
	h := NewAPIExperienceHandler(svc, validator, logger)

	r := chi.NewRouter()
	r.Delete("/api/experiences/{id}", h.DeleteExperience)
	
	req := httptest.NewRequest(http.MethodDelete, "/api/experiences/1", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}
