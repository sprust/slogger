package objects

import "slogger/internal/modules/setting/entities"

type SettingDefinition struct {
	key          entities.SettingKey
	envName      string
	defaultValue int
	min          int
	max          int
	description  string
}

func NewSettingDefinition(
	key entities.SettingKey,
	envName string,
	defaultValue int,
	min int,
	max int,
	description string,
) *SettingDefinition {
	return &SettingDefinition{
		key:          key,
		envName:      envName,
		defaultValue: defaultValue,
		min:          min,
		max:          max,
		description:  description,
	}
}

func (d *SettingDefinition) Key() entities.SettingKey {
	return d.key
}

func (d *SettingDefinition) EnvName() string {
	return d.envName
}

func (d *SettingDefinition) DefaultValue() int {
	return d.defaultValue
}

func (d *SettingDefinition) Min() int {
	return d.min
}

func (d *SettingDefinition) Max() int {
	return d.max
}

func (d *SettingDefinition) Description() string {
	return d.description
}
