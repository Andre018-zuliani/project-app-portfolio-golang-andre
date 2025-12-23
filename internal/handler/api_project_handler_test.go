package handler

import (
	"bytes"
	"context"
	"encoding/json"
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

// mock service implementing ProjectService
type mockProjectService struct {
	projects []model.Project
}

func (m *mockProjectService) CreateProject(_ context.Context, _ *dto.ProjectRequest) (*model.Project, error) { return &model.Project{ID: 1}, nil }
func (m *mockProjectService) GetAllProjects(_ context.Context) ([]model.Project, error) { return m.projects, nil }
func (m *mockProjectService) GetProjectByID(_ context.Context, id int) (*model.Project, error) { return &model.Project{ID: id}, nil }
func (m *mockProjectService) UpdateProject(_ context.Context, id int, _ *dto.ProjectRequest) (*model.Project, error) {
	return &model.Project{ID: id}, nil
}
func (m *mockProjectService) DeleteProject(_ context.Context, _ int) error { return nil }

var _ service.ProjectService = (*mockProjectService)(nil)

func TestAPIProjectHandler_Create_And_List(t *testing.T) {
	logger := zap.NewNop()
	validator := util.NewValidator()
	svc := &mockProjectService{projects: []model.Project{{ID:1, Title:"A"}}}
	h := NewAPIProjectHandler(svc, validator, logger)

	// Test create
	reqBody := dto.ProjectRequest{Title:"Test Project", Description:"A long enough description", TechStack:"Go, PostgreSQL"}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/projects", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	h.CreateProject(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}

	// Test list via router
	r := chi.NewRouter()
	r.Get("/api/projects", h.GetAllProjects)
	req = httptest.NewRequest(http.MethodGet, "/api/projects", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestAPIProjectHandler_Create_ValidationError(t *testing.T) {
	logger := zap.NewNop()
	validator := util.NewValidator()
	svc := &mockProjectService{}
	h := NewAPIProjectHandler(svc, validator, logger)

	req := httptest.NewRequest(http.MethodPost, "/api/projects", bytes.NewReader([]byte(`{}`)))
	rec := httptest.NewRecorder()
	h.CreateProject(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestAPIProjectHandler_GetByID(t *testing.T) {
	logger := zap.NewNop()
	validator := util.NewValidator()
	svc := &mockProjectService{}
	h := NewAPIProjectHandler(svc, validator, logger)

	r := chi.NewRouter()
	r.Get("/api/projects/{id}", h.GetProjectByID)
	
	// Valid ID
	req := httptest.NewRequest(http.MethodGet, "/api/projects/1", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	// Invalid ID
	req = httptest.NewRequest(http.MethodGet, "/api/projects/invalid", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestAPIProjectHandler_Update(t *testing.T) {
	logger := zap.NewNop()
	validator := util.NewValidator()
	svc := &mockProjectService{}
	h := NewAPIProjectHandler(svc, validator, logger)

	r := chi.NewRouter()
	r.Put("/api/projects/{id}", h.UpdateProject)
	
	reqBody := dto.ProjectRequest{Title:"Updated Project", Description:"Updated description text", TechStack:"Go"}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/api/projects/1", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestAPIProjectHandler_Delete(t *testing.T) {
	logger := zap.NewNop()
	validator := util.NewValidator()
	svc := &mockProjectService{}
	h := NewAPIProjectHandler(svc, validator, logger)

	r := chi.NewRouter()
	r.Delete("/api/projects/{id}", h.DeleteProject)
	
	req := httptest.NewRequest(http.MethodDelete, "/api/projects/1", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestAPIProjectHandler_Create_InvalidJSON(t *testing.T) {
	logger := zap.NewNop()
	validator := util.NewValidator()
	svc := &mockProjectService{}
	h := NewAPIProjectHandler(svc, validator, logger)

	req := httptest.NewRequest(http.MethodPost, "/api/projects", bytes.NewReader([]byte(`invalid json`)))
	rec := httptest.NewRecorder()
	h.CreateProject(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestAPIProjectHandler_Update_InvalidJSON(t *testing.T) {
	logger := zap.NewNop()
	validator := util.NewValidator()
	svc := &mockProjectService{}
	h := NewAPIProjectHandler(svc, validator, logger)

	r := chi.NewRouter()
	r.Put("/api/projects/{id}", h.UpdateProject)
	
	req := httptest.NewRequest(http.MethodPut, "/api/projects/1", bytes.NewReader([]byte(`{invalid}`)))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestAPIProjectHandler_Update_ValidationError(t *testing.T) {
	logger := zap.NewNop()
	validator := util.NewValidator()
	svc := &mockProjectService{}
	h := NewAPIProjectHandler(svc, validator, logger)

	r := chi.NewRouter()
	r.Put("/api/projects/{id}", h.UpdateProject)
	
	reqBody := dto.ProjectRequest{Title:"", Description:"", TechStack:""}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/api/projects/1", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
