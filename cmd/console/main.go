package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"

	commonConsole "slogger/internal/modules/common/infra/console"
	serviceConsole "slogger/internal/modules/service/infra/console"
	userConsole "slogger/internal/modules/user/infra/console"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/rabbitmq"
	"slogger/pkg/foundation/console"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		slog.Error("Error loading .env file", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	root := newRootCommand(
		commonConsole.Init(),
		serviceConsole.Init(),
		userConsole.Init(),
	)

	execErr := root.ExecuteContext(ctx)
	mysqlCloseErr := mysql.Get().Close()
	if mysqlCloseErr != nil {
		slog.Error("failed to close MySQL connection", "error", mysqlCloseErr)
	}

	rmqCloseErr := rabbitmq.Get().Close()
	if rmqCloseErr != nil {
		slog.Error("failed to close RabbitMQ connection", "error", rmqCloseErr)
	}

	if err := errors.Join(execErr, mysqlCloseErr, rmqCloseErr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRootCommand(modules ...console.Module) *cobra.Command {
	root := &cobra.Command{
		Use:           "console",
		Short:         "SLogger console commands",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	console.RegisterModules(root, modules...)

	return root
}
