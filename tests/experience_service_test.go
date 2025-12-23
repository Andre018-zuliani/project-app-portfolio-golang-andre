package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.uber.org/zap"

	"project-app-portfolio-golang-andre/internal/dto"
	"project-app-portfolio-golang-andre/internal/model"
	"project-app-portfolio-golang-andre/internal/service"
)

// Mock ExperienceRepository for testing
type mockExperienceRepo struct {
	experiences   []model.Experience
	shouldError   bool
	createError   bool
	findByIDError bool
}

func (m *mockExperienceRepo) Create(ctx context.Context, e *model.Experience) error {
	if m.createError {
		return errors.New("create error")
	}
	e.ID = 1
	m.experiences = append(m.experiences, *e)
	return nil
}

func (m *mockExperienceRepo) FindAll(ctx context.Context) ([]model.Experience, error) {
	if m.shouldError {
		return nil, errors.New("database error")
	}
	return m.experiences, nil
}

func (m *mockExperienceRepo) FindByID(ctx context.Context, id int) (*model.Experience, error) {
	if m.findByIDError {
		return nil, errors.New("not found")
	}
	for _, e := range m.experiences {
		if e.ID == id {
			return &e, nil
		}
	}
	return nil, errors.New("experience not found")
}

func (m *mockExperienceRepo) Update(ctx context.Context, e *model.Experience) error {
	if m.shouldError {
		return errors.New("update error")
	}
	return nil
}

func (m *mockExperienceRepo) Delete(ctx context.Context, id int) error {
	if m.shouldError {
		return errors.New("delete error")
	}
	return nil
}

func TestExperienceService_CreateExperience(t *testing.T) {
	logger := zap.NewNop()

	t.Run("successful creation", func(t *testing.T) {
		repo := &mockExperienceRepo{}
		svc := service.NewExperienceService(repo, logger)

		req := &dto.ExperienceRequest{
			Company:     "Tech Co",
			Position:    "Engineer",
			Description: "Did things",
			StartDate:   "2023-01-01",
			EndDate:     "2023-12-31",
		}

		e, err := svc.CreateExperience(context.Background(), req)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if e.ID != 1 {
			t.Errorf("Expected ID 1, got %d", e.ID)
		}
	})

	t.Run("validation error - missing fields", func(t *testing.T) {
		repo := &mockExperienceRepo{}
		svc := service.NewExperienceService(repo, logger)

		req := &dto.ExperienceRequest{StartDate: "2023-01-01"}
		_, err := svc.CreateExperience(context.Background(), req)
		if err == nil {
			t.Error("Expected validation error, got nil")
		}
	})

	t.Run("invalid date format", func(t *testing.T) {
		repo := &mockExperienceRepo{}
		svc := service.NewExperienceService(repo, logger)

		req := &dto.ExperienceRequest{
			Company:     "Tech Co",
			Position:    "Engineer",
			Description: "Did things",
			StartDate:   "01-01-2023",
		}
		_, err := svc.CreateExperience(context.Background(), req)
		if err == nil {
			t.Error("Expected date format error, got nil")
		}
	})
}

func TestExperienceService_GetAllAndGetByID(t *testing.T) {
	logger := zap.NewNop()

	repo := &mockExperienceRepo{experiences: []model.Experience{
		{ID: 1, Company: "Tech", Position: "Eng", Description: "Desc", StartDate: time.Now()},
	}} 
	svc := service.NewExperienceService(repo, logger)

	list, err := svc.GetAllExperiences(context.Background())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(list) != 1 {
		t.Errorf("Expected 1 experience, got %d", len(list))
	}

	_, err = svc.GetExperienceByID(context.Background(), 0)
	if err == nil {
		t.Error("Expected invalid ID error, got nil")
	}

	_, err = svc.GetExperienceByID(context.Background(), 999)
	if err == nil {
		t.Error("Expected not found error, got nil")
	}
}

func TestExperienceService_UpdateAndDelete(t *testing.T) {
	logger := zap.NewNop()

	repo := &mockExperienceRepo{experiences: []model.Experience{{ID: 1, Company: "Old", Position: "Dev", Description: "Old", StartDate: time.Now()}}}
	svc := service.NewExperienceService(repo, logger)

	req := &dto.ExperienceRequest{
		Company:     "New",
		Position:    "Lead",
		Description: "New Desc",
		StartDate:   "2023-01-01",
		EndDate:     "2023-12-31",
	}

	_, err := svc.UpdateExperience(context.Background(), 1, req)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	err = svc.DeleteExperience(context.Background(), 1)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	err = svc.DeleteExperience(context.Background(), 0)
	if err == nil {
		t.Error("Expected invalid ID error, got nil")
	}
}
