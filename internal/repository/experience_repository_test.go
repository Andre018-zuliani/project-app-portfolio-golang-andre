package repository

import (
	"context"
	"testing"
	"time"

	"project-app-portfolio-golang-andre/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestExperienceRepository_CreateAndFindAll(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, getTestDBURL())
	if err != nil { t.Fatalf("db connect err: %v", err) }
	defer pool.Close()

	_, _ = pool.Exec(ctx, "TRUNCATE TABLE experiences RESTART IDENTITY CASCADE")

	repo := NewExperienceRepo(pool)
	e := &model.Experience{
		Company: "Test Co",
		Position: "Dev",
		Description: "Desc",
		StartDate: time.Now(),
	}
	if err := repo.Create(ctx, e); err != nil { t.Fatalf("create err: %v", err) }
	if e.ID == 0 { t.Fatal("expected ID set") }

	list, err := repo.FindAll(ctx)
	if err != nil { t.Fatalf("find all err: %v", err) }
	if len(list) < 1 { t.Fatalf("expected list length >=1, got %d", len(list)) }
}

func TestExperienceRepository_FindByID(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, getTestDBURL())
	if err != nil { t.Fatalf("db connect err: %v", err) }
	defer pool.Close()

	_, _ = pool.Exec(ctx, "TRUNCATE TABLE experiences RESTART IDENTITY CASCADE")
	repo := NewExperienceRepo(pool)

	e := &model.Experience{Company: "Test Co", Position: "Dev", Description: "Desc", StartDate: time.Now()}
	if err := repo.Create(ctx, e); err != nil { t.Fatalf("create err: %v", err) }

	found, err := repo.FindByID(ctx, e.ID)
	if err != nil { t.Fatalf("find by id err: %v", err) }
	if found.Company != "Test Co" { t.Fatalf("expected Test Co, got %s", found.Company) }
}

func TestExperienceRepository_Update(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, getTestDBURL())
	if err != nil { t.Fatalf("db connect err: %v", err) }
	defer pool.Close()

	_, _ = pool.Exec(ctx, "TRUNCATE TABLE experiences RESTART IDENTITY CASCADE")
	repo := NewExperienceRepo(pool)

	e := &model.Experience{Company: "Old", Position: "Dev", Description: "Desc", StartDate: time.Now()}
	if err := repo.Create(ctx, e); err != nil { t.Fatalf("create err: %v", err) }

	e.Company = "Updated"
	if err := repo.Update(ctx, e); err != nil { t.Fatalf("update err: %v", err) }

	updated, _ := repo.FindByID(ctx, e.ID)
	if updated.Company != "Updated" { t.Fatalf("expected Updated, got %s", updated.Company) }
}

func TestExperienceRepository_Delete(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, getTestDBURL())
	if err != nil { t.Fatalf("db connect err: %v", err) }
	defer pool.Close()

	_, _ = pool.Exec(ctx, "TRUNCATE TABLE experiences RESTART IDENTITY CASCADE")
	repo := NewExperienceRepo(pool)

	e := &model.Experience{Company: "Delete Me", Position: "Dev", Description: "Desc", StartDate: time.Now()}
	if err := repo.Create(ctx, e); err != nil { t.Fatalf("create err: %v", err) }

	if err := repo.Delete(ctx, e.ID); err != nil { t.Fatalf("delete err: %v", err) }

	_, err = repo.FindByID(ctx, e.ID)
	if err == nil { t.Fatal("expected error after delete") }
}
