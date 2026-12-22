package findServiceByTokenAction

import (
	"context"
	"slogger/internal/modules/service/internal/deps"
	"slogger/internal/modules/service/internal/domain/services/tokenCache"
	"slogger/internal/modules/service/internal/errors"
	"slogger/internal/modules/service/internal/repository"
	"sync"
)

var once sync.Once
var instance *Action

type Action struct {
	repository repository.ServiceRepository
	cache      *tokenCache.Cache
}

func Get() *Action {
	once.Do(func() {
		instance = New(
			deps.Get().ServiceRepository,
			tokenCache.Get(),
		)
	})

	return instance
}

func New(repository repository.ServiceRepository, cache *tokenCache.Cache) *Action {
	if cache == nil {
		cache = tokenCache.New(tokenCache.DefaultTtl)
	}

	return &Action{
		repository: repository,
		cache:      cache,
	}
}

func (a *Action) Handle(ctx context.Context, token string) (int, errors.Error) {
	if token == "" {
		return 0, errors.NotFoundByToken("")
	}

	if serviceId, found := a.cache.Find(token); found {
		return serviceId, nil
	}

	serviceId, err := a.repository.FindIdByToken(ctx, token)

	if err != nil {
		return 0, errors.Internal(err)
	}

	if serviceId == 0 {
		return 0, errors.NotFoundByToken(token)
	}

	a.cache.Set(token, serviceId)

	return serviceId, nil
}
