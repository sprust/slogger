package createServiceByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/service/internal/domain/actions/mutations/createServiceAction"
	"slogger/internal/modules/service/internal/domain/actions/queries/findServiceAction"
	"slogger/internal/modules/service/internal/errors"
	"slogger/internal/modules/service/internal/objects"
	"slogger/internal/modules/service/internal/parameters"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	createServiceAction *createServiceAction.Action
	findServiceAction   *findServiceAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(
			createServiceAction.Get(),
			findServiceAction.Get(),
		)
	})

	return instance
}

func New(
	createServiceAction *createServiceAction.Action,
	findServiceAction *findServiceAction.Action,
) *UseCase {
	return &UseCase{
		createServiceAction: createServiceAction,
		findServiceAction:   findServiceAction,
	}
}

func (u *UseCase) Handle(ctx context.Context, params *parameters.CreateServiceByAdminParams) (*objects.RawService, errors.Error) {
	id, err := u.createServiceAction.Handle(ctx, params)

	if err != nil {
		return nil, err
	}

	service, err := u.findServiceAction.Handle(ctx, id)

	if err != nil {
		return nil, err
	}

	if service == nil {
		return nil, errors.NotFoundById(id)
	}

	return service, nil
}
