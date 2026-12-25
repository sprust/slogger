package findServicesAction

import (
	"context"
	"sync"

	"slogger/internal/modules/service/internal/deps"
	"slogger/internal/modules/service/internal/errors"
	"slogger/internal/modules/service/internal/objects"
	"slogger/internal/modules/service/internal/parameters"
	"slogger/internal/modules/service/internal/repository"
	"slogger/internal/platform/mysql"
)

var once sync.Once
var instance *Action

type Action struct {
	rawServiceRepository repository.RawServiceRepository
}

func Get() *Action {
	once.Do(func() {
		instance = New(deps.Get().RawServiceRepository)
	})

	return instance
}

func New(rawServiceRepository repository.RawServiceRepository) *Action {
	return &Action{
		rawServiceRepository: rawServiceRepository,
	}
}

func (a *Action) Handle(ctx context.Context, ids *[]int) ([]*objects.RawService, errors.Error) {
	services, err := a.rawServiceRepository.FindMany(ctx, &parameters.FindServiceParams{
		Ids: ids,
		Sort: []parameters.ServiceSort{
			{Field: parameters.ServiceSortFieldPosition, Direction: mysql.SortAsc},
			{Field: parameters.ServiceSortFieldId, Direction: mysql.SortAsc},
		},
	})

	if err != nil {
		return nil, errors.Internal(err)
	}

	return services, nil
}
