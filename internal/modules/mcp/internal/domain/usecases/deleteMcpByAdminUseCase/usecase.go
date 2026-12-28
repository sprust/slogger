package deleteMcpByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/mcp/internal/domain/actions/mutations/deleteMcpAction"
	"slogger/internal/modules/mcp/internal/errors"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	deleteMcpAction *deleteMcpAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(deleteMcpAction.Get())
	})

	return instance
}

func New(deleteMcp *deleteMcpAction.Action) *UseCase {
	return &UseCase{
		deleteMcpAction: deleteMcp,
	}
}

func (u *UseCase) Handle(ctx context.Context, id int) errors.Error {
	return u.deleteMcpAction.Handle(ctx, id)
}
