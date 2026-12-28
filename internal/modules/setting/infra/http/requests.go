package settingHttp

type updateSettingRequest struct {
	Value *int `json:"value" validate:"required"`
}
