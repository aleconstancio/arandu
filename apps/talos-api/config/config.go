package config

import (
	"log"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	AdminEmail     string
	AdminPassword  string
	CORSOrigins    []string
	DBMaxOpenConns int
	DBMaxIdleConns int
	LLMProvider    string
	LLMAPIKey      string
	LLMModel       string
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
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://talos:talos@localhost:5432/talos?sslmode=disable"),
		JWTSecret:      requireEnv("JWT_SECRET", "a strong random string (min 32 chars)"),
		AdminEmail:     getEnv("ADMIN_EMAIL", "admin@talos.local"),
		AdminPassword:  requireEnv("ADMIN_PASSWORD", "a strong random password"),
		CORSOrigins:    corsOrigins,
		DBMaxOpenConns: getEnvInt("DB_MAX_OPEN_CONNS", 10),
		DBMaxIdleConns: getEnvInt("DB_MAX_IDLE_CONNS", 5),
		LLMProvider:    getEnv("LLM_PROVIDER", "gemini"),
		LLMAPIKey:      getEnv("LLM_API_KEY", ""),
		LLMModel:       getEnv("LLM_MODEL", "gemini-2.5-flash"),
	}
	return cfg
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil && i > 0 {
			return i
		}
	}
	return fallback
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
