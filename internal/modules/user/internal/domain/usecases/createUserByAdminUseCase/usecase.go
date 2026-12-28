package createUserByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/user/internal/domain/actions/mutations/createUserAction"
	"slogger/internal/modules/user/internal/domain/actions/queries/findUserAction"
	"slogger/internal/modules/user/internal/errors"
	"slogger/internal/modules/user/internal/objects"
	"slogger/internal/modules/user/internal/parameters"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	createUserAction *createUserAction.Action
	findUserAction   *findUserAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(
			createUserAction.Get(),
			findUserAction.Get(),
		)
	})

	return instance
}

func New(
	createUser *createUserAction.Action,
	findUser *findUserAction.Action,
) *UseCase {
	return &UseCase{
		createUserAction: createUser,
		findUserAction:   findUser,
	}
}

func (u *UseCase) Handle(ctx context.Context, params *parameters.CreateUserParams) (*objects.RawUser, errors.Error) {
	id, err := u.createUserAction.Handle(ctx, params)

	if err != nil {
		return nil, err
	}

	user, err := u.findUserAction.Handle(ctx, id)

	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.NotFoundById(id)
	}

	return user, nil
}
