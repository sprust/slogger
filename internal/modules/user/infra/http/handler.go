package userHttp

import (
	"context"

	"github.com/go-chi/chi/v5"

	"slogger/internal/modules/common/infra/http/urlHttpHelper"
	"slogger/internal/modules/user/internal/domain/usecases/createUserByAdminUseCase"
	"slogger/internal/modules/user/internal/domain/usecases/findUsersByAdminUseCase"
	"slogger/internal/modules/user/internal/domain/usecases/updateUserByAdminUseCase"
	"slogger/internal/modules/user/internal/parameters"
	"slogger/pkg/foundation/httpserver/resource"
	"slogger/pkg/foundation/httpserver/router"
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
	router.Route(r, "/users", mapError, func(r *router.Router) {
		r.Get("/", router.JSON(h.Index))
		r.Post("/", router.JSON(h.Create))
		r.Patch(urlHttpHelper.IntPath("id"), router.JSON(h.Update))
	})
}

func (h *Handler) Index(ctx context.Context, _ *router.EmptyRequest) (*resource.Collection[*UserResource], error) {
	users, err := h.findUsersByAdminUseCase.Handle(ctx)
	if err != nil {
		return nil, err
	}

	return resource.Map(users, NewUserResource), nil
}

func (h *Handler) Create(ctx context.Context, req *createUserRequest) (*UserResource, error) {
	user, err := h.createUserByAdminUseCase.Handle(
		ctx,
		parameters.NewCreateUserParams(
			req.FirstName,
			normalizeOptionalString(req.LastName),
			req.Email,
			req.Password,
		),
	)
	if err != nil {
		return nil, err
	}

	return NewUserResource(user), nil
}

func (h *Handler) Update(ctx context.Context, req *updateUserRequest) (*UserResource, error) {
	user, err := h.updateUserByAdminUseCase.Handle(
		ctx,
		parameters.NewUpdateUserParams(
			req.Id,
			req.FirstName,
			normalizeOptionalString(req.LastName),
		),
	)
	if err != nil {
		return nil, err
	}

	return NewUserResource(user), nil
}
