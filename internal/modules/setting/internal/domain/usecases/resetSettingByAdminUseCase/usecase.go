package resetSettingByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/setting/entities"
	"slogger/internal/modules/setting/internal/domain/actions/mutations/resetSettingAction"
	"slogger/internal/modules/setting/internal/errors"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	resetSettingAction *resetSettingAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(resetSettingAction.Get())
	})

	return instance
}

func New(resetSetting *resetSettingAction.Action) *UseCase {
	return &UseCase{
		resetSettingAction: resetSetting,
	}
}

func (u *UseCase) Handle(ctx context.Context, key entities.SettingKey) errors.Error {
	return u.resetSettingAction.Handle(ctx, key)
}
