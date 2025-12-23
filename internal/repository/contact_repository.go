package repository

import (
	"context"
	"fmt"

	"project-app-portfolio-golang-andre/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type contactRepo struct {
	db *pgxpool.Pool
}

// NewContactRepo creates a new instance of ContactRepository
func NewContactRepo(db *pgxpool.Pool) ContactRepository {
	return &contactRepo{db: db}
}

// Create inserts a new contact message into the database
func (r *contactRepo) Create(ctx context.Context, contact *model.Contact) error {
	query := `
		INSERT INTO contacts (name, email, subject, message, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		ctx, query,
		contact.Name,
		contact.Email,
		contact.Subject,
		contact.Message,
	).Scan(&contact.ID, &contact.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create contact: %w", err)
	}
	return nil
}

// FindAll retrieves all contact messages from the database
func (r *contactRepo) FindAll(ctx context.Context) ([]model.Contact, error) {
	query := `
		SELECT id, name, email, subject, message, created_at
		FROM contacts
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query contacts: %w", err)
	}
	defer rows.Close()

	var contacts []model.Contact
	for rows.Next() {
		var c model.Contact
		err := rows.Scan(
			&c.ID,
			&c.Name,
			&c.Email,
			&c.Subject,
			&c.Message,
			&c.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan contact: %w", err)
		}
		contacts = append(contacts, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating contacts: %w", err)
	}

	return contacts, nil
}

// FindByID retrieves a single contact message by ID
func (r *contactRepo) FindByID(ctx context.Context, id int) (*model.Contact, error) {
	query := `
		SELECT id, name, email, subject, message, created_at
		FROM contacts
		WHERE id = $1
	`

	var c model.Contact
	err := r.db.QueryRow(ctx, query, id).Scan(
		&c.ID,
		&c.Name,
		&c.Email,
		&c.Subject,
		&c.Message,
		&c.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to find contact: %w", err)
	}
	return &c, nil
}

// Delete removes a contact message from the database
func (r *contactRepo) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM contacts WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete contact: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("contact not found with id: %d", id)
	}

	return nil
}
