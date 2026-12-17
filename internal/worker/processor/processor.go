package processor

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"file-parser-service/internal/model"

	"github.com/google/uuid"
)

const batchSize = 100

type Repository interface {
	GetFile(context.Context, string) (model.File, error)
	StartProcessing(context.Context, string) (bool, error)
	SaveBatch(context.Context, string, []json.RawMessage, int) error
	MarkFailed(context.Context, string) error
	CompleteProcessing(context.Context, string) error
}

type Processor struct {
	repository Repository
	uploadDir  string
}

func NewProcessor(repository Repository, uploadDir string) *Processor {
	return &Processor{repository: repository, uploadDir: uploadDir}
}

func (p *Processor) Process(ctx context.Context, fileID string) error {
	id, err := uuid.Parse(fileID)
	if err != nil || id.Version() != 4 {
		return fmt.Errorf("invalid file id in queue task")
	}

	file, err := p.repository.GetFile(ctx, fileID)
	if errors.Is(err, model.ErrNotFound) {
		slog.WarnContext(ctx, "queued file record no longer exists", "file_id", fileID)
		return nil
	}
	if err != nil {
		return fmt.Errorf("load queued file: %w", err)
	}
	if !strings.EqualFold(filepath.Ext(file.FileName), ".csv") {
		return p.fail(ctx, fileID, fmt.Errorf("stored file extension is not CSV"))
	}
	started, err := p.repository.StartProcessing(ctx, fileID)
	if err != nil {
		return p.fail(ctx, fileID, err)
	}
	if !started {
		slog.WarnContext(ctx, "file record deleted before processing", "file_id", fileID)
		return nil
	}

	path := filepath.Join(p.uploadDir, fileID+".csv")
	handle, err := os.Open(path)
	if err != nil {
		return p.fail(ctx, fileID, fmt.Errorf("open uploaded CSV: %w", err))
	}
	defer handle.Close()

	reader := csv.NewReader(handle)
	header, totalRows, err := inspectCSV(reader)
	if err != nil {
		return p.fail(ctx, fileID, err)
	}
	if _, err := handle.Seek(0, io.SeekStart); err != nil {
		return p.fail(ctx, fileID, fmt.Errorf("rewind uploaded CSV: %w", err))
	}
	reader = csv.NewReader(handle)
	reader.LazyQuotes = true
	reader.FieldsPerRecord = len(header)
	if _, err := reader.Read(); err != nil {
		return p.fail(ctx, fileID, fmt.Errorf("read CSV header: %w", err))
	}

	batch := make([]json.RawMessage, 0, batchSize)
	var processed int64
	for {
		record, err := reader.Read()
		slog.Info("Record details", "record", record, "error", err)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return p.fail(ctx, fileID, fmt.Errorf("read CSV row %d: %w", processed+2, err))
		}

		row := make(map[string]string, len(header))
		for i, name := range header {
			if !utf8.ValidString(record[i]) {
				return p.fail(ctx, fileID, fmt.Errorf("CSV row %d contains invalid UTF-8", processed+2))
			}
			row[name] = record[i]
		}
		encoded, err := json.Marshal(row)
		if err != nil {
			return p.fail(ctx, fileID, fmt.Errorf("encode CSV row %d: %w", processed+2, err))
		}
		batch = append(batch, encoded)
		processed++

		if len(batch) == batchSize {
			if err := p.saveBatch(ctx, fileID, batch, processed, totalRows); err != nil {
				return p.fail(ctx, fileID, err)
			}
			batch = batch[:0]
		}
	}
	if len(batch) > 0 {
		if err := p.saveBatch(ctx, fileID, batch, processed, totalRows); err != nil {
			return p.fail(ctx, fileID, err)
		}
	}
	if processed == 0 {
		if err := p.repository.SaveBatch(ctx, fileID, nil, 100); err != nil {
			return p.fail(ctx, fileID, err)
		}
	}
	if err := p.repository.CompleteProcessing(ctx, fileID); err != nil {
		return p.fail(ctx, fileID, err)
	}
	slog.InfoContext(ctx, "file processing completed", "file_id", fileID, "processed_rows", processed)
	return nil
}

func (p *Processor) saveBatch(ctx context.Context, fileID string, batch []json.RawMessage, processed, total int64) error {
	progress := int(processed * 100 / total)
	if progress > 100 {
		progress = 100
	}
	if err := p.repository.SaveBatch(ctx, fileID, batch, progress); err != nil {
		return fmt.Errorf("save processed rows: %w", err)
	}
	slog.InfoContext(ctx, "file processing progress", "file_id", fileID, "processed_rows", processed, "total_rows", total, "progress", progress)
	return nil
}

func (p *Processor) fail(ctx context.Context, fileID string, cause error) error {
	if err := p.repository.MarkFailed(ctx, fileID); err != nil {
		slog.ErrorContext(ctx, "mark file as failed", "file_id", fileID, "error", err, "cause", cause)
	}
	slog.ErrorContext(ctx, "file processing failed", "file_id", fileID, "error", cause)
	return cause
}

func inspectCSV(reader *csv.Reader) ([]string, int64, error) {
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil {
		return nil, 0, fmt.Errorf("read CSV header: %w", err)
	}
	if len(header) == 0 {
		return nil, 0, fmt.Errorf("CSV header is empty")
	}
	for i := range header {
		if !utf8.ValidString(header[i]) {
			return nil, 0, fmt.Errorf("CSV header contains invalid UTF-8")
		}
		header[i] = strings.TrimSpace(strings.TrimPrefix(header[i], "\ufeff"))
		if header[i] == "" {
			return nil, 0, fmt.Errorf("CSV header contains an empty column name")
		}
		for j := 0; j < i; j++ {
			if header[i] == header[j] {
				return nil, 0, fmt.Errorf("CSV header contains duplicate column %q", header[i])
			}
		}
	}

	reader.FieldsPerRecord = len(header)
	var rows int64
	for {
		_, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return header, rows, nil
		}
		if err != nil {
			slog.Warn("Invalid field value found", "error", err.Error())
		}
		rows++
	}
}
