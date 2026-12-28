package createMcpByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/mcp/internal/domain/actions/mutations/createMcpAction"
	"slogger/internal/modules/mcp/internal/domain/actions/queries/findMcpAction"
	"slogger/internal/modules/mcp/internal/errors"
	"slogger/internal/modules/mcp/internal/objects"
	"slogger/internal/modules/mcp/internal/parameters"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	createMcpAction *createMcpAction.Action
	findMcpAction   *findMcpAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(createMcpAction.Get(), findMcpAction.Get())
	})

	return instance
}

func New(createMcp *createMcpAction.Action, findMcp *findMcpAction.Action) *UseCase {
	return &UseCase{
		createMcpAction: createMcp,
		findMcpAction:   findMcp,
	}
}

func (u *UseCase) Handle(ctx context.Context, params *parameters.CreateMcpByAdminParams) (*objects.RawMcp, errors.Error) {
	id, err := u.createMcpAction.Handle(ctx, params)

	if err != nil {
		return nil, err
	}

	item, err := u.findMcpAction.Handle(ctx, id)

	if err != nil {
		return nil, err
	}

	if item == nil {
		return nil, errors.NotFoundById(id)
	}

	return item, nil
}
