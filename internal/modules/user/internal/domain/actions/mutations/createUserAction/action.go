package createUserAction

import (
	"context"
	"sync"

	"golang.org/x/crypto/bcrypt"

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

func (a *Action) Handle(ctx context.Context, params *parameters.CreateUserParams) (int, errors.Error) {
	email := params.Email()

	exists, err := a.userRepository.Exists(ctx, &parameters.FindUserParams{
		Email: &email,
	})

	if err != nil {
		return 0, errors.Internal(err)
	}

	if exists {
		return 0, errors.AlreadyExists(email)
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(params.Password()), bcrypt.DefaultCost)

	if err != nil {
		return 0, errors.Internal(err)
	}

	id, err := a.userRepository.Create(
		ctx,
		parameters.NewCreateUserParams(
			params.FirstName(),
			params.LastName(),
			email,
			string(passwordHash),
		),
	)

	if err != nil {
		return 0, errors.Internal(err)
	}

	return id, nil
}
