package serviceHttp

import (
	"context"

	"github.com/go-chi/chi/v5"

	"slogger/internal/modules/common/infra/http/urlHttpHelper"
	"slogger/internal/modules/service/internal/domain/usecases/createServiceByAdminUseCase"
	"slogger/internal/modules/service/internal/domain/usecases/findServiceByAdminUseCase"
	"slogger/internal/modules/service/internal/domain/usecases/findServicesByAdminUseCase"
	"slogger/internal/modules/service/internal/domain/usecases/sortServicesByAdminUseCase"
	"slogger/internal/modules/service/internal/domain/usecases/updateServiceByAdminUseCase"
	"slogger/internal/modules/service/internal/parameters"
	"slogger/pkg/foundation/httpserver"
	"slogger/pkg/foundation/httpserver/resource"
	"slogger/pkg/foundation/httpserver/router"
)

type Handler struct {
	findServicesByAdminUseCase  *findServicesByAdminUseCase.UseCase
	findServiceByAdminUseCase   *findServiceByAdminUseCase.UseCase
	createServiceByAdminUseCase *createServiceByAdminUseCase.UseCase
	updateServiceByAdminUseCase *updateServiceByAdminUseCase.UseCase
	sortServicesByAdminUseCase  *sortServicesByAdminUseCase.UseCase
}

func NewHandler(
	findServices *findServicesByAdminUseCase.UseCase,
	findService *findServiceByAdminUseCase.UseCase,
	createService *createServiceByAdminUseCase.UseCase,
	updateService *updateServiceByAdminUseCase.UseCase,
	sortServices *sortServicesByAdminUseCase.UseCase,
) *Handler {
	return &Handler{
		findServicesByAdminUseCase:  findServices,
		findServiceByAdminUseCase:   findService,
		createServiceByAdminUseCase: createService,
		updateServiceByAdminUseCase: updateService,
		sortServicesByAdminUseCase:  sortServices,
	}
}

func (h *Handler) Mount(r chi.Router) {
	idPath := urlHttpHelper.IntPath("id")

	router.Route(r, "/services", mapError, func(r *router.Router) {
		r.Get("/", router.JSON(h.Index))
		r.Post("/", router.JSON(h.Create))
		r.Patch("/positions", router.JSON(h.Sort))
		r.Get(idPath, router.JSON(h.Show))
		r.Patch(idPath, router.JSON(h.Update))
	})
}

func (h *Handler) Index(ctx context.Context, _ *router.EmptyRequest) (*resource.Collection[*ServiceResource], error) {
	services, err := h.findServicesByAdminUseCase.Handle(ctx)
	if err != nil {
		return nil, err
	}

	return resource.Map(services, NewServiceResource), nil
}

func (h *Handler) Show(ctx context.Context, req *serviceIdRequest) (*ServiceDetailResource, error) {
	service, err := h.findServiceByAdminUseCase.Handle(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return NewServiceDetailResource(service), nil
}

func (h *Handler) Create(ctx context.Context, req *createServiceRequest) (*ServiceDetailResource, error) {
	service, err := h.createServiceByAdminUseCase.Handle(
		ctx,
		parameters.NewCreateServiceByAdminParams(req.Name),
	)
	if err != nil {
		return nil, err
	}

	return NewServiceDetailResource(service), nil
}

func (h *Handler) Update(ctx context.Context, req *updateServiceRequest) (*ServiceDetailResource, error) {
	service, err := h.updateServiceByAdminUseCase.Handle(
		ctx,
		parameters.NewUpdateServiceByAdminParams(req.Id, req.Name),
	)
	if err != nil {
		return nil, err
	}

	return NewServiceDetailResource(service), nil
}

func (h *Handler) Sort(ctx context.Context, req *sortServicesRequest) (resource.Resource, error) {
	if req.Ids == nil {
		return nil, httpserver.NewValidationError(
			"The ids field must be present.",
			map[string][]string{
				"ids": {"The ids field must be present."},
			},
		)
	}

	if err := h.sortServicesByAdminUseCase.Handle(
		ctx,
		parameters.NewSortServicesParams(*req.Ids),
	); err != nil {
		return nil, err
	}

	return nil, nil
}
