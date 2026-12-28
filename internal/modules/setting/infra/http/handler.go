package settingHttp

import (
	"net/http"

	"github.com/go-chi/chi/v5"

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
	r.Route("/settings", func(r chi.Router) {
		r.Get("/", h.Index)
		r.Patch("/{key}", h.Update)
		r.Delete("/{key}", h.Reset)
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
	key, ok := parseKeyParam(w, r)

	if !ok {
		return
	}

	var req updateSettingRequest

	if !httpserver.DecodeAndValidate(w, r, &req) {
		return
	}

	if err := h.updateSettingByAdminUseCase.Handle(
		r.Context(),
		parameters.NewUpdateSettingParams(key, *req.Value),
	); err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	httpserver.WriteEmpty(w, http.StatusOK)
}

func (h *Handler) Reset(w http.ResponseWriter, r *http.Request) {
	key, ok := parseKeyParam(w, r)

	if !ok {
		return
	}

	if err := h.resetSettingByAdminUseCase.Handle(r.Context(), key); err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	httpserver.WriteEmpty(w, http.StatusOK)
}

func parseKeyParam(w http.ResponseWriter, r *http.Request) (entities.SettingKey, bool) {
	rawKey := chi.URLParam(r, "key")
	key, ok := entities.ParseSettingKey(rawKey)

	if !ok {
		httpserver.WriteError(w, http.StatusNotFound, "Not Found")

		return "", false
	}

	return key, true
}
