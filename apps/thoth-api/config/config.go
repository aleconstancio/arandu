package config

import "os"

type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	AdminEmail     string
	AdminPassword  string
	CORSOrigins    []string
}

func Load() *Config {
	cfg := &Config{
		Port:          getEnv("PORT", "8080"),
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://thoth:thoth@localhost:5432/thoth?sslmode=disable"),
		JWTSecret:     getEnv("JWT_SECRET", "change-me-in-production"),
		AdminEmail:    getEnv("ADMIN_EMAIL", "admin@thoth.local"),
		AdminPassword: getEnv("ADMIN_PASSWORD", "changeme"),
	}
	return cfg
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
