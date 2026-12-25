package parameters

import "slogger/internal/platform/mysql"

type WatcherSortField string

const (
	WatcherSortFieldId WatcherSortField = "id"
)

type WatcherSort struct {
	Field     WatcherSortField
	Direction mysql.SortDirection
}

type FindWatcherParams struct {
	Id            *int
	Ids           *[]int
	Enabled       *bool
	HasTraceMatch *bool
	WithDeleted   bool
	Sort          []WatcherSort
	Limit         *int64
	Offset        *int64
}
