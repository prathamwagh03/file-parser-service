package task_handlers

import (
	"context"
	"encoding/json"
	"file-parser-service/internal/worker/processor"
	"fmt"
	"log/slog"

	"github.com/hibiken/asynq"
)

type taskPayload struct {
	FileID string `json:"fileId"`
}

func FileParserTaskProcessHandler(processor *processor.Processor) asynq.HandlerFunc {
	return func(ctx context.Context, task *asynq.Task) error {
		var payload taskPayload
		if err := json.Unmarshal(task.Payload(), &payload); err != nil {
			slog.ErrorContext(ctx, "decode file processing task", "error", err)
			return fmt.Errorf("decode file processing task: %w", err)
		}
		slog.InfoContext(ctx, "file processing task received", "file_id", payload.FileID)
		return processor.Process(ctx, payload.FileID)
	}
}
