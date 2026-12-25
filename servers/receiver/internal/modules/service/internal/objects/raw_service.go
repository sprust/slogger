package objects

import "time"

// RawService mirrors the columns of the `services` table in migration order.
type RawService struct {
	Id        int
	Name      string
	UniqueKey string
	ApiToken  string
	Position  int
	CreatedAt *time.Time
	UpdatedAt *time.Time
}
