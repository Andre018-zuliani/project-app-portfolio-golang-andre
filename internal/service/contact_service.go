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

// ContactService defines the interface for contact business logic
type ContactService interface {
	CreateContact(ctx context.Context, req *dto.ContactRequest) (*model.Contact, error)
	GetAllContacts(ctx context.Context) ([]model.Contact, error)
	GetContactByID(ctx context.Context, id int) (*model.Contact, error)
	DeleteContact(ctx context.Context, id int) error
}

type contactService struct {
	repo   repository.ContactRepository
	logger *zap.Logger
}

// NewContactService creates a new instance of ContactService
func NewContactService(repo repository.ContactRepository, logger *zap.Logger) ContactService {
	return &contactService{
		repo:   repo,
		logger: logger,
	}
}

// CreateContact handles contact message submission with validation and logging
func (s *contactService) CreateContact(ctx context.Context, req *dto.ContactRequest) (*model.Contact, error) {
	s.logger.Info("Creating new contact message", zap.String("email", req.Email))

	// Validate required fields
	if req.Name == "" || req.Email == "" || req.Subject == "" || req.Message == "" {
		s.logger.Error("Validation failed: missing required fields")
		return nil, errors.New("name, email, subject, and message are required")
	}

	contact := &model.Contact{
		Name:    req.Name,
		Email:   req.Email,
		Subject: req.Subject,
		Message: req.Message,
	}

	if err := s.repo.Create(ctx, contact); err != nil {
		s.logger.Error("Failed to create contact", zap.Error(err))
		return nil, fmt.Errorf("failed to create contact: %w", err)
	}

	s.logger.Info("Contact message created successfully", zap.Int("id", contact.ID))
	return contact, nil
}

// GetAllContacts retrieves all contact messages with error handling and logging
func (s *contactService) GetAllContacts(ctx context.Context) ([]model.Contact, error) {
	s.logger.Info("Fetching all contacts")

	contacts, err := s.repo.FindAll(ctx)
	if err != nil {
		s.logger.Error("Failed to fetch contacts", zap.Error(err))
		return nil, fmt.Errorf("failed to fetch contacts: %w", err)
	}

	s.logger.Info("Contacts fetched successfully", zap.Int("count", len(contacts)))
	return contacts, nil
}

// GetContactByID retrieves a single contact message by ID
func (s *contactService) GetContactByID(ctx context.Context, id int) (*model.Contact, error) {
	s.logger.Info("Fetching contact by ID", zap.Int("id", id))

	if id <= 0 {
		s.logger.Error("Invalid contact ID", zap.Int("id", id))
		return nil, errors.New("invalid contact ID")
	}

	contact, err := s.repo.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("Failed to fetch contact", zap.Int("id", id), zap.Error(err))
		return nil, fmt.Errorf("contact not found: %w", err)
	}

	s.logger.Info("Contact fetched successfully", zap.Int("id", id))
	return contact, nil
}

// DeleteContact removes a contact message from the system
func (s *contactService) DeleteContact(ctx context.Context, id int) error {
	s.logger.Info("Deleting contact", zap.Int("id", id))

	if id <= 0 {
		s.logger.Error("Invalid contact ID", zap.Int("id", id))
		return errors.New("invalid contact ID")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.Error("Failed to delete contact", zap.Int("id", id), zap.Error(err))
		return fmt.Errorf("failed to delete contact: %w", err)
	}

	s.logger.Info("Contact deleted successfully", zap.Int("id", id))
	return nil
}
