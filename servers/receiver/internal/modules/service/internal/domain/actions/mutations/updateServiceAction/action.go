package updateServiceAction

import (
	"context"
	"sync"

	"github.com/gosimple/slug"

	"slogger/internal/modules/service/internal/deps"
	"slogger/internal/modules/service/internal/errors"
	"slogger/internal/modules/service/internal/parameters"
	"slogger/internal/modules/service/internal/repository"
)

var once sync.Once
var instance *Action

type Action struct {
	serviceRepository repository.ServiceRepository
}

func Get() *Action {
	once.Do(func() {
		instance = New(deps.Get().ServiceRepository)
	})

	return instance
}

func New(serviceRepository repository.ServiceRepository) *Action {
	return &Action{
		serviceRepository: serviceRepository,
	}
}

func (a *Action) Handle(ctx context.Context, params *parameters.UpdateServiceByAdminParams) errors.Error {
	id := params.Id()

	exists, err := a.serviceRepository.Exists(ctx, &parameters.FindServiceParams{
		Id: &id,
	})

	if err != nil {
		return errors.Internal(err)
	}

	if !exists {
		return errors.NotFoundById(id)
	}

	uniqueKey := slug.Make(params.Name())

	duplicate, err := a.serviceRepository.Exists(ctx, &parameters.FindServiceParams{
		UniqueKey: &uniqueKey,
		ExceptId:  &id,
	})

	if err != nil {
		return errors.Internal(err)
	}

	if duplicate {
		return errors.AlreadyExists(params.Name())
	}

	if err := a.serviceRepository.Update(
		ctx,
		parameters.NewUpdateServiceParams(id, params.Name(), uniqueKey),
	); err != nil {
		return errors.Internal(err)
	}

	return nil
}
