package findSettingValueAction

import (
	"context"
	"sync"

	"slogger/internal/modules/setting/entities"
	"slogger/internal/modules/setting/internal/deps"
	"slogger/internal/modules/setting/internal/domain/services/definitionFinder"
	"slogger/internal/modules/setting/internal/domain/services/valueResolver"
	"slogger/internal/modules/setting/internal/errors"
	"slogger/internal/modules/setting/internal/parameters"
	"slogger/internal/modules/setting/internal/repository"
)

var once sync.Once
var instance *Action

type Action struct {
	rawSettingRepository repository.RawSettingRepository
	definitionFinder     *definitionFinder.Service
	valueResolver        *valueResolver.Service
}

func Get() *Action {
	once.Do(func() {
		instance = New(
			deps.Get().RawSettingRepository,
			definitionFinder.Get(),
			valueResolver.Get(),
		)
	})

	return instance
}

func New(
	rawSettingRepository repository.RawSettingRepository,
	definitions *definitionFinder.Service,
	resolver *valueResolver.Service,
) *Action {
	return &Action{
		rawSettingRepository: rawSettingRepository,
		definitionFinder:     definitions,
		valueResolver:        resolver,
	}
}

func (a *Action) Handle(ctx context.Context, key entities.SettingKey) (int, errors.Error) {
	def := a.definitionFinder.Find(key)
	if def == nil {
		return 0, errors.UnknownKey(string(key))
	}

	rawKey := string(key)
	stored, err := a.rawSettingRepository.FindOne(ctx, &parameters.FindSettingParams{
		Key: &rawKey,
	})

	if err != nil {
		return 0, errors.Internal(err)
	}

	storedValue, _ := a.valueResolver.ResolveStored(def, stored)
	if storedValue != nil {
		return *storedValue, nil
	}

	return def.DefaultValue(), nil
}
