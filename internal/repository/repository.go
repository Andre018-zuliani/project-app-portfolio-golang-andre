package repository

import (
	"context"
	"project-app-portfolio-golang-andre/internal/model"
)

// ProjectRepository defines the interface for project data operations
type ProjectRepository interface {
	Create(ctx context.Context, project *model.Project) error
	FindAll(ctx context.Context) ([]model.Project, error)
	FindByID(ctx context.Context, id int) (*model.Project, error)
	Update(ctx context.Context, project *model.Project) error
	Delete(ctx context.Context, id int) error
}

// ExperienceRepository defines the interface for experience data operations
type ExperienceRepository interface {
	Create(ctx context.Context, experience *model.Experience) error
	FindAll(ctx context.Context) ([]model.Experience, error)
	FindByID(ctx context.Context, id int) (*model.Experience, error)
	Update(ctx context.Context, experience *model.Experience) error
	Delete(ctx context.Context, id int) error
}

// ContactRepository defines the interface for contact message operations
type ContactRepository interface {
	Create(ctx context.Context, contact *model.Contact) error
	FindAll(ctx context.Context) ([]model.Contact, error)
	FindByID(ctx context.Context, id int) (*model.Contact, error)
	Delete(ctx context.Context, id int) error
}

// ProfileRepository defines the interface for profile operations
type ProfileRepository interface {
	Get(ctx context.Context) (*model.Profile, error)
	Update(ctx context.Context, profile *model.Profile) error
}
