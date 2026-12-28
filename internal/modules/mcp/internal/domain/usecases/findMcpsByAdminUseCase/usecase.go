package findMcpsByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/mcp/internal/domain/actions/queries/findMcpsAction"
	"slogger/internal/modules/mcp/internal/errors"
	"slogger/internal/modules/mcp/internal/objects"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	findMcpsAction *findMcpsAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(findMcpsAction.Get())
	})

	return instance
}

func New(findMcps *findMcpsAction.Action) *UseCase {
	return &UseCase{
		findMcpsAction: findMcps,
	}
}

func (u *UseCase) Handle(ctx context.Context) ([]*objects.RawMcp, errors.Error) {
	return u.findMcpsAction.Handle(ctx)
}
