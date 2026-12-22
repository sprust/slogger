package handlers

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMakeMessageByRecordIncludesAttrs(t *testing.T) {
	record := slog.NewRecord(time.Date(2026, 9, 7, 10, 0, 0, 0, time.UTC), slog.LevelError, "Application stopped with error", 0)
	record.AddAttrs(
		slog.Any("error", errors.New("boom")),
		slog.Int("watcher", 42),
	)

	got := makeMessageByRecord(record)

	if !strings.Contains(got, "Application stopped with error") ||
		!strings.Contains(got, "error=boom") ||
		!strings.Contains(got, "watcher=42") {
		t.Fatalf("structured attributes were dropped: %q", got)
	}
}

func TestFileHandlerSupportsAbsolutePathAndConcurrentClose(t *testing.T) {
	dir := t.TempDir()
	handler, err := NewFileHandler(dir, 1)
	if err != nil {
		t.Fatalf("NewFileHandler(%q) failed: %v", dir, err)
	}

	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 10 {
				record := slog.NewRecord(time.Now(), slog.LevelInfo, "hello", 0)
				_ = handler.Handle(context.Background(), record)
			}
		}()
	}

	wg.Wait()

	if err := handler.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Writing after Close must not fail or panic.
	if err := handler.Handle(context.Background(), slog.NewRecord(time.Now(), slog.LevelInfo, "after", 0)); err != nil {
		t.Fatalf("Handle after Close returned error: %v", err)
	}

	entries, err := os.ReadDir(filepath.Clean(dir))
	if err != nil || len(entries) == 0 {
		t.Fatalf("expected log file in %q, got entries=%v err=%v", dir, entries, err)
	}
}
