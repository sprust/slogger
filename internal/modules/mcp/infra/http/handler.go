package mcpHttp

import (
	"context"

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
	"slogger/pkg/foundation/httpserver/resource"
	"slogger/pkg/foundation/httpserver/router"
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

	router.Route(r, "/mcps", mapError, func(r *router.Router) {
		r.Get("/", router.JSON(h.Index))
		r.Post("/", router.JSON(h.Create))
		r.Get("/settings", router.JSON(h.Settings))
		r.Get(idPath, router.JSON(h.Show))
		r.Patch(idPath, router.JSON(h.Update))
		r.Patch(idPath+"/token", router.JSON(h.RegenerateToken))
		r.Delete(idPath, router.JSON(h.Delete))
	})
}

func (h *Handler) Index(ctx context.Context, _ *router.EmptyRequest) (*resource.Collection[*McpResource], error) {
	items, err := h.findMcpsByAdminUseCase.Handle(ctx)
	if err != nil {
		return nil, err
	}

	return resource.Map(items, NewMcpResource), nil
}

func (h *Handler) Settings(_ context.Context, _ *router.EmptyRequest) (*McpSettingsResource, error) {
	settings, err := h.findMcpSettingsByAdminUseCase.Handle()
	if err != nil {
		return nil, err
	}

	return NewMcpSettingsResource(settings), nil
}

func (h *Handler) Show(ctx context.Context, req *mcpIdRequest) (*McpResource, error) {
	item, err := h.findMcpByAdminUseCase.Handle(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return NewMcpResource(item), nil
}

func (h *Handler) Create(ctx context.Context, req *createMcpRequest) (*McpResource, error) {
	item, err := h.createMcpByAdminUseCase.Handle(
		ctx,
		parameters.NewCreateMcpByAdminParams(req.Name),
	)
	if err != nil {
		return nil, err
	}

	return NewMcpResource(item), nil
}

func (h *Handler) Update(ctx context.Context, req *updateMcpRequest) (*McpResource, error) {
	item, err := h.updateMcpByAdminUseCase.Handle(
		ctx,
		parameters.NewUpdateMcpParams(req.Id, req.Name, *req.Enabled),
	)
	if err != nil {
		return nil, err
	}

	return NewMcpResource(item), nil
}

func (h *Handler) RegenerateToken(ctx context.Context, req *mcpIdRequest) (*McpResource, error) {
	item, err := h.regenerateMcpTokenByAdminUseCase.Handle(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return NewMcpResource(item), nil
}

func (h *Handler) Delete(ctx context.Context, req *mcpIdRequest) (resource.Resource, error) {
	if err := h.deleteMcpByAdminUseCase.Handle(ctx, req.Id); err != nil {
		return nil, err
	}

	return nil, nil
}
