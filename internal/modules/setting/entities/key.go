package entities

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
