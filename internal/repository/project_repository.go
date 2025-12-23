package repository

import (
	"context"
	"fmt"

	"project-app-portfolio-golang-andre/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type projectRepo struct {
	db *pgxpool.Pool
}

// NewProjectRepo creates a new instance of ProjectRepository
func NewProjectRepo(db *pgxpool.Pool) ProjectRepository {
	return &projectRepo{db: db}
}

// Create inserts a new project into the database
func (r *projectRepo) Create(ctx context.Context, project *model.Project) error {
	query := `
		INSERT INTO projects (title, description, tech_stack, project_url, image_url, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		ctx, query,
		project.Title,
		project.Description,
		project.TechStack,
		project.ProjectURL,
		project.ImageURL,
	).Scan(&project.ID, &project.CreatedAt, &project.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create project: %w", err)
	}
	return nil
}

// FindAll retrieves all projects from the database
func (r *projectRepo) FindAll(ctx context.Context) ([]model.Project, error) {
	query := `
		SELECT id, title, description, tech_stack, project_url, image_url, created_at, updated_at
		FROM projects
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query projects: %w", err)
	}
	defer rows.Close()

	var projects []model.Project
	for rows.Next() {
		var p model.Project
		err := rows.Scan(
			&p.ID,
			&p.Title,
			&p.Description,
			&p.TechStack,
			&p.ProjectURL,
			&p.ImageURL,
			&p.CreatedAt,
			&p.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan project: %w", err)
		}
		projects = append(projects, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating projects: %w", err)
	}

	return projects, nil
}

// FindByID retrieves a single project by ID
func (r *projectRepo) FindByID(ctx context.Context, id int) (*model.Project, error) {
	query := `
		SELECT id, title, description, tech_stack, project_url, image_url, created_at, updated_at
		FROM projects
		WHERE id = $1
	`

	var p model.Project
	err := r.db.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.Title,
		&p.Description,
		&p.TechStack,
		&p.ProjectURL,
		&p.ImageURL,
		&p.CreatedAt,
		&p.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to find project: %w", err)
	}
	return &p, nil
}

// Update updates an existing project
func (r *projectRepo) Update(ctx context.Context, project *model.Project) error {
	query := `
		UPDATE projects
		SET title = $1, description = $2, tech_stack = $3, project_url = $4, image_url = $5, updated_at = NOW()
		WHERE id = $6
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		ctx, query,
		project.Title,
		project.Description,
		project.TechStack,
		project.ProjectURL,
		project.ImageURL,
		project.ID,
	).Scan(&project.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update project: %w", err)
	}
	return nil
}

// Delete removes a project from the database
func (r *projectRepo) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM projects WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("project not found with id: %d", id)
	}

	return nil
}
