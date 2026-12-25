package parameters

import "slogger/internal/platform/mysql"

type UserSortField string

const (
	UserSortFieldId UserSortField = "id"
)

type UserSort struct {
	Field     UserSortField
	Direction mysql.SortDirection
}

type FindUserParams struct {
	Id     *int
	Ids    *[]int
	Email  *string
	Sort   []UserSort
	Limit  *int64
	Offset *int64
}
