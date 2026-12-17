package model

import (
	"encoding/json"
	"time"
)

type FileData struct {
	ID        string          `json:"id"`
	FileID    string          `json:"file_id"`
	Data      json.RawMessage `json:"file_data"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	DeletedAt *time.Time      `json:"deleted_at"`
}
