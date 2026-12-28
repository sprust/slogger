package settingHttp

import (
	"sync"

	"slogger/internal/modules/setting/internal/deps"
	"slogger/internal/modules/setting/internal/domain/actions/mutations/resetSettingAction"
	"slogger/internal/modules/setting/internal/domain/actions/mutations/updateSettingAction"
	"slogger/internal/modules/setting/internal/domain/actions/queries/findSettingsAction"
	"slogger/internal/modules/setting/internal/domain/services/definitionFinder"
	"slogger/internal/modules/setting/internal/domain/services/valueResolver"
	"slogger/internal/modules/setting/internal/domain/usecases/findSettingsByAdminUseCase"
	"slogger/internal/modules/setting/internal/domain/usecases/resetSettingByAdminUseCase"
	"slogger/internal/modules/setting/internal/domain/usecases/updateSettingByAdminUseCase"
	"slogger/internal/platform/mysql"
)

var once sync.Once
var instance *Handler

func Init() *Handler {
	once.Do(func() {
		instance = NewHandler(
			findSettingsByAdminUseCase.Get(),
			updateSettingByAdminUseCase.Get(),
			resetSettingByAdminUseCase.Get(),
		)
	})

	return instance
}

func NewWithConnection(
	conn *mysql.Connection,
	tracesLifetimeHours int,
	logsNginxKeepDays int,
) *Handler {
	dependencies := deps.New(conn)
	definitions := definitionFinder.New(tracesLifetimeHours, logsNginxKeepDays)
	resolver := valueResolver.New()

	return NewHandler(
		findSettingsByAdminUseCase.New(
			findSettingsAction.New(dependencies.RawSettingRepository, definitions, resolver),
		),
		updateSettingByAdminUseCase.New(
			updateSettingAction.New(dependencies.SettingRepository, definitions, resolver),
		),
		resetSettingByAdminUseCase.New(
			resetSettingAction.New(dependencies.SettingRepository, definitions),
		),
	)
}
