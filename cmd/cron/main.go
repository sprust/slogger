package main

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/joho/godotenv"

	userCron "slogger/internal/modules/user/infra/cron"
	"slogger/internal/platform/mysql"
	"slogger/pkg/foundation/app"
	"slogger/pkg/foundation/cron"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		slog.Error("Error loading .env file", "error", err)
		os.Exit(1)
	}

	application := app.InitApp()

	scheduler, err := newScheduler(
		userCron.Init(),
	)
	if err != nil {
		slog.Error("Failed to register cron schedules", "error", err)
		os.Exit(1)
	}

	runErr := application.Run(
		func(ctx context.Context) error {
			return scheduler.Run(ctx)
		},
	)

	closeErr := mysql.Get().Close()
	if closeErr != nil {
		slog.Error("failed to close MySQL connection", "error", closeErr)
	}

	if err := errors.Join(runErr, closeErr); err != nil {
		os.Exit(1)
	}
}

func newScheduler(modules ...cron.Module) (*cron.Scheduler, error) {
	scheduler := cron.New()

	if err := scheduler.Register(modules...); err != nil {
		return nil, err
	}

	return scheduler, nil
}
