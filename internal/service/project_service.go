package service

import (
	"context"
	"errors"
	"fmt"

	"go.uber.org/zap"

	"project-app-portfolio-golang-andre/internal/dto"
	"project-app-portfolio-golang-andre/internal/model"
	"project-app-portfolio-golang-andre/internal/repository"
)

// ProjectService defines the interface for project business logic
type ProjectService interface {
	CreateProject(ctx context.Context, req *dto.ProjectRequest) (*model.Project, error)
	GetAllProjects(ctx context.Context) ([]model.Project, error)
	GetProjectByID(ctx context.Context, id int) (*model.Project, error)
	UpdateProject(ctx context.Context, id int, req *dto.ProjectRequest) (*model.Project, error)
	DeleteProject(ctx context.Context, id int) error
}

type projectService struct {
	repo   repository.ProjectRepository
	logger *zap.Logger
}

// NewProjectService creates a new instance of ProjectService
func NewProjectService(repo repository.ProjectRepository, logger *zap.Logger) ProjectService {
	return &projectService{
		repo:   repo,
		logger: logger,
	}
}

// CreateProject handles project creation with validation and logging
func (s *projectService) CreateProject(ctx context.Context, req *dto.ProjectRequest) (*model.Project, error) {
	s.logger.Info("Creating new project", zap.String("title", req.Title))

	// Validate required fields
	if req.Title == "" || req.Description == "" || req.TechStack == "" {
		s.logger.Error("Validation failed: missing required fields")
		return nil, errors.New("title, description, and tech_stack are required")
	}

	project := &model.Project{
		Title:       req.Title,
		Description: req.Description,
		TechStack:   req.TechStack,
		ProjectURL:  req.ProjectURL,
		ImageURL:    req.ImageURL,
	}

	if err := s.repo.Create(ctx, project); err != nil {
		s.logger.Error("Failed to create project", zap.Error(err))
		return nil, fmt.Errorf("failed to create project: %w", err)
	}

	s.logger.Info("Project created successfully", zap.Int("id", project.ID))
	return project, nil
}

// GetAllProjects retrieves all projects with error handling and logging
func (s *projectService) GetAllProjects(ctx context.Context) ([]model.Project, error) {
	s.logger.Info("Fetching all projects")

	projects, err := s.repo.FindAll(ctx)
	if err != nil {
		s.logger.Error("Failed to fetch projects", zap.Error(err))
		return nil, fmt.Errorf("failed to fetch projects: %w", err)
	}

	s.logger.Info("Projects fetched successfully", zap.Int("count", len(projects)))
	return projects, nil
}

// GetProjectByID retrieves a single project by ID
func (s *projectService) GetProjectByID(ctx context.Context, id int) (*model.Project, error) {
	s.logger.Info("Fetching project by ID", zap.Int("id", id))

	if id <= 0 {
		s.logger.Error("Invalid project ID", zap.Int("id", id))
		return nil, errors.New("invalid project ID")
	}

	project, err := s.repo.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("Failed to fetch project", zap.Int("id", id), zap.Error(err))
		return nil, fmt.Errorf("project not found: %w", err)
	}

	s.logger.Info("Project fetched successfully", zap.Int("id", id))
	return project, nil
}

// UpdateProject updates an existing project
func (s *projectService) UpdateProject(ctx context.Context, id int, req *dto.ProjectRequest) (*model.Project, error) {
	s.logger.Info("Updating project", zap.Int("id", id))

	if id <= 0 {
		s.logger.Error("Invalid project ID", zap.Int("id", id))
		return nil, errors.New("invalid project ID")
	}

	// Check if project exists
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("Project not found", zap.Int("id", id), zap.Error(err))
		return nil, fmt.Errorf("project not found: %w", err)
	}

	// Update fields
	existing.Title = req.Title
	existing.Description = req.Description
	existing.TechStack = req.TechStack
	existing.ProjectURL = req.ProjectURL
	existing.ImageURL = req.ImageURL

	if err := s.repo.Update(ctx, existing); err != nil {
		s.logger.Error("Failed to update project", zap.Int("id", id), zap.Error(err))
		return nil, fmt.Errorf("failed to update project: %w", err)
	}

	s.logger.Info("Project updated successfully", zap.Int("id", id))
	return existing, nil
}

// DeleteProject removes a project from the system
func (s *projectService) DeleteProject(ctx context.Context, id int) error {
	s.logger.Info("Deleting project", zap.Int("id", id))

	if id <= 0 {
		s.logger.Error("Invalid project ID", zap.Int("id", id))
		return errors.New("invalid project ID")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.Error("Failed to delete project", zap.Int("id", id), zap.Error(err))
		return fmt.Errorf("failed to delete project: %w", err)
	}

	s.logger.Info("Project deleted successfully", zap.Int("id", id))
	return nil
}
