package parameters

import (
	"time"

	"slogger/internal/platform/mysql"
)

type UserTokenSortField string

const (
	UserTokenSortFieldId UserTokenSortField = "id"
)

type UserTokenSort struct {
	Field     UserTokenSortField
	Direction mysql.SortDirection
}

type FindUserTokenParams struct {
	Id           *int
	UserId       *int
	Token        *string
	ExpiresAfter *time.Time
	Sort         []UserTokenSort
	Limit        *int64
	Offset       *int64
}
