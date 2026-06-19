package env

import (
	"os"
	"strconv"
	"strings"
	"time"
)

func FirstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func DefaultString(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func GetList(key, separator string) []string {
	raw := os.Getenv(key)
	if raw == "" {
		return nil
	}
	var result []string
	for _, item := range strings.Split(raw, separator) {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func GetListDefault(key, separator string, fallback []string) []string {
	if v := GetList(key, separator); v != nil {
		return v
	}
	return fallback
}

func DefaultInt(key string, defaultVal int) int {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return defaultVal
	}
	return i
}

func DefaultBool(key string, defaultVal bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return defaultVal
	}
	return b
}

func DefaultDuration(key string, defaultVal time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return defaultVal
	}
	return d
}

func RequireEnv(key, hint string) string {
	if v := os.Getenv(key); v != "" && v != key {
		return v
	}
	panic("FATAL: " + key + " must be set (e.g., " + hint + ")")
}
