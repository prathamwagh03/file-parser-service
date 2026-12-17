package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/hibiken/asynq"
)

const (
	QueueName = "file-parser-queue"
	TaskType  = "file-parser:process"
)

type AsynqClient struct {
	client *asynq.Client
}

type fileTaskPayload struct {
	FileID string `json:"fileId"`
}

func NewAsynqClient(redisURL string) (*AsynqClient, error) {
	redisOptions, err := asynq.ParseRedisURI(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse Redis URL: %w", err)
	}
	return &AsynqClient{client: asynq.NewClient(redisOptions)}, nil
}

func (c *AsynqClient) EnqueueFile(ctx context.Context, fileID string) error {
	payload, err := json.Marshal(fileTaskPayload{FileID: fileID})
	if err != nil {
		return fmt.Errorf("encode file processing task: %w", err)
	}
	task := asynq.NewTask(TaskType, payload)
	if _, err := c.client.EnqueueContext(ctx, task, asynq.Queue(QueueName)); err != nil {
		return fmt.Errorf("enqueue file processing task: %w", err)
	}
	slog.InfoContext(ctx, "file processing queued", "file_id", fileID, "queue", QueueName)
	return nil
}

func (c *AsynqClient) Close() error {
	return c.client.Close()
}
