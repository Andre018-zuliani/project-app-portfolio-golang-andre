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

type csMockRepo struct {
	contacts    []model.Contact
	shouldError bool
}

func (m *csMockRepo) Create(ctx context.Context, c *model.Contact) error {
	if m.shouldError { return errors.New("create error") }
	c.ID = 1; m.contacts = append(m.contacts, *c); return nil
}
func (m *csMockRepo) FindAll(ctx context.Context) ([]model.Contact, error) {
	if m.shouldError { return nil, errors.New("db error") }
	return m.contacts, nil
}
func (m *csMockRepo) FindByID(ctx context.Context, id int) (*model.Contact, error) {
	if m.shouldError { return nil, errors.New("not found") }
	for _, c := range m.contacts { if c.ID == id { return &c, nil } }
	return nil, errors.New("contact not found")
}
func (m *csMockRepo) Delete(ctx context.Context, id int) error {
	if m.shouldError { return errors.New("delete error") }
	return nil
}

var _ repository.ContactRepository = (*csMockRepo)(nil)

func TestContactService_Basics(t *testing.T) {
	logger := zap.NewNop()
	repo := &csMockRepo{}
	svc := NewContactService(repo, logger)

	req := &dto.ContactRequest{Name:"John", Email:"john@example.com", Subject:"Hi", Message:"Test"}
	c, err := svc.CreateContact(context.Background(), req)
	if err != nil { t.Fatalf("create err: %v", err) }
	if c.ID == 0 { t.Fatal("expected ID set") }

	_, err = svc.CreateContact(context.Background(), &dto.ContactRequest{})
	if err == nil { t.Fatal("expected validation error") }

	list, err := svc.GetAllContacts(context.Background())
	if err != nil { t.Fatalf("list err: %v", err) }
	if len(list) == 0 { t.Fatal("expected non-empty list") }

	_, err = svc.GetContactByID(context.Background(), 0)
	if err == nil { t.Fatal("expected invalid id error") }

	err = svc.DeleteContact(context.Background(), 0)
	if err == nil { t.Fatal("expected invalid id error") }
}
