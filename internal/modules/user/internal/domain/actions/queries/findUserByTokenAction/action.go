package findUserByTokenAction

import (
	"context"
	"sync"
	"time"

	"slogger/internal/modules/user/entities"
	"slogger/internal/modules/user/internal/deps"
	"slogger/internal/modules/user/internal/parameters"
	"slogger/internal/modules/user/internal/repository/user_repository"
	"slogger/internal/modules/user/internal/repository/user_token_repository"
	"slogger/pkg/foundation/errs"
)

var once sync.Once
var instance *Action

type Action struct {
	rawUserRepository      user_repository.RawUserRepository
	rawUserTokenRepository user_token_repository.RawUserTokenRepository
}

func Get() *Action {
	once.Do(func() {
		dependencies := deps.Get()

		instance = New(
			dependencies.RawUserRepository,
			dependencies.RawUserTokenRepository,
		)
	})

	return instance
}

func New(
	rawUserRepository user_repository.RawUserRepository,
	rawUserTokenRepository user_token_repository.RawUserTokenRepository,
) *Action {
	return &Action{
		rawUserRepository:      rawUserRepository,
		rawUserTokenRepository: rawUserTokenRepository,
	}
}

func (a *Action) Handle(ctx context.Context, token string) (*entities.User, error) {
	if token == "" {
		return nil, nil
	}

	now := time.Now().UTC()

	userToken, err := a.rawUserTokenRepository.FindOne(ctx, &parameters.FindUserTokenParams{
		Token:        &token,
		ExpiresAfter: &now,
	})

	if err != nil {
		return nil, errs.Err(err)
	}

	if userToken == nil {
		return nil, nil
	}

	userId := userToken.UserId()

	rawUser, err := a.rawUserRepository.FindOne(ctx, &parameters.FindUserParams{
		Id: &userId,
	})

	if err != nil {
		return nil, errs.Err(err)
	}

	if rawUser == nil {
		return nil, nil
	}

	return entities.NewUser(
		rawUser.Id(),
		rawUser.FirstName(),
		rawUser.LastName(),
		rawUser.Email(),
	), nil
}
