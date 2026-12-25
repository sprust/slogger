package findServicesByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/service/internal/domain/actions/queries/findServicesAction"
	"slogger/internal/modules/service/internal/errors"
	"slogger/internal/modules/service/internal/objects"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	findServicesAction *findServicesAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(findServicesAction.Get())
	})

	return instance
}

func New(findServicesAction *findServicesAction.Action) *UseCase {
	return &UseCase{
		findServicesAction: findServicesAction,
	}
}

func (u *UseCase) Handle(ctx context.Context) ([]*objects.RawService, errors.Error) {
	return u.findServicesAction.Handle(ctx, nil)
}
