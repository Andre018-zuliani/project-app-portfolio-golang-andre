package tests

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/zap"

	"project-app-portfolio-golang-andre/internal/dto"
	"project-app-portfolio-golang-andre/internal/model"
	"project-app-portfolio-golang-andre/internal/service"
)

// Mock ProjectRepository for testing
type mockProjectRepo struct {
	projects      []model.Project
	shouldError   bool
	createError   bool
	findByIDError bool
}

func (m *mockProjectRepo) Create(ctx context.Context, project *model.Project) error {
	if m.createError {
		return errors.New("create error")
	}
	project.ID = 1
	m.projects = append(m.projects, *project)
	return nil
}

func (m *mockProjectRepo) FindAll(ctx context.Context) ([]model.Project, error) {
	if m.shouldError {
		return nil, errors.New("database error")
	}
	return m.projects, nil
}

func (m *mockProjectRepo) FindByID(ctx context.Context, id int) (*model.Project, error) {
	if m.findByIDError {
		return nil, errors.New("not found")
	}
	for _, p := range m.projects {
		if p.ID == id {
			return &p, nil
		}
	}
	return nil, errors.New("project not found")
}

func (m *mockProjectRepo) Update(ctx context.Context, project *model.Project) error {
	if m.shouldError {
		return errors.New("update error")
	}
	return nil
}

func (m *mockProjectRepo) Delete(ctx context.Context, id int) error {
	if m.shouldError {
		return errors.New("delete error")
	}
	return nil
}

func TestProjectService_CreateProject(t *testing.T) {
	logger := zap.NewNop()

	t.Run("successful creation", func(t *testing.T) {
		repo := &mockProjectRepo{}
		svc := service.NewProjectService(repo, logger)

		req := &dto.ProjectRequest{
			Title:       "Test Project",
			Description: "Test Description",
			TechStack:   "Go, PostgreSQL",
			ProjectURL:  "https://example.com",
		}

		project, err := svc.CreateProject(context.Background(), req)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if project.ID != 1 {
			t.Errorf("Expected project ID 1, got %d", project.ID)
		}
		if project.Title != req.Title {
			t.Errorf("Expected title %s, got %s", req.Title, project.Title)
		}
	})

	t.Run("validation error - missing title", func(t *testing.T) {
		repo := &mockProjectRepo{}
		svc := service.NewProjectService(repo, logger)

		req := &dto.ProjectRequest{
			Description: "Test Description",
			TechStack:   "Go",
		}

		_, err := svc.CreateProject(context.Background(), req)
		if err == nil {
			t.Error("Expected validation error, got nil")
		}
	})

	t.Run("repository error", func(t *testing.T) {
		repo := &mockProjectRepo{createError: true}
		svc := service.NewProjectService(repo, logger)

		req := &dto.ProjectRequest{
			Title:       "Test Project",
			Description: "Test Description",
			TechStack:   "Go",
		}

		_, err := svc.CreateProject(context.Background(), req)
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})
}

func TestProjectService_GetAllProjects(t *testing.T) {
	logger := zap.NewNop()

	t.Run("successful retrieval", func(t *testing.T) {
		repo := &mockProjectRepo{
			projects: []model.Project{
				{ID: 1, Title: "Project 1", Description: "Desc 1", TechStack: "Go"},
				{ID: 2, Title: "Project 2", Description: "Desc 2", TechStack: "Python"},
			},
		}
		svc := service.NewProjectService(repo, logger)

		projects, err := svc.GetAllProjects(context.Background())
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if len(projects) != 2 {
			t.Errorf("Expected 2 projects, got %d", len(projects))
		}
	})

	t.Run("empty projects list", func(t *testing.T) {
		repo := &mockProjectRepo{projects: []model.Project{}}
		svc := service.NewProjectService(repo, logger)

		projects, err := svc.GetAllProjects(context.Background())
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if len(projects) != 0 {
			t.Errorf("Expected 0 projects, got %d", len(projects))
		}
	})

	t.Run("repository error", func(t *testing.T) {
		repo := &mockProjectRepo{shouldError: true}
		svc := service.NewProjectService(repo, logger)

		_, err := svc.GetAllProjects(context.Background())
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})
}

func TestProjectService_GetProjectByID(t *testing.T) {
	logger := zap.NewNop()

	t.Run("successful retrieval", func(t *testing.T) {
		repo := &mockProjectRepo{
			projects: []model.Project{
				{ID: 1, Title: "Project 1", Description: "Desc 1", TechStack: "Go"},
			},
		}
		svc := service.NewProjectService(repo, logger)

		project, err := svc.GetProjectByID(context.Background(), 1)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if project.ID != 1 {
			t.Errorf("Expected project ID 1, got %d", project.ID)
		}
	})

	t.Run("invalid ID", func(t *testing.T) {
		repo := &mockProjectRepo{}
		svc := service.NewProjectService(repo, logger)

		_, err := svc.GetProjectByID(context.Background(), 0)
		if err == nil {
			t.Error("Expected error for invalid ID, got nil")
		}
	})

	t.Run("project not found", func(t *testing.T) {
		repo := &mockProjectRepo{findByIDError: true}
		svc := service.NewProjectService(repo, logger)

		_, err := svc.GetProjectByID(context.Background(), 999)
		if err == nil {
			t.Error("Expected not found error, got nil")
		}
	})
}

func TestProjectService_UpdateProject(t *testing.T) {
	logger := zap.NewNop()

	t.Run("successful update", func(t *testing.T) {
		repo := &mockProjectRepo{
			projects: []model.Project{
				{ID: 1, Title: "Old Title", Description: "Old Desc", TechStack: "Go"},
			},
		}
		svc := service.NewProjectService(repo, logger)

		req := &dto.ProjectRequest{
			Title:       "New Title",
			Description: "New Description",
			TechStack:   "Go, PostgreSQL",
		}

		project, err := svc.UpdateProject(context.Background(), 1, req)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if project.Title != req.Title {
			t.Errorf("Expected title %s, got %s", req.Title, project.Title)
		}
	})

	t.Run("invalid ID", func(t *testing.T) {
		repo := &mockProjectRepo{}
		svc := service.NewProjectService(repo, logger)

		req := &dto.ProjectRequest{
			Title:       "New Title",
			Description: "New Description",
			TechStack:   "Go",
		}

		_, err := svc.UpdateProject(context.Background(), 0, req)
		if err == nil {
			t.Error("Expected error for invalid ID, got nil")
		}
	})
}

func TestProjectService_DeleteProject(t *testing.T) {
	logger := zap.NewNop()

	t.Run("successful deletion", func(t *testing.T) {
		repo := &mockProjectRepo{}
		svc := service.NewProjectService(repo, logger)

		err := svc.DeleteProject(context.Background(), 1)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
	})

	t.Run("invalid ID", func(t *testing.T) {
		repo := &mockProjectRepo{}
		svc := service.NewProjectService(repo, logger)

		err := svc.DeleteProject(context.Background(), 0)
		if err == nil {
			t.Error("Expected error for invalid ID, got nil")
		}
	})

	t.Run("repository error", func(t *testing.T) {
		repo := &mockProjectRepo{shouldError: true}
		svc := service.NewProjectService(repo, logger)

		err := svc.DeleteProject(context.Background(), 1)
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})
}
