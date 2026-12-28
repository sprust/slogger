package sortServicesAction

import (
	"context"
	"slices"
	"sync"

	"slogger/internal/modules/service/internal/deps"
	"slogger/internal/modules/service/internal/errors"
	"slogger/internal/modules/service/internal/parameters"
	"slogger/internal/modules/service/internal/repository"
)

var once sync.Once
var instance *Action

type Action struct {
	serviceRepository    repository.ServiceRepository
	rawServiceRepository repository.RawServiceRepository
}

func Get() *Action {
	once.Do(func() {
		dependencies := deps.Get()

		instance = New(
			dependencies.ServiceRepository,
			dependencies.RawServiceRepository,
		)
	})

	return instance
}

func New(
	serviceRepository repository.ServiceRepository,
	rawServiceRepository repository.RawServiceRepository,
) *Action {
	return &Action{
		serviceRepository:    serviceRepository,
		rawServiceRepository: rawServiceRepository,
	}
}

func (a *Action) Handle(ctx context.Context, params *parameters.SortServicesParams) errors.Error {
	existing, err := a.rawServiceRepository.FindMany(ctx, &parameters.FindServiceParams{})

	if err != nil {
		return errors.Internal(err)
	}

	actualIds := make([]int, 0, len(existing))

	for _, item := range existing {
		actualIds = append(actualIds, item.Id())
	}

	requestedIds := params.Ids()
	sortedRequested := append([]int(nil), requestedIds...)

	slices.Sort(sortedRequested)
	slices.Sort(actualIds)

	if !slices.Equal(sortedRequested, actualIds) {
		return errors.SortMismatch()
	}

	if err := a.serviceRepository.UpdatePositions(ctx, requestedIds); err != nil {
		return errors.Internal(err)
	}

	return nil
}
