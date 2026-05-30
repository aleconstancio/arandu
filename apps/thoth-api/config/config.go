package config

import (
	"log"
	"os"
	"strings"
)

type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	AdminEmail     string
	AdminPassword  string
	CORSOrigins    []string
}

func Load() *Config {
	corsRaw := os.Getenv("CORS_ORIGINS")
	var corsOrigins []string
	if corsRaw != "" {
		for _, origin := range strings.Split(corsRaw, ",") {
			trimmed := strings.TrimSpace(origin)
			if trimmed != "" {
				corsOrigins = append(corsOrigins, trimmed)
			}
		}
	}

	cfg := &Config{
		Port:           getEnv("PORT", "8080"),
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://thoth:thoth@localhost:5432/thoth?sslmode=disable"),
		JWTSecret:      requireEnv("JWT_SECRET", "a strong random string (min 32 chars)"),
		AdminEmail:     getEnv("ADMIN_EMAIL", "admin@thoth.local"),
		AdminPassword:  requireEnv("ADMIN_PASSWORD", "a strong random password"),
		CORSOrigins:    corsOrigins,
	}
	return cfg
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func requireEnv(key, hint string) string {
	if v := os.Getenv(key); v != "" && v != key {
		return v
	}
	log.Fatalf("FATAL: %s must be set (e.g., %s)", key, hint)
	return "" // unreachable
}
