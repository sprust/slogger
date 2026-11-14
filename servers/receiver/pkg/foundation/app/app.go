package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/signal"
	"slogger/pkg/foundation/logging"
	"syscall"
	"time"

	"slogger/pkg/contracts"
)

var instance *App

type App struct {
	modules contracts.Modules
}

func InitApp(modules contracts.Modules) *App {
	if instance != nil {
		panic("app already initialized")
	}

	instance = &App{
		modules: modules,
	}

	return instance
}

func (a *App) Run(tasks ...func(context.Context) error) (err error) {
	logger := logging.Init()

	defer func() {
		err = errors.Join(err, logger.Close())
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	err = a.runTasks(ctx, 10*time.Second, tasks...)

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
			return errors.Join(result, fmt.Errorf("shutdown timed out with %d tasks remaining", remaining))
		}
	}

	return result
}
