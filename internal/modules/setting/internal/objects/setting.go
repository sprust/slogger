package objects

import "time"

type Setting struct {
	definition   *SettingDefinition
	value        int
	defaultValue int
	isOverridden bool
	updatedAt    *time.Time
}

func NewSetting(
	definition *SettingDefinition,
	value int,
	defaultValue int,
	isOverridden bool,
	updatedAt *time.Time,
) *Setting {
	return &Setting{
		definition:   definition,
		value:        value,
		defaultValue: defaultValue,
		isOverridden: isOverridden,
		updatedAt:    updatedAt,
	}
}

func (s *Setting) Definition() *SettingDefinition {
	return s.definition
}

func (s *Setting) Value() int {
	return s.value
}

func (s *Setting) DefaultValue() int {
	return s.defaultValue
}

func (s *Setting) IsOverridden() bool {
	return s.isOverridden
}

func (s *Setting) UpdatedAt() *time.Time {
	return s.updatedAt
}
