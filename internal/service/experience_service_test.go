package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.uber.org/zap"

	"project-app-portfolio-golang-andre/internal/dto"
	"project-app-portfolio-golang-andre/internal/model"
	"project-app-portfolio-golang-andre/internal/repository"
)

// local mock implementing repository.ExperienceRepository
type esMockRepo struct {
	experiences   []model.Experience
	shouldError   bool
	createError   bool
	findByIDError bool
}

func (m *esMockRepo) Create(ctx context.Context, e *model.Experience) error {
	if m.createError { return errors.New("create error") }
	e.ID = 1
	m.experiences = append(m.experiences, *e)
	return nil
}
func (m *esMockRepo) FindAll(ctx context.Context) ([]model.Experience, error) {
	if m.shouldError { return nil, errors.New("db error") }
	return m.experiences, nil
}
func (m *esMockRepo) FindByID(ctx context.Context, id int) (*model.Experience, error) {
	if m.findByIDError { return nil, errors.New("not found") }
	for _, e := range m.experiences { if e.ID == id { return &e, nil } }
	return nil, errors.New("experience not found")
}
func (m *esMockRepo) Update(ctx context.Context, e *model.Experience) error {
	if m.shouldError { return errors.New("update error") }
	return nil
}
func (m *esMockRepo) Delete(ctx context.Context, id int) error {
	if m.shouldError { return errors.New("delete error") }
	return nil
}

var _ repository.ExperienceRepository = (*esMockRepo)(nil)

func TestExperienceService_Basics(t *testing.T) {
	logger := zap.NewNop()
	repo := &esMockRepo{}
	svc := NewExperienceService(repo, logger)

	req := &dto.ExperienceRequest{
		Company: "C", Position: "P", Description: "D",
		StartDate: "2023-01-01", EndDate: "2023-02-01",
	}
	_, err := svc.CreateExperience(context.Background(), req)
	if err != nil { t.Fatalf("create err: %v", err) }

	// invalid date
	_, err = svc.CreateExperience(context.Background(), &dto.ExperienceRequest{Company:"C", Position:"P", Description:"D", StartDate:"01-01-2023"})
	if err == nil { t.Fatal("expected date error") }

	// list
	list, err := svc.GetAllExperiences(context.Background())
	if err != nil { t.Fatalf("list err: %v", err) }
	if len(list) == 0 { t.Fatal("expected non-empty list") }

	// get invalid id
	_, err = svc.GetExperienceByID(context.Background(), 0)
	if err == nil { t.Fatal("expected invalid id error") }

	// update invalid id
	_, err = svc.UpdateExperience(context.Background(), 0, req)
	if err == nil { t.Fatal("expected invalid id error") }

	// delete invalid id
	err = svc.DeleteExperience(context.Background(), 0)
	if err == nil { t.Fatal("expected invalid id error") }
}

func TestExperienceService_UpdateValid(t *testing.T) {
	logger := zap.NewNop()
	repo := &esMockRepo{experiences: []model.Experience{{ID:1, Company:"Old", Position:"Dev", Description:"Old", StartDate: time.Now()}}}
	svc := NewExperienceService(repo, logger)

	req := &dto.ExperienceRequest{Company:"New", Position:"Lead", Description:"New", StartDate:"2023-01-01"}
	_, err := svc.UpdateExperience(context.Background(), 1, req)
	if err != nil { t.Fatalf("update err: %v", err) }
}
