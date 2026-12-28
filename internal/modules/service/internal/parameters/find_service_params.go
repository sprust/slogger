package parameters

import "slogger/internal/platform/mysql"

type ServiceSortField string

const (
	ServiceSortFieldId       ServiceSortField = "id"
	ServiceSortFieldPosition ServiceSortField = "position"
)

type ServiceSort struct {
	Field     ServiceSortField
	Direction mysql.SortDirection
}

type FindServiceParams struct {
	Id        *int
	ExceptId  *int
	Ids       *[]int
	ApiToken  *string
	UniqueKey *string
	Sort      []ServiceSort
	Limit     *int64
	Offset    *int64
}
