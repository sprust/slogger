package loginByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/auth/internal/domain/actions/mutations/loginAction"
	"slogger/internal/modules/auth/internal/errors"
	"slogger/internal/modules/auth/internal/objects"
	"slogger/internal/modules/auth/internal/parameters"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	loginAction *loginAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(loginAction.Get())
	})

	return instance
}

func New(login *loginAction.Action) *UseCase {
	return &UseCase{
		loginAction: login,
	}
}

func (u *UseCase) Handle(ctx context.Context, params *parameters.LoginParams) (*objects.LoggedUser, errors.Error) {
	loggedUser, err := u.loginAction.Handle(ctx, params)

	if err != nil {
		return nil, err
	}

	if loggedUser == nil {
		return nil, errors.AuthenticationFailed()
	}

	return loggedUser, nil
}
