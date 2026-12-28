package updateSettingAction

import (
	"context"
	"strconv"
	"sync"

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
	settingRepository repository.SettingRepository
	definitionFinder  *definitionFinder.Service
	valueResolver     *valueResolver.Service
}

func Get() *Action {
	once.Do(func() {
		instance = New(
			deps.Get().SettingRepository,
			definitionFinder.Get(),
			valueResolver.Get(),
		)
	})

	return instance
}

func New(
	settingRepository repository.SettingRepository,
	definitions *definitionFinder.Service,
	resolver *valueResolver.Service,
) *Action {
	return &Action{
		settingRepository: settingRepository,
		definitionFinder:  definitions,
		valueResolver:     resolver,
	}
}

func (a *Action) Handle(ctx context.Context, params *parameters.UpdateSettingParams) errors.Error {
	def := a.definitionFinder.Find(params.Key())
	if def == nil {
		return errors.UnknownKey(string(params.Key()))
	}

	if !a.valueResolver.IsValid(def, params.Value()) {
		return errors.OutOfRange(def.EnvName(), def.Min(), def.Max(), params.Value())
	}

	err := a.settingRepository.Upsert(
		ctx,
		parameters.NewUpsertSettingParams(
			string(params.Key()),
			strconv.Itoa(params.Value()),
		),
	)

	if err != nil {
		return errors.Internal(err)
	}

	return nil
}
