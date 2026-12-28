package deleteExpiredUserTokensAction

import (
	"context"
	"sync"
	"time"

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

func (a *Action) Handle(ctx context.Context) (int64, errors.Error) {
	deleted, err := a.userTokenRepository.DeleteExpired(ctx, time.Now().UTC())

	if err != nil {
		return 0, errors.Internal(err)
	}

	return deleted, nil
}
