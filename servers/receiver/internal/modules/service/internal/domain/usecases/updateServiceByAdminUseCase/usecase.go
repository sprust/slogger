package updateServiceByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/service/internal/domain/actions/mutations/updateServiceAction"
	"slogger/internal/modules/service/internal/domain/actions/queries/findServiceAction"
	"slogger/internal/modules/service/internal/errors"
	"slogger/internal/modules/service/internal/objects"
	"slogger/internal/modules/service/internal/parameters"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	updateServiceAction *updateServiceAction.Action
	findServiceAction   *findServiceAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(
			updateServiceAction.Get(),
			findServiceAction.Get(),
		)
	})

	return instance
}

func New(
	updateServiceAction *updateServiceAction.Action,
	findServiceAction *findServiceAction.Action,
) *UseCase {
	return &UseCase{
		updateServiceAction: updateServiceAction,
		findServiceAction:   findServiceAction,
	}
}

func (u *UseCase) Handle(ctx context.Context, params *parameters.UpdateServiceByAdminParams) (*objects.RawService, errors.Error) {
	if err := u.updateServiceAction.Handle(ctx, params); err != nil {
		return nil, err
	}

	service, err := u.findServiceAction.Handle(ctx, params.Id())

	if err != nil {
		return nil, err
	}

	if service == nil {
		return nil, errors.NotFoundById(params.Id())
	}

	return service, nil
}
