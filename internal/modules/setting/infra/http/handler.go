package settingHttp

import (
	"context"

	"github.com/go-chi/chi/v5"

	"slogger/internal/modules/common/infra/http/urlHttpHelper"
	"slogger/internal/modules/setting/entities"
	"slogger/internal/modules/setting/internal/domain/usecases/findSettingsByAdminUseCase"
	"slogger/internal/modules/setting/internal/domain/usecases/resetSettingByAdminUseCase"
	"slogger/internal/modules/setting/internal/domain/usecases/updateSettingByAdminUseCase"
	"slogger/internal/modules/setting/internal/parameters"
	"slogger/pkg/foundation/httpserver/resource"
	"slogger/pkg/foundation/httpserver/router"
)

type Handler struct {
	findSettingsByAdminUseCase  *findSettingsByAdminUseCase.UseCase
	updateSettingByAdminUseCase *updateSettingByAdminUseCase.UseCase
	resetSettingByAdminUseCase  *resetSettingByAdminUseCase.UseCase
}

func NewHandler(
	findSettings *findSettingsByAdminUseCase.UseCase,
	updateSetting *updateSettingByAdminUseCase.UseCase,
	resetSetting *resetSettingByAdminUseCase.UseCase,
) *Handler {
	return &Handler{
		findSettingsByAdminUseCase:  findSettings,
		updateSettingByAdminUseCase: updateSetting,
		resetSettingByAdminUseCase:  resetSetting,
	}
}

func (h *Handler) Mount(r chi.Router) {
	keyPath := urlHttpHelper.EnumPath("key", entities.AllSettingKeys())

	router.Route(r, "/settings", mapError, func(r *router.Router) {
		r.Get("/", router.JSON(h.Index))
		r.Patch(keyPath, router.JSON(h.Update))
		r.Delete(keyPath, router.JSON(h.Reset))
	})
}

func (h *Handler) Index(ctx context.Context, _ *router.EmptyRequest) (*resource.Collection[*SettingResource], error) {
	settings, err := h.findSettingsByAdminUseCase.Handle(ctx)
	if err != nil {
		return nil, err
	}

	return resource.Map(settings, NewSettingResource), nil
}

func (h *Handler) Update(ctx context.Context, req *updateSettingRequest) (resource.Resource, error) {
	if err := h.updateSettingByAdminUseCase.Handle(
		ctx,
		parameters.NewUpdateSettingParams(req.Key, *req.Value),
	); err != nil {
		return nil, err
	}

	return nil, nil
}

func (h *Handler) Reset(ctx context.Context, req *settingKeyRequest) (resource.Resource, error) {
	if err := h.resetSettingByAdminUseCase.Handle(ctx, req.Key); err != nil {
		return nil, err
	}

	return nil, nil
}
