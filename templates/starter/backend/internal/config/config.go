package config

import (
	"log"
	"os"
)

type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
}

func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/{{PROJECT_NAME}}?sslmode=disable"),
		JWTSecret:   requireEnv("JWT_SECRET", "a-random-64-char-string"),
	}
}

func requireEnv(key, hint string) string {
	if v := os.Getenv(key); v != "" && v != key {
		return v
	}
	log.Fatalf("FATAL: %s must be set (e.g., %s)", key, hint)
	return ""
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
