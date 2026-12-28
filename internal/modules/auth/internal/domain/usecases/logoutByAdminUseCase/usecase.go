package logoutByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/auth/internal/domain/actions/mutations/logoutAction"
	"slogger/internal/modules/auth/internal/errors"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	logoutAction *logoutAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(logoutAction.Get())
	})

	return instance
}

func New(logout *logoutAction.Action) *UseCase {
	return &UseCase{
		logoutAction: logout,
	}
}

func (u *UseCase) Handle(ctx context.Context, token string) errors.Error {
	return u.logoutAction.Handle(ctx, token)
}
