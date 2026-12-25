package updateUserByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/user/internal/domain/actions/mutations/updateUserAction"
	"slogger/internal/modules/user/internal/domain/actions/queries/findUserAction"
	"slogger/internal/modules/user/internal/errors"
	"slogger/internal/modules/user/internal/objects"
	"slogger/internal/modules/user/internal/parameters"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	updateUserAction *updateUserAction.Action
	findUserAction   *findUserAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(
			updateUserAction.Get(),
			findUserAction.Get(),
		)
	})

	return instance
}

func New(
	updateUser *updateUserAction.Action,
	findUser *findUserAction.Action,
) *UseCase {
	return &UseCase{
		updateUserAction: updateUser,
		findUserAction:   findUser,
	}
}

func (u *UseCase) Handle(ctx context.Context, params *parameters.UpdateUserParams) (*objects.RawUser, errors.Error) {
	if err := u.updateUserAction.Handle(ctx, params); err != nil {
		return nil, err
	}

	user, err := u.findUserAction.Handle(ctx, params.Id())

	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.NotFoundById(params.Id())
	}

	return user, nil
}
