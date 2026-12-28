package parameters

import "slogger/internal/modules/setting/entities"

type UpdateSettingParams struct {
	key   entities.SettingKey
	value int
}

func NewUpdateSettingParams(key entities.SettingKey, value int) *UpdateSettingParams {
	return &UpdateSettingParams{
		key:   key,
		value: value,
	}
}

func (p *UpdateSettingParams) Key() entities.SettingKey {
	return p.key
}

func (p *UpdateSettingParams) Value() int {
	return p.value
}
