package config

import (
	"fmt"
	"os"
)

// Config holds application configuration
type Config struct {
	DBUrl      string
	ServerPort string
}

// Load reads configuration from environment variables with fallback defaults
func Load() Config {
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "portfolio_db")

	// Build PostgreSQL connection string
	dbUrl := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPassword, dbHost, dbPort, dbName,
	)

	return Config{
		DBUrl:      dbUrl,
		ServerPort: getEnv("SERVER_PORT", "8080"),
	}
}

// getEnv retrieves environment variable or returns default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
