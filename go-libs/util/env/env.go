package env

import (
	"os"
	"strings"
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

func RequireEnv(key, hint string) string {
	if v := os.Getenv(key); v != "" && v != key {
		return v
	}
	panic("FATAL: " + key + " must be set (e.g., " + hint + ")")
}
