package updateMcpByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/mcp/internal/domain/actions/mutations/updateMcpAction"
	"slogger/internal/modules/mcp/internal/domain/actions/queries/findMcpAction"
	"slogger/internal/modules/mcp/internal/errors"
	"slogger/internal/modules/mcp/internal/objects"
	"slogger/internal/modules/mcp/internal/parameters"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	updateMcpAction *updateMcpAction.Action
	findMcpAction   *findMcpAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(updateMcpAction.Get(), findMcpAction.Get())
	})

	return instance
}

func New(updateMcp *updateMcpAction.Action, findMcp *findMcpAction.Action) *UseCase {
	return &UseCase{
		updateMcpAction: updateMcp,
		findMcpAction:   findMcp,
	}
}

func (u *UseCase) Handle(ctx context.Context, params *parameters.UpdateMcpParams) (*objects.RawMcp, errors.Error) {
	if err := u.updateMcpAction.Handle(ctx, params); err != nil {
		return nil, err
	}

	item, err := u.findMcpAction.Handle(ctx, params.Id())

	if err != nil {
		return nil, err
	}

	if item == nil {
		return nil, errors.NotFoundById(params.Id())
	}

	return item, nil
}
