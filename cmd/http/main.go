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
	commonHttp "slogger/internal/modules/common/infra/http"
	mcpHttp "slogger/internal/modules/mcp/infra/http"
	serviceHttp "slogger/internal/modules/service/infra/http"
	settingHttp "slogger/internal/modules/setting/infra/http"
	toolsHttp "slogger/internal/modules/tools/infra/http"
	userHttp "slogger/internal/modules/user/infra/http"
	"slogger/internal/platform/mysql"
	"slogger/pkg/foundation/app"
	"slogger/pkg/foundation/httpserver"
	"slogger/pkg/foundation/httpserver/router"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		slog.Error("Error loading .env file", "error", err)
		os.Exit(1)
	}

	application := app.InitApp()

	httpRouter := newRouter(
		authHttp.Init(),
		mcpHttp.Init(),
		serviceHttp.Init(),
		settingHttp.Init(),
		toolsHttp.Init(),
		userHttp.Init(),
	)
	server := httpserver.New(":"+config.Get().Http().Port(), httpRouter)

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

func newRouter(
	authHandler *authHttp.Handler,
	modules ...router.Module,
) chi.Router {
	httpserver.SetGlobalErrorMappers(commonHttp.MapError)

	r := chi.NewRouter()
	r.Use(httpserver.Recoverer)
	r.Use(httpserver.AccessLog)
	r.Use(httpserver.CORS)
	r.NotFound(commonHttp.NotFoundHandler)
	r.MethodNotAllowed(commonHttp.MethodNotAllowedHandler)

	r.Route("/admin-api", func(r chi.Router) {
		authHandler.MountPublic(r)

		r.Group(func(r chi.Router) {
			r.Use(authHandler.Middleware)
			authHandler.MountProtected(r)
			router.MountModules(r, modules...)
		})
	})

	return r
}
