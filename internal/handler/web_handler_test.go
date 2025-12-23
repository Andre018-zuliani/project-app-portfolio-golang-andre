package handler

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"go.uber.org/zap"

	"project-app-portfolio-golang-andre/internal/dto"
	"project-app-portfolio-golang-andre/internal/model"
)

// Mock services for web handler
type mockWebProjectService struct{}
func (m *mockWebProjectService) CreateProject(_ context.Context, _ *dto.ProjectRequest) (*model.Project, error) { return nil, nil }
func (m *mockWebProjectService) GetAllProjects(_ context.Context) ([]model.Project, error) { return []model.Project{{ID:1}}, nil }
func (m *mockWebProjectService) GetProjectByID(_ context.Context, _ int) (*model.Project, error) { return nil, nil }
func (m *mockWebProjectService) UpdateProject(_ context.Context, _ int, _ *dto.ProjectRequest) (*model.Project, error) { return nil, nil }
func (m *mockWebProjectService) DeleteProject(_ context.Context, _ int) error { return nil }

type mockWebExpService struct{}
func (m *mockWebExpService) CreateExperience(_ context.Context, _ *dto.ExperienceRequest) (*model.Experience, error) { return nil, nil }
func (m *mockWebExpService) GetAllExperiences(_ context.Context) ([]model.Experience, error) { return []model.Experience{{ID:1}}, nil }
func (m *mockWebExpService) GetExperienceByID(_ context.Context, _ int) (*model.Experience, error) { return nil, nil }
func (m *mockWebExpService) UpdateExperience(_ context.Context, _ int, _ *dto.ExperienceRequest) (*model.Experience, error) { return nil, nil }
func (m *mockWebExpService) DeleteExperience(_ context.Context, _ int) error { return nil }

type mockWebContactService struct{}
func (m *mockWebContactService) CreateContact(_ context.Context, _ *dto.ContactRequest) (*model.Contact, error) { return &model.Contact{ID:1}, nil }
func (m *mockWebContactService) GetAllContacts(_ context.Context) ([]model.Contact, error) { return nil, nil }
func (m *mockWebContactService) GetContactByID(_ context.Context, _ int) (*model.Contact, error) { return nil, nil }
func (m *mockWebContactService) DeleteContact(_ context.Context, _ int) error { return nil }

func TestWebHandler_Index(t *testing.T) {
	tpl := template.Must(template.New("layout").Parse(`{{.Title}}`))
	logger := zap.NewNop()
	h := NewWebHandler(tpl, &mockWebProjectService{}, &mockWebExpService{}, &mockWebContactService{}, logger)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.Index(rec, req)
	
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestWebHandler_ProjectsPage(t *testing.T) {
	tpl := template.Must(template.New("layout").Parse(`{{.Title}}`))
	logger := zap.NewNop()
	h := NewWebHandler(tpl, &mockWebProjectService{}, &mockWebExpService{}, &mockWebContactService{}, logger)

	req := httptest.NewRequest(http.MethodGet, "/projects", nil)
	rec := httptest.NewRecorder()
	h.ProjectsPage(rec, req)
	
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestWebHandler_ContactPage(t *testing.T) {
	tpl := template.Must(template.New("layout").Parse(`{{.Title}}`))
	logger := zap.NewNop()
	h := NewWebHandler(tpl, &mockWebProjectService{}, &mockWebExpService{}, &mockWebContactService{}, logger)

	req := httptest.NewRequest(http.MethodGet, "/contact", nil)
	rec := httptest.NewRecorder()
	h.ContactPage(rec, req)
	
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestWebHandler_HandleContactForm(t *testing.T) {
	tpl := template.Must(template.New("layout").Parse(`{{.Message}}`))
	logger := zap.NewNop()
	h := NewWebHandler(tpl, &mockWebProjectService{}, &mockWebExpService{}, &mockWebContactService{}, logger)

	form := url.Values{}
	form.Add("name", "John Doe")
	form.Add("email", "john@test.com")
	form.Add("subject", "Hello")
	form.Add("message", "Test message")

	req := httptest.NewRequest(http.MethodPost, "/contact", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.HandleContactForm(rec, req)
	
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}
