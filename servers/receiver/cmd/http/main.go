package main

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"

	"slogger/internal/config"
	"slogger/internal/modules/auth"
	"slogger/internal/modules/service"
	"slogger/internal/platform/mysql"
	"slogger/pkg/foundation/app"
	"slogger/pkg/foundation/httpserver"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		slog.Error("Error loading .env file", "error", err)
		os.Exit(1)
	}

	application := app.InitApp()

	router := newRouter(auth.Init(), service.Get())
	server := httpserver.New(":"+config.Get().Http().Port(), router)

	runErr := application.Run(
		func(ctx context.Context) error {
			return server.Run(ctx)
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

func newRouter(authModule *auth.Auth, serviceModule *service.Service) chi.Router {
	router := chi.NewRouter()
	router.Use(httpserver.Recoverer)
	router.Use(httpserver.AccessLog)

	router.Route("/admin-api", func(r chi.Router) {
		r.Use(authModule.Middleware)
		serviceModule.MountAdminRoutes(r)
	})

	return router
}
