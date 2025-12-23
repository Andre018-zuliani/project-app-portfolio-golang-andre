package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"project-app-portfolio-golang-andre/internal/dto"
	"project-app-portfolio-golang-andre/internal/model"
	"project-app-portfolio-golang-andre/internal/repository"
)

// ExperienceService defines the interface for experience business logic
type ExperienceService interface {
	CreateExperience(ctx context.Context, req *dto.ExperienceRequest) (*model.Experience, error)
	GetAllExperiences(ctx context.Context) ([]model.Experience, error)
	GetExperienceByID(ctx context.Context, id int) (*model.Experience, error)
	UpdateExperience(ctx context.Context, id int, req *dto.ExperienceRequest) (*model.Experience, error)
	DeleteExperience(ctx context.Context, id int) error
}

type experienceService struct {
	repo   repository.ExperienceRepository
	logger *zap.Logger
}

// NewExperienceService creates a new instance of ExperienceService
func NewExperienceService(repo repository.ExperienceRepository, logger *zap.Logger) ExperienceService {
	return &experienceService{
		repo:   repo,
		logger: logger,
	}
}

// CreateExperience handles experience creation with validation and logging
func (s *experienceService) CreateExperience(ctx context.Context, req *dto.ExperienceRequest) (*model.Experience, error) {
	s.logger.Info("Creating new experience", zap.String("company", req.Company))

	// Validate required fields
	if req.Company == "" || req.Position == "" || req.Description == "" {
		s.logger.Error("Validation failed: missing required fields")
		return nil, errors.New("company, position, and description are required")
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		s.logger.Error("Invalid start date format", zap.Error(err))
		return nil, errors.New("invalid start_date format, use YYYY-MM-DD")
	}

	var endDate *time.Time
	if req.EndDate != "" {
		ed, err := time.Parse("2006-01-02", req.EndDate)
		if err != nil {
			s.logger.Error("Invalid end date format", zap.Error(err))
			return nil, errors.New("invalid end_date format, use YYYY-MM-DD")
		}
		endDate = &ed
	}

	experience := &model.Experience{
		Company:     req.Company,
		Position:    req.Position,
		Description: req.Description,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	if err := s.repo.Create(ctx, experience); err != nil {
		s.logger.Error("Failed to create experience", zap.Error(err))
		return nil, fmt.Errorf("failed to create experience: %w", err)
	}

	s.logger.Info("Experience created successfully", zap.Int("id", experience.ID))
	return experience, nil
}

// GetAllExperiences retrieves all experiences with error handling and logging
func (s *experienceService) GetAllExperiences(ctx context.Context) ([]model.Experience, error) {
	s.logger.Info("Fetching all experiences")

	experiences, err := s.repo.FindAll(ctx)
	if err != nil {
		s.logger.Error("Failed to fetch experiences", zap.Error(err))
		return nil, fmt.Errorf("failed to fetch experiences: %w", err)
	}

	s.logger.Info("Experiences fetched successfully", zap.Int("count", len(experiences)))
	return experiences, nil
}

// GetExperienceByID retrieves a single experience by ID
func (s *experienceService) GetExperienceByID(ctx context.Context, id int) (*model.Experience, error) {
	s.logger.Info("Fetching experience by ID", zap.Int("id", id))

	if id <= 0 {
		s.logger.Error("Invalid experience ID", zap.Int("id", id))
		return nil, errors.New("invalid experience ID")
	}

	experience, err := s.repo.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("Failed to fetch experience", zap.Int("id", id), zap.Error(err))
		return nil, fmt.Errorf("experience not found: %w", err)
	}

	s.logger.Info("Experience fetched successfully", zap.Int("id", id))
	return experience, nil
}

// UpdateExperience updates an existing experience
func (s *experienceService) UpdateExperience(ctx context.Context, id int, req *dto.ExperienceRequest) (*model.Experience, error) {
	s.logger.Info("Updating experience", zap.Int("id", id))

	if id <= 0 {
		s.logger.Error("Invalid experience ID", zap.Int("id", id))
		return nil, errors.New("invalid experience ID")
	}

	// Check if experience exists
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("Experience not found", zap.Int("id", id), zap.Error(err))
		return nil, fmt.Errorf("experience not found: %w", err)
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		s.logger.Error("Invalid start date format", zap.Error(err))
		return nil, errors.New("invalid start_date format, use YYYY-MM-DD")
	}

	var endDate *time.Time
	if req.EndDate != "" {
		ed, err := time.Parse("2006-01-02", req.EndDate)
		if err != nil {
			s.logger.Error("Invalid end date format", zap.Error(err))
			return nil, errors.New("invalid end_date format, use YYYY-MM-DD")
		}
		endDate = &ed
	}

	// Update fields
	existing.Company = req.Company
	existing.Position = req.Position
	existing.Description = req.Description
	existing.StartDate = startDate
	existing.EndDate = endDate

	if err := s.repo.Update(ctx, existing); err != nil {
		s.logger.Error("Failed to update experience", zap.Int("id", id), zap.Error(err))
		return nil, fmt.Errorf("failed to update experience: %w", err)
	}

	s.logger.Info("Experience updated successfully", zap.Int("id", id))
	return existing, nil
}

// DeleteExperience removes an experience from the system
func (s *experienceService) DeleteExperience(ctx context.Context, id int) error {
	s.logger.Info("Deleting experience", zap.Int("id", id))

	if id <= 0 {
		s.logger.Error("Invalid experience ID", zap.Int("id", id))
		return errors.New("invalid experience ID")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.Error("Failed to delete experience", zap.Int("id", id), zap.Error(err))
		return fmt.Errorf("failed to delete experience: %w", err)
	}

	s.logger.Info("Experience deleted successfully", zap.Int("id", id))
	return nil
}
