package logging

import (
	"fmt"
	"log/slog"
	"os"

	"slogger/pkg/foundation/logging/handlers"
)

// DailyLogger writes structured log records to a dedicated daily-rotated YYYY-MM-DD.log file
// with automatic retention cleanup.
type DailyLogger struct {
	handler *handlers.FileHandler
	logger  *slog.Logger
}

func NewDailyFileLogger(logDir string, keepDays int) (*DailyLogger, error) {
	if logDir == "" {
		return nil, fmt.Errorf("log directory is required")
	}

	if keepDays < 0 {
		keepDays = 0
	}

	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory [%s]: %w", logDir, err)
	}

	fileHandler, err := handlers.NewFileHandler(logDir, keepDays)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize daily log handler [%s]: %w", logDir, err)
	}

	return &DailyLogger{
		handler: fileHandler,
		logger:  slog.New(fileHandler),
	}, nil
}

func (l *DailyLogger) Logger() *slog.Logger {
	if l == nil {
		return slog.Default()
	}

	return l.logger
}

func (l *DailyLogger) Close() error {
	if l == nil || l.handler == nil {
		return nil
	}

	return l.handler.Close()
}
