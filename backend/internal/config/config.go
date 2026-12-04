package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds application runtime configuration loaded from environment variables.
type Config struct {
	Port                    string
	DatabaseURL             string
	JWTSecret               string
	CORSOrigin              string
	AdminEmail              string
	AdminPassword           string
	AdminName               string
	AppsScriptWebhookURL    string
	AppsScriptWebhookSecret string
}

// Load reads .env (if present) and environment variables with safe defaults for local dev.
func Load() Config {
	_ = godotenv.Load()

	return Config{
		Port:                    getEnv("PORT", "8080"),
		DatabaseURL:             getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/coordinator_platform?sslmode=disable"),
		JWTSecret:               getEnv("JWT_SECRET", "dev-secret-change-in-production"),
		CORSOrigin:              getEnv("CORS_ORIGIN", "http://localhost:5173"),
		AdminEmail:              getEnv("ADMIN_EMAIL", "admin@foundation.local"),
		AdminPassword:           getEnv("ADMIN_PASSWORD", "Admin@12345"),
		AdminName:               getEnv("ADMIN_NAME", "Foundation Admin"),
		AppsScriptWebhookURL:    getEnv("APPS_SCRIPT_WEBHOOK_URL", ""),
		AppsScriptWebhookSecret: getEnv("APPS_SCRIPT_WEBHOOK_SECRET", "FEM-BRIDGE-2026"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
