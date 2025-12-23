package config

import (
	"os"
	"testing"
)

func TestLoad_UsesEnvVars(t *testing.T) {
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_USER", "postgres")
	os.Setenv("DB_PASSWORD", "postgres")
	os.Setenv("DB_NAME", "portfolio_db")
	os.Setenv("SERVER_PORT", "9090")

	cfg := Load()
	if cfg.ServerPort != "9090" {
		t.Fatalf("expected server port 9090, got %s", cfg.ServerPort)
	}
	if cfg.DBUrl == "" {
		t.Fatal("expected non-empty DBUrl")
	}
}
