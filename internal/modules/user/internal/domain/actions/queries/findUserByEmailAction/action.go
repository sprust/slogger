package findUserByEmailAction

import (
	"context"
	"sync"

	"slogger/internal/modules/user/entities"
	"slogger/internal/modules/user/internal/deps"
	"slogger/internal/modules/user/internal/errors"
	"slogger/internal/modules/user/internal/parameters"
	"slogger/internal/modules/user/internal/repository/user_repository"
)

var once sync.Once
var instance *Action

type Action struct {
	rawUserRepository user_repository.RawUserRepository
}

func Get() *Action {
	once.Do(func() {
		instance = New(deps.Get().RawUserRepository)
	})

	return instance
}

func New(rawUserRepository user_repository.RawUserRepository) *Action {
	return &Action{
		rawUserRepository: rawUserRepository,
	}
}

func (a *Action) Handle(ctx context.Context, email string) (*entities.UserCredentials, errors.Error) {
	if email == "" {
		return nil, nil
	}

	rawUser, err := a.rawUserRepository.FindOne(ctx, &parameters.FindUserParams{
		Email: &email,
	})

	if err != nil {
		return nil, errors.Internal(err)
	}

	if rawUser == nil {
		return nil, nil
	}

	return entities.NewUserCredentials(
		rawUser.Id(),
		rawUser.FirstName(),
		rawUser.LastName(),
		rawUser.Email(),
		rawUser.Password(),
	), nil
}
