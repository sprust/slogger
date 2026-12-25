package logoutAction

import (
	"context"
	"sync"

	"slogger/internal/modules/auth/internal/errors"
	"slogger/internal/modules/user"
)

type TokenDeleter interface {
	DeleteToken(ctx context.Context, token string) error
}

var once sync.Once
var instance *Action

type Action struct {
	tokenDeleter TokenDeleter
}

func Get() *Action {
	once.Do(func() {
		instance = New(user.Init())
	})

	return instance
}

func New(tokenDeleter TokenDeleter) *Action {
	return &Action{
		tokenDeleter: tokenDeleter,
	}
}

func (a *Action) Handle(ctx context.Context, token string) errors.Error {
	if token == "" {
		return nil
	}

	if err := a.tokenDeleter.DeleteToken(ctx, token); err != nil {
		return errors.Internal(err)
	}

	return nil
}
