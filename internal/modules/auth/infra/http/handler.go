package authHttp

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"slogger/internal/modules/auth/internal/domain/usecases/loginByAdminUseCase"
	"slogger/internal/modules/auth/internal/domain/usecases/logoutByAdminUseCase"
	"slogger/internal/modules/auth/internal/domain/usecases/meByAdminUseCase"
	"slogger/internal/modules/auth/internal/parameters"
	"slogger/pkg/foundation/httpserver"
	"slogger/pkg/foundation/httpserver/router"
)

type Handler struct {
	middleware           *Middleware
	loginByAdminUseCase  *loginByAdminUseCase.UseCase
	logoutByAdminUseCase *logoutByAdminUseCase.UseCase
	meByAdminUseCase     *meByAdminUseCase.UseCase
}

func NewHandler(
	middleware *Middleware,
	login *loginByAdminUseCase.UseCase,
	logout *logoutByAdminUseCase.UseCase,
	me *meByAdminUseCase.UseCase,
) *Handler {
	return &Handler{
		middleware:           middleware,
		loginByAdminUseCase:  login,
		logoutByAdminUseCase: logout,
		meByAdminUseCase:     me,
	}
}

func (h *Handler) Middleware(next http.Handler) http.Handler {
	return h.middleware.Handle(next)
}

func (h *Handler) MountPublic(r chi.Router) {
	rt := router.New(r, mapError)

	rt.Post("/auth/login", router.JSON(h.Login))
}

func (h *Handler) MountProtected(r chi.Router) {
	rt := router.New(r, mapError)

	rt.Get("/auth/me", router.JSON(h.Me))
	rt.Post("/auth/logout", router.Response(h.Logout))
}

func (h *Handler) Login(ctx context.Context, req *loginRequest) (*LoggedUserResource, error) {
	loggedUser, err := h.loginByAdminUseCase.Handle(
		ctx,
		parameters.NewLoginParams(req.Email, req.Password),
	)
	if err != nil {
		return nil, err
	}

	return NewLoggedUserResource(loggedUser), nil
}

func (h *Handler) Me(ctx context.Context, _ *router.EmptyRequest) (*LoggedUserResource, error) {
	loggedUser, err := h.meByAdminUseCase.Handle(
		UserFromContext(ctx),
		TokenFromContext(ctx),
	)
	if err != nil {
		return nil, err
	}

	return NewLoggedUserResource(loggedUser), nil
}

func (h *Handler) Logout(ctx context.Context, _ *router.EmptyRequest) (httpserver.Responder, error) {
	token := TokenFromContext(ctx)

	if token != "" {
		if err := h.logoutByAdminUseCase.Handle(ctx, token); err != nil {
			return nil, err
		}
	}

	return httpserver.NoContent(), nil
}
