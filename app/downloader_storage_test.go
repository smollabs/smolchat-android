package app

import (
	"context"
	"errors"
	"testing"
)

func TestDownloaderStartReservesSpaceForActiveDownloads(t *testing.T) {
	paths, err := NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	d := NewDownloader(paths, NewModelManager(paths), nil, nil)
	d.TreeURL = nil
	d.Retries = 0
	d.URLFor = func(ModelSpec, ModelFile) string { return "http://127.0.0.1:1/model" }
	d.FreeSpace = func(string) int64 { return 150 << 20 }

	_, cancel := context.WithCancel(context.Background())
	defer cancel()
	d.mu.Lock()
	d.jobs["already-running"] = &dlJob{
		cancel: cancel,
		prog: DownloadProgress{
			ModelID:    "already-running",
			Status:     DLDownloading,
			Downloaded: 10 << 20,
			Total:      100 << 20,
		},
	}
	d.mu.Unlock()

	spec := ModelSpec{
		ID:        "second-model",
		Name:      "Second model",
		Supported: true,
		Files:     []ModelFile{{Name: "weights.gguf", Size: 20 << 20}},
	}

	err = d.Start(spec)
	if !errors.Is(err, ErrInsufficientStorage) {
		t.Fatalf("Start() error = %v, want %v", err, ErrInsufficientStorage)
	}

	d.mu.Lock()
	_, started := d.jobs[spec.ID]
	d.mu.Unlock()
	if started {
		t.Fatal("download started even though active downloads reserve the available space")
	}
}
