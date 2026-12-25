package auth

import (
	"context"
	"net/http"

	authHttp "slogger/internal/modules/auth/internal/infrastructure/http"
	"slogger/internal/modules/user"
	userEntities "slogger/internal/modules/user/entities"
	"slogger/internal/platform/mysql"
)

type Auth struct {
	middleware *authHttp.Middleware
}

func Init() *Auth {
	return &Auth{
		middleware: authHttp.NewMiddleware(user.Init()),
	}
}

func NewWithConnection(conn *mysql.Connection) *Auth {
	return &Auth{
		middleware: authHttp.NewMiddleware(user.NewWithConnection(conn)),
	}
}

func (a *Auth) Middleware(next http.Handler) http.Handler {
	return a.middleware.Handle(next)
}

func UserFromContext(ctx context.Context) *userEntities.User {
	return authHttp.UserFromContext(ctx)
}
