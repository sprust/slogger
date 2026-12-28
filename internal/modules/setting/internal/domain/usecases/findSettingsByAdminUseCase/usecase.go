package findSettingsByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/setting/internal/domain/actions/queries/findSettingsAction"
	"slogger/internal/modules/setting/internal/errors"
	"slogger/internal/modules/setting/internal/objects"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	findSettingsAction *findSettingsAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(findSettingsAction.Get())
	})

	return instance
}

func New(findSettings *findSettingsAction.Action) *UseCase {
	return &UseCase{
		findSettingsAction: findSettings,
	}
}

func (u *UseCase) Handle(ctx context.Context) ([]*objects.Setting, errors.Error) {
	return u.findSettingsAction.Handle(ctx)
}
