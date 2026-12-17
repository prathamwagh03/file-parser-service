package main

import (
	"context"
	"log"
	"log/slog"
	"os"

	"file-parser-service/internal/config"
	"file-parser-service/internal/database"
	"file-parser-service/internal/worker"
	"file-parser-service/internal/worker/processor"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	cfg := config.Load()
	ctx := context.Background()

	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	processor := processor.NewProcessor(database.NewPostgres(db), cfg.UploadDir)
	if err := worker.Run(ctx, cfg.RedisURL, processor); err != nil {
		log.Fatal(err)
	}
}
