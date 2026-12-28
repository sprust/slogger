package findMcpByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/mcp/internal/domain/actions/queries/findMcpAction"
	"slogger/internal/modules/mcp/internal/errors"
	"slogger/internal/modules/mcp/internal/objects"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	findMcpAction *findMcpAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(findMcpAction.Get())
	})

	return instance
}

func New(findMcp *findMcpAction.Action) *UseCase {
	return &UseCase{
		findMcpAction: findMcp,
	}
}

func (u *UseCase) Handle(ctx context.Context, id int) (*objects.RawMcp, errors.Error) {
	item, err := u.findMcpAction.Handle(ctx, id)

	if err != nil {
		return nil, err
	}

	if item == nil {
		return nil, errors.NotFoundById(id)
	}

	return item, nil
}
