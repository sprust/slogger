package settingHttp

import (
	"time"

	"slogger/internal/modules/setting/internal/objects"
)

const dateTimeFormat = "2006-01-02 15:04:05"

type settingResource struct {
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

func makeSettingResources(items []*objects.Setting) []settingResource {
	resources := make([]settingResource, 0, len(items))

	for _, item := range items {
		def := item.Definition()
		resources = append(resources, settingResource{
			Key:          string(def.Key()),
			EnvName:      def.EnvName(),
			Description:  def.Description(),
			Value:        item.Value(),
			DefaultValue: item.DefaultValue(),
			Min:          def.Min(),
			Max:          def.Max(),
			IsOverridden: item.IsOverridden(),
			UpdatedAt:    formatNullableDateTime(item.UpdatedAt()),
		})
	}

	return resources
}

func formatNullableDateTime(value *time.Time) *string {
	if value == nil {
		return nil
	}

	formatted := value.UTC().Format(dateTimeFormat)

	return &formatted
}
