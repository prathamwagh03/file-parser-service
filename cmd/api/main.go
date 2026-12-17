package main

import (
	"context"
	"log"
	"log/slog"
	"os"

	"file-parser-service/api/routes"
	"file-parser-service/internal/config"
	"file-parser-service/internal/database"
	"file-parser-service/internal/queue"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config.Load()
	ctx := context.Background()
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	queueClient, err := queue.NewAsynqClient(cfg.RedisURL)
	if err != nil {
		log.Fatal(err)
	}

	slog.Info("Connected to Redis", "url", cfg.RedisURL)
	defer queueClient.Close()

	server := routes.InitRoutes(database.NewPostgres(db), queueClient, cfg.UploadDir)
	slog.Info("Starting server", "port", cfg.Port)
	if err := server.Run(":" + cfg.Port); err != nil {
		slog.Error("Failed to start server", "error", err)
	}
}
