package deleteUserTokenAction

import (
	"context"
	"sync"

	"slogger/internal/modules/user/internal/deps"
	"slogger/internal/modules/user/internal/errors"
	"slogger/internal/modules/user/internal/repository/user_token_repository"
)

var once sync.Once
var instance *Action

type Action struct {
	userTokenRepository user_token_repository.UserTokenRepository
}

func Get() *Action {
	once.Do(func() {
		instance = New(deps.Get().UserTokenRepository)
	})

	return instance
}

func New(userTokenRepository user_token_repository.UserTokenRepository) *Action {
	return &Action{
		userTokenRepository: userTokenRepository,
	}
}

func (a *Action) Handle(ctx context.Context, token string) errors.Error {
	if token == "" {
		return nil
	}

	if err := a.userTokenRepository.Delete(ctx, token); err != nil {
		return errors.Internal(err)
	}

	return nil
}
