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

// Mock ContactRepository for testing
type mockContactRepo struct {
	contacts    []model.Contact
	shouldError bool
}

func (m *mockContactRepo) Create(ctx context.Context, contact *model.Contact) error {
	if m.shouldError {
		return errors.New("create error")
	}
	contact.ID = 1
	m.contacts = append(m.contacts, *contact)
	return nil
}

func (m *mockContactRepo) FindAll(ctx context.Context) ([]model.Contact, error) {
	if m.shouldError {
		return nil, errors.New("database error")
	}
	return m.contacts, nil
}

func (m *mockContactRepo) FindByID(ctx context.Context, id int) (*model.Contact, error) {
	if m.shouldError {
		return nil, errors.New("not found")
	}
	for _, c := range m.contacts {
		if c.ID == id {
			return &c, nil
		}
	}
	return nil, errors.New("contact not found")
}

func (m *mockContactRepo) Delete(ctx context.Context, id int) error {
	if m.shouldError {
		return errors.New("delete error")
	}
	return nil
}

func TestContactService_CreateContact(t *testing.T) {
	logger := zap.NewNop()

	t.Run("successful creation", func(t *testing.T) {
		repo := &mockContactRepo{}
		svc := service.NewContactService(repo, logger)

		req := &dto.ContactRequest{
			Name:    "John Doe",
			Email:   "john@example.com",
			Subject: "Test Subject",
			Message: "This is a test message",
		}

		contact, err := svc.CreateContact(context.Background(), req)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if contact.ID != 1 {
			t.Errorf("Expected contact ID 1, got %d", contact.ID)
		}
		if contact.Email != req.Email {
			t.Errorf("Expected email %s, got %s", req.Email, contact.Email)
		}
	})

	t.Run("validation error - missing name", func(t *testing.T) {
		repo := &mockContactRepo{}
		svc := service.NewContactService(repo, logger)

		req := &dto.ContactRequest{
			Email:   "john@example.com",
			Subject: "Test",
			Message: "Message",
		}

		_, err := svc.CreateContact(context.Background(), req)
		if err == nil {
			t.Error("Expected validation error, got nil")
		}
	})

	t.Run("validation error - missing email", func(t *testing.T) {
		repo := &mockContactRepo{}
		svc := service.NewContactService(repo, logger)

		req := &dto.ContactRequest{
			Name:    "John Doe",
			Subject: "Test",
			Message: "Message",
		}

		_, err := svc.CreateContact(context.Background(), req)
		if err == nil {
			t.Error("Expected validation error, got nil")
		}
	})

	t.Run("repository error", func(t *testing.T) {
		repo := &mockContactRepo{shouldError: true}
		svc := service.NewContactService(repo, logger)

		req := &dto.ContactRequest{
			Name:    "John Doe",
			Email:   "john@example.com",
			Subject: "Test Subject",
			Message: "Test Message",
		}

		_, err := svc.CreateContact(context.Background(), req)
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})
}

func TestContactService_GetAllContacts(t *testing.T) {
	logger := zap.NewNop()

	t.Run("successful retrieval", func(t *testing.T) {
		repo := &mockContactRepo{
			contacts: []model.Contact{
				{ID: 1, Name: "John Doe", Email: "john@example.com", Subject: "Test", Message: "Message 1"},
				{ID: 2, Name: "Jane Doe", Email: "jane@example.com", Subject: "Hello", Message: "Message 2"},
			},
		}
		svc := service.NewContactService(repo, logger)

		contacts, err := svc.GetAllContacts(context.Background())
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if len(contacts) != 2 {
			t.Errorf("Expected 2 contacts, got %d", len(contacts))
		}
	})

	t.Run("empty contacts list", func(t *testing.T) {
		repo := &mockContactRepo{contacts: []model.Contact{}}
		svc := service.NewContactService(repo, logger)

		contacts, err := svc.GetAllContacts(context.Background())
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if len(contacts) != 0 {
			t.Errorf("Expected 0 contacts, got %d", len(contacts))
		}
	})

	t.Run("repository error", func(t *testing.T) {
		repo := &mockContactRepo{shouldError: true}
		svc := service.NewContactService(repo, logger)

		_, err := svc.GetAllContacts(context.Background())
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})
}

func TestContactService_GetContactByID(t *testing.T) {
	logger := zap.NewNop()

	t.Run("successful retrieval", func(t *testing.T) {
		repo := &mockContactRepo{
			contacts: []model.Contact{
				{ID: 1, Name: "John Doe", Email: "john@example.com", Subject: "Test", Message: "Message"},
			},
		}
		svc := service.NewContactService(repo, logger)

		contact, err := svc.GetContactByID(context.Background(), 1)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if contact.ID != 1 {
			t.Errorf("Expected contact ID 1, got %d", contact.ID)
		}
	})

	t.Run("invalid ID", func(t *testing.T) {
		repo := &mockContactRepo{}
		svc := service.NewContactService(repo, logger)

		_, err := svc.GetContactByID(context.Background(), 0)
		if err == nil {
			t.Error("Expected error for invalid ID, got nil")
		}
	})

	t.Run("contact not found", func(t *testing.T) {
		repo := &mockContactRepo{shouldError: true}
		svc := service.NewContactService(repo, logger)

		_, err := svc.GetContactByID(context.Background(), 999)
		if err == nil {
			t.Error("Expected not found error, got nil")
		}
	})
}

func TestContactService_DeleteContact(t *testing.T) {
	logger := zap.NewNop()

	t.Run("successful deletion", func(t *testing.T) {
		repo := &mockContactRepo{}
		svc := service.NewContactService(repo, logger)

		err := svc.DeleteContact(context.Background(), 1)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
	})

	t.Run("invalid ID", func(t *testing.T) {
		repo := &mockContactRepo{}
		svc := service.NewContactService(repo, logger)

		err := svc.DeleteContact(context.Background(), 0)
		if err == nil {
			t.Error("Expected error for invalid ID, got nil")
		}
	})

	t.Run("repository error", func(t *testing.T) {
		repo := &mockContactRepo{shouldError: true}
		svc := service.NewContactService(repo, logger)

		err := svc.DeleteContact(context.Background(), 1)
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})
}
