package model

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("file not found")

type File struct {
	ID               string     `json:"id"`
	FileName         string     `json:"file_name"`
	ProcessingStatus string     `json:"processing_status"`
	Progress         int        `json:"progress"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	DeletedAt        *time.Time `json:"deleted_at"`
}
