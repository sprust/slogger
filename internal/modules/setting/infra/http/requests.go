package settingHttp

import "slogger/internal/modules/setting/entities"

type settingKeyRequest struct {
	Key entities.SettingKey `path:"key" json:"-"`
}

type updateSettingRequest struct {
	Key   entities.SettingKey `path:"key" json:"-"`
	Value *int                `json:"value" validate:"required"`
}
