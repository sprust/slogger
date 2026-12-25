package authHttp

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"slogger/internal/modules/auth/internal/domain/usecases/loginByAdminUseCase"
	"slogger/internal/modules/auth/internal/domain/usecases/logoutByAdminUseCase"
	"slogger/internal/modules/auth/internal/domain/usecases/meByAdminUseCase"
	"slogger/internal/modules/auth/internal/parameters"
	"slogger/pkg/foundation/httpserver"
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
	r.Post("/auth/login", h.Login)
}

func (h *Handler) MountProtected(r chi.Router) {
	r.Get("/auth/me", h.Me)
	r.Post("/auth/logout", h.Logout)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest

	if !httpserver.DecodeAndValidate(w, r, &req) {
		return
	}

	loggedUser, err := h.loginByAdminUseCase.Handle(
		r.Context(),
		parameters.NewLoginParams(req.Email, req.Password),
	)

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	httpserver.WriteData(w, http.StatusOK, makeLoggedUserResource(loggedUser))
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	loggedUser, err := h.meByAdminUseCase.Handle(
		UserFromContext(r.Context()),
		TokenFromContext(r.Context()),
	)

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	httpserver.WriteData(w, http.StatusOK, makeLoggedUserResource(loggedUser))
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	token := TokenFromContext(r.Context())

	if token != "" {
		if err := h.logoutByAdminUseCase.Handle(r.Context(), token); err != nil {
			httpserver.WriteMappedError(w, err, mapError)

			return
		}
	}

	httpserver.WriteEmpty(w, http.StatusNoContent)
}
