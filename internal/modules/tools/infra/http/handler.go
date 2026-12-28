package toolsHttp

import (
	"context"

	"github.com/go-chi/chi/v5"

	"slogger/internal/modules/tools/internal/domain/usecases/findToolLinksByAdminUseCase"
	"slogger/pkg/foundation/httpserver/resource"
	"slogger/pkg/foundation/httpserver/router"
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
	rt := router.New(r)

	rt.Get("/tools/links", router.JSON(h.Links))
}

func (h *Handler) Links(_ context.Context, _ *router.EmptyRequest) (*resource.Collection[*ToolLinkResource], error) {
	links := h.findToolLinksByAdminUseCase.Handle()

	return resource.Map(links, NewToolLinkResource), nil
}
