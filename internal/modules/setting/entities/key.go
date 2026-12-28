package entities

import "fmt"

type SettingKey string

const (
	SettingKeyTracesLifetimeHours SettingKey = "traces_lifetime_hours"
	SettingKeyLogsNginxKeepDays   SettingKey = "logs_nginx_keep_days"
)

func AllSettingKeys() []SettingKey {
	return []SettingKey{
		SettingKeyTracesLifetimeHours,
		SettingKeyLogsNginxKeepDays,
	}
}

func ParseSettingKey(raw string) (SettingKey, bool) {
	switch SettingKey(raw) {
	case SettingKeyTracesLifetimeHours:
		return SettingKeyTracesLifetimeHours, true
	case SettingKeyLogsNginxKeepDays:
		return SettingKeyLogsNginxKeepDays, true
	default:
		return "", false
	}
}

func (k *SettingKey) UnmarshalText(text []byte) error {
	parsed, ok := ParseSettingKey(string(text))
	if !ok {
		return fmt.Errorf("invalid setting key: %q", string(text))
	}

	*k = parsed

	return nil
}
