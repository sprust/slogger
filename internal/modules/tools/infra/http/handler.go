package toolsHttp

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"slogger/internal/modules/tools/internal/domain/usecases/findToolLinksByAdminUseCase"
	"slogger/pkg/foundation/httpserver"
)

type Handler struct {
	findToolLinksByAdminUseCase *findToolLinksByAdminUseCase.UseCase
}

func NewHandler(findToolLinks *findToolLinksByAdminUseCase.UseCase) *Handler {
	return &Handler{
		findToolLinksByAdminUseCase: findToolLinks,
	}
}

func (h *Handler) Mount(r chi.Router) {
	r.Get("/tools/links", h.Links)
}

func (h *Handler) Links(w http.ResponseWriter, r *http.Request) {
	links := h.findToolLinksByAdminUseCase.Handle()

	httpserver.WriteData(w, http.StatusOK, makeToolLinkResources(links))
}
