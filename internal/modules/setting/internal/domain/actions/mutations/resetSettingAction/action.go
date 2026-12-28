package resetSettingAction

import (
	"context"
	"sync"

	"slogger/internal/modules/setting/entities"
	"slogger/internal/modules/setting/internal/deps"
	"slogger/internal/modules/setting/internal/domain/services/definitionFinder"
	"slogger/internal/modules/setting/internal/errors"
	"slogger/internal/modules/setting/internal/repository"
)

var once sync.Once
var instance *Action

type Action struct {
	settingRepository repository.SettingRepository
	definitionFinder  *definitionFinder.Service
}

func Get() *Action {
	once.Do(func() {
		instance = New(
			deps.Get().SettingRepository,
			definitionFinder.Get(),
		)
	})

	return instance
}

func New(
	settingRepository repository.SettingRepository,
	definitions *definitionFinder.Service,
) *Action {
	return &Action{
		settingRepository: settingRepository,
		definitionFinder:  definitions,
	}
}

func (a *Action) Handle(ctx context.Context, key entities.SettingKey) errors.Error {
	if a.definitionFinder.Find(key) == nil {
		return errors.UnknownKey(string(key))
	}

	if err := a.settingRepository.Delete(ctx, string(key)); err != nil {
		return errors.Internal(err)
	}

	return nil
}
