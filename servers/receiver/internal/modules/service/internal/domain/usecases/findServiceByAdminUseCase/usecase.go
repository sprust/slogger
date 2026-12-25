package findServiceByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/service/internal/domain/actions/queries/findServiceAction"
	"slogger/internal/modules/service/internal/errors"
	"slogger/internal/modules/service/internal/objects"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	findServiceAction *findServiceAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(findServiceAction.Get())
	})

	return instance
}

func New(findServiceAction *findServiceAction.Action) *UseCase {
	return &UseCase{
		findServiceAction: findServiceAction,
	}
}

func (u *UseCase) Handle(ctx context.Context, id int) (*objects.RawService, errors.Error) {
	service, err := u.findServiceAction.Handle(ctx, id)

	if err != nil {
		return nil, err
	}

	if service == nil {
		return nil, errors.NotFoundById(id)
	}

	return service, nil
}
