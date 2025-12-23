package repository

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"project-app-portfolio-golang-andre/internal/model"
)

func getTestDBURL() string {
	user := getenv("DB_USER", "postgres")
	pass := getenv("DB_PASSWORD", "postgres")
	host := getenv("DB_HOST", "localhost")
	port := getenv("DB_PORT", "5432")
	name := getenv("DB_NAME", "portfolio_db")
	return "postgres://" + user + ":" + pass + "@" + host + ":" + port + "/" + name + "?sslmode=disable"
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// This is a lightweight integration test that requires a local PostgreSQL
func TestProjectRepository_CreateAndFindAll(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, getTestDBURL())
	if err != nil {
		t.Fatalf("failed to connect to db: %v", err)
	}
	defer pool.Close()

	repo := NewProjectRepo(pool)

	// Cleanup before test
	_, _ = pool.Exec(ctx, "TRUNCATE TABLE projects RESTART IDENTITY CASCADE")

	p := &model.Project{
		Title:       "Test Repo Project",
		Description: "Desc",
		TechStack:   "Go, PostgreSQL",
		ProjectURL:  "https://example.com",
		ImageURL:    "https://placehold.co/600x400",
	}

	if err := repo.Create(ctx, p); err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if p.ID == 0 {
		t.Fatalf("expected ID to be set, got 0")
	}

	list, err := repo.FindAll(ctx)
	if err != nil {
		t.Fatalf("find all failed: %v", err)
	}
	if len(list) < 1 {
		t.Fatalf("expected at least 1 project, got %d", len(list))
	}
}

func TestProjectRepository_FindByID(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, getTestDBURL())
	if err != nil { t.Fatalf("db connect err: %v", err) }
	defer pool.Close()

	_, _ = pool.Exec(ctx, "TRUNCATE TABLE projects RESTART IDENTITY CASCADE")
	repo := NewProjectRepo(pool)

	p := &model.Project{Title: "Find Test", Description: "Desc", TechStack: "Go"}
	if err := repo.Create(ctx, p); err != nil { t.Fatalf("create err: %v", err) }

	found, err := repo.FindByID(ctx, p.ID)
	if err != nil { t.Fatalf("find by id err: %v", err) }
	if found.Title != "Find Test" { t.Fatalf("expected Find Test, got %s", found.Title) }

	// Test not found
	_, err = repo.FindByID(ctx, 9999)
	if err == nil { t.Fatal("expected error for non-existent ID") }
}

func TestProjectRepository_Update(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, getTestDBURL())
	if err != nil { t.Fatalf("db connect err: %v", err) }
	defer pool.Close()

	_, _ = pool.Exec(ctx, "TRUNCATE TABLE projects RESTART IDENTITY CASCADE")
	repo := NewProjectRepo(pool)

	p := &model.Project{Title: "Old", Description: "Old Desc", TechStack: "Go"}
	if err := repo.Create(ctx, p); err != nil { t.Fatalf("create err: %v", err) }

	p.Title = "Updated"
	p.Description = "Updated Desc"
	if err := repo.Update(ctx, p); err != nil { t.Fatalf("update err: %v", err) }

	updated, _ := repo.FindByID(ctx, p.ID)
	if updated.Title != "Updated" { t.Fatalf("expected Updated, got %s", updated.Title) }
}

func TestProjectRepository_Delete(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, getTestDBURL())
	if err != nil { t.Fatalf("db connect err: %v", err) }
	defer pool.Close()

	_, _ = pool.Exec(ctx, "TRUNCATE TABLE projects RESTART IDENTITY CASCADE")
	repo := NewProjectRepo(pool)

	p := &model.Project{Title: "Delete Me", Description: "Desc", TechStack: "Go"}
	if err := repo.Create(ctx, p); err != nil { t.Fatalf("create err: %v", err) }

	if err := repo.Delete(ctx, p.ID); err != nil { t.Fatalf("delete err: %v", err) }

	_, err = repo.FindByID(ctx, p.ID)
	if err == nil { t.Fatal("expected error after delete") }

	// Test delete non-existent
	err = repo.Delete(ctx, 9999)
	if err == nil { t.Fatal("expected error deleting non-existent project") }
}
