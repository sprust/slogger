package findUserAction

import (
	"context"
	"sync"

	"slogger/internal/modules/user/internal/deps"
	"slogger/internal/modules/user/internal/errors"
	"slogger/internal/modules/user/internal/objects"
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

func (a *Action) Handle(ctx context.Context, id int) (*objects.RawUser, errors.Error) {
	user, err := a.rawUserRepository.FindOne(ctx, &parameters.FindUserParams{
		Id: &id,
	})

	if err != nil {
		return nil, errors.Internal(err)
	}

	return user, nil
}
