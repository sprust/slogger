package touchUserTokenAction

import (
	"context"
	"sync"
	"time"

	"slogger/internal/modules/user/internal/deps"
	"slogger/internal/modules/user/internal/repository/user_token_repository"
	"slogger/pkg/foundation/errs"
)

// IdleLifetime matches UserTokenLifetimeService::IDLE_DAYS (5 days of idle time).
const IdleLifetime = 5 * 24 * time.Hour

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

func (a *Action) Handle(ctx context.Context, token string) (bool, error) {
	if token == "" {
		return false, nil
	}

	now := time.Now().UTC()
	expiresAt := now.Add(IdleLifetime)

	touched, err := a.userTokenRepository.Touch(ctx, token, now, expiresAt)

	if err != nil {
		return false, errs.Err(err)
	}

	return touched, nil
}
