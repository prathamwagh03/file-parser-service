package config

import (
	"os"
)

type Config struct {
	DatabaseURL string
	RedisURL    string
	Port        string
	UploadDir   string
}

func Load() Config {
	return Config{
		DatabaseURL: valueOrDefault("DATABASE_URL", "postgres://fileparser:fileparser@localhost:5432/file_parser?sslmode=disable"),
		RedisURL:    valueOrDefault("REDIS_URL", "redis://localhost:6379/0"),
		Port:        valueOrDefault("PORT", "3000"),
		UploadDir:   valueOrDefault("UPLOAD_DIR", "uploads"),
	}
}

func valueOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
