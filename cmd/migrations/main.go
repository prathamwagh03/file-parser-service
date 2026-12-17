package main

import (
	"file-parser-service/internal/config"
	"file-parser-service/internal/database"
	"log/slog"
)

func main() {
	slog.Info("Loading environment config...")

	databaseUrl := config.Load().DatabaseURL
	database.RunMigrations(databaseUrl)
}
