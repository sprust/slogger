package serviceHttp

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"slogger/internal/modules/common/infra/http/urlHttpHelper"
	"slogger/internal/modules/service/internal/domain/usecases/createServiceByAdminUseCase"
	"slogger/internal/modules/service/internal/domain/usecases/findServiceByAdminUseCase"
	"slogger/internal/modules/service/internal/domain/usecases/findServicesByAdminUseCase"
	"slogger/internal/modules/service/internal/domain/usecases/sortServicesByAdminUseCase"
	"slogger/internal/modules/service/internal/domain/usecases/updateServiceByAdminUseCase"
	"slogger/internal/modules/service/internal/parameters"
	"slogger/pkg/foundation/httpserver"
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

	r.Route("/services", func(r chi.Router) {
		r.Get("/", h.Index)
		r.Post("/", h.Create)
		r.Patch("/positions", h.Sort)
		r.Get(idPath, h.Show)
		r.Patch(idPath, h.Update)
	})
}

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	services, err := h.findServicesByAdminUseCase.Handle(r.Context())

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	httpserver.WriteData(w, http.StatusOK, makeServiceResources(services))
}

func (h *Handler) Show(w http.ResponseWriter, r *http.Request) {
	id, err := urlHttpHelper.ParseIntParam(r, "id")

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	service, serviceErr := h.findServiceByAdminUseCase.Handle(r.Context(), id)

	if serviceErr != nil {
		httpserver.WriteMappedError(w, serviceErr, mapError)

		return
	}

	httpserver.WriteData(w, http.StatusOK, makeServiceDetailResource(service))
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createServiceRequest

	if !httpserver.DecodeAndValidate(w, r, &req) {
		return
	}

	service, err := h.createServiceByAdminUseCase.Handle(
		r.Context(),
		parameters.NewCreateServiceByAdminParams(req.Name),
	)

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	httpserver.WriteData(w, http.StatusOK, makeServiceDetailResource(service))
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := urlHttpHelper.ParseIntParam(r, "id")

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	var req updateServiceRequest

	if !httpserver.DecodeAndValidate(w, r, &req) {
		return
	}

	service, serviceErr := h.updateServiceByAdminUseCase.Handle(
		r.Context(),
		parameters.NewUpdateServiceByAdminParams(id, req.Name),
	)

	if serviceErr != nil {
		httpserver.WriteMappedError(w, serviceErr, mapError)

		return
	}

	httpserver.WriteData(w, http.StatusOK, makeServiceDetailResource(service))
}

func (h *Handler) Sort(w http.ResponseWriter, r *http.Request) {
	var req sortServicesRequest

	if !httpserver.DecodeAndValidate(w, r, &req) {
		return
	}

	if req.Ids == nil {
		httpserver.WriteValidationError(w, "The ids field must be present.", map[string][]string{
			"ids": {"The ids field must be present."},
		})

		return
	}

	if err := h.sortServicesByAdminUseCase.Handle(
		r.Context(),
		parameters.NewSortServicesParams(*req.Ids),
	); err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	httpserver.WriteEmpty(w, http.StatusOK)
}
