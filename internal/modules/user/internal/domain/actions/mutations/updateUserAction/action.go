package updateUserAction

import (
	"context"
	"sync"

	"slogger/internal/modules/user/internal/deps"
	"slogger/internal/modules/user/internal/errors"
	"slogger/internal/modules/user/internal/parameters"
	"slogger/internal/modules/user/internal/repository/user_repository"
)

var once sync.Once
var instance *Action

type Action struct {
	userRepository user_repository.UserRepository
}

func Get() *Action {
	once.Do(func() {
		instance = New(deps.Get().UserRepository)
	})

	return instance
}

func New(userRepository user_repository.UserRepository) *Action {
	return &Action{
		userRepository: userRepository,
	}
}

func (a *Action) Handle(ctx context.Context, params *parameters.UpdateUserParams) errors.Error {
	id := params.Id()

	exists, err := a.userRepository.Exists(ctx, &parameters.FindUserParams{
		Id: &id,
	})

	if err != nil {
		return errors.Internal(err)
	}

	if !exists {
		return errors.NotFoundById(id)
	}

	if err := a.userRepository.UpdateName(ctx, params); err != nil {
		return errors.Internal(err)
	}

	return nil
}
