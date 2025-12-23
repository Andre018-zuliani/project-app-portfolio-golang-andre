package repository

import (
	"context"
	"fmt"

	"project-app-portfolio-golang-andre/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type experienceRepo struct {
	db *pgxpool.Pool
}

// NewExperienceRepo creates a new instance of ExperienceRepository
func NewExperienceRepo(db *pgxpool.Pool) ExperienceRepository {
	return &experienceRepo{db: db}
}

// Create inserts a new experience into the database
func (r *experienceRepo) Create(ctx context.Context, experience *model.Experience) error {
	query := `
		INSERT INTO experiences (company, position, description, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		ctx, query,
		experience.Company,
		experience.Position,
		experience.Description,
		experience.StartDate,
		experience.EndDate,
	).Scan(&experience.ID, &experience.CreatedAt, &experience.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create experience: %w", err)
	}
	return nil
}

// FindAll retrieves all experiences from the database
func (r *experienceRepo) FindAll(ctx context.Context) ([]model.Experience, error) {
	query := `
		SELECT id, company, position, description, start_date, end_date, created_at, updated_at
		FROM experiences
		ORDER BY start_date DESC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query experiences: %w", err)
	}
	defer rows.Close()

	var experiences []model.Experience
	for rows.Next() {
		var e model.Experience
		err := rows.Scan(
			&e.ID,
			&e.Company,
			&e.Position,
			&e.Description,
			&e.StartDate,
			&e.EndDate,
			&e.CreatedAt,
			&e.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan experience: %w", err)
		}
		experiences = append(experiences, e)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating experiences: %w", err)
	}

	return experiences, nil
}

// FindByID retrieves a single experience by ID
func (r *experienceRepo) FindByID(ctx context.Context, id int) (*model.Experience, error) {
	query := `
		SELECT id, company, position, description, start_date, end_date, created_at, updated_at
		FROM experiences
		WHERE id = $1
	`

	var e model.Experience
	err := r.db.QueryRow(ctx, query, id).Scan(
		&e.ID,
		&e.Company,
		&e.Position,
		&e.Description,
		&e.StartDate,
		&e.EndDate,
		&e.CreatedAt,
		&e.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to find experience: %w", err)
	}
	return &e, nil
}

// Update updates an existing experience
func (r *experienceRepo) Update(ctx context.Context, experience *model.Experience) error {
	query := `
		UPDATE experiences
		SET company = $1, position = $2, description = $3, start_date = $4, end_date = $5, updated_at = NOW()
		WHERE id = $6
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		ctx, query,
		experience.Company,
		experience.Position,
		experience.Description,
		experience.StartDate,
		experience.EndDate,
		experience.ID,
	).Scan(&experience.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update experience: %w", err)
	}
	return nil
}

// Delete removes an experience from the database
func (r *experienceRepo) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM experiences WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete experience: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("experience not found with id: %d", id)
	}

	return nil
}
