package handlers

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"slogger/pkg/foundation/errs"
	"strings"
	"sync"
	"time"
)

type FileHandler struct {
	logFile            *os.File
	logDirPath         string
	logKeepDays        int
	initFileMutex      sync.Mutex
	currentLogFileName string
	closed             bool
	stopCleanup        chan struct{}
	stopOnce           sync.Once
	cleanupDone        chan struct{}
}

func NewFileHandler(logDirPath string, logKeepDays int) (*FileHandler, error) {
	if logKeepDays < 0 {
		logKeepDays = 0
	}

	h := &FileHandler{
		logDirPath:  filepath.Clean(logDirPath),
		logKeepDays: logKeepDays,
		stopCleanup: make(chan struct{}),
		cleanupDone: make(chan struct{}),
	}

	h.initFileMutex.Lock()
	err := h.ensureFileLocked()
	h.initFileMutex.Unlock()

	if err != nil {
		close(h.cleanupDone)
		return nil, err
	}

	h.deleteOldFiles()

	return h, nil
}

func (h *FileHandler) Handle(_ context.Context, r slog.Record) error {
	msg := makeMessageByRecord(r) + "\n"

	h.initFileMutex.Lock()
	defer h.initFileMutex.Unlock()

	if h.closed {
		return nil
	}

	if err := h.ensureFileLocked(); err != nil {
		return errs.Err(err)
	}

	_, err := h.logFile.WriteString(msg)

	return errs.Err(err)
}

func (h *FileHandler) Enabled(_ context.Context, _ slog.Level) bool {
	return true
}

func (h *FileHandler) WithAttrs(_ []slog.Attr) slog.Handler {
	return h
}

func (h *FileHandler) WithGroup(_ string) slog.Handler {
	return h
}

func (h *FileHandler) Close() error {
	slog.Warn("Closing log file")

	h.stopOnce.Do(func() {
		close(h.stopCleanup)
	})

	<-h.cleanupDone

	h.initFileMutex.Lock()
	defer h.initFileMutex.Unlock()

	h.closed = true
	h.currentLogFileName = ""

	if h.logFile != nil {
		err := h.logFile.Close()
		h.logFile = nil

		return errs.Err(err)
	}

	return nil
}

func (h *FileHandler) ensureFileLocked() error {
	actualLogFileName := h.makeLogFileName(time.Now())

	if h.logFile != nil && actualLogFileName == h.currentLogFileName {
		return nil
	}

	filePath := filepath.Join(h.logDirPath, actualLogFileName)

	dir := filepath.Dir(filePath)

	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return errs.Err(err)
	}

	logFile, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)

	if err != nil {
		return errs.Err(err)
	}

	if h.logFile != nil {
		_ = h.logFile.Close()
	}

	h.logFile = logFile
	h.currentLogFileName = actualLogFileName

	return nil
}

func (h *FileHandler) deleteOldFiles() {
	go func() {
		defer close(h.cleanupDone)

		for {
			wait := h.cleanupOnce()

			timer := time.NewTimer(wait)

			select {
			case <-h.stopCleanup:
				timer.Stop()

				return
			case <-timer.C:
			}
		}
	}()
}

func (h *FileHandler) cleanupOnce() time.Duration {
	var currentLogFilePaths []string

	filesInLogDir, err := os.ReadDir(h.logDirPath)

	if err != nil {
		slog.Error("Failed to read log directory: " + err.Error())

		return 1 * time.Minute
	}

	for _, file := range filesInLogDir {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".log") {
			currentLogFilePaths = append(currentLogFilePaths, filepath.Join(h.logDirPath, file.Name()))
		}
	}

	keepDays := h.logKeepDays + 1

	var expectedFilePaths []string

	for i := 0; i < keepDays; i++ {
		expectedFilePaths = append(
			expectedFilePaths,
			filepath.Join(
				h.logDirPath,
				h.makeLogFileName(time.Now().AddDate(0, 0, -i)),
			),
		)
	}

	for _, currentLogFilePath := range currentLogFilePaths {
		if slices.Index(expectedFilePaths, currentLogFilePath) != -1 {
			continue
		}

		err = os.Remove(currentLogFilePath)

		if err != nil {
			slog.Error("Failed to remove old log file: " + currentLogFilePath + ": " + err.Error())
		} else {
			slog.Warn("Removed old log file: " + currentLogFilePath)
		}
	}

	return 1 * time.Hour
}

func (h *FileHandler) makeLogFileName(t time.Time) string {
	return t.Format("2006-01-02") + ".log"
}
