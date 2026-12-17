package processor

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"file-parser-service/internal/model"
)

type testRepository struct {
	file      model.File
	started   bool
	batches   [][]json.RawMessage
	progress  []int
	failed    bool
	completed bool
}

func (r *testRepository) GetFile(context.Context, string) (model.File, error) {
	return r.file, nil
}

func (r *testRepository) StartProcessing(context.Context, string) (bool, error) {
	r.started = true
	return true, nil
}

func (r *testRepository) SaveBatch(_ context.Context, _ string, rows []json.RawMessage, progress int) error {
	batch := append([]json.RawMessage(nil), rows...)
	r.batches = append(r.batches, batch)
	r.progress = append(r.progress, progress)
	return nil
}

func (r *testRepository) MarkFailed(context.Context, string) error {
	r.failed = true
	return nil
}

func (r *testRepository) CompleteProcessing(context.Context, string) error {
	r.completed = true
	return nil
}

func TestProcessCSVStoresRowsInHundredRowBatches(t *testing.T) {
	const fileID = "7fef24bc-5fbd-4ea6-9c00-4675c347d77d"
	dir := t.TempDir()
	path := filepath.Join(dir, fileID+".csv")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString("name,age\n"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 205; i++ {
		if _, err := file.WriteString("Ada,36\n"); err != nil {
			t.Fatal(err)
		}
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	repository := &testRepository{file: model.File{ID: fileID, FileName: "people.csv"}}
	processor := NewProcessor(repository, dir)
	if err := processor.Process(context.Background(), fileID); err != nil {
		t.Fatal(err)
	}

	if !repository.started || repository.failed || !repository.completed {
		t.Fatalf("expected successful processing; started=%t failed=%t completed=%t", repository.started, repository.failed, repository.completed)
	}
	if len(repository.batches) != 3 || len(repository.batches[0]) != 100 || len(repository.batches[1]) != 100 || len(repository.batches[2]) != 5 {
		t.Fatalf("expected batch sizes [100 100 5], got %v", batchLengths(repository.batches))
	}
	if len(repository.progress) != 3 || repository.progress[2] != 100 {
		t.Fatalf("expected progress to finish at 100, got %v", repository.progress)
	}
	var row map[string]string
	if err := json.Unmarshal(repository.batches[0][0], &row); err != nil {
		t.Fatal(err)
	}
	if row["name"] != "Ada" || row["age"] != "36" {
		t.Fatalf("unexpected stored row: %#v", row)
	}
}

func batchLengths(batches [][]json.RawMessage) []int {
	lengths := make([]int, len(batches))
	for i, batch := range batches {
		lengths[i] = len(batch)
	}
	return lengths
}
