package parameters

import "slogger/internal/platform/mysql"

type SettingSortField string

const (
	SettingSortFieldId  SettingSortField = "id"
	SettingSortFieldKey SettingSortField = "key"
)

type SettingSort struct {
	Field     SettingSortField
	Direction mysql.SortDirection
}

type FindSettingParams struct {
	Id     *int
	Key    *string
	Keys   *[]string
	Sort   []SettingSort
	Limit  *int64
	Offset *int64
}
