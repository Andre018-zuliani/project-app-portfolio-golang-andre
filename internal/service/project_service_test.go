package service

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/zap"

	"project-app-portfolio-golang-andre/internal/dto"
	"project-app-portfolio-golang-andre/internal/model"
	"project-app-portfolio-golang-andre/internal/repository"
)

// local mock implementing repository.ProjectRepository
type psMockRepo struct {
	projects      []model.Project
	shouldError   bool
	createError   bool
	findByIDError bool
}

func (m *psMockRepo) Create(ctx context.Context, project *model.Project) error {
	if m.createError { return errors.New("create error") }
	project.ID = 1
	m.projects = append(m.projects, *project)
	return nil
}
func (m *psMockRepo) FindAll(ctx context.Context) ([]model.Project, error) {
	if m.shouldError { return nil, errors.New("db error") }
	return m.projects, nil
}
func (m *psMockRepo) FindByID(ctx context.Context, id int) (*model.Project, error) {
	if m.findByIDError { return nil, errors.New("not found") }
	for _, p := range m.projects { if p.ID == id { return &p, nil } }
	return nil, errors.New("project not found")
}
func (m *psMockRepo) Update(ctx context.Context, project *model.Project) error {
	if m.shouldError { return errors.New("update error") }
	return nil
}
func (m *psMockRepo) Delete(ctx context.Context, id int) error {
	if m.shouldError { return errors.New("delete error") }
	return nil
}

var _ repository.ProjectRepository = (*psMockRepo)(nil)

func TestProjectService_Basics(t *testing.T) {
	logger := zap.NewNop()
	repo := &psMockRepo{}
	svc := NewProjectService(repo, logger)

	// create ok
	req := &dto.ProjectRequest{ Title: "T", Description: "D", TechStack: "Go" }
	p, err := svc.CreateProject(context.Background(), req)
	if err != nil { t.Fatalf("create err: %v", err) }
	if p.ID == 0 { t.Fatal("expected ID set") }

	// create validation
	_, err = svc.CreateProject(context.Background(), &dto.ProjectRequest{})
	if err == nil { t.Fatal("expected validation error") }

	// list ok
	list, err := svc.GetAllProjects(context.Background())
	if err != nil { t.Fatalf("list err: %v", err) }
	if len(list) == 0 { t.Fatal("expected non-empty list") }

	// get invalid id
	_, err = svc.GetProjectByID(context.Background(), 0)
	if err == nil { t.Fatal("expected invalid id error") }

	// update invalid id
	_, err = svc.UpdateProject(context.Background(), 0, req)
	if err == nil { t.Fatal("expected invalid id error") }

	// delete invalid id
	err = svc.DeleteProject(context.Background(), 0)
	if err == nil { t.Fatal("expected invalid id error") }
}
