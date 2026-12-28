package mcpHttp

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"slogger/internal/modules/common/infra/http/urlHttpHelper"
	"slogger/internal/modules/mcp/internal/domain/usecases/createMcpByAdminUseCase"
	"slogger/internal/modules/mcp/internal/domain/usecases/deleteMcpByAdminUseCase"
	"slogger/internal/modules/mcp/internal/domain/usecases/findMcpByAdminUseCase"
	"slogger/internal/modules/mcp/internal/domain/usecases/findMcpSettingsByAdminUseCase"
	"slogger/internal/modules/mcp/internal/domain/usecases/findMcpsByAdminUseCase"
	"slogger/internal/modules/mcp/internal/domain/usecases/regenerateMcpTokenByAdminUseCase"
	"slogger/internal/modules/mcp/internal/domain/usecases/updateMcpByAdminUseCase"
	"slogger/internal/modules/mcp/internal/parameters"
	"slogger/pkg/foundation/httpserver"
)

type Handler struct {
	findMcpsByAdminUseCase           *findMcpsByAdminUseCase.UseCase
	findMcpByAdminUseCase            *findMcpByAdminUseCase.UseCase
	findMcpSettingsByAdminUseCase    *findMcpSettingsByAdminUseCase.UseCase
	createMcpByAdminUseCase          *createMcpByAdminUseCase.UseCase
	updateMcpByAdminUseCase          *updateMcpByAdminUseCase.UseCase
	regenerateMcpTokenByAdminUseCase *regenerateMcpTokenByAdminUseCase.UseCase
	deleteMcpByAdminUseCase          *deleteMcpByAdminUseCase.UseCase
}

func NewHandler(
	findMcps *findMcpsByAdminUseCase.UseCase,
	findMcp *findMcpByAdminUseCase.UseCase,
	findSettings *findMcpSettingsByAdminUseCase.UseCase,
	createMcp *createMcpByAdminUseCase.UseCase,
	updateMcp *updateMcpByAdminUseCase.UseCase,
	regenerateToken *regenerateMcpTokenByAdminUseCase.UseCase,
	deleteMcp *deleteMcpByAdminUseCase.UseCase,
) *Handler {
	return &Handler{
		findMcpsByAdminUseCase:           findMcps,
		findMcpByAdminUseCase:            findMcp,
		findMcpSettingsByAdminUseCase:    findSettings,
		createMcpByAdminUseCase:          createMcp,
		updateMcpByAdminUseCase:          updateMcp,
		regenerateMcpTokenByAdminUseCase: regenerateToken,
		deleteMcpByAdminUseCase:          deleteMcp,
	}
}

func (h *Handler) Mount(r chi.Router) {
	idPath := urlHttpHelper.IntPath("id")

	r.Route("/mcps", func(r chi.Router) {
		r.Get("/", h.Index)
		r.Post("/", h.Create)
		r.Get("/settings", h.Settings)
		r.Get(idPath, h.Show)
		r.Patch(idPath, h.Update)
		r.Patch(idPath+"/token", h.RegenerateToken)
		r.Delete(idPath, h.Delete)
	})
}

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	items, err := h.findMcpsByAdminUseCase.Handle(r.Context())

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	httpserver.WriteData(w, http.StatusOK, makeMcpResources(items))
}

func (h *Handler) Settings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.findMcpSettingsByAdminUseCase.Handle()

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	httpserver.WriteData(w, http.StatusOK, makeMcpSettingsResource(settings))
}

func (h *Handler) Show(w http.ResponseWriter, r *http.Request) {
	id, err := urlHttpHelper.ParseIntParam(r, "id")

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	item, mcpErr := h.findMcpByAdminUseCase.Handle(r.Context(), id)

	if mcpErr != nil {
		httpserver.WriteMappedError(w, mcpErr, mapError)

		return
	}

	httpserver.WriteData(w, http.StatusOK, makeMcpResource(item))
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createMcpRequest

	if !httpserver.DecodeAndValidate(w, r, &req) {
		return
	}

	item, err := h.createMcpByAdminUseCase.Handle(
		r.Context(),
		parameters.NewCreateMcpByAdminParams(req.Name),
	)

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	httpserver.WriteData(w, http.StatusOK, makeMcpResource(item))
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := urlHttpHelper.ParseIntParam(r, "id")

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	var req updateMcpRequest

	if !httpserver.DecodeAndValidate(w, r, &req) {
		return
	}

	item, mcpErr := h.updateMcpByAdminUseCase.Handle(
		r.Context(),
		parameters.NewUpdateMcpParams(id, req.Name, *req.Enabled),
	)

	if mcpErr != nil {
		httpserver.WriteMappedError(w, mcpErr, mapError)

		return
	}

	httpserver.WriteData(w, http.StatusOK, makeMcpResource(item))
}

func (h *Handler) RegenerateToken(w http.ResponseWriter, r *http.Request) {
	id, err := urlHttpHelper.ParseIntParam(r, "id")

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	item, mcpErr := h.regenerateMcpTokenByAdminUseCase.Handle(r.Context(), id)

	if mcpErr != nil {
		httpserver.WriteMappedError(w, mcpErr, mapError)

		return
	}

	httpserver.WriteData(w, http.StatusOK, makeMcpResource(item))
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := urlHttpHelper.ParseIntParam(r, "id")

	if err != nil {
		httpserver.WriteMappedError(w, err, mapError)

		return
	}

	if mcpErr := h.deleteMcpByAdminUseCase.Handle(r.Context(), id); mcpErr != nil {
		httpserver.WriteMappedError(w, mcpErr, mapError)

		return
	}

	httpserver.WriteEmpty(w, http.StatusOK)
}
