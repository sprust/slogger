package settingHttp

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"slogger/internal/modules/common/infra/http/urlHttpHelper"
	"slogger/internal/modules/setting/entities"
	"slogger/internal/modules/setting/internal/domain/usecases/findSettingsByAdminUseCase"
	"slogger/internal/modules/setting/internal/domain/usecases/resetSettingByAdminUseCase"
	"slogger/internal/modules/setting/internal/domain/usecases/updateSettingByAdminUseCase"
	"slogger/internal/modules/setting/internal/parameters"
	"slogger/pkg/foundation/httpserver"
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

	r.Route("/settings", func(r chi.Router) {
		r.Get("/", h.Index)
		r.Patch(keyPath, h.Update)
		r.Delete(keyPath, h.Reset)
	})
}

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	settings, err := h.findSettingsByAdminUseCase.Handle(r.Context())

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	httpserver.WriteData(w, http.StatusOK, makeSettingResources(settings))
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	key, err := urlHttpHelper.ParseEnumParam(r, "key", entities.ParseSettingKey)

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	var req updateSettingRequest

	if !httpserver.DecodeAndValidate(w, r, &req) {
		return
	}

	if updateErr := h.updateSettingByAdminUseCase.Handle(
		r.Context(),
		parameters.NewUpdateSettingParams(key, *req.Value),
	); updateErr != nil {
		httpserver.WriteMappedError(w, updateErr, mapError)

		return
	}

	httpserver.WriteEmpty(w, http.StatusOK)
}

func (h *Handler) Reset(w http.ResponseWriter, r *http.Request) {
	key, err := urlHttpHelper.ParseEnumParam(r, "key", entities.ParseSettingKey)

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	if resetErr := h.resetSettingByAdminUseCase.Handle(r.Context(), key); resetErr != nil {
		httpserver.WriteMappedError(w, resetErr, mapError)

		return
	}

	httpserver.WriteEmpty(w, http.StatusOK)
}
