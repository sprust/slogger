package authHttp

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	userEntities "slogger/internal/modules/user/entities"
	"slogger/pkg/foundation/httpserver"
)

type userContextKey struct{}
type tokenContextKey struct{}

type UserAuthenticator interface {
	FindByToken(ctx context.Context, token string) (*userEntities.User, error)
	TouchToken(ctx context.Context, token string) (bool, error)
}

type Middleware struct {
	authenticator UserAuthenticator
}

func NewMiddleware(authenticator UserAuthenticator) *Middleware {
	return &Middleware{
		authenticator: authenticator,
	}
}

func (m *Middleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := bearerToken(r)

		if token == "" {
			httpserver.WriteError(w, http.StatusUnauthorized, "Unauthenticated.")

			return
		}

		loggedUser, err := m.authenticator.FindByToken(r.Context(), token)

		if err != nil {
			slog.Error("failed to authenticate bearer token", "error", err)
			httpserver.WriteError(w, http.StatusInternalServerError, "Server Error")

			return
		}

		if loggedUser == nil {
			httpserver.WriteError(w, http.StatusUnauthorized, "Unauthenticated.")

			return
		}

		ctx := context.WithValue(r.Context(), userContextKey{}, loggedUser)
		ctx = context.WithValue(ctx, tokenContextKey{}, token)

		next.ServeHTTP(w, r.WithContext(ctx))

		// Renew session expiry after response, mirroring AuthMiddleware::terminate.
		touchCtx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 2*time.Second)
		defer cancel()

		if _, err := m.authenticator.TouchToken(touchCtx, token); err != nil {
			slog.Error("failed to touch user token", "error", err)
		}
	})
}

func UserFromContext(ctx context.Context) *userEntities.User {
	loggedUser, _ := ctx.Value(userContextKey{}).(*userEntities.User)

	return loggedUser
}

func TokenFromContext(ctx context.Context) string {
	token, _ := ctx.Value(tokenContextKey{}).(string)

	return token
}

func bearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")

	if header == "" {
		return ""
	}

	prefix, token, ok := strings.Cut(header, " ")

	if !ok || !strings.EqualFold(prefix, "Bearer") {
		return ""
	}

	return strings.TrimSpace(token)
}
