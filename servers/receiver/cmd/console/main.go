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

	serviceConsole "slogger/internal/modules/service/infra/console"
	userConsole "slogger/internal/modules/user/infra/console"
	"slogger/internal/platform/mysql"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		slog.Error("Error loading .env file", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	root := newRootCommand(
		serviceConsole.Init(),
		userConsole.Init(),
	)

	execErr := root.ExecuteContext(ctx)
	closeErr := mysql.Get().Close()

	if closeErr != nil {
		slog.Error("failed to close MySQL connection", "error", closeErr)
	}

	if err := errors.Join(execErr, closeErr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRootCommand(
	serviceCommands *serviceConsole.Commands,
	userCommands *userConsole.Commands,
) *cobra.Command {
	root := &cobra.Command{
		Use:           "console",
		Short:         "SLogger console commands",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	serviceCommands.Register(root)
	userCommands.Register(root)

	return root
}
