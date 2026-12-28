package setting

import (
	"context"

	"slogger/internal/modules/setting/entities"
	"slogger/internal/modules/setting/internal/deps"
	"slogger/internal/modules/setting/internal/domain/actions/queries/findSettingValueAction"
	"slogger/internal/modules/setting/internal/domain/services/definitionFinder"
	"slogger/internal/modules/setting/internal/domain/services/valueResolver"
	"slogger/internal/platform/mysql"
)

type Setting struct {
	findSettingValue *findSettingValueAction.Action
}

func Init() *Setting {
	return &Setting{
		findSettingValue: findSettingValueAction.Get(),
	}
}

func NewWithConnection(
	conn *mysql.Connection,
	tracesLifetimeHours int,
	logsNginxKeepDays int,
) *Setting {
	dependencies := deps.New(conn)

	return &Setting{
		findSettingValue: findSettingValueAction.New(
			dependencies.RawSettingRepository,
			definitionFinder.New(tracesLifetimeHours, logsNginxKeepDays),
			valueResolver.New(),
		),
	}
}

func (s *Setting) FindValue(ctx context.Context, key entities.SettingKey) (int, error) {
	value, err := s.findSettingValue.Handle(ctx, key)

	if err != nil {
		return 0, err
	}

	return value, nil
}
