package findServiceAction

import (
	"context"
	"sync"

	"slogger/internal/modules/service/internal/deps"
	"slogger/internal/modules/service/internal/errors"
	"slogger/internal/modules/service/internal/objects"
	"slogger/internal/modules/service/internal/parameters"
	"slogger/internal/modules/service/internal/repository"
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

func (a *Action) Handle(ctx context.Context, id int) (*objects.RawService, errors.Error) {
	service, err := a.rawServiceRepository.FindOne(ctx, &parameters.FindServiceParams{
		Id: &id,
	})

	if err != nil {
		return nil, errors.Internal(err)
	}

	return service, nil
}
