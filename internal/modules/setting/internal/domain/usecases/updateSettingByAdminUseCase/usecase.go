package updateSettingByAdminUseCase

import (
	"context"
	"sync"

	"slogger/internal/modules/setting/internal/domain/actions/mutations/updateSettingAction"
	"slogger/internal/modules/setting/internal/errors"
	"slogger/internal/modules/setting/internal/parameters"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	updateSettingAction *updateSettingAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(updateSettingAction.Get())
	})

	return instance
}

func New(updateSetting *updateSettingAction.Action) *UseCase {
	return &UseCase{
		updateSettingAction: updateSetting,
	}
}

func (u *UseCase) Handle(ctx context.Context, params *parameters.UpdateSettingParams) errors.Error {
	return u.updateSettingAction.Handle(ctx, params)
}
