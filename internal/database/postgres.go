package database

import (
	"context"
	"encoding/json"
	"errors"
	"file-parser-service/internal/model"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	conn *pgxpool.Pool
}

func NewPostgres(conn *pgxpool.Pool) *Postgres {
	return &Postgres{conn: conn}
}

func (p *Postgres) CreateFile(ctx context.Context, id, fileName string) (model.File, error) {
	var file model.File
	err := p.conn.QueryRow(ctx, `
		INSERT INTO files (id, file_name) VALUES ($1, $2)
		RETURNING id, file_name, processing_status, progress, created_at, updated_at, deleted_at`,
		id, fileName,
	).Scan(&file.ID, &file.FileName, &file.ProcessingStatus, &file.Progress, &file.CreatedAt, &file.UpdatedAt, &file.DeletedAt)
	if err != nil {
		return model.File{}, fmt.Errorf("create file record: %w", err)
	}
	return file, nil
}

func (p *Postgres) GetFile(ctx context.Context, id string) (model.File, error) {
	var file model.File
	err := p.conn.QueryRow(ctx, `
		SELECT id, file_name, processing_status, progress, created_at, updated_at, deleted_at
		FROM files WHERE id = $1 AND deleted_at IS NULL`, id,
	).Scan(&file.ID, &file.FileName, &file.ProcessingStatus, &file.Progress, &file.CreatedAt, &file.UpdatedAt, &file.DeletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.File{}, model.ErrNotFound
	}
	if err != nil {
		return model.File{}, fmt.Errorf("get file record: %w", err)
	}
	return file, nil
}

func (p *Postgres) ListFiles(ctx context.Context) ([]model.File, error) {
	rows, err := p.conn.Query(ctx, `
		SELECT id, file_name, processing_status, progress, created_at, updated_at, deleted_at
		FROM files WHERE deleted_at IS NULL ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list file records: %w", err)
	}
	defer rows.Close()

	files := make([]model.File, 0)
	for rows.Next() {
		var file model.File
		if err := rows.Scan(&file.ID, &file.FileName, &file.ProcessingStatus, &file.Progress, &file.CreatedAt, &file.UpdatedAt, &file.DeletedAt); err != nil {
			return nil, fmt.Errorf("scan file record: %w", err)
		}
		files = append(files, file)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate file records: %w", err)
	}
	return files, nil
}

func (p *Postgres) ListFileData(ctx context.Context, fileID string, limit, offset int) ([]model.FileData, error) {
	rows, err := p.conn.Query(ctx, `
		SELECT id, file_id, file_data, created_at, updated_at, deleted_at
		FROM file_data
		WHERE file_id = $1 AND deleted_at IS NULL
		ORDER BY created_at, id
		LIMIT $2 OFFSET $3`, fileID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list processed file rows: %w", err)
	}
	defer rows.Close()

	data := make([]model.FileData, 0)
	for rows.Next() {
		var item model.FileData
		var raw []byte
		if err := rows.Scan(&item.ID, &item.FileID, &raw, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt); err != nil {
			return nil, fmt.Errorf("scan processed file row: %w", err)
		}
		item.Data = json.RawMessage(raw)
		data = append(data, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate processed file rows: %w", err)
	}
	return data, nil
}

func (p *Postgres) StartProcessing(ctx context.Context, id string) (bool, error) {
	tx, err := p.conn.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("begin file processing: %w", err)
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		UPDATE files SET processing_status = 'IN_PROGRESS', progress = 0, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return false, fmt.Errorf("mark file in progress: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	if _, err := tx.Exec(ctx, "DELETE FROM file_data WHERE file_id = $1", id); err != nil {
		return false, fmt.Errorf("clear previous file rows: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("commit file processing start: %w", err)
	}
	return true, nil
}

func (p *Postgres) SaveBatch(ctx context.Context, fileID string, batch []json.RawMessage, progress int) error {
	tx, err := p.conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin processed rows batch: %w", err)
	}
	defer tx.Rollback(ctx)

	for _, row := range batch {
		if _, err := tx.Exec(ctx, "INSERT INTO file_data (file_id, file_data) VALUES ($1, $2)", fileID, []byte(row)); err != nil {
			return fmt.Errorf("insert processed row: %w", err)
		}
	}
	if _, err := tx.Exec(ctx, "UPDATE files SET progress = $2, updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL", fileID, progress); err != nil {
		return fmt.Errorf("update file progress: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit processed rows batch: %w", err)
	}
	return nil
}

func (p *Postgres) MarkFailed(ctx context.Context, id string) error {
	_, err := p.conn.Exec(ctx, `
		UPDATE files SET processing_status = 'FAILED', updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("mark file failed: %w", err)
	}
	return nil
}

func (p *Postgres) CompleteProcessing(ctx context.Context, id string) error {
	_, err := p.conn.Exec(ctx, `
		UPDATE files SET processing_status = 'COMPLETED', progress = 100, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("mark file completed: %w", err)
	}
	return nil
}

var _ interface {
	CreateFile(context.Context, string, string) (model.File, error)
	GetFile(context.Context, string) (model.File, error)
	ListFiles(context.Context) ([]model.File, error)
	ListFileData(context.Context, string, int, int) ([]model.FileData, error)
	StartProcessing(context.Context, string) (bool, error)
	SaveBatch(context.Context, string, []json.RawMessage, int) error
	MarkFailed(context.Context, string) error
	CompleteProcessing(context.Context, string) error
} = (*Postgres)(nil)
