package saveBufferAction

import (
	"context"
	"slogger/internal/modules/buffer/internal/deps"
	"slogger/internal/modules/buffer/internal/errors"
	"slogger/internal/modules/buffer/internal/repository"
	traceEntities "slogger/internal/modules/trace/entities"
	"slogger/pkg/foundation/errs"
	"sync"
)

var once sync.Once
var instance *Action

type Action struct {
	repository repository.BufferRepository
}

func Get() *Action {
	once.Do(func() {
		instance = New(
			deps.Get().BufferRepository,
		)
	})

	return instance
}

func New(repository repository.BufferRepository) *Action {
	return &Action{
		repository: repository,
	}
}

func (a *Action) Handle(
	ctx context.Context,
	serviceId int,
	creating []traceEntities.TraceCreating,
	updating []traceEntities.TraceUpdating,
) errors.Error {
	if err := a.repository.InsertCreatingTraces(ctx, serviceId, creating); err != nil {
		return errors.Internal(errs.Err(err))
	}

	if err := a.repository.InsertUpdatingTraces(ctx, serviceId, updating); err != nil {
		return errors.Internal(errs.Err(err))
	}

	return nil
}
