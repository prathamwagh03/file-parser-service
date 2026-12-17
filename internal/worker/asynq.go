package worker

import (
	"context"
	"fmt"
	"log/slog"

	"file-parser-service/internal/queue"
	task_handlers "file-parser-service/internal/worker/handlers"
	"file-parser-service/internal/worker/processor"

	"github.com/hibiken/asynq"
)

func Run(ctx context.Context, redisURL string, processor *processor.Processor) error {
	redisOptions, err := asynq.ParseRedisURI(redisURL)
	if err != nil {
		return fmt.Errorf("parse Redis URL: %w", err)
	}
	server := asynq.NewServer(
		redisOptions,
		asynq.Config{Concurrency: 5, Queues: map[string]int{queue.QueueName: 1}},
	)
	mux := asynq.NewServeMux()
	mux.HandleFunc(queue.TaskType, task_handlers.FileParserTaskProcessHandler(processor))

	slog.Info("starting file parser worker", "queue", queue.QueueName)
	if err := server.Run(mux); err != nil {
		return fmt.Errorf("run asynq worker: %w", err)
	}
	return nil
}
