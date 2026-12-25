package sortServicesByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/service/internal/domain/actions/mutations/sortServicesAction"
	"slogger/internal/modules/service/internal/errors"
	"slogger/internal/modules/service/internal/parameters"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	sortServicesAction *sortServicesAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(sortServicesAction.Get())
	})

	return instance
}

func New(sortServicesAction *sortServicesAction.Action) *UseCase {
	return &UseCase{
		sortServicesAction: sortServicesAction,
	}
}

func (u *UseCase) Handle(ctx context.Context, params *parameters.SortServicesParams) errors.Error {
	return u.sortServicesAction.Handle(ctx, params)
}
