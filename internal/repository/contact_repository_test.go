package repository

import (
	"context"
	"testing"

	"project-app-portfolio-golang-andre/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestContactRepository_CreateAndFindAll(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, getTestDBURL())
	if err != nil { t.Fatalf("db connect err: %v", err) }
	defer pool.Close()

	_, _ = pool.Exec(ctx, "TRUNCATE TABLE contacts RESTART IDENTITY CASCADE")
	repo := NewContactRepo(pool)

	c := &model.Contact{
		Name: "John", Email: "john@test.com", Subject: "Hi", Message: "Test",
	}
	if err := repo.Create(ctx, c); err != nil { t.Fatalf("create err: %v", err) }
	if c.ID == 0 { t.Fatal("expected ID set") }

	list, err := repo.FindAll(ctx)
	if err != nil { t.Fatalf("find all err: %v", err) }
	if len(list) < 1 { t.Fatalf("expected list length >=1, got %d", len(list)) }
}

func TestContactRepository_FindByID(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, getTestDBURL())
	if err != nil { t.Fatalf("db connect err: %v", err) }
	defer pool.Close()

	_, _ = pool.Exec(ctx, "TRUNCATE TABLE contacts RESTART IDENTITY CASCADE")
	repo := NewContactRepo(pool)

	c := &model.Contact{Name: "Jane", Email: "jane@test.com", Subject: "Sub", Message: "Msg"}
	if err := repo.Create(ctx, c); err != nil { t.Fatalf("create err: %v", err) }

	found, err := repo.FindByID(ctx, c.ID)
	if err != nil { t.Fatalf("find by id err: %v", err) }
	if found.Name != "Jane" { t.Fatalf("expected Jane, got %s", found.Name) }
}

func TestContactRepository_Delete(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, getTestDBURL())
	if err != nil { t.Fatalf("db connect err: %v", err) }
	defer pool.Close()

	_, _ = pool.Exec(ctx, "TRUNCATE TABLE contacts RESTART IDENTITY CASCADE")
	repo := NewContactRepo(pool)

	c := &model.Contact{Name: "Delete", Email: "del@test.com", Subject: "S", Message: "M"}
	if err := repo.Create(ctx, c); err != nil { t.Fatalf("create err: %v", err) }

	if err := repo.Delete(ctx, c.ID); err != nil { t.Fatalf("delete err: %v", err) }

	_, err = repo.FindByID(ctx, c.ID)
	if err == nil { t.Fatal("expected error after delete") }
}
