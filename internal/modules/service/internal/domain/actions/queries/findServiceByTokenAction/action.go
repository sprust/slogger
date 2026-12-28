package findServiceByTokenAction

import (
	"context"
	"slogger/internal/modules/service/internal/deps"
	"slogger/internal/modules/service/internal/domain/services/tokenCache"
	"slogger/internal/modules/service/internal/errors"
	"slogger/internal/modules/service/internal/parameters"
	"slogger/internal/modules/service/internal/repository"
	"sync"
)

var once sync.Once
var instance *Action

type Action struct {
	rawServiceRepository repository.RawServiceRepository
	cache                *tokenCache.Cache
}

func Get() *Action {
	once.Do(func() {
		instance = New(
			deps.Get().RawServiceRepository,
			tokenCache.Get(),
		)
	})

	return instance
}

func New(rawServiceRepository repository.RawServiceRepository, cache *tokenCache.Cache) *Action {
	if cache == nil {
		cache = tokenCache.New(tokenCache.DefaultTtl)
	}

	return &Action{
		rawServiceRepository: rawServiceRepository,
		cache:                cache,
	}
}

func (a *Action) Handle(ctx context.Context, token string) (int, errors.Error) {
	if token == "" {
		return 0, errors.NotFoundByToken("")
	}

	if serviceId, found := a.cache.Find(token); found {
		return serviceId, nil
	}

	service, err := a.rawServiceRepository.FindOne(ctx, &parameters.FindServiceParams{
		ApiToken: &token,
	})

	if err != nil {
		return 0, errors.Internal(err)
	}

	if service == nil {
		return 0, errors.NotFoundByToken(token)
	}

	a.cache.Set(token, service.Id())

	return service.Id(), nil
}
