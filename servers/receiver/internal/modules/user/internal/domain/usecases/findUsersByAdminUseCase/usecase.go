package findUsersByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/user/internal/domain/actions/queries/findUsersAction"
	"slogger/internal/modules/user/internal/errors"
	"slogger/internal/modules/user/internal/objects"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	findUsersAction *findUsersAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(findUsersAction.Get())
	})

	return instance
}

func New(findUsers *findUsersAction.Action) *UseCase {
	return &UseCase{
		findUsersAction: findUsers,
	}
}

func (u *UseCase) Handle(ctx context.Context) ([]*objects.RawUser, errors.Error) {
	return u.findUsersAction.Handle(ctx)
}
