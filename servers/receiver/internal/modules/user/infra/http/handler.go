package userHttp

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"slogger/internal/modules/user/internal/domain/usecases/createUserByAdminUseCase"
	"slogger/internal/modules/user/internal/domain/usecases/findUsersByAdminUseCase"
	"slogger/internal/modules/user/internal/domain/usecases/updateUserByAdminUseCase"
	"slogger/internal/modules/user/internal/parameters"
	"slogger/pkg/foundation/httpserver"
)

type Handler struct {
	findUsersByAdminUseCase  *findUsersByAdminUseCase.UseCase
	createUserByAdminUseCase *createUserByAdminUseCase.UseCase
	updateUserByAdminUseCase *updateUserByAdminUseCase.UseCase
}

func NewHandler(
	findUsers *findUsersByAdminUseCase.UseCase,
	createUser *createUserByAdminUseCase.UseCase,
	updateUser *updateUserByAdminUseCase.UseCase,
) *Handler {
	return &Handler{
		findUsersByAdminUseCase:  findUsers,
		createUserByAdminUseCase: createUser,
		updateUserByAdminUseCase: updateUser,
	}
}

func (h *Handler) Mount(r chi.Router) {
	r.Route("/users", func(r chi.Router) {
		r.Get("/", h.Index)
		r.Post("/", h.Create)
		r.Patch("/{id:[0-9]+}", h.Update)
	})
}

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	users, err := h.findUsersByAdminUseCase.Handle(r.Context())

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	httpserver.WriteData(w, http.StatusOK, makeUserResources(users))
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest

	if !httpserver.DecodeAndValidate(w, r, &req) {
		return
	}

	user, err := h.createUserByAdminUseCase.Handle(
		r.Context(),
		parameters.NewCreateUserParams(
			req.FirstName,
			normalizeOptionalString(req.LastName),
			req.Email,
			req.Password,
		),
	)

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	httpserver.WriteData(w, http.StatusOK, makeUserResource(user))
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIdParam(w, r)

	if !ok {
		return
	}

	var req updateUserRequest

	if !httpserver.DecodeAndValidate(w, r, &req) {
		return
	}

	user, err := h.updateUserByAdminUseCase.Handle(
		r.Context(),
		parameters.NewUpdateUserParams(
			id,
			req.FirstName,
			normalizeOptionalString(req.LastName),
		),
	)

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	httpserver.WriteData(w, http.StatusOK, makeUserResource(user))
}

func parseIdParam(w http.ResponseWriter, r *http.Request) (int, bool) {
	rawId := chi.URLParam(r, "id")
	id, err := strconv.Atoi(rawId)

	if err != nil || id <= 0 {
		httpserver.WriteError(w, http.StatusNotFound, "Not Found")

		return 0, false
	}

	return id, true
}
