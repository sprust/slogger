package parameters

import "slogger/internal/platform/mysql"

type McpSortField string

const (
	McpSortFieldId McpSortField = "id"
)

type McpSort struct {
	Field     McpSortField
	Direction mysql.SortDirection
}

type FindMcpParams struct {
	Id      *int
	Ids     *[]int
	Token   *string
	Enabled *bool
	Sort    []McpSort
	Limit   *int64
	Offset  *int64
}
