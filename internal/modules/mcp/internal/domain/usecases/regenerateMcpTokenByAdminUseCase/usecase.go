package regenerateMcpTokenByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/mcp/internal/domain/actions/mutations/regenerateMcpTokenAction"
	"slogger/internal/modules/mcp/internal/domain/actions/queries/findMcpAction"
	"slogger/internal/modules/mcp/internal/errors"
	"slogger/internal/modules/mcp/internal/objects"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	regenerateMcpTokenAction *regenerateMcpTokenAction.Action
	findMcpAction            *findMcpAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(regenerateMcpTokenAction.Get(), findMcpAction.Get())
	})

	return instance
}

func New(
	regenerateMcpToken *regenerateMcpTokenAction.Action,
	findMcp *findMcpAction.Action,
) *UseCase {
	return &UseCase{
		regenerateMcpTokenAction: regenerateMcpToken,
		findMcpAction:            findMcp,
	}
}

func (u *UseCase) Handle(ctx context.Context, id int) (*objects.RawMcp, errors.Error) {
	if err := u.regenerateMcpTokenAction.Handle(ctx, id); err != nil {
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
