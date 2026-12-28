package settingHttp

import (
	"slogger/internal/modules/setting/internal/objects"
	"slogger/pkg/foundation/httpserver/resource"
)

type SettingResource struct {
	resource.Base

	Key          string  `json:"key"`
	EnvName      string  `json:"env_name"`
	Description  string  `json:"description"`
	Value        int     `json:"value"`
	DefaultValue int     `json:"default_value"`
	Min          int     `json:"min"`
	Max          int     `json:"max"`
	IsOverridden bool    `json:"is_overridden"`
	UpdatedAt    *string `json:"updated_at"`
}

func NewSettingResource(item *objects.Setting) *SettingResource {
	def := item.Definition()

	return &SettingResource{
		Key:          string(def.Key()),
		EnvName:      def.EnvName(),
		Description:  def.Description(),
		Value:        item.Value(),
		DefaultValue: item.DefaultValue(),
		Min:          def.Min(),
		Max:          def.Max(),
		IsOverridden: item.IsOverridden(),
		UpdatedAt:    resource.FormatNullableDateTime(item.UpdatedAt()),
	}
}
