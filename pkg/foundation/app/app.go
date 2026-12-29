package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/signal"
	"slogger/pkg/foundation/logging"
	"sync"
	"syscall"
	"time"
)

var (
	instanceMu sync.Mutex
	instance   *App

	ErrShutdownTimeout = errors.New("shutdown timed out")
)

type App struct {
	logger *logging.Logger
}

func InitApp() *App {
	instanceMu.Lock()
	defer instanceMu.Unlock()

	if instance != nil {
		panic("app already initialized")
	}

	instance = &App{
		logger: logging.Init(),
	}

	return instance
}

const defaultShutdownTimeout = 10 * time.Second

func (a *App) Run(tasks ...func(context.Context) error) error {
	return a.RunWithTimeout(defaultShutdownTimeout, tasks...)
}

func (a *App) RunWithTimeout(shutdownTimeout time.Duration, tasks ...func(context.Context) error) (err error) {
	if shutdownTimeout <= 0 {
		shutdownTimeout = defaultShutdownTimeout
	}

	logger := a.logger
	if logger == nil {
		logger = logging.Init()
	}

	defer func() {
		err = errors.Join(err, logger.Close())
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	err = a.runTasks(ctx, shutdownTimeout, tasks...)

	if err != nil {
		slog.Error("Application stopped with error", "error", err)
	} else {
		slog.Info("Application stopped successfully")
	}

	return err
}

func (a *App) runTasks(
	ctx context.Context,
	shutdownTimeout time.Duration,
	tasks ...func(context.Context) error,
) error {
	if len(tasks) == 0 {
		return nil
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Tasks can still report completion after the shutdown deadline has expired.
	done := make(chan error, len(tasks))

	for _, task := range tasks {
		go func() {
			done <- task(ctx)
		}()
	}

	remaining := len(tasks)
	var result error

	select {
	case result = <-done:
		remaining--
	case <-ctx.Done():
	}

	cancel()

	deadline := time.NewTimer(shutdownTimeout)
	defer deadline.Stop()

	for remaining > 0 {
		select {
		case err := <-done:
			result = errors.Join(result, err)
			remaining--
		case <-deadline.C:
			return errors.Join(result, fmt.Errorf("%w with %d tasks remaining", ErrShutdownTimeout, remaining))
		}
	}

	return result
}

// IsOnlyShutdownTimeout reports whether err consists solely of shutdown timeout errors.
func IsOnlyShutdownTimeout(err error) bool {
	if err == nil || !errors.Is(err, ErrShutdownTimeout) {
		return false
	}

	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		for _, item := range joined.Unwrap() {
			if item != nil && !errors.Is(item, ErrShutdownTimeout) {
				return false
			}
		}
	}

	return true
}
