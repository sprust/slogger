package findSettingsAction

import (
	"context"
	"sync"

	"slogger/internal/modules/setting/internal/deps"
	"slogger/internal/modules/setting/internal/domain/services/definitionFinder"
	"slogger/internal/modules/setting/internal/domain/services/valueResolver"
	"slogger/internal/modules/setting/internal/errors"
	"slogger/internal/modules/setting/internal/objects"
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

func (a *Action) Handle(ctx context.Context) ([]*objects.Setting, errors.Error) {
	storedRows, err := a.rawSettingRepository.FindMany(ctx, &parameters.FindSettingParams{})

	if err != nil {
		return nil, errors.Internal(err)
	}

	storedByKey := make(map[string]*objects.RawSetting, len(storedRows))
	for _, row := range storedRows {
		storedByKey[row.Key()] = row
	}

	definitions := a.definitionFinder.FindAll()
	result := make([]*objects.Setting, 0, len(definitions))

	for _, def := range definitions {
		raw := storedByKey[string(def.Key())]
		storedValue, updatedAt := a.valueResolver.ResolveStored(def, raw)

		effectiveValue := def.DefaultValue()
		isOverridden := false
		if storedValue != nil {
			effectiveValue = *storedValue
			isOverridden = true
		}

		result = append(
			result,
			objects.NewSetting(
				def,
				effectiveValue,
				def.DefaultValue(),
				isOverridden,
				updatedAt,
			),
		)
	}

	return result, nil
}
