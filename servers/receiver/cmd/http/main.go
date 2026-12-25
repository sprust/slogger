package main

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"

	"slogger/internal/config"
	authHttp "slogger/internal/modules/auth/infra/http"
	serviceHttp "slogger/internal/modules/service/infra/http"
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

	router := newRouter(authHttp.Init(), serviceHttp.Init())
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

func newRouter(authMiddleware *authHttp.Middleware, serviceHandler *serviceHttp.Handler) chi.Router {
	router := chi.NewRouter()
	router.Use(httpserver.Recoverer)
	router.Use(httpserver.AccessLog)
	router.Use(httpserver.CORS)

	router.Route("/admin-api", func(r chi.Router) {
		r.Use(authMiddleware.Handle)
		serviceHandler.Mount(r)
	})

	return router
}
